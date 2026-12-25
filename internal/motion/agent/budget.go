package agent

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/apizeno/Canvloom/internal/protocol"
)

var (
	// ErrBudgetExceeded indicates the job hit its call, token, wall-time, or cost limit.
	ErrBudgetExceeded = errors.New("motion generation budget exceeded")
)

const minViableStageTokens = 1024

// BudgetRequest describes optional user/job budget constraints intersected with
// task complexity and provider capabilities (Q1-04, Q1-05).
type BudgetRequest struct {
	Mode                     string   `json:"mode,omitempty"`
	Complexity               string   `json:"complexity,omitempty"`
	DurationSeconds          int      `json:"durationSeconds,omitempty"`
	SceneCount               int      `json:"sceneCount,omitempty"`
	MaxTotalTokens           int      `json:"maxTotalTokens,omitempty"`
	MaxCalls                 int      `json:"maxCalls,omitempty"`
	MaxWallTimeSeconds       int      `json:"maxWallTimeSeconds,omitempty"`
	MaxCostUSD               *float64 `json:"maxCostUsd,omitempty"`
	InputPricePerMillionUSD  *float64 `json:"inputPricePerMillionUsd,omitempty"`
	OutputPricePerMillionUSD *float64 `json:"outputPricePerMillionUsd,omitempty"`
	AllowedModalities        []string `json:"allowedModalities,omitempty"`
	DisableDynamicBudget     bool     `json:"disableDynamicBudget,omitempty"`
	DisableQualityLoop       bool     `json:"disableQualityLoop,omitempty"`
	DisableRetries           bool     `json:"disableRetries,omitempty"`
	NarrativeDirectorEnabled bool     `json:"narrativeDirectorEnabled,omitempty"`
	MotionSpecV2Enabled      bool     `json:"motionSpecV2Enabled,omitempty"`
	StrictMotionSpecV2       bool     `json:"strictMotionSpecV2,omitempty"`
	AuthorizeImageGeneration bool     `json:"authorizeImageGeneration,omitempty"`
	MaxImageCalls            *int     `json:"maxImageCalls,omitempty"`
}

// StageBudget defines the resolved output limit, optional reasoning control, and retry ceiling for a single stage.
type StageBudget struct {
	MaxOutputTokens         int                       `json:"maxOutputTokens"`
	MaxAttempts             int                       `json:"maxAttempts"`
	MaxCandidates           int                       `json:"maxCandidates"`
	ReservedTokens          int                       `json:"reservedTokens,omitempty"`
	Reasoning               *protocol.ReasoningConfig `json:"reasoning,omitempty"`
	ReasoningHeadroomTokens int                       `json:"reasoningHeadroomTokens,omitempty"`
}

// BudgetPlan is the resolved per-stage allocation produced by BudgetPlanner.Resolve.
type BudgetPlan struct {
	DynamicEnabled             bool        `json:"dynamicEnabled"`
	Mode                       string      `json:"mode"`
	Complexity                 string      `json:"complexity"`
	Planning                   StageBudget `json:"planning"`
	Implementing               StageBudget `json:"implementing"`
	Repair                     StageBudget `json:"repair"`
	Critique                   StageBudget `json:"critique"`
	TotalTokenCap              int         `json:"totalTokenCap,omitempty"`
	MaxCalls                   int         `json:"maxCalls"`
	ImageCallsCap              int         `json:"imageCallsCap"`
	ImageGenerationAuthorized  bool        `json:"imageGenerationAuthorized"`
	ImageCostEnforcementStatus string      `json:"imageCostEnforcementStatus,omitempty"` // not_applicable | blocked_unknown_pricing | unenforced_unknown_pricing
	MaxWallTimeSeconds         int         `json:"maxWallTimeSeconds,omitempty"`
	MaxCostUSD                 *float64    `json:"maxCostUsd,omitempty"`
	InputPricePerMillionUSD    *float64    `json:"inputPricePerMillionUsd,omitempty"`
	OutputPricePerMillionUSD   *float64    `json:"outputPricePerMillionUsd,omitempty"`
	CostEnforcementStatus      string      `json:"costEnforcementStatus"` // post_call_enforced | post_call_partial_unknown_usage | post_call_partial_unknown_pricing | unenforced_unknown_pricing | not_configured
	TokenCapEnforcementMode    string      `json:"tokenCapEnforcementMode"`
	CapabilityConstrained      bool        `json:"capabilityConstrained"`
	ConstraintNotes            []string    `json:"constraintNotes,omitempty"`
}

// BudgetPlanner computes task- and capability-aware stage budgets (Q1-04, Q1-07).
type BudgetPlanner struct{}

// Resolve intersects mode/complexity targets with model capabilities and optional job caps.
func (BudgetPlanner) Resolve(req BudgetRequest, caps ModelCapabilities) BudgetPlan {
	mode := normalizeMode(req.Mode)
	complexity := normalizeComplexity(req.Complexity)
	modelCap := caps.MaxOutputTokens
	if modelCap <= 0 {
		modelCap = 16384
	}

	// Optional rollback switch to M8 legacy fixed budgets for ablation studies.
	if req.DisableDynamicBudget {
		costStatus, costNote := resolveCostEnforcementStatus(req)
		tokenMode := "not_configured"
		if req.MaxTotalTokens > 0 {
			tokenMode = "best_effort_cap"
		}
		var legacyNotes []string
		if costNote != "" {
			legacyNotes = append(legacyNotes, costNote)
		}
		plan := BudgetPlan{
			DynamicEnabled:           false,
			Mode:                     mode,
			Complexity:               complexity,
			MaxCalls:                 3,
			TotalTokenCap:            req.MaxTotalTokens,
			MaxWallTimeSeconds:       req.MaxWallTimeSeconds,
			MaxCostUSD:               req.MaxCostUSD,
			InputPricePerMillionUSD:  req.InputPricePerMillionUSD,
			OutputPricePerMillionUSD: req.OutputPricePerMillionUSD,
			CostEnforcementStatus:    costStatus,
			TokenCapEnforcementMode:  tokenMode,
			ConstraintNotes:          legacyNotes,
		}
		if mode == "fast" {
			plan.Implementing = StageBudget{MaxOutputTokens: minInt(8192, modelCap), MaxAttempts: 1, MaxCandidates: 1}
			plan.MaxCalls = 1
		} else {
			plan.Planning = StageBudget{MaxOutputTokens: minInt(2048, modelCap), MaxAttempts: 1, MaxCandidates: 1}
			plan.Implementing = StageBudget{MaxOutputTokens: minInt(8192, modelCap), MaxAttempts: 1, MaxCandidates: 1}
			plan.Repair = StageBudget{MaxOutputTokens: minInt(8192, modelCap), MaxAttempts: 1, MaxCandidates: 1}
		}
		if req.DisableRetries {
			if plan.Planning.MaxAttempts > 1 {
				plan.Planning.MaxAttempts = 1
			}
			if plan.Implementing.MaxAttempts > 1 {
				plan.Implementing.MaxAttempts = 1
			}
			plan.Repair.MaxAttempts = 0
			plan.Critique.MaxAttempts = 0
			plan.ConstraintNotes = append(plan.ConstraintNotes, "job disableRetries=true: planning/implementing maxAttempts=1, technical repair disabled")
		}
		if req.MaxCalls > 0 && req.MaxCalls < plan.MaxCalls {
			plan.MaxCalls = req.MaxCalls
		}
		return plan
	}

	var planTarget, implTarget, repairTarget, critiqueTarget int
	var planAttempts, repairAttempts, critiqueAttempts, maxCalls int

	switch mode {
	case "fast":
		planTarget, planAttempts = 0, 0
		repairTarget, repairAttempts = 0, 0
		critiqueTarget, critiqueAttempts = 0, 0
		maxCalls = 1
		switch complexity {
		case "low":
			implTarget = 6144
		case "high":
			implTarget = 10240
		default:
			implTarget = 8192
		}
	case "pro":
		planAttempts = 3
		repairAttempts = 2
		if !req.DisableQualityLoop {
			critiqueTarget, critiqueAttempts = 4096, 3 // initial critique + up to 2 post-repair re-verifications
			maxCalls = 9
		} else {
			maxCalls = 6
		}
		switch complexity {
		case "low":
			planTarget, implTarget, repairTarget = 4096, 14336, 14336
		case "high":
			planTarget, implTarget, repairTarget = 8192, 28672, 24576
		default:
			planTarget, implTarget, repairTarget = 6144, 20480, 18432
		}
	default: // standard
		planAttempts = 2
		repairAttempts = 1
		if !req.DisableQualityLoop {
			critiqueTarget, critiqueAttempts = 3072, 2 // initial critique + 1 post-repair re-verification
			maxCalls = 6
		} else {
			maxCalls = 4
		}
		switch complexity {
		case "low":
			planTarget, implTarget, repairTarget = 3072, 10240, 10240
		case "high":
			planTarget, implTarget, repairTarget = 6144, 20480, 16384
		default:
			planTarget, implTarget, repairTarget = 4096, 14336, 14336
		}
	}

	// Scale moderately for longer durations (>10s) up to +25%.
	if req.DurationSeconds > 10 {
		bonus := float64(req.DurationSeconds-10) * 0.025
		if bonus > 0.25 {
			bonus = 0.25
		}
		implTarget = int(float64(implTarget) * (1.0 + bonus))
		if repairTarget > 0 {
			repairTarget = int(float64(repairTarget) * (1.0 + bonus*0.5))
		}
	}

	notes := make([]string, 0, 4)
	constrained := false

	// Q6-aware stage output sizing: ONLY activates when NarrativeDirector or MotionSpecV2 is enabled
	// (Q3-Q6 ALL OFF keeps exact historical M8/Q1/Q2 default budgets with zero regression).
	var planHeadroom, implHeadroom, repairHeadroom int
	if mode != "fast" && (req.MotionSpecV2Enabled || req.NarrativeDirectorEnabled) {
		if req.MotionSpecV2Enabled {
			if caps.SupportsReasoning && caps.SharedReasoningOutputCap {
				// Shared thinking+output ceiling (e.g. Gemini 2.5/3/4): reserve headroom for reasoning
				// so thinking tokens never starve MotionSpec 2.0 JSON or object-annotated HTML.
				planHeadroom = 4096
				implHeadroom = 6144
				repairHeadroom = 4096
				if planTarget < 12288 {
					planTarget = 12288
				}
				if complexity == "high" {
					if implTarget < 32768 {
						implTarget = 32768
					}
					if repairTarget > 0 && repairTarget < 24576 {
						repairTarget = 24576
					}
				} else {
					if implTarget < 24576 {
						implTarget = 24576
					}
					if repairTarget > 0 && repairTarget < 20480 {
						repairTarget = 20480
					}
				}
			} else {
				if complexity == "high" {
					if planTarget < 8192 {
						planTarget = 8192
					}
					if implTarget < 24576 {
						implTarget = 24576
					}
				} else {
					if planTarget < 6144 {
						planTarget = 6144
					}
					if implTarget < 18432 {
						implTarget = 18432
					}
				}
			}
		} else if req.NarrativeDirectorEnabled && caps.SupportsReasoning && caps.SharedReasoningOutputCap {
			planHeadroom = 3072
			if planTarget < 8192 {
				planTarget = 8192
			}
		}
	}

	clampToModel := func(stage string, target int) int {
		if target <= 0 {
			return 0
		}
		if target > modelCap {
			constrained = true
			notes = append(notes, fmt.Sprintf(
				"%s target (%d tokens) exceeds model maxOutputTokens (%d); clamped to %d (consider a higher-output model or scene splitting)",
				stage, target, modelCap, modelCap,
			))
			return modelCap
		}
		return target
	}

	planOut := clampToModel("planning", planTarget)
	implOut := clampToModel("implementing", implTarget)
	repairOut := clampToModel("repair", repairTarget)
	critiqueOut := clampToModel("critique", critiqueTarget)

	// Reserve repair headroom when an explicit total token cap is configured so
	// implementing does not exhaust the entire job budget on pass 1.
	if req.MaxTotalTokens > 0 {
		minSum := planOut + implOut + repairOut
		if minSum > req.MaxTotalTokens && minSum > 0 {
			constrained = true
			ratio := float64(req.MaxTotalTokens) / float64(minSum)
			if planOut > 0 {
				planOut = maxInt(minViableStageTokens, int(float64(planOut)*ratio))
			}
			implOut = maxInt(minViableStageTokens, int(float64(implOut)*ratio))
			if repairOut > 0 {
				repairOut = maxInt(minViableStageTokens, int(float64(repairOut)*ratio))
			}
			notes = append(notes, fmt.Sprintf(
				"job maxTotalTokens (%d) constrained per-stage output caps (planning=%d, implementing=%d, repair=%d)",
				req.MaxTotalTokens, planOut, implOut, repairOut,
			))
		}
	}

	if req.DisableRetries {
		if planAttempts > 1 {
			planAttempts = 1
		}
		repairAttempts = 0
		critiqueAttempts = 0
		constrained = true
		notes = append(notes, "job disableRetries=true: planning/implementing maxAttempts=1, technical repair disabled")
	}
	if req.MaxCalls > 0 && req.MaxCalls < maxCalls {
		maxCalls = req.MaxCalls
		if planAttempts > maxCalls {
			planAttempts = maxCalls
		}
		constrained = true
		notes = append(notes, fmt.Sprintf("job maxCalls capped at %d", maxCalls))
	}

	costStatus, costNote := resolveCostEnforcementStatus(req)
	if costNote != "" {
		notes = append(notes, costNote)
	}
	tokenMode := "not_configured"
	if req.MaxTotalTokens > 0 {
		tokenMode = "best_effort_cap"
	}

	// Map optional vendor-agnostic reasoning control ONLY when Q6 is active and the model supports it.
	// Never sends both thinkingLevel and thinkingBudget; omits when unsupported.
	var planReason, implReason, repairReason *protocol.ReasoningConfig
	if mode != "fast" && (req.MotionSpecV2Enabled || req.NarrativeDirectorEnabled) && caps.SupportsReasoning {
		switch caps.ReasoningControlMode {
		case "level":
			planReason = &protocol.ReasoningConfig{Mode: "level", Level: "MEDIUM"}
			implReason = &protocol.ReasoningConfig{Mode: "level", Level: "MEDIUM"}
			if repairOut > 0 {
				repairReason = &protocol.ReasoningConfig{Mode: "level", Level: "MEDIUM"}
			}
		case "budget":
			if planOut >= 4096 {
				planReason = &protocol.ReasoningConfig{Mode: "budget", Budget: minInt(4096, planOut/3)}
			}
			if implOut >= 8192 {
				implReason = &protocol.ReasoningConfig{Mode: "budget", Budget: minInt(6144, implOut/4)}
			}
			if repairOut >= 8192 {
				repairReason = &protocol.ReasoningConfig{Mode: "budget", Budget: minInt(4096, repairOut/4)}
			}
		default:
			if caps.SharedReasoningOutputCap {
				notes = append(notes, "reasoning control parameter unsupported by model/protocol; relying on output token headroom only")
			}
		}
	}

	// Resolve explicit image generation budget cap (P0-03 & P0-06):
	// - Fast mode ALWAYS enforces 0 image calls (preserving historical Fast budget=1).
	// - Un-authorized requests ALWAYS enforce 0 image calls (env flags NEVER imply billing auth).
	// - When user configured a hard MaxCostUSD cap without known image pricing, safely BLOCK image generation
	//   rather than falsely claiming the cost cap is enforceable.
	imageCallsCap := 0
	imageCostStatus := "not_applicable"
	if mode != "fast" && req.AuthorizeImageGeneration {
		if req.MaxCostUSD != nil && *req.MaxCostUSD > 0 {
			imageCallsCap = 0
			imageCostStatus = "blocked_unknown_pricing"
			notes = append(notes, "image generation blocked: maxCostUsd hard cap is configured but image pricing is unknown (cannot enforce cost cap)")
		} else {
			imageCostStatus = "unenforced_unknown_pricing"
			if mode == "pro" {
				imageCallsCap = 2
			} else {
				imageCallsCap = 1
			}
			if req.MaxImageCalls != nil {
				if *req.MaxImageCalls <= 0 {
					imageCallsCap = 0
				} else if *req.MaxImageCalls < imageCallsCap {
					imageCallsCap = *req.MaxImageCalls
				}
			}
		}
	}

	return BudgetPlan{
		DynamicEnabled: true,
		Mode:           mode,
		Complexity:     complexity,
		Planning: StageBudget{
			MaxOutputTokens:         planOut,
			MaxAttempts:             planAttempts,
			MaxCandidates:           1,
			ReservedTokens:          planOut,
			Reasoning:               planReason,
			ReasoningHeadroomTokens: planHeadroom,
		},
		Implementing: StageBudget{
			MaxOutputTokens:         implOut,
			MaxAttempts:             1,
			MaxCandidates:           1,
			ReservedTokens:          implOut,
			Reasoning:               implReason,
			ReasoningHeadroomTokens: implHeadroom,
		},
		Repair: StageBudget{
			MaxOutputTokens:         repairOut,
			MaxAttempts:             repairAttempts,
			MaxCandidates:           1,
			ReservedTokens:          repairOut,
			Reasoning:               repairReason,
			ReasoningHeadroomTokens: repairHeadroom,
		},
		Critique: StageBudget{
			MaxOutputTokens: critiqueOut,
			MaxAttempts:     critiqueAttempts,
			MaxCandidates:   1,
			ReservedTokens:  critiqueOut,
		},
		TotalTokenCap:              req.MaxTotalTokens,
		MaxCalls:                   maxCalls,
		ImageCallsCap:              imageCallsCap,
		ImageGenerationAuthorized:  mode != "fast" && req.AuthorizeImageGeneration && imageCallsCap > 0,
		ImageCostEnforcementStatus: imageCostStatus,
		MaxWallTimeSeconds:         req.MaxWallTimeSeconds,
		MaxCostUSD:                 req.MaxCostUSD,
		InputPricePerMillionUSD:    req.InputPricePerMillionUSD,
		OutputPricePerMillionUSD:   req.OutputPricePerMillionUSD,
		CostEnforcementStatus:      costStatus,
		TokenCapEnforcementMode:    tokenMode,
		CapabilityConstrained:      constrained,
		ConstraintNotes:            notes,
	}
}

func resolveCostEnforcementStatus(req BudgetRequest) (string, string) {
	if req.MaxCostUSD == nil || *req.MaxCostUSD <= 0 {
		return "not_configured", ""
	}
	if req.InputPricePerMillionUSD != nil && req.OutputPricePerMillionUSD != nil &&
		*req.InputPricePerMillionUSD >= 0 && *req.OutputPricePerMillionUSD >= 0 {
		return "post_call_enforced", ""
	}
	return "unenforced_unknown_pricing", "maxCostUsd was provided without model token pricing; local post-call cost cap cannot be enforced (enforce true hard cap on provider side)"
}

// BudgetReservation represents an atomic in-flight budget hold.
type BudgetReservation struct {
	Stage               string
	GrantedOutputTokens int
	ReservedTokens      int
}

// ImageCallLedgerEntry records one audited image generation/editing call in the unified multimodal budget tracker (P0-06).
type ImageCallLedgerEntry struct {
	Status           string   `json:"status"` // succeeded | failed | rejected_by_gate | canceled | unknown | submission_uncertain
	AssetID          string   `json:"assetId,omitempty"`
	ModelRequested   string   `json:"modelRequested,omitempty"`
	ModelReturned    string   `json:"modelReturned,omitempty"`
	ImagesRequested  int      `json:"imagesRequested,omitempty"`
	ImagesReturned   int      `json:"imagesReturned,omitempty"`
	InputTokens      *int     `json:"inputTokens,omitempty"`
	OutputTokens     *int     `json:"outputTokens,omitempty"`
	TotalTokens      *int     `json:"totalTokens,omitempty"`
	UsageReported    bool     `json:"usageReported"`
	BillingStatus    string   `json:"billingStatus"` // actual | estimated | unknown | submission_uncertain
	EstimatedCostUSD *float64 `json:"estimatedCostUsd,omitempty"`
	DurationMs       int64    `json:"durationMs"`
	Error            string   `json:"error,omitempty"`
}

// BudgetTracker enforces atomic reservation and reconciliation across sequential
// or concurrent text and image calls (Q1-05 & P0-06).
type BudgetTracker struct {
	mu                       sync.Mutex
	plan                     BudgetPlan
	startedAt                time.Time
	callsStarted             int
	imageCallsStarted        int
	imageUnknownUsageCalls   int
	imageUnknownPricingCalls int
	imageLedger              []ImageCallLedgerEntry
	reservedTokens           int
	usedInputTokens          int
	usedOutputTokens         int
	usedBillableOutputTokens int
	usedTotalTokens          int
	usedReasoningTokens      int
	unknownUsageCalls        int
	unknownPricingCalls      int
	knownCostUSD             *float64
	costLimitExceeded        bool
	costOvershootUSD         *float64
	exhausted                bool
	exhaustedReason          string
}

func NewBudgetTracker(plan BudgetPlan) *BudgetTracker {
	return &BudgetTracker{
		plan:      plan,
		startedAt: time.Now(),
	}
}

// Plan returns the resolved BudgetPlan bound to this tracker.
func (t *BudgetTracker) Plan() BudgetPlan {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.plan
}

// ReserveImageCall atomically reserves one image generation call against plan.ImageCallsCap.
// Once reserved, failed / unknown / submission_uncertain calls NEVER refund budget or allow retries.
func (t *BudgetTracker) ReserveImageCall() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.plan.ImageGenerationAuthorized || t.plan.ImageCallsCap <= 0 {
		return fmt.Errorf("%w: image generation not authorized or imageCallsCap=0 (mode=%s)", ErrBudgetExceeded, t.plan.Mode)
	}
	if t.imageCallsStarted >= t.plan.ImageCallsCap {
		return fmt.Errorf("%w: image call cap %d reached", ErrBudgetExceeded, t.plan.ImageCallsCap)
	}
	t.imageCallsStarted++
	return nil
}

// ReconcileImageCall records a full multimodal image ledger entry without refunding the reserved quota.
// Unknown usage and unknown cost remain nil / "unknown" (never forged as 0).
func (t *BudgetTracker) ReconcileImageCall(entry ImageCallLedgerEntry) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if entry.Status == "" {
		entry.Status = "unknown"
	}
	if entry.BillingStatus == "" {
		if entry.Status == "submission_uncertain" {
			entry.BillingStatus = "submission_uncertain"
		} else {
			entry.BillingStatus = "unknown"
		}
	}
	if !entry.UsageReported {
		t.imageUnknownUsageCalls++
	}
	if entry.EstimatedCostUSD == nil {
		t.imageUnknownPricingCalls++
	} else {
		if t.knownCostUSD == nil {
			v := *entry.EstimatedCostUSD
			t.knownCostUSD = &v
		} else {
			*t.knownCostUSD += *entry.EstimatedCostUSD
		}
	}
	t.imageLedger = append(t.imageLedger, entry)
}

// ImageCallsUsed returns the number of image calls started/reserved in this run.
func (t *BudgetTracker) ImageCallsUsed() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.imageCallsStarted
}

// ImageLedger returns a snapshot copy of all recorded image calls in this run.
func (t *BudgetTracker) ImageLedger() []ImageCallLedgerEntry {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]ImageCallLedgerEntry, len(t.imageLedger))
	copy(out, t.imageLedger)
	return out
}

// StartedAt returns the wall-clock start time of the tracked run.
func (t *BudgetTracker) StartedAt() time.Time {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.startedAt
}

// RemainingWallTime returns the remaining wall-time duration when MaxWallTimeSeconds > 0.
func (t *BudgetTracker) RemainingWallTime() (time.Duration, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.plan.MaxWallTimeSeconds <= 0 {
		return 0, false
	}
	rem := time.Duration(t.plan.MaxWallTimeSeconds)*time.Second - time.Since(t.startedAt)
	if rem < 0 {
		rem = 0
	}
	return rem, true
}

// RemainingCalls returns the number of unused calls left under MaxCalls (or -1 if unlimited).
func (t *BudgetTracker) RemainingCalls() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.plan.MaxCalls <= 0 {
		return -1
	}
	rem := t.plan.MaxCalls - t.callsStarted
	if rem < 0 {
		return 0
	}
	return rem
}

// CanAffordCalls checks whether at least n additional model calls can be started
// under the current MaxCalls, wall-time, and known cost caps without mutating state.
func (t *BudgetTracker) CanAffordCalls(n int) bool {
	if n <= 0 {
		return true
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.plan.MaxCalls > 0 && t.callsStarted+n > t.plan.MaxCalls {
		return false
	}
	if t.plan.MaxWallTimeSeconds > 0 && time.Since(t.startedAt) >= time.Duration(t.plan.MaxWallTimeSeconds)*time.Second {
		return false
	}
	if t.plan.MaxCostUSD != nil && t.knownCostUSD != nil && *t.knownCostUSD >= *t.plan.MaxCostUSD {
		return false
	}
	return true
}

// Reserve atomically checks call, wall-time, cost, and token caps before issuing a call.
func (t *BudgetTracker) Reserve(stage string, requestedOutputTokens int) (BudgetReservation, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.plan.MaxCalls > 0 && t.callsStarted >= t.plan.MaxCalls {
		t.exhausted = true
		t.exhaustedReason = fmt.Sprintf("max calls (%d) reached before %s", t.plan.MaxCalls, stage)
		return BudgetReservation{}, fmt.Errorf("%w: %s", ErrBudgetExceeded, t.exhaustedReason)
	}
	if t.plan.MaxWallTimeSeconds > 0 && time.Since(t.startedAt) >= time.Duration(t.plan.MaxWallTimeSeconds)*time.Second {
		t.exhausted = true
		t.exhaustedReason = fmt.Sprintf("max wall time (%ds) reached before %s", t.plan.MaxWallTimeSeconds, stage)
		return BudgetReservation{}, fmt.Errorf("%w: %s", ErrBudgetExceeded, t.exhaustedReason)
	}
	if t.plan.MaxCostUSD != nil && t.knownCostUSD != nil && *t.knownCostUSD >= *t.plan.MaxCostUSD {
		t.exhausted = true
		t.exhaustedReason = fmt.Sprintf("max cost ($%.4f) reached before %s", *t.plan.MaxCostUSD, stage)
		return BudgetReservation{}, fmt.Errorf("%w: %s", ErrBudgetExceeded, t.exhaustedReason)
	}

	granted := requestedOutputTokens
	if granted <= 0 {
		granted = minViableStageTokens
	}
	if t.plan.TotalTokenCap > 0 {
		remaining := t.plan.TotalTokenCap - (t.usedTotalTokens + t.reservedTokens)
		if remaining < minViableStageTokens {
			t.exhausted = true
			t.exhaustedReason = fmt.Sprintf("remaining token budget (%d) below minimum (%d) before %s", remaining, minViableStageTokens, stage)
			return BudgetReservation{}, fmt.Errorf("%w: %s", ErrBudgetExceeded, t.exhaustedReason)
		}
		if granted > remaining {
			granted = remaining
		}
	}

	t.callsStarted++
	t.reservedTokens += granted
	return BudgetReservation{
		Stage:               stage,
		GrantedOutputTokens: granted,
		ReservedTokens:      granted,
	}, nil
}

// EstimateCostForPricing computes call cost using explicit per-call model token pricing.
// Uses EffectiveBillableOutputTokens so Gemini thinking tokens (billed at output rate and excluded
// from candidatesTokenCount) are counted while OpenAI completion_tokens (which already includes
// reasoning_tokens) are never double-counted.
// Returns nil when either pricing or usage is unavailable (unknown stays unknown).
func EstimateCostForPricing(actual *protocol.Usage, inputPricePerM, outputPricePerM *float64) *float64 {
	if actual == nil || inputPricePerM == nil || outputPricePerM == nil {
		return nil
	}
	if actual.UnaccountedTokens > 0 {
		// Missing thinking/reasoning tokens with a non-zero totalTokenCount gap:
		// never report an incomplete estimate as a complete accurate cost.
		return nil
	}
	if *inputPricePerM < 0 || *outputPricePerM < 0 {
		return nil
	}
	billableOut := actual.EffectiveBillableOutputTokens()
	if actual.PromptTokens == 0 && billableOut == 0 {
		return nil
	}
	cost := (float64(actual.PromptTokens)/1_000_000.0)*(*inputPricePerM) +
		(float64(billableOut)/1_000_000.0)*(*outputPricePerM)
	return &cost
}

// EstimateCostUSD computes call cost using the plan's default model pricing.
func (t *BudgetTracker) EstimateCostUSD(actual *protocol.Usage) *float64 {
	return EstimateCostForPricing(actual, t.plan.InputPricePerMillionUSD, t.plan.OutputPricePerMillionUSD)
}

// Reconcile releases the in-flight reservation and records actual provider usage using the plan's pricing.
func (t *BudgetTracker) Reconcile(res BudgetReservation, actual *protocol.Usage, actualCostUSD *float64) {
	t.ReconcileWithPricing(res, actual, t.plan.InputPricePerMillionUSD, t.plan.OutputPricePerMillionUSD, actualCostUSD)
}

// ReconcileWithPricing releases the in-flight reservation and settles cost using THAT call's actual
// routed model pricing (Q2 multi-model rule: never apply generator pricing to a different critic model).
// Unknown usage or unknown pricing stays unknown rather than being forged as zero.
func (t *BudgetTracker) ReconcileWithPricing(
	res BudgetReservation,
	actual *protocol.Usage,
	inputPricePerM, outputPricePerM *float64,
	actualCostUSD *float64,
) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.reservedTokens -= res.ReservedTokens
	if t.reservedTokens < 0 {
		t.reservedTokens = 0
	}

	if actual == nil {
		t.unknownUsageCalls++
	} else {
		t.usedInputTokens += actual.PromptTokens
		t.usedOutputTokens += actual.CompletionTokens
		t.usedBillableOutputTokens += actual.EffectiveBillableOutputTokens()
		tot := actual.TotalTokens
		if tot == 0 && (actual.PromptTokens > 0 || actual.EffectiveBillableOutputTokens() > 0) {
			tot = actual.PromptTokens + actual.EffectiveBillableOutputTokens()
		}
		t.usedTotalTokens += tot
		t.usedReasoningTokens += actual.ReasoningTokens
		if actual.UnaccountedTokens > 0 {
			t.unknownUsageCalls++
		}
	}

	if actualCostUSD == nil {
		actualCostUSD = EstimateCostForPricing(actual, inputPricePerM, outputPricePerM)
	}
	if actualCostUSD == nil {
		if actual != nil && (inputPricePerM == nil || outputPricePerM == nil) {
			t.unknownPricingCalls++
		}
	} else {
		if t.knownCostUSD == nil {
			v := *actualCostUSD
			t.knownCostUSD = &v
		} else {
			*t.knownCostUSD += *actualCostUSD
		}
		if t.plan.MaxCostUSD != nil && *t.plan.MaxCostUSD > 0 && *t.knownCostUSD > *t.plan.MaxCostUSD {
			t.costLimitExceeded = true
			overshoot := *t.knownCostUSD - *t.plan.MaxCostUSD
			t.costOvershootUSD = &overshoot
			t.exhausted = true
			t.exhaustedReason = fmt.Sprintf(
				"post-call settled cost ($%.4f) exceeded maxCostUsd ($%.4f) after %s (overshoot $%.4f)",
				*t.knownCostUSD, *t.plan.MaxCostUSD, res.Stage, overshoot,
			)
		}
	}
}

// BudgetSnapshot is a thread-safe readout of reconciled text + image usage and budget state (P0-06).
type BudgetSnapshot struct {
	CallsStarted             int
	ImageCallsStarted        int
	ImageCallsCap            int
	ImageUnknownUsageCalls   int
	ImageUnknownPricingCalls int
	ImageLedger              []ImageCallLedgerEntry
	UsedInputTokens          int
	UsedOutputTokens         int
	UsedBillableOutputTokens int
	UsedTotalTokens          int
	UsedReasoningTokens      int
	UnknownUsageCalls        int
	UnknownPricingCalls      int
	KnownCostUSD             *float64
	CostLimitExceeded        bool
	CostOvershootUSD         *float64
	Exhausted                bool
	ExhaustedReason          string
}

func (t *BudgetTracker) Snapshot() BudgetSnapshot {
	t.mu.Lock()
	defer t.mu.Unlock()
	var costCopy *float64
	if t.knownCostUSD != nil {
		v := *t.knownCostUSD
		costCopy = &v
	}
	var overshootCopy *float64
	if t.costOvershootUSD != nil {
		v := *t.costOvershootUSD
		overshootCopy = &v
	}
	ledgerCopy := make([]ImageCallLedgerEntry, len(t.imageLedger))
	copy(ledgerCopy, t.imageLedger)
	return BudgetSnapshot{
		CallsStarted:             t.callsStarted,
		ImageCallsStarted:        t.imageCallsStarted,
		ImageCallsCap:            t.plan.ImageCallsCap,
		ImageUnknownUsageCalls:   t.imageUnknownUsageCalls,
		ImageUnknownPricingCalls: t.imageUnknownPricingCalls,
		ImageLedger:              ledgerCopy,
		UsedInputTokens:          t.usedInputTokens,
		UsedOutputTokens:         t.usedOutputTokens,
		UsedBillableOutputTokens: t.usedBillableOutputTokens,
		UsedTotalTokens:          t.usedTotalTokens,
		UsedReasoningTokens:      t.usedReasoningTokens,
		UnknownUsageCalls:        t.unknownUsageCalls,
		UnknownPricingCalls:      t.unknownPricingCalls,
		KnownCostUSD:             costCopy,
		CostLimitExceeded:        t.costLimitExceeded,
		CostOvershootUSD:         overshootCopy,
		Exhausted:                t.exhausted,
		ExhaustedReason:          t.exhaustedReason,
	}
}

func normalizeComplexity(c string) string {
	switch c {
	case "low", "high":
		return c
	default:
		return "medium"
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
