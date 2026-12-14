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
}

// StageBudget defines the resolved output limit and retry ceiling for a single stage.
type StageBudget struct {
	MaxOutputTokens int `json:"maxOutputTokens"`
	MaxAttempts     int `json:"maxAttempts"`
	MaxCandidates   int `json:"maxCandidates"`
	ReservedTokens  int `json:"reservedTokens,omitempty"`
}

// BudgetPlan is the resolved per-stage allocation produced by BudgetPlanner.Resolve.
type BudgetPlan struct {
	DynamicEnabled           bool        `json:"dynamicEnabled"`
	Mode                     string      `json:"mode"`
	Complexity               string      `json:"complexity"`
	Planning                 StageBudget `json:"planning"`
	Implementing             StageBudget `json:"implementing"`
	Repair                   StageBudget `json:"repair"`
	Critique                 StageBudget `json:"critique"`
	TotalTokenCap            int         `json:"totalTokenCap,omitempty"`
	MaxCalls                 int         `json:"maxCalls"`
	MaxWallTimeSeconds       int         `json:"maxWallTimeSeconds,omitempty"`
	MaxCostUSD               *float64    `json:"maxCostUsd,omitempty"`
	InputPricePerMillionUSD  *float64    `json:"inputPricePerMillionUsd,omitempty"`
	OutputPricePerMillionUSD *float64    `json:"outputPricePerMillionUsd,omitempty"`
	CostEnforcementStatus    string      `json:"costEnforcementStatus"` // post_call_enforced | post_call_partial_unknown_usage | unenforced_unknown_pricing | not_configured
	TokenCapEnforcementMode  string      `json:"tokenCapEnforcementMode"`
	CapabilityConstrained    bool        `json:"capabilityConstrained"`
	ConstraintNotes          []string    `json:"constraintNotes,omitempty"`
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
		if req.MaxCalls > 0 && req.MaxCalls < plan.MaxCalls {
			plan.MaxCalls = req.MaxCalls
		}
		return plan
	}

	var planTarget, implTarget, repairTarget int
	var planAttempts, repairAttempts, maxCalls int

	switch mode {
	case "fast":
		planTarget, planAttempts = 0, 0
		repairTarget, repairAttempts = 0, 0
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
		maxCalls = 6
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
		maxCalls = 4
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

	notes := make([]string, 0, 3)
	constrained := false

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

	return BudgetPlan{
		DynamicEnabled: true,
		Mode:           mode,
		Complexity:     complexity,
		Planning: StageBudget{
			MaxOutputTokens: planOut,
			MaxAttempts:     planAttempts,
			MaxCandidates:   1,
			ReservedTokens:  planOut,
		},
		Implementing: StageBudget{
			MaxOutputTokens: implOut,
			MaxAttempts:     1,
			MaxCandidates:   1,
			ReservedTokens:  implOut,
		},
		Repair: StageBudget{
			MaxOutputTokens: repairOut,
			MaxAttempts:     repairAttempts,
			MaxCandidates:   1,
			ReservedTokens:  repairOut,
		},
		Critique: StageBudget{
			MaxOutputTokens: 0,
			MaxAttempts:     0,
			MaxCandidates:   0,
		},
		TotalTokenCap:            req.MaxTotalTokens,
		MaxCalls:                 maxCalls,
		MaxWallTimeSeconds:       req.MaxWallTimeSeconds,
		MaxCostUSD:               req.MaxCostUSD,
		InputPricePerMillionUSD:  req.InputPricePerMillionUSD,
		OutputPricePerMillionUSD: req.OutputPricePerMillionUSD,
		CostEnforcementStatus:    costStatus,
		TokenCapEnforcementMode:  tokenMode,
		CapabilityConstrained:    constrained,
		ConstraintNotes:          notes,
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

// BudgetTracker enforces atomic reservation and reconciliation across sequential
// or concurrent LLM calls (Q1-05).
type BudgetTracker struct {
	mu                  sync.Mutex
	plan                BudgetPlan
	startedAt           time.Time
	callsStarted        int
	reservedTokens      int
	usedInputTokens     int
	usedOutputTokens    int
	usedTotalTokens     int
	usedReasoningTokens int
	unknownUsageCalls   int
	knownCostUSD        *float64
	costLimitExceeded   bool
	costOvershootUSD    *float64
	exhausted           bool
	exhaustedReason     string
}

func NewBudgetTracker(plan BudgetPlan) *BudgetTracker {
	return &BudgetTracker{
		plan:      plan,
		startedAt: time.Now(),
	}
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

// EstimateCostUSD computes call cost when both token usage and model pricing are known.
// Returns nil when either pricing or usage is unavailable (unknown stays unknown).
func (t *BudgetTracker) EstimateCostUSD(actual *protocol.Usage) *float64 {
	if actual == nil || t.plan.InputPricePerMillionUSD == nil || t.plan.OutputPricePerMillionUSD == nil {
		return nil
	}
	if actual.PromptTokens == 0 && actual.CompletionTokens == 0 {
		return nil
	}
	cost := (float64(actual.PromptTokens)/1_000_000.0)*(*t.plan.InputPricePerMillionUSD) +
		(float64(actual.CompletionTokens)/1_000_000.0)*(*t.plan.OutputPricePerMillionUSD)
	return &cost
}

// Reconcile releases the in-flight reservation and records actual provider usage.
// Unknown usage stays unknown (counted in unknownUsageCalls rather than forged as zero).
// When actualCostUSD is nil, Reconcile computes cost if pricing and usage are known.
func (t *BudgetTracker) Reconcile(res BudgetReservation, actual *protocol.Usage, actualCostUSD *float64) {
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
		tot := actual.TotalTokens
		if tot == 0 && (actual.PromptTokens > 0 || actual.CompletionTokens > 0) {
			tot = actual.PromptTokens + actual.CompletionTokens
		}
		t.usedTotalTokens += tot
		t.usedReasoningTokens += actual.ReasoningTokens
	}

	if actualCostUSD == nil {
		actualCostUSD = t.EstimateCostUSD(actual)
	}
	if actualCostUSD != nil {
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

// BudgetSnapshot is a thread-safe readout of reconciled usage and budget state.
type BudgetSnapshot struct {
	CallsStarted        int
	UsedInputTokens     int
	UsedOutputTokens    int
	UsedTotalTokens     int
	UsedReasoningTokens int
	UnknownUsageCalls   int
	KnownCostUSD        *float64
	CostLimitExceeded   bool
	CostOvershootUSD    *float64
	Exhausted           bool
	ExhaustedReason     string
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
	return BudgetSnapshot{
		CallsStarted:        t.callsStarted,
		UsedInputTokens:     t.usedInputTokens,
		UsedOutputTokens:    t.usedOutputTokens,
		UsedTotalTokens:     t.usedTotalTokens,
		UsedReasoningTokens: t.usedReasoningTokens,
		UnknownUsageCalls:   t.unknownUsageCalls,
		KnownCostUSD:        costCopy,
		CostLimitExceeded:   t.costLimitExceeded,
		CostOvershootUSD:    overshootCopy,
		Exhausted:           t.exhausted,
		ExhaustedReason:     t.exhaustedReason,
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
