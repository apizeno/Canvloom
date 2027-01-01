package agent

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol"
	"github.com/google/uuid"
)

var (
	ErrRunNotFound          = errors.New("quality run not found or expired")
	ErrRunCanceled          = errors.New("quality run canceled")
	ErrRunFinalized         = errors.New("quality run already finalized")
	ErrQualityLoopDisabled  = errors.New("quality loop is disabled for this run")
	ErrRevisionMismatch     = errors.New("revisionId or htmlSha256 does not match authoritative active revision")
	ErrRevisionAlreadyRated = errors.New("revision has already been critiqued")
	ErrIdempotencyConflict  = errors.New("idempotency key reused with different request payload")
	ErrNoEligibleCandidate  = errors.New("no technically valid, non-truncated, renderable candidate revision exists")
	ErrRepairRoundLimitHit  = errors.New("maximum visual repair rounds reached")
)

// CachedHTTPResponse preserves both the original HTTP status code and request digest
// for strict idempotency replay and conflict detection.
type CachedHTTPResponse struct {
	StatusCode  int
	RequestHash string
	Body        []byte
}

const (
	defaultMaxActiveRuns = 128
	defaultRunTTL        = 30 * time.Minute
)

// CandidateRevision is an immutable snapshot of an initial, user-patched, or repaired HTML candidate.
type CandidateRevision struct {
	RevisionID        string                          `json:"revisionId"`
	ParentID          string                          `json:"parentId,omitempty"`
	Round             int                             `json:"round"`
	Source            string                          `json:"source,omitempty"`          // initial | user_edit | quality_loop_local | quality_loop_full | rollback
	EditMode          string                          `json:"editMode,omitempty"`        // full_gen | local_patch | full_repair | rollback
	TargetObjectIDs   []string                        `json:"targetObjectIds,omitempty"` // objects touched by local patch
	PatchSummary      string                          `json:"patchSummary,omitempty"`
	HTML              string                          `json:"-"`
	HTMLSHA256        string                          `json:"htmlSha256"`
	Spec              *spec.MotionSpec                `json:"-"`
	SpecSHA256        string                          `json:"specSha256,omitempty"`
	AssetManifest     []spec.MotionAssetManifestEntry `json:"assetManifest,omitempty"`
	Truncated         bool                            `json:"truncated"`
	Technical         critic.TechnicalReport          `json:"technical"`
	RenderStatus      string                          `json:"renderStatus"`                // not_rendered | succeeded | partial | capture_failed | render_failed | timeout
	RuntimeVerified   bool                            `json:"runtimeVerified,omitempty"`   // true ONLY after real browser runtime verification passes
	VerificationState string                          `json:"verificationState,omitempty"` // pending_runtime_verification | runtime_verified | user_accepted_unverified | promoted_auto_repair | verification_failed_rolled_back
	VerificationNote  string                          `json:"verificationNote,omitempty"`
	Capture           *critic.RenderCaptureResult     `json:"capture,omitempty"`
	IntegrityReport   *critic.IntegrityReport         `json:"integrityReport,omitempty"`
	Critique          *critic.VisualCritiqueReport    `json:"critique,omitempty"`
	RepairPlan        *RepairPlan                     `json:"repairPlan,omitempty"`
	Eligible          bool                            `json:"eligible"`
}

// QualityLoopRevisionSummary is the sanitized per-revision summary embedded in RunReport.
type QualityLoopRevisionSummary struct {
	RevisionID               string   `json:"revisionId"`
	ParentID                 string   `json:"parentId,omitempty"`
	Round                    int      `json:"round"`
	Source                   string   `json:"source,omitempty"`
	EditMode                 string   `json:"editMode,omitempty"`
	HTMLSHA256               string   `json:"htmlSha256"`
	SpecSHA256               string   `json:"specSha256,omitempty"`
	Truncated                bool     `json:"truncated"`
	TechnicalPassed          bool     `json:"technicalPassed"`
	RenderStatus             string   `json:"renderStatus"`
	RuntimeVerified          bool     `json:"runtimeVerified,omitempty"`
	VerificationState        string   `json:"verificationState,omitempty"`
	IntegrityStatus          string   `json:"integrityStatus,omitempty"`
	IntegrityFailureCategory string   `json:"integrityFailureCategory,omitempty"`
	EvaluationStatus         string   `json:"evaluationStatus"`
	ArtisticScore            *float64 `json:"artisticScore,omitempty"`
	CriticalDefects          int      `json:"criticalDefects"`
	MajorDefects             int      `json:"majorDefects"`
	Eligible                 bool     `json:"eligible"`
}

// QualityLoopReport records the Q2 closed-loop execution summary inside RunReport.
type QualityLoopReport struct {
	RunID              string                       `json:"runId"`
	Enabled            bool                         `json:"enabled"`
	Status             string                       `json:"status"` // pending | passed | best_effort_draft | degraded_no_vision | degraded_budget | degraded_capture | degraded_critique_error | user_accepted_draft | canceled | failed
	MaxRepairRounds    int                          `json:"maxRepairRounds"`
	RoundsCompleted    int                          `json:"roundsCompleted"`
	ActiveRevisionID   string                       `json:"activeRevisionId"`
	SelectedRevisionID string                       `json:"selectedRevisionId,omitempty"`
	RolledBack         bool                         `json:"rolledBack"`
	SelectionReason    string                       `json:"selectionReason,omitempty"`
	StopReason         string                       `json:"stopReason,omitempty"`
	Revisions          []QualityLoopRevisionSummary `json:"revisions,omitempty"`
}

// HashHTML computes the hex SHA-256 digest of a candidate HTML document.
func HashHTML(html string) string {
	sum := sha256.Sum256([]byte(html))
	return hex.EncodeToString(sum[:])
}

// IsQualityLoopDisabledEnv checks the ablation toggle env var.
func IsQualityLoopDisabledEnv() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("CANVLOOM_MOTION_DISABLE_QUALITY_LOOP")))
	return v == "1" || v == "true" || v == "yes"
}

// MaxRepairRoundsForMode returns the Q2 bounded visual repair round ceiling.
func MaxRepairRoundsForMode(mode string, disabled bool) int {
	if disabled {
		return 0
	}
	switch normalizeMode(mode) {
	case "pro":
		return 2
	case "standard":
		return 1
	default:
		return 0
	}
}

// CandidateSelector enforces hard eligibility gates, comparable evaluation rules,
// and deterministic best-version selection with rollback on regression.
type CandidateSelector struct{}

// IsEligible returns true only when a candidate is non-empty, non-truncated,
// passes Layer 1 technical hard-gate, and has not suffered an actual browser render failure.
func (CandidateSelector) IsEligible(rev CandidateRevision) bool {
	if rev.VerificationState == "verification_failed_rolled_back" ||
		rev.VerificationState == "user_rejected_rolled_back" ||
		rev.VerificationState == "runtime_verification_failed" {
		return false
	}
	return strings.TrimSpace(rev.HTML) != "" &&
		!rev.Truncated &&
		rev.Technical.Passed &&
		rev.RenderStatus != "render_failed"
}

func countDefects(rep *critic.VisualCritiqueReport) (critical, majorVisual, majorIntent, majorAll int) {
	if rep == nil {
		return 0, 0, 0, 0
	}
	for _, d := range rep.Defects {
		switch d.Severity {
		case "critical":
			critical++
			if d.Type == "intent_mismatch" {
				majorIntent++
			}
		case "major":
			majorAll++
			if d.Category != "subjective_aesthetic" {
				majorVisual++
			}
			if d.Type == "intent_mismatch" {
				majorIntent++
			}
		}
	}
	return
}

func hasComparableEvaluation(base, cand *critic.VisualCritiqueReport) (bool, string) {
	if base == nil || cand == nil {
		return false, "missing critique report"
	}
	if base.SchemaVersion != cand.SchemaVersion {
		return false, "evaluation schema mismatch"
	}
	if base.ProtocolVersion != "" && cand.ProtocolVersion != "" && base.ProtocolVersion != cand.ProtocolVersion {
		return false, fmt.Sprintf("evaluation protocol mismatch (%s -> %s)", base.ProtocolVersion, cand.ProtocolVersion)
	}
	if base.Model != "" && cand.Model != "" && base.Model != cand.Model {
		return false, fmt.Sprintf("evaluation model changed (%s -> %s)", base.Model, cand.Model)
	}
	// Candidate cannot win by shrinking coverage or dropping sampled frames.
	if len(cand.Coverage) < len(base.Coverage) {
		return false, fmt.Sprintf("coverage shrank (%d -> %d)", len(base.Coverage), len(cand.Coverage))
	}
	baseCov := map[string]bool{}
	for _, c := range base.Coverage {
		baseCov[c] = true
	}
	candCov := map[string]bool{}
	for _, c := range cand.Coverage {
		candCov[c] = true
	}
	for dim := range baseCov {
		if !candCov[dim] {
			return false, fmt.Sprintf("candidate dropped evaluated dimension %q", dim)
		}
	}
	if base.SampledFrameCount > 0 && cand.SampledFrameCount < base.SampledFrameCount {
		return false, fmt.Sprintf("sampled frame count shrank (%d -> %d)", base.SampledFrameCount, cand.SampledFrameCount)
	}
	if len(base.SampledTimestamps) > 0 && len(cand.SampledTimestamps) > 0 {
		overlapping := 0
		for _, bt := range base.SampledTimestamps {
			for _, ct := range cand.SampledTimestamps {
				if math.Abs(bt-ct) <= 0.5 {
					overlapping++
					break
				}
			}
		}
		minOverlap := (len(base.SampledTimestamps) + 1) / 2
		if overlapping < minOverlap {
			return false, fmt.Sprintf("insufficient shared sampled timestamps (%d/%d matched)", overlapping, len(base.SampledTimestamps))
		}
		for _, d := range base.Defects {
			if !critic.IsBlockingVisualDefect(d) {
				continue
			}
			if d.TimeRange[0] > 0 || d.TimeRange[1] > 0 {
				covered := false
				for _, ct := range cand.SampledTimestamps {
					if ct >= d.TimeRange[0]-0.5 && ct <= d.TimeRange[1]+0.5 {
						covered = true
						break
					}
				}
				if !covered {
					return false, fmt.Sprintf("prior blocking defect %s time range [%.2f, %.2f] was not re-sampled", d.ID, d.TimeRange[0], d.TimeRange[1])
				}
			}
		}
	}
	return true, ""
}

// ShouldPromoteCandidate decides whether cand strictly improves upon (or safely replaces) best.
// Returns (promote bool, reason string). When promote is false, the caller keeps best (rollback).
func (s CandidateSelector) ShouldPromoteCandidate(best *CandidateRevision, cand CandidateRevision) (bool, string) {
	if !s.IsEligible(cand) {
		return false, "candidate failed technical hard-gate, was truncated, or failed browser render"
	}
	if best == nil || !s.IsEligible(*best) {
		return true, "first eligible candidate revision"
	}

	bestEvalOK := best.Critique != nil && (best.Critique.EvaluationStatus == "evaluated" || best.Critique.EvaluationStatus == "partial")
	candEvalOK := cand.Critique != nil && (cand.Critique.EvaluationStatus == "evaluated" || cand.Critique.EvaluationStatus == "partial")

	if !candEvalOK {
		if bestEvalOK {
			return false, "repair candidate lacks valid visual evaluation; retaining evaluated best version"
		}
		return false, "neither candidate has valid visual evaluation; retaining initial eligible draft"
	}
	if !bestEvalOK {
		return true, "candidate completed valid visual evaluation while prior revision was unevaluated"
	}

	if ok, why := hasComparableEvaluation(best.Critique, cand.Critique); !ok {
		return false, fmt.Sprintf("incomparable evaluation (%s); rolling back to previous best", why)
	}

	bCrit, bMajVis, bIntent, bMajAll := countDefects(best.Critique)
	cCrit, cMajVis, cIntent, cMajAll := countDefects(cand.Critique)

	// Reject any repair that introduces new critical defects, new intent mismatch,
	// or new major objective visual defects (cannot be masked by higher scores on other dimensions).
	if cCrit > bCrit {
		return false, fmt.Sprintf("repair introduced critical visual defects (%d -> %d); rolling back", bCrit, cCrit)
	}
	if cIntent > bIntent {
		return false, fmt.Sprintf("repair introduced user intent deviation (%d -> %d); rolling back", bIntent, cIntent)
	}
	if cMajVis > bMajVis {
		return false, fmt.Sprintf("repair introduced major visual defects (%d -> %d); rolling back", bMajVis, cMajVis)
	}
	if cCrit < bCrit {
		return true, fmt.Sprintf("repair reduced critical visual defects (%d -> %d)", bCrit, cCrit)
	}
	if cMajVis < bMajVis {
		return true, fmt.Sprintf("repair reduced major visual defects (%d -> %d)", bMajVis, cMajVis)
	}

	// Check overall passed transition.
	if cand.Critique.Passed && !best.Critique.Passed {
		return true, "repair achieved passing visual critique"
	}
	if !cand.Critique.Passed && best.Critique.Passed {
		return false, "repair regressed from passed to failed; rolling back"
	}

	// Compare authoritative artistic scores ONLY when both have full coverage and verified comparable 0-100 scale.
	if best.Critique.ArtisticScore != nil && cand.Critique.ArtisticScore != nil {
		if ok, why := hasComparableScoreScale(best.Critique, cand.Critique); ok {
			if *cand.Critique.ArtisticScore > *best.Critique.ArtisticScore {
				return true, fmt.Sprintf("repair improved artistic score (%.1f -> %.1f)", *best.Critique.ArtisticScore, *cand.Critique.ArtisticScore)
			}
			if *cand.Critique.ArtisticScore < *best.Critique.ArtisticScore {
				return false, fmt.Sprintf("repair regressed artistic score (%.1f -> %.1f); rolling back", *best.Critique.ArtisticScore, *cand.Critique.ArtisticScore)
			}
		} else {
			if cMajAll < bMajAll {
				return true, fmt.Sprintf("repair reduced total major defects (%d -> %d)", bMajAll, cMajAll)
			}
			return false, fmt.Sprintf("artistic scores excluded from comparison (%s); keeping best revision", why)
		}
	}

	if cMajAll < bMajAll {
		return true, fmt.Sprintf("repair reduced total major defects (%d -> %d)", bMajAll, cMajAll)
	}
	return false, "no measurable visual improvement over previous best; keeping best revision"
}

// hasComparableScoreScale ensures artistic score comparison never treats 0-10 vs 0-100 scale drift
// or unverified score scales as real quality improvement.
func hasComparableScoreScale(base, cand *critic.VisualCritiqueReport) (bool, string) {
	if base == nil || cand == nil {
		return false, "missing critique report"
	}
	bs := base.ScoreScale
	cs := cand.ScoreScale
	// Legacy reports without ProtocolVersion/ScoreScale default to 0-100 ONLY if not ambiguous <=10.
	if bs == "" && base.ArtisticScore != nil {
		if *base.ArtisticScore <= 10.0 {
			bs = critic.ScoreScaleAmbiguousLow
		} else {
			bs = critic.ScoreScale0To100
		}
	}
	if cs == "" && cand.ArtisticScore != nil {
		if *cand.ArtisticScore <= 10.0 {
			cs = critic.ScoreScaleAmbiguousLow
		} else {
			cs = critic.ScoreScale0To100
		}
	}
	if bs != critic.ScoreScale0To100 {
		return false, fmt.Sprintf("baseline score scale %q is not verified 0-100", bs)
	}
	if cs != critic.ScoreScale0To100 {
		return false, fmt.Sprintf("candidate score scale %q is not verified 0-100", cs)
	}
	return true, ""
}

// QualityRun is the server-authoritative state container for one motion generation
// and its bounded Q2 QualityLoop (critique -> targeted repair -> re-verify -> select/rollback).
type QualityRun struct {
	mu sync.Mutex

	// Lock-free cancellation primitives so cancel/accept_draft aborts in-flight LLM calls
	// immediately without waiting for run.mu, while preserving the exact user stop intent.
	cancelMu       sync.Mutex
	runCtx         context.Context
	runCancel      context.CancelFunc
	stopIntent     string // "" | "cancel" | "accept_draft"
	canceledAt     atomic.Bool
	hasImplemented atomic.Bool

	RunID     string
	Source    string // generate | manual_audit
	CreatedAt time.Time
	ExpiresAt time.Time
	Deadline  time.Time // non-zero when MaxWallTimeSeconds > 0
	Canceled  bool
	Finalized bool
	FinalResp *CachedHTTPResponse

	// Original generation context
	Prompt             string
	StylePreset        string
	AspectRatio        string
	DurationSec        int
	LogoURL            string
	Language           string
	Mode               string
	DisableTaskRouting bool
	RecipeID           string
	TemplateID         string
	TemplateVersion    string
	Spec               *spec.MotionSpec
	GenProviderID      string
	GenChannelID       string
	GenModelID         string
	GenProtocolType    string
	GenRouteMode       string
	GenCapabilities    ModelCapabilities
	GenInputPrice      *float64
	GenOutputPrice     *float64
	SamplingPlan       critic.SamplingPlan
	MaxRepairRounds    int
	Enabled            bool

	// Shared authoritative Q1 budget & report state
	Tracker              *BudgetTracker
	BaseReport           RunReport
	PriorDegradedReasons []string
	StageReports         []StageExecutionReport

	// Immutable revision history & separate pointers
	Revisions          []CandidateRevision
	ActiveRevisionID   string
	SelectedRevisionID string
	RoundsCompleted    int
	RolledBack         bool
	SelectionReason    string
	StopReason         string
	QualityLoopStatus  string

	// Q4 Creative Design & Styleframe authoritative state
	CreativeDesignEnabled      bool
	InteractiveConceptSelect   bool
	DesignPhase                string // "" | awaiting_user_selection | awaiting_styleframes | ready_to_implement | implemented | failed
	Exploration                *CreativeExplorationRecord
	CreativeBrief              *CreativeBrief
	FrozenArtDirection         *FrozenArtDirection
	Styleframes                []StyleframeArtifact
	DesignRevisions            []DesignRevisionEvent
	ConsistencyReport          *StyleframeConsistencyReport
	PromptFootprints           []PromptFootprint
	DesignEvidenceAssetID      string
	DesignEvidencePersistState string // persisted | failed | not_configured
	StyleframeImagesAttached   int
	AttachedStyleframes        []AttachedStyleframeRef

	// Q5 Reference Library 2.0 & Composable Primitives pinned run config
	VisualReferencesEnabled  bool
	Q5PrimitivesEnabled      bool
	ReferenceIDs             []string
	AttachedVisualReferences []AttachedVisualReference

	// Q6 Narrative Director & MotionSpec 2.0 pinned run config
	Q6RequestedFlags    Q6RequestedFlags
	Q6EffectiveFlags    *Q6EffectiveFlags
	NarrativeOverride   *NarrativeOverride
	ObjectBindingReport *critic.ObjectBindingReport

	// Q7 Multimodal Assets, Verified Styleframe & Three.js Hybrid unified run state
	Q7EffectiveFlags               *Q7EffectiveFlags
	Q7Report                       *Q7MultimodalReport
	AuthorizedAssets               []spec.MotionAssetManifestEntry
	NativeStyleframeImages         []protocol.ImageInput
	AssetManifestAudit             *critic.AssetManifestAuditReport
	EnableVisualQualityDiagnostics bool
	BaselineSpec                   *spec.MotionSpec
	RecipeEnteredPlanning          bool
	RecipeEnteredImplementing      bool
	VisualQualityDiagnostics       *critic.VisualQualityDiagnosticReport

	// Idempotency response cache keyed by "action:revisionId:idempotencyKey"
	IdempotencyCache map[string]CachedHTTPResponse
}

// HasImplementedMotion returns true (lock-free) once at least one motion HTML revision exists.
func (r *QualityRun) HasImplementedMotion() bool {
	return r.hasImplemented.Load()
}

// MarkImplementedMotion records (lock-free) that a motion HTML revision now exists.
func (r *QualityRun) MarkImplementedMotion() {
	r.hasImplemented.Store(true)
}

// HasImplementedMotionLocked returns true once at least one final motion HTML
// candidate revision has been created (distinguishes pre-implementation Q4 design
// phases from post-implementation runs).
func (r *QualityRun) HasImplementedMotionLocked() bool {
	if len(r.Revisions) > 0 {
		r.hasImplemented.Store(true)
		return true
	}
	return false
}

// FindStyleframeLocked returns the latest immutable version for a StyleframeID.
func (r *QualityRun) FindStyleframeLocked(sfID string) *StyleframeArtifact {
	var best *StyleframeArtifact
	for i := range r.Styleframes {
		if r.Styleframes[i].Spec.StyleframeID == sfID {
			if best == nil || r.Styleframes[i].Version >= best.Version {
				best = &r.Styleframes[i]
			}
		}
	}
	return best
}

// FindStyleframeVersionLocked returns the exact immutable version of a StyleframeID.
func (r *QualityRun) FindStyleframeVersionLocked(sfID string, version int) *StyleframeArtifact {
	for i := range r.Styleframes {
		if r.Styleframes[i].Spec.StyleframeID == sfID && r.Styleframes[i].Version == version {
			return &r.Styleframes[i]
		}
	}
	return nil
}

// HasPendingStyleframeLocked returns true if any Styleframe's latest version is still pending render.
func (r *QualityRun) HasPendingStyleframeLocked() bool {
	latest := r.ActiveStyleframesLocked()
	for _, sf := range latest {
		if sf.RenderStatus == "pending" {
			return true
		}
	}
	return false
}

// ActiveStyleframesLocked returns the latest version for each distinct StyleframeID,
// while run.Styleframes preserves the complete immutable version history (V1, V2, ...).
func (r *QualityRun) ActiveStyleframesLocked() []StyleframeArtifact {
	order := make([]string, 0, len(r.Styleframes))
	byID := make(map[string]StyleframeArtifact, len(r.Styleframes))
	for _, sf := range r.Styleframes {
		id := sf.Spec.StyleframeID
		prev, ok := byID[id]
		if !ok {
			order = append(order, id)
			byID[id] = sf
		} else if sf.Version >= prev.Version {
			byID[id] = sf
		}
	}
	out := make([]StyleframeArtifact, 0, len(order))
	for _, id := range order {
		out = append(out, byID[id])
	}
	return out
}

// InitLifecycle initializes the run-scoped cancellable context (bounded by Deadline if set).
func (r *QualityRun) InitLifecycle() {
	r.cancelMu.Lock()
	defer r.cancelMu.Unlock()
	if r.runCtx != nil {
		return
	}
	if !r.Deadline.IsZero() {
		r.runCtx, r.runCancel = context.WithDeadline(context.Background(), r.Deadline)
	} else {
		r.runCtx, r.runCancel = context.WithCancel(context.Background())
	}
}

// CancelImmediately cancels any in-flight LLM calls for this run without waiting for run.mu.
func (r *QualityRun) CancelImmediately() {
	r.CancelWithIntent("cancel")
}

// CancelWithIntent aborts in-flight LLM calls immediately while preserving whether the user
// requested "cancel" or "accept_draft" so terminal status is never misclassified.
func (r *QualityRun) CancelWithIntent(intent string) {
	if intent != "accept_draft" {
		intent = "cancel"
	}
	r.canceledAt.Store(true)
	r.cancelMu.Lock()
	if r.stopIntent == "" {
		r.stopIntent = intent
	}
	cancel := r.runCancel
	r.cancelMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// StopIntent returns the recorded lock-free user stop intent ("", "cancel", or "accept_draft").
func (r *QualityRun) StopIntent() string {
	r.cancelMu.Lock()
	defer r.cancelMu.Unlock()
	return r.stopIntent
}

// IsCanceled returns true if the run was canceled (lock-free).
func (r *QualityRun) IsCanceled() bool {
	return r.canceledAt.Load()
}

// DeriveCallContext returns a child context that cancels when EITHER parent OR the run itself
// is canceled or hits its Deadline.
func (r *QualityRun) DeriveCallContext(parent context.Context) (context.Context, context.CancelFunc) {
	r.InitLifecycle()
	r.cancelMu.Lock()
	rctx := r.runCtx
	r.cancelMu.Unlock()

	ctx, cancel := context.WithCancel(parent)
	if !r.Deadline.IsZero() {
		var dlCancel context.CancelFunc
		ctx, dlCancel = context.WithDeadline(ctx, r.Deadline)
		orig := cancel
		cancel = func() {
			dlCancel()
			orig()
		}
	}
	stop := context.AfterFunc(rctx, cancel)
	return ctx, func() {
		stop()
		cancel()
	}
}

// Lock acquires the per-run mutex (enforcing concurrency mutual exclusion across HTTP calls).
func (r *QualityRun) Lock()   { r.mu.Lock() }
func (r *QualityRun) Unlock() { r.mu.Unlock() }

// FindRevision returns a pointer to a revision by ID (caller must hold Lock).
func (r *QualityRun) FindRevision(revID string) *CandidateRevision {
	for i := range r.Revisions {
		if r.Revisions[i].RevisionID == revID {
			return &r.Revisions[i]
		}
	}
	return nil
}

// SelectedRevision returns the authoritative best candidate (caller must hold Lock).
func (r *QualityRun) SelectedRevision() *CandidateRevision {
	if r.SelectedRevisionID == "" {
		return nil
	}
	return r.FindRevision(r.SelectedRevisionID)
}

// RefreshSelectionLocked recomputes the authoritative selected revision and rollback flag
// after a revision is evaluated or added (caller must hold Lock).
func (r *QualityRun) RefreshSelectionLocked(candID string) (promoted bool, reason string) {
	sel := CandidateSelector{}
	cand := r.FindRevision(candID)
	if cand == nil {
		return false, "candidate revision not found"
	}
	cand.Eligible = sel.IsEligible(*cand)

	best := r.SelectedRevision()
	if best != nil && best.RevisionID == cand.RevisionID {
		// Re-evaluating the currently selected revision (e.g., rev-000 first critique).
		if !cand.Eligible {
			r.SelectedRevisionID = ""
			r.SelectionReason = "initial revision became ineligible after render failure"
			return false, r.SelectionReason
		}
		if cand.Critique != nil && cand.Critique.Passed {
			r.SelectionReason = "initial revision passed technical hard-gate and visual critique"
		} else {
			r.SelectionReason = "initial revision retained as best eligible candidate"
		}
		return true, r.SelectionReason
	}

	// P0 QL2 Guard: normal browser rendering (RenderStatus="succeeded") MUST NEVER
	// substitute for object-level RuntimeVerified from POST /patch/verify.
	// A quality_loop_local candidate must pass BOTH real probe verification
	// (RuntimeVerified=true) AND visual re-critique before promotion.
	if cand.Source == "quality_loop_local" && !cand.RuntimeVerified {
		r.RolledBack = true
		cand.VerificationState = "verification_failed_rolled_back"
		cand.VerificationNote = "quality_loop_local candidate rejected: missing object-level runtime probe verification (/patch/verify)"
		if best != nil {
			r.ActiveRevisionID = best.RevisionID
		}
		r.SelectionReason = cand.VerificationNote
		return false, r.SelectionReason
	}

	ok, why := sel.ShouldPromoteCandidate(best, *cand)
	if ok {
		r.SelectedRevisionID = cand.RevisionID
		r.ActiveRevisionID = cand.RevisionID
		if cand.Source == "quality_loop_local" {
			cand.RuntimeVerified = true
			cand.VerificationState = "promoted_auto_repair"
			cand.VerificationNote = "visually and runtime verified via QualityLoop re-critique: " + why
		}
		r.SelectionReason = why
		return true, why
	}
	if best != nil && cand.Round > best.Round {
		r.RolledBack = true
		if cand.Source == "quality_loop_local" {
			cand.VerificationState = "verification_failed_rolled_back"
			cand.VerificationNote = "re-critique did not confirm visual improvement; rolled back: " + why
			r.ActiveRevisionID = best.RevisionID
		}
	}
	r.SelectionReason = why
	return false, why
}

// BuildRunReportLocked synthesizes an authoritative, sanitized RunReport that
// preserves all Q1 degraded reasons, reflects shared cross-request BudgetTracker totals,
// and embeds the Q2 QualityLoop summary (caller must hold Lock).
func (r *QualityRun) BuildRunReportLocked() *RunReport {
	rep := r.BaseReport
	rep.StageReports = append([]StageExecutionReport(nil), r.StageReports...)
	rep.DegradedReasons = append([]string(nil), r.PriorDegradedReasons...)

	snap := r.Tracker.Snapshot()
	rep.TotalCalls = snap.CallsStarted
	rep.UnknownUsageCalls = snap.UnknownUsageCalls
	rep.UnknownPricingCalls = snap.UnknownPricingCalls
	if snap.UsedTotalTokens > 0 || snap.UsedInputTokens > 0 || snap.UsedOutputTokens > 0 {
		in := snap.UsedInputTokens
		out := snap.UsedOutputTokens
		tot := snap.UsedTotalTokens
		rep.TotalInputTokens = &in
		rep.TotalOutputTokens = &out
		rep.TotalTokens = &tot
	}
	if snap.UsedReasoningTokens > 0 {
		rt := snap.UsedReasoningTokens
		rep.TotalReasoningTokens = &rt
	}
	rep.EstimatedCostUSD = snap.KnownCostUSD
	rep.CostLimitExceeded = snap.CostLimitExceeded
	rep.CostOvershootUSD = snap.CostOvershootUSD
	rep.BudgetExhausted = snap.Exhausted
	if snap.Exhausted && snap.ExhaustedReason != "" {
		rep.DegradedReasons = appendUnique(rep.DegradedReasons, snap.ExhaustedReason)
	}

	// Cost enforcement status reflects multi-model pricing & usage completeness.
	rep.CostEnforcementStatus = rep.BudgetPlan.CostEnforcementStatus
	if rep.BudgetPlan.MaxCostUSD != nil && *rep.BudgetPlan.MaxCostUSD > 0 {
		if snap.UnknownPricingCalls > 0 {
			if snap.KnownCostUSD != nil {
				rep.CostEnforcementStatus = "post_call_partial_unknown_pricing"
			} else {
				rep.CostEnforcementStatus = "unenforced_unknown_pricing"
			}
			rep.DegradedReasons = appendUnique(rep.DegradedReasons, "one or more calls lacked model pricing; cost tracking is partial")
		} else if rep.CostEnforcementStatus == "post_call_enforced" && snap.UnknownUsageCalls > 0 {
			rep.CostEnforcementStatus = "post_call_partial_unknown_usage"
		}
	}

	if rep.BudgetPlan.TotalTokenCap <= 0 {
		rep.TokenCapEnforcementStatus = "not_configured"
	} else if snap.UnknownUsageCalls > 0 {
		rep.TokenCapEnforcementStatus = "best_effort_partial_unknown_usage"
	} else {
		rep.TokenCapEnforcementStatus = "best_effort_enforced"
	}

	revs := make([]QualityLoopRevisionSummary, 0, len(r.Revisions))
	for _, rev := range r.Revisions {
		evalSt := "not_evaluated"
		var artScore *float64
		var critCnt, majCnt int
		if rev.Critique != nil {
			evalSt = rev.Critique.EvaluationStatus
			artScore = rev.Critique.ArtisticScore
			c, _, _, m := countDefects(rev.Critique)
			critCnt, majCnt = c, m
		}
		var intSt, intCat string
		if rev.IntegrityReport != nil {
			intSt = rev.IntegrityReport.Status
			intCat = rev.IntegrityReport.FailureCategory
		}
		revs = append(revs, QualityLoopRevisionSummary{
			RevisionID:               rev.RevisionID,
			ParentID:                 rev.ParentID,
			Round:                    rev.Round,
			Source:                   rev.Source,
			EditMode:                 rev.EditMode,
			HTMLSHA256:               rev.HTMLSHA256,
			SpecSHA256:               rev.SpecSHA256,
			Truncated:                rev.Truncated,
			TechnicalPassed:          rev.Technical.Passed,
			RenderStatus:             rev.RenderStatus,
			RuntimeVerified:          rev.RuntimeVerified,
			VerificationState:        rev.VerificationState,
			IntegrityStatus:          intSt,
			IntegrityFailureCategory: intCat,
			EvaluationStatus:         evalSt,
			ArtisticScore:            artScore,
			CriticalDefects:          critCnt,
			MajorDefects:             majCnt,
			Eligible:                 rev.Eligible,
		})
	}

	rep.QualityLoop = &QualityLoopReport{
		RunID:              r.RunID,
		Enabled:            r.Enabled,
		Status:             r.QualityLoopStatus,
		MaxRepairRounds:    r.MaxRepairRounds,
		RoundsCompleted:    r.RoundsCompleted,
		ActiveRevisionID:   r.ActiveRevisionID,
		SelectedRevisionID: r.SelectedRevisionID,
		RolledBack:         r.RolledBack,
		SelectionReason:    r.SelectionReason,
		StopReason:         r.StopReason,
		Revisions:          revs,
	}

	if r.CreativeDesignEnabled {
		rep.CreativeDesignEnabled = true
		rep.Exploration = r.Exploration
		rep.CreativeBrief = r.CreativeBrief
		rep.FrozenArtDirection = r.FrozenArtDirection
		if len(r.Styleframes) > 0 {
			rep.Styleframes = append([]StyleframeArtifact(nil), r.Styleframes...)
		}
		if len(r.DesignRevisions) > 0 {
			rep.DesignRevisions = append([]DesignRevisionEvent(nil), r.DesignRevisions...)
		}
		rep.ConsistencyReport = r.ConsistencyReport
		if len(r.PromptFootprints) > 0 {
			rep.PromptFootprints = append([]PromptFootprint(nil), r.PromptFootprints...)
		}
		rep.DesignEvidenceAssetID = r.DesignEvidenceAssetID
	}

	if r.Q6EffectiveFlags != nil {
		rep.Q6Flags = r.Q6EffectiveFlags
	}
	if r.ObjectBindingReport != nil {
		rep.ObjectBindingReport = r.ObjectBindingReport
	}
	if r.Q7EffectiveFlags != nil {
		rep.Q7Flags = r.Q7EffectiveFlags
	}
	if r.Q7Report != nil {
		rep.Q7Report = r.Q7Report
	}
	if len(r.AuthorizedAssets) > 0 {
		rep.AssetManifest = append([]spec.MotionAssetManifestEntry(nil), r.AuthorizedAssets...)
	}
	if r.AssetManifestAudit != nil {
		rep.AssetManifestAudit = r.AssetManifestAudit
	}
	if r.VisualQualityDiagnostics != nil {
		rep.VisualQualityDiagnostics = r.VisualQualityDiagnostics
	}
	if r.TemplateID != "" {
		rep.TemplateID = r.TemplateID
	}
	if r.TemplateVersion != "" {
		rep.TemplateVersion = r.TemplateVersion
	}
	if r.Tracker != nil {
		ledger := r.Tracker.ImageLedger()
		rep.ImageCalls = len(ledger)
		rep.ImageCallsCap = r.Tracker.Plan().ImageCallsCap
		rep.ImageLedger = ledger
	}
	if rep.ModePolicy != nil {
		mpCopy := *rep.ModePolicy
		ReconcileModePolicy(&mpCopy, &rep, rep.Q7Flags, rep.Q7Report, rep.AssetManifestAudit)
		rep.ModePolicy = &mpCopy
	}

	best := r.SelectedRevision()
	if best == nil || !best.Eligible {
		// During pre-implementation Q4 design phases, no motion revision exists yet;
		// report in-progress/degraded honestly rather than failing prematurely unless design failed.
		if r.CreativeDesignEnabled && r.DesignPhase != "" && r.DesignPhase != "implemented" && r.DesignPhase != "failed" {
			rep.TechnicalPassed = false
			rep.Truncated = false
			rep.Status = RunStatusDegraded
			return &rep
		}
		rep.TechnicalPassed = false
		rep.Truncated = best != nil && best.Truncated
		rep.Status = RunStatusFailed
		return &rep
	}

	rep.TechnicalPassed = best.Technical.Passed
	rep.Truncated = best.Truncated

	// Preserve Q1 degraded reasons AND reflect Q2 degradation states.
	q2Degraded := false
	if r.Enabled {
		switch r.QualityLoopStatus {
		case "passed":
			// Clean Q2 pass; Q1 degraded reasons still preserved below!
		case "pending":
			// Still awaiting critique; draft is not yet visually verified.
			q2Degraded = true
		default:
			q2Degraded = true
		}
	}

	switch {
	case rep.PlanningStatus == "planning_failed":
		rep.Status = RunStatusFailed
	case q2Degraded ||
		rep.PlanningStatus == "planning_degraded" ||
		rep.BudgetExhausted ||
		rep.CostLimitExceeded ||
		rep.BudgetPlan.CapabilityConstrained ||
		len(rep.DegradedReasons) > 0:
		rep.Status = RunStatusDegraded
	default:
		rep.Status = RunStatusSucceeded
	}
	return &rep
}

// CreateIdemEntry coordinates atomic create-request deduplication across concurrent HTTP callers.
type CreateIdemEntry struct {
	RequestHash string
	ReadyCh     chan struct{}
	Done        bool
	Resp        *CachedHTTPResponse
}

// QualityRunStore is a lightweight, bounded, TTL-evicting in-memory store for active QualityRuns.
type QualityRunStore struct {
	mu         sync.Mutex
	runs       map[string]*QualityRun
	createIdem map[string]*CreateIdemEntry
	order      []string
	maxRuns    int
	ttl        time.Duration
}

func NewQualityRunStore(maxRuns int, ttl time.Duration) *QualityRunStore {
	if maxRuns <= 0 {
		maxRuns = defaultMaxActiveRuns
	}
	if ttl <= 0 {
		ttl = defaultRunTTL
	}
	return &QualityRunStore{
		runs:       make(map[string]*QualityRun),
		createIdem: make(map[string]*CreateIdemEntry),
		maxRuns:    maxRuns,
		ttl:        ttl,
	}
}

// AcquireCreateIdempotency atomically checks and reserves a create idempotencyKey.
// - If the key is new, reserves it and returns (owner=true, nil, nil); caller MUST call CompleteCreateIdempotency.
// - If the key exists with a different reqHash, returns ErrIdempotencyConflict immediately.
// - If the key is in-flight, blocks until the owner finishes (or ctx cancels) and returns the owner's cached response.
func (s *QualityRunStore) AcquireCreateIdempotency(ctx context.Context, key, reqHash string) (owner bool, cached *CachedHTTPResponse, err error) {
	if strings.TrimSpace(key) == "" {
		return true, nil, nil
	}
	s.mu.Lock()
	if s.createIdem == nil {
		s.createIdem = make(map[string]*CreateIdemEntry)
	}
	if existing, ok := s.createIdem[key]; ok {
		if existing.RequestHash != reqHash {
			s.mu.Unlock()
			return false, nil, ErrIdempotencyConflict
		}
		if existing.Done && existing.Resp != nil {
			respCopy := *existing.Resp
			s.mu.Unlock()
			return false, &respCopy, nil
		}
		ready := existing.ReadyCh
		s.mu.Unlock()
		select {
		case <-ready:
			s.mu.Lock()
			defer s.mu.Unlock()
			if existing.Resp != nil {
				respCopy := *existing.Resp
				return false, &respCopy, nil
			}
			return false, nil, errors.New("concurrent create request aborted without cached response")
		case <-ctx.Done():
			return false, nil, ctx.Err()
		}
	}
	s.createIdem[key] = &CreateIdemEntry{
		RequestHash: reqHash,
		ReadyCh:     make(chan struct{}),
	}
	s.mu.Unlock()
	return true, nil, nil
}

// CompleteCreateIdempotency publishes the terminal response for a reserved create idempotencyKey
// and wakes any concurrent waiters.
func (s *QualityRunStore) CompleteCreateIdempotency(key string, resp CachedHTTPResponse) {
	if strings.TrimSpace(key) == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry, ok := s.createIdem[key]; ok && !entry.Done {
		respCopy := resp
		entry.Resp = &respCopy
		entry.Done = true
		close(entry.ReadyCh)
	}
}

// AbortCreateIdempotency releases a reserved key if the owner aborted before producing a response.
func (s *QualityRunStore) AbortCreateIdempotency(key string) {
	if strings.TrimSpace(key) == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry, ok := s.createIdem[key]; ok && !entry.Done {
		delete(s.createIdem, key)
		close(entry.ReadyCh)
	}
}

func (s *QualityRunStore) Create(run *QualityRun) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	s.evictLocked(now)

	if run.RunID == "" {
		run.RunID = "qrun-" + uuid.NewString()
	} else if _, exists := s.runs[run.RunID]; exists {
		// Never overwrite an active existing QualityRun with the same RunID.
		run.RunID = run.RunID + "-" + uuid.NewString()[:8]
	}
	if run.CreatedAt.IsZero() {
		run.CreatedAt = now
	}
	if run.ExpiresAt.IsZero() {
		run.ExpiresAt = now.Add(s.ttl)
	}
	if run.IdempotencyCache == nil {
		run.IdempotencyCache = make(map[string]CachedHTTPResponse)
	}
	run.InitLifecycle()
	if len(run.Revisions) > 0 {
		run.MarkImplementedMotion()
	}
	s.runs[run.RunID] = run
	s.order = append(s.order, run.RunID)
	s.evictLocked(now)
	return run.RunID
}

func (s *QualityRunStore) Get(runID string) (*QualityRun, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	s.evictLocked(now)

	run, ok := s.runs[runID]
	if !ok || now.After(run.ExpiresAt) {
		return nil, ErrRunNotFound
	}
	return run, nil
}

func (s *QualityRunStore) evictLocked(now time.Time) {
	kept := s.order[:0]
	for _, id := range s.order {
		run, ok := s.runs[id]
		if !ok {
			continue
		}
		if now.After(run.ExpiresAt) {
			delete(s.runs, id)
			continue
		}
		kept = append(kept, id)
	}
	s.order = kept

	for len(s.order) > s.maxRuns {
		oldest := s.order[0]
		s.order = s.order[1:]
		delete(s.runs, oldest)
	}
}
