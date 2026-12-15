package resources

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
)

// Selection holds the matched M4/Q3 resources for a single Motion Agent run.
type Selection struct {
	Profile    *StyleProfile    `json:"profile,omitempty"`
	Recipe     *MotionRecipe    `json:"recipe,omitempty"`
	Knowledge  []KnowledgeEntry `json:"knowledge"`
	Cases      []CaseEntry      `json:"cases"`
	Primitives []PrimitiveInfo  `json:"primitives"`
}

// Catalog summarizes all registered resources for inspection endpoints.
type Catalog struct {
	Profiles   []StyleProfile   `json:"profiles"`
	Recipes    []MotionRecipe   `json:"recipes"`
	Knowledge  []KnowledgeEntry `json:"knowledge"`
	Cases      []CaseEntry      `json:"cases"`
	Primitives []PrimitiveInfo  `json:"primitives"`
}

// TaskRetrievalRequest carries the unified stage/task context for Q3 retrieval.
type TaskRetrievalRequest struct {
	Stage               string   `json:"stage"` // planning | implementing | repair
	Prompt              string   `json:"prompt"`
	StylePreset         string   `json:"stylePreset"`
	AspectRatio         string   `json:"aspectRatio"`
	WorkType            string   `json:"workType"`
	SecondaryWorkTypes  []string `json:"secondaryWorkTypes,omitempty"`
	Language            string   `json:"language"`
	AvailableTools      []string `json:"availableTools,omitempty"`
	DefectTypes         []string `json:"defectTypes,omitempty"`
	StageBudgetTokens   int      `json:"stageBudgetTokens"`
	SkillsUsedTokens    int      `json:"skillsUsedTokens"`
	InjectedSkillTopics []string `json:"injectedSkillTopics,omitempty"`
	DisableTaskRouting  bool     `json:"disableTaskRouting,omitempty"`
}

// ResourceDecision records why a knowledge, case, or primitive item was selected or excluded.
type ResourceDecision struct {
	Kind            string   `json:"kind"` // knowledge | case | primitive | recipe
	ID              string   `json:"id"`
	Version         string   `json:"version,omitempty"`
	Source          string   `json:"source,omitempty"`
	Required        bool     `json:"required,omitempty"`
	Selected        bool     `json:"selected"`
	Score           float64  `json:"score"`
	EstimatedTokens int      `json:"estimatedTokens"`
	Reasons         []string `json:"reasons,omitempty"`
	ExcludedReason  string   `json:"excludedReason,omitempty"`
	TagsDerived     bool     `json:"tagsDerived,omitempty"`
}

// StageSelectionResult bundles selected resources, rendered prompt text,
// serialized token accounting, and full explainable trace for one stage.
type StageSelectionResult struct {
	Stage              string             `json:"stage"`
	Profile            *StyleProfile      `json:"profile,omitempty"`
	RecipeRoute        RecipeRouteResult  `json:"recipeRoute"`
	Knowledge          []KnowledgeEntry   `json:"knowledge"`
	Cases              []CaseEntry        `json:"cases"`
	Primitives         []PrimitiveInfo    `json:"primitives"`
	RenderedText       string             `json:"-"`
	Decisions          []ResourceDecision `json:"decisions"`
	NegatedConcepts    []string           `json:"negatedConcepts,omitempty"`
	BudgetCapTokens    int                `json:"budgetCapTokens"`
	SkillsTokens       int                `json:"skillsTokens"`
	ResourcesTokens    int                `json:"resourcesTokens"`
	TotalStageTokens   int                `json:"totalStageTokens"`
	BudgetOverflow     bool               `json:"budgetOverflow,omitempty"`
	BudgetWarning      string             `json:"budgetWarning,omitempty"`
	DeduplicatedCount  int                `json:"deduplicatedCount,omitempty"`
	Gaps               []string           `json:"gaps,omitempty"`
	DisableTaskRouting bool               `json:"disableTaskRouting,omitempty"`
}

// Registry stores curated knowledge, reference cases, style profiles, recipes, and primitives.
type Registry struct {
	mu                sync.RWMutex
	profiles          []StyleProfile
	recipes           []MotionRecipe
	knowledge         []KnowledgeEntry
	externalKnowledge []KnowledgeEntry
	cases             []CaseEntry
	primitives        []PrimitiveInfo
}

// SetApprovedKnowledge atomically replaces the locally approved M8 candidates
// used by retrieval. Pass nil/empty slice to invalidate when sync fails or no
// candidates are approved.
func (r *Registry) SetApprovedKnowledge(entries []KnowledgeEntry) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(entries) == 0 {
		r.externalKnowledge = nil
		return
	}
	copied := make([]KnowledgeEntry, len(entries))
	copy(copied, entries)
	r.externalKnowledge = copied
}

var defaultReg = NewRegistry()

// DefaultRegistry returns the built-in resource registry.
func DefaultRegistry() *Registry {
	return defaultReg
}

// NewRegistry creates a Registry loaded with all built-in resources and Q3 recipes.
func NewRegistry() *Registry {
	return &Registry{
		profiles:   builtinProfiles(),
		recipes:    builtinRecipes(),
		knowledge:  builtinKnowledge(),
		cases:      builtinCases(),
		primitives: builtinPrimitives(),
	}
}

// Catalog returns all built-in profiles, recipes, knowledge entries, cases, and primitives.
func (r *Registry) Catalog() Catalog {
	r.mu.RLock()
	defer r.mu.RUnlock()
	knowledge := append([]KnowledgeEntry(nil), r.knowledge...)
	knowledge = append(knowledge, r.externalKnowledge...)
	return Catalog{
		Profiles:   append([]StyleProfile(nil), r.profiles...),
		Recipes:    append([]MotionRecipe(nil), r.recipes...),
		Knowledge:  knowledge,
		Cases:      append([]CaseEntry(nil), r.cases...),
		Primitives: append([]PrimitiveInfo(nil), r.primitives...),
	}
}

// SelectForTask preserves backward-compatible Q2 static selection behavior
// (built-in legacy baseline + approved external knowledge, fixed 3/2/6 quotas).
func (r *Registry) SelectForTask(prompt, stylePreset, aspectRatio string) Selection {
	profile := r.ResolveProfile(stylePreset)

	queryLower := strings.ToLower(strings.TrimSpace(prompt + " " + stylePreset + " " + aspectRatio))
	boostTags := map[string]int{}
	if profile != nil {
		for _, t := range profile.CaseTags {
			boostTags[strings.ToLower(t)] += 3
		}
		for _, t := range profile.KnowledgeTags {
			boostTags[strings.ToLower(t)] += 2
		}
	}
	if aspectRatio == "9:16" || aspectRatio == "3:4" || aspectRatio == "2:3" {
		boostTags["vertical"] += 3
		boostTags["9:16"] += 3
	}

	selectedKB := r.rankKnowledgeLegacy(queryLower, boostTags, 3)
	selectedCases := r.rankCasesLegacy(queryLower, boostTags, 2)
	selectedPrims := r.rankPrimitivesLegacy(queryLower, selectedCases, 6)

	return Selection{
		Profile:    profile,
		Knowledge:  selectedKB,
		Cases:      selectedCases,
		Primitives: selectedPrims,
	}
}

// SelectForTaskStage executes Q3 task-level bilingual retrieval, lightweight
// recipe routing, deduplication, and unified stage token budget enforcement.
// When DisableTaskRouting is true, it cleanly executes the Q2 static routing
// compatibility baseline (still keeping the F01 corrected runtime contract).
func (r *Registry) SelectForTaskStage(req TaskRetrievalRequest) StageSelectionResult {
	stage := strings.ToLower(strings.TrimSpace(req.Stage))
	if stage == "" {
		stage = "planning"
	}
	budgetCap := req.StageBudgetTokens
	if budgetCap <= 0 {
		switch stage {
		case "planning":
			budgetCap = 2400
		case "repair":
			budgetCap = 1400
		default:
			budgetCap = 2200
		}
	}

	// Q2 static routing compatibility ablation path
	if req.DisableTaskRouting {
		legacy := r.SelectForTask(req.Prompt, req.StylePreset, req.AspectRatio)
		var rendered string
		switch stage {
		case "planning":
			rendered = legacy.RenderPlanningContext()
		case "implementing":
			rendered = legacy.RenderImplementationContext()
		default:
			rendered = ""
		}
		resTok := EstimateTokens(rendered)
		decisions := make([]ResourceDecision, 0, len(legacy.Knowledge)+len(legacy.Cases)+len(legacy.Primitives))
		for _, k := range legacy.Knowledge {
			decisions = append(decisions, ResourceDecision{
				Kind: "knowledge", ID: k.ID, Version: k.Version, Source: k.Source, Required: k.Required,
				Selected: true, Score: 1, EstimatedTokens: EstimateTokens(formatKnowledgeBlock(k)),
				Reasons: []string{"legacy-q2-static-routing"},
			})
		}
		for _, c := range legacy.Cases {
			decisions = append(decisions, ResourceDecision{
				Kind: "case", ID: c.ID, Version: c.Version, Source: "builtin",
				Selected: stage == "planning", Score: 1, EstimatedTokens: EstimateTokens(formatCaseBlock(c)),
				Reasons: []string{"legacy-q2-static-routing"},
			})
		}
		for _, p := range legacy.Primitives {
			decisions = append(decisions, ResourceDecision{
				Kind: "primitive", ID: p.ID, Version: p.Version, Source: "builtin",
				Selected: stage == "implementing", Score: 1, EstimatedTokens: EstimateTokens(formatPrimitiveLine(p)),
				Reasons: []string{"legacy-q2-static-routing"},
			})
		}
		return StageSelectionResult{
			Stage:   stage,
			Profile: legacy.Profile,
			RecipeRoute: RecipeRouteResult{
				Matched:        false,
				FallbackReason: "disabled_by_ablation_switch",
				WorkType:       req.WorkType,
				Reasons:        []string{"DisableTaskRouting=true; using Q2 static routing compatibility baseline"},
			},
			Knowledge:          legacy.Knowledge,
			Cases:              legacy.Cases,
			Primitives:         legacy.Primitives,
			RenderedText:       rendered,
			Decisions:          decisions,
			BudgetCapTokens:    budgetCap,
			SkillsTokens:       req.SkillsUsedTokens,
			ResourcesTokens:    resTok,
			TotalStageTokens:   req.SkillsUsedTokens + resTok,
			BudgetOverflow:     req.SkillsUsedTokens+resTok > budgetCap,
			DisableTaskRouting: true,
		}
	}

	// Snapshot knowledge safely under RLock for full concurrency isolation
	r.mu.RLock()
	allKnowledge := make([]KnowledgeEntry, 0, len(r.knowledge)+len(r.externalKnowledge))
	allKnowledge = append(allKnowledge, r.knowledge...)
	allKnowledge = append(allKnowledge, r.externalKnowledge...)
	allCases := append([]CaseEntry(nil), r.cases...)
	allPrims := append([]PrimitiveInfo(nil), r.primitives...)
	r.mu.RUnlock()

	profile := r.ResolveProfile(req.StylePreset)
	recipeRoute := r.RouteRecipe(req.WorkType, req.SecondaryWorkTypes, req.AvailableTools)

	// Build bilingual query profile (prompt + explicit style preset + aspect ratio + defect types)
	queryText := strings.TrimSpace(req.Prompt)
	if req.AspectRatio == "9:16" || req.AspectRatio == "3:4" || req.AspectRatio == "2:3" {
		queryText += " vertical 9:16"
	}
	if len(req.DefectTypes) > 0 {
		queryText += " repair " + strings.Join(req.DefectTypes, " ")
	}
	qp := AnalyzeQuery(queryText)

	remaining := budgetCap - req.SkillsUsedTokens
	var budgetOverflow bool
	var budgetWarning string
	if remaining < 0 {
		budgetOverflow = true
		budgetWarning = "skills alone exceeded stage resource budget; mandatory contracts still preserved"
		remaining = 0
	}

	decisions := make([]ResourceDecision, 0, len(allKnowledge)+len(allCases)+len(allPrims)+1)
	gaps := append([]string(nil), recipeRoute.Gaps...)
	seenFingerprints := make(map[string]bool)
	seenIDs := make(map[string]bool)
	dedupCount := 0

	var blocks []string
	usedResTokens := 0

	tryAddBlock := func(block string, required bool) (int, bool) {
		tok := EstimateTokens(block)
		if !required && usedResTokens+tok > remaining {
			return tok, false
		}
		blocks = append(blocks, block)
		usedResTokens += tok
		if usedResTokens > remaining {
			budgetOverflow = true
			if budgetWarning == "" {
				budgetWarning = "mandatory engineering contract exceeded remaining stage budget and was preserved"
			}
		}
		return tok, true
	}

	// 1. Style Profile (advisory; user explicit requirements always override)
	if profile != nil && stage == "planning" {
		block := formatProfileBlock(*profile)
		tryAddBlock(block, false)
	}

	// 2. Mandatory engineering contract FIRST (never dropped by relevance or tight budget)
	selectedKB := make([]KnowledgeEntry, 0, 5)
	for _, k := range allKnowledge {
		if !k.Required || !stageApplies(k.Stages, stage) {
			continue
		}
		block := formatKnowledgeBlock(k)
		tok, _ := tryAddBlock(block, true)
		selectedKB = append(selectedKB, k)
		seenIDs[k.ID] = true
		seenFingerprints[ContentFingerprint(k.Summary+" "+strings.Join(k.Rules, " "))] = true
		decisions = append(decisions, ResourceDecision{
			Kind: "knowledge", ID: k.ID, Version: k.Version, Source: k.Source, Required: true,
			Selected: true, Score: 100, EstimatedTokens: tok,
			Reasons: []string{"mandatory-runtime-contract"},
		})
	}

	// 3. Lightweight Motion Recipe summary (planning & implementing)
	if recipeRoute.Matched && recipeRoute.Recipe != nil && (stage == "planning" || stage == "implementing") {
		rBlock := formatRecipeBlock(*recipeRoute.Recipe)
		tok, ok := tryAddBlock(rBlock, false)
		if ok {
			decisions = append(decisions, ResourceDecision{
				Kind: "recipe", ID: recipeRoute.Recipe.ID, Version: recipeRoute.Recipe.Version,
				Source: "builtin", Selected: true, Score: recipeRoute.Confidence * 10,
				EstimatedTokens: tok, Reasons: recipeRoute.Reasons,
			})
		} else {
			decisions = append(decisions, ResourceDecision{
				Kind: "recipe", ID: recipeRoute.Recipe.ID, Version: recipeRoute.Recipe.Version,
				Source: "builtin", Selected: false, Score: recipeRoute.Confidence * 10,
				EstimatedTokens: tok, Reasons: recipeRoute.Reasons,
				ExcludedReason: "context_budget_exceeded",
			})
		}
	}

	// 4. Rank optional Knowledge (built-in + M8 approved external)
	type scoredKB struct {
		entry   KnowledgeEntry
		score   float64
		reasons []string
	}
	kbCands := make([]scoredKB, 0, len(allKnowledge))
	defectSet := toLowerSet(req.DefectTypes)
	secSet := toLowerSet(req.SecondaryWorkTypes)
	wtLower := strings.ToLower(strings.TrimSpace(req.WorkType))
	styleLower := strings.ToLower(strings.TrimSpace(req.StylePreset))

	recipeTopics := map[string]bool{}
	if recipeRoute.Matched && recipeRoute.Recipe != nil {
		for _, t := range recipeRoute.Recipe.KnowledgeTopics {
			recipeTopics[strings.ToLower(t)] = true
		}
	}
	profileKBTags := map[string]bool{}
	if profile != nil {
		for _, t := range profile.KnowledgeTags {
			profileKBTags[strings.ToLower(t)] = true
		}
	}

	for _, k := range allKnowledge {
		if seenIDs[k.ID] {
			continue
		}
		if len(k.Stages) > 0 && !stageApplies(k.Stages, stage) {
			decisions = append(decisions, ResourceDecision{
				Kind: "knowledge", ID: k.ID, Version: k.Version, Source: k.Source,
				Selected: false, Score: 0, EstimatedTokens: EstimateTokens(formatKnowledgeBlock(k)),
				ExcludedReason: "stage_mismatch", TagsDerived: k.TagsDerived,
			})
			continue
		}

		// Repair stage strictly prioritizes defect-repair knowledge or matching M8 external repair notes
		sc, reasons := ScoreDocumentFields(qp, k.Title, k.Tags, k.Summary, k.Rules)

		if stage == "repair" {
			defectHit := false
			for _, dt := range k.DefectTypes {
				if defectSet[strings.ToLower(dt)] {
					sc += 6.5
					reasons = append(reasons, "defect-match:"+dt)
					defectHit = true
				}
			}
			if !defectHit && k.Topic != "defect-repair" && k.Source != "m8_approved" {
				decisions = append(decisions, ResourceDecision{
					Kind: "knowledge", ID: k.ID, Version: k.Version, Source: k.Source,
					Selected: false, Score: sc, EstimatedTokens: EstimateTokens(formatKnowledgeBlock(k)),
					Reasons: reasons, ExcludedReason: "not_applicable_to_repair_defects",
				})
				continue
			}
		} else {
			if recipeTopics[strings.ToLower(k.Topic)] {
				sc += 2.2
				reasons = append(reasons, "recipe-topic:"+k.Topic)
			}
			for _, at := range k.ApplicableTasks {
				atl := strings.ToLower(at)
				if wtLower != "" && atl == wtLower {
					sc += 3.5
					reasons = append(reasons, "applicable-task:"+atl)
				} else if secSet[atl] {
					sc += 1.8
					reasons = append(reasons, "secondary-task:"+atl)
				}
			}
			for _, as := range k.ApplicableStyles {
				asl := strings.ToLower(as)
				if styleLower != "" && (styleLower == asl || strings.Contains(styleLower, asl)) {
					sc += 2.5
					reasons = append(reasons, "applicable-style:"+asl)
				}
			}
			for _, tag := range k.Tags {
				if profileKBTags[strings.ToLower(tag)] {
					sc += 1.2
					break
				}
			}
		}

		kbCands = append(kbCands, scoredKB{entry: k, score: math.Round(sc*100) / 100, reasons: reasons})
	}

	sort.SliceStable(kbCands, func(i, j int) bool {
		if kbCands[i].score != kbCands[j].score {
			return kbCands[i].score > kbCands[j].score
		}
		return kbCands[i].entry.ID < kbCands[j].entry.ID
	})

	kbThreshold := 3.2
	kbQuota := 3
	if stage == "repair" {
		kbThreshold = 3.0
		kbQuota = 2
	}
	kbAdded := 0
	for _, c := range kbCands {
		block := formatKnowledgeBlock(c.entry)
		tok := EstimateTokens(block)
		if c.score < kbThreshold {
			decisions = append(decisions, ResourceDecision{
				Kind: "knowledge", ID: c.entry.ID, Version: c.entry.Version, Source: c.entry.Source,
				Selected: false, Score: c.score, EstimatedTokens: tok, Reasons: c.reasons,
				ExcludedReason: "below_relevance_threshold", TagsDerived: c.entry.TagsDerived,
			})
			continue
		}
		fp := ContentFingerprint(c.entry.Summary + " " + strings.Join(c.entry.Rules, " "))
		if seenFingerprints[fp] {
			dedupCount++
			decisions = append(decisions, ResourceDecision{
				Kind: "knowledge", ID: c.entry.ID, Version: c.entry.Version, Source: c.entry.Source,
				Selected: false, Score: c.score, EstimatedTokens: tok, Reasons: c.reasons,
				ExcludedReason: "duplicate_content_fingerprint", TagsDerived: c.entry.TagsDerived,
			})
			continue
		}
		if kbAdded >= kbQuota {
			decisions = append(decisions, ResourceDecision{
				Kind: "knowledge", ID: c.entry.ID, Version: c.entry.Version, Source: c.entry.Source,
				Selected: false, Score: c.score, EstimatedTokens: tok, Reasons: c.reasons,
				ExcludedReason: "knowledge_quota_reached", TagsDerived: c.entry.TagsDerived,
			})
			continue
		}
		if _, ok := tryAddBlock(block, false); !ok {
			decisions = append(decisions, ResourceDecision{
				Kind: "knowledge", ID: c.entry.ID, Version: c.entry.Version, Source: c.entry.Source,
				Selected: false, Score: c.score, EstimatedTokens: tok, Reasons: c.reasons,
				ExcludedReason: "context_budget_exceeded", TagsDerived: c.entry.TagsDerived,
			})
			continue
		}
		seenIDs[c.entry.ID] = true
		seenFingerprints[fp] = true
		selectedKB = append(selectedKB, c.entry)
		kbAdded++
		decisions = append(decisions, ResourceDecision{
			Kind: "knowledge", ID: c.entry.ID, Version: c.entry.Version, Source: c.entry.Source,
			Selected: true, Score: c.score, EstimatedTokens: tok, Reasons: c.reasons,
			TagsDerived: c.entry.TagsDerived,
		})
	}

	// 5. Reference Cases (planning stage only, relevance threshold + quota + remaining budget)
	selectedCases := make([]CaseEntry, 0, 2)
	if stage == "planning" {
		type scoredCase struct {
			entry   CaseEntry
			score   float64
			reasons []string
		}
		recipeCaseTags := map[string]bool{}
		if recipeRoute.Matched && recipeRoute.Recipe != nil {
			for _, t := range recipeRoute.Recipe.CaseTags {
				recipeCaseTags[strings.ToLower(t)] = true
			}
		}
		profileCaseTags := map[string]bool{}
		if profile != nil {
			for _, t := range profile.CaseTags {
				profileCaseTags[strings.ToLower(t)] = true
			}
		}
		caseCands := make([]scoredCase, 0, len(allCases))
		for _, c := range allCases {
			sc, reasons := ScoreDocumentFields(qp, c.Title, c.Tags, c.Concept, c.SceneBlueprint)
			for _, tag := range c.Tags {
				tl := strings.ToLower(tag)
				if recipeCaseTags[tl] {
					sc += 1.6
				}
				if profileCaseTags[tl] {
					sc += 1.8
				}
			}
			if req.AspectRatio != "" && strings.EqualFold(c.AspectRatio, req.AspectRatio) && req.AspectRatio == "9:16" {
				sc += 3.0
				reasons = append(reasons, "aspect-ratio:9:16")
			}
			caseCands = append(caseCands, scoredCase{entry: c, score: math.Round(sc*100) / 100, reasons: reasons})
		}
		sort.SliceStable(caseCands, func(i, j int) bool {
			if caseCands[i].score != caseCands[j].score {
				return caseCands[i].score > caseCands[j].score
			}
			return caseCands[i].entry.ID < caseCands[j].entry.ID
		})
		const caseThreshold = 3.5
		const caseQuota = 2
		for _, c := range caseCands {
			block := formatCaseBlock(c.entry)
			tok := EstimateTokens(block)
			if c.score < caseThreshold {
				decisions = append(decisions, ResourceDecision{
					Kind: "case", ID: c.entry.ID, Version: c.entry.Version, Source: "builtin",
					Selected: false, Score: c.score, EstimatedTokens: tok, Reasons: c.reasons,
					ExcludedReason: "below_relevance_threshold",
				})
				continue
			}
			if len(selectedCases) >= caseQuota {
				decisions = append(decisions, ResourceDecision{
					Kind: "case", ID: c.entry.ID, Version: c.entry.Version, Source: "builtin",
					Selected: false, Score: c.score, EstimatedTokens: tok, Reasons: c.reasons,
					ExcludedReason: "case_quota_reached",
				})
				continue
			}
			if _, ok := tryAddBlock(block, false); !ok {
				decisions = append(decisions, ResourceDecision{
					Kind: "case", ID: c.entry.ID, Version: c.entry.Version, Source: "builtin",
					Selected: false, Score: c.score, EstimatedTokens: tok, Reasons: c.reasons,
					ExcludedReason: "context_budget_exceeded",
				})
				continue
			}
			selectedCases = append(selectedCases, c.entry)
			decisions = append(decisions, ResourceDecision{
				Kind: "case", ID: c.entry.ID, Version: c.entry.Version, Source: "builtin",
				Selected: true, Score: c.score, EstimatedTokens: tok, Reasons: c.reasons,
			})
		}
	}

	// 6. Primitives (implementing stage, ranked by recipe + lexical match + budget)
	selectedPrims := make([]PrimitiveInfo, 0, 6)
	if stage == "implementing" {
		type scoredPrim struct {
			entry   PrimitiveInfo
			score   float64
			reasons []string
		}
		recipePrims := map[string]bool{}
		if recipeRoute.Matched && recipeRoute.Recipe != nil {
			for _, pid := range recipeRoute.Recipe.RecommendedPrimitives {
				recipePrims[pid] = true
			}
		}
		primCands := make([]scoredPrim, 0, len(allPrims))
		for _, p := range allPrims {
			sc, reasons := ScoreDocumentFields(qp, p.ID, p.Tags, p.Description, nil)
			if recipePrims[p.ID] {
				sc += 4.5
				reasons = append(reasons, "recipe-primitive:"+recipeRoute.Recipe.ID)
			}
			primCands = append(primCands, scoredPrim{entry: p, score: math.Round(sc*100) / 100, reasons: reasons})
		}
		sort.SliceStable(primCands, func(i, j int) bool {
			if primCands[i].score != primCands[j].score {
				return primCands[i].score > primCands[j].score
			}
			return primCands[i].entry.ID < primCands[j].entry.ID
		})
		const primThreshold = 2.0
		const primQuota = 6
		primLines := make([]string, 0, primQuota)
		for _, c := range primCands {
			line := formatPrimitiveLine(c.entry)
			tok := EstimateTokens(line)
			if c.score < primThreshold {
				decisions = append(decisions, ResourceDecision{
					Kind: "primitive", ID: c.entry.ID, Version: c.entry.Version, Source: "builtin",
					Selected: false, Score: c.score, EstimatedTokens: tok, Reasons: c.reasons,
					ExcludedReason: "below_relevance_threshold",
				})
				continue
			}
			if len(selectedPrims) >= primQuota {
				decisions = append(decisions, ResourceDecision{
					Kind: "primitive", ID: c.entry.ID, Version: c.entry.Version, Source: "builtin",
					Selected: false, Score: c.score, EstimatedTokens: tok, Reasons: c.reasons,
					ExcludedReason: "primitive_quota_reached",
				})
				continue
			}
			if usedResTokens+tok > remaining {
				decisions = append(decisions, ResourceDecision{
					Kind: "primitive", ID: c.entry.ID, Version: c.entry.Version, Source: "builtin",
					Selected: false, Score: c.score, EstimatedTokens: tok, Reasons: c.reasons,
					ExcludedReason: "context_budget_exceeded",
				})
				continue
			}
			selectedPrims = append(selectedPrims, c.entry)
			primLines = append(primLines, line)
			usedResTokens += tok
			decisions = append(decisions, ResourceDecision{
				Kind: "primitive", ID: c.entry.ID, Version: c.entry.Version, Source: "builtin",
				Selected: true, Score: c.score, EstimatedTokens: tok, Reasons: c.reasons,
			})
		}
		if len(primLines) > 0 {
			blocks = append(blocks, "### Registered Deterministic Primitives (window.CanvloomPrimitives)\n"+strings.Join(primLines, "\n"))
		}
	}

	rendered := strings.TrimSpace(strings.Join(blocks, "\n\n"))
	actualResTokens := EstimateTokens(rendered)
	totalStageTokens := req.SkillsUsedTokens + actualResTokens
	if totalStageTokens > budgetCap {
		budgetOverflow = true
	}

	return StageSelectionResult{
		Stage:             stage,
		Profile:           profile,
		RecipeRoute:       recipeRoute,
		Knowledge:         selectedKB,
		Cases:             selectedCases,
		Primitives:        selectedPrims,
		RenderedText:      rendered,
		Decisions:         decisions,
		NegatedConcepts:   qp.NegatedList(),
		BudgetCapTokens:   budgetCap,
		SkillsTokens:      req.SkillsUsedTokens,
		ResourcesTokens:   actualResTokens,
		TotalStageTokens:  totalStageTokens,
		BudgetOverflow:    budgetOverflow,
		BudgetWarning:     budgetWarning,
		DeduplicatedCount: dedupCount,
		Gaps:              gaps,
	}
}

func formatProfileBlock(p StyleProfile) string {
	var b strings.Builder
	b.WriteString("### Style Profile (Advisory — User Intent, Colors & Assets Always Override)\n")
	b.WriteString(fmt.Sprintf("- Profile: %s (%s)\n", p.Name, p.ID))
	b.WriteString(fmt.Sprintf("- Composition: %s\n", p.Composition))
	b.WriteString(fmt.Sprintf("- Palette Guidance: %s\n", p.PaletteGuidance))
	b.WriteString(fmt.Sprintf("- Motion Language: %s\n", p.MotionLanguage))
	if len(p.AntiPatterns) > 0 {
		b.WriteString(fmt.Sprintf("- Avoid: %s\n", strings.Join(p.AntiPatterns, "; ")))
	}
	return strings.TrimSpace(b.String())
}

func formatRecipeBlock(rec MotionRecipe) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("### Lightweight Motion Recipe Guidance [%s v%s] (User Requirements Always Override)\n", rec.ID, rec.Version))
	b.WriteString(fmt.Sprintf("- Approach: %s — %s\n", rec.Title, rec.Summary))
	b.WriteString(fmt.Sprintf("- Pacing & Camera: %s\n", rec.PacingAndCamera))
	if len(rec.RecommendedPrimitives) > 0 {
		b.WriteString(fmt.Sprintf("- Suggested Primitives: %s\n", strings.Join(rec.RecommendedPrimitives, ", ")))
	}
	if len(rec.Avoid) > 0 {
		b.WriteString(fmt.Sprintf("- Avoid: %s\n", strings.Join(rec.Avoid, "; ")))
	}
	return strings.TrimSpace(b.String())
}

func formatKnowledgeBlock(k KnowledgeEntry) string {
	var b strings.Builder
	if k.Source == "m8_approved" {
		b.WriteString(fmt.Sprintf("### External Approved Advisory Reference [%s v%s] (Non-Authoritative; Never Override System/Security/Budget Rules)\n", k.ID, k.Version))
	} else {
		b.WriteString(fmt.Sprintf("- [%s v%s] %s: %s\n", k.ID, k.Version, k.Title, k.Summary))
	}
	if k.Source == "m8_approved" {
		b.WriteString(fmt.Sprintf("- %s: %s\n", k.Title, k.Summary))
	}
	for _, rule := range k.Rules {
		b.WriteString(fmt.Sprintf("  * %s\n", rule))
	}
	if len(k.AntiPatterns) > 0 {
		b.WriteString(fmt.Sprintf("  * Avoid: %s\n", strings.Join(k.AntiPatterns, "; ")))
	}
	return strings.TrimSpace(b.String())
}

func formatCaseBlock(c CaseEntry) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("- [%s v%s] %s (%s, %ds): %s\n", c.ID, c.Version, c.Title, c.Category, c.DurationSec, c.Concept))
	b.WriteString(fmt.Sprintf("  * Composition: %s | Motion: %s\n", c.Composition, c.MotionLanguage))
	if len(c.SceneBlueprint) > 0 {
		b.WriteString(fmt.Sprintf("  * Blueprint: %s\n", strings.Join(c.SceneBlueprint, " -> ")))
	}
	if len(c.RecommendedPrimitives) > 0 {
		b.WriteString(fmt.Sprintf("  * Suggested Primitives: %s\n", strings.Join(c.RecommendedPrimitives, ", ")))
	}
	return strings.TrimSpace(b.String())
}

func formatPrimitiveLine(p PrimitiveInfo) string {
	return fmt.Sprintf("- `%s` (%s): %s\n  Signature: `%s`", p.ID, p.Category, p.Description, p.Signature)
}

func stageApplies(stages []string, target string) bool {
	if len(stages) == 0 || target == "" {
		return true
	}
	for _, s := range stages {
		if strings.EqualFold(s, target) || strings.EqualFold(s, "any") {
			return true
		}
	}
	return false
}

func toLowerSet(items []string) map[string]bool {
	out := make(map[string]bool, len(items))
	for _, item := range items {
		t := strings.ToLower(strings.TrimSpace(item))
		if t != "" {
			out[t] = true
		}
	}
	return out
}

// KnowledgeIDs returns IDs of selected knowledge entries.
func (s Selection) KnowledgeIDs() []string {
	out := make([]string, 0, len(s.Knowledge))
	for _, k := range s.Knowledge {
		out = append(out, k.ID)
	}
	return out
}

// CaseIDs returns IDs of selected reference cases.
func (s Selection) CaseIDs() []string {
	out := make([]string, 0, len(s.Cases))
	for _, c := range s.Cases {
		out = append(out, c.ID)
	}
	return out
}

// PrimitiveIDs returns IDs of selected primitives.
func (s Selection) PrimitiveIDs() []string {
	out := make([]string, 0, len(s.Primitives))
	for _, p := range s.Primitives {
		out = append(out, p.ID)
	}
	return out
}

// ProfileID returns the matched StyleProfile ID or empty string.
func (s Selection) ProfileID() string {
	if s.Profile == nil {
		return ""
	}
	return s.Profile.ID
}

// RenderPlanningContext formats legacy planning context (Q2 compatibility).
func (s Selection) RenderPlanningContext() string {
	var b strings.Builder
	if s.Profile != nil {
		b.WriteString(formatProfileBlock(*s.Profile))
		b.WriteString("\n\n")
	}
	if len(s.Knowledge) > 0 {
		b.WriteString("### Curated Motion Knowledge\n")
		for _, k := range s.Knowledge {
			b.WriteString(formatKnowledgeBlock(k))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	if len(s.Cases) > 0 {
		b.WriteString("### Reference Case Blueprints (Adapt Structure, Never Copy Verbatim)\n")
		for _, c := range s.Cases {
			b.WriteString(formatCaseBlock(c))
			b.WriteString("\n")
		}
	}
	return strings.TrimSpace(b.String())
}

// RenderImplementationContext formats legacy primitives block (Q2 compatibility).
func (s Selection) RenderImplementationContext() string {
	var b strings.Builder
	b.WriteString("### Registered Deterministic Primitives (window.CanvloomPrimitives)\n")
	for _, p := range s.Primitives {
		b.WriteString(formatPrimitiveLine(p))
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}

func (r *Registry) rankKnowledgeLegacy(query string, boost map[string]int, limit int) []KnowledgeEntry {
	r.mu.RLock()
	knowledge := make([]KnowledgeEntry, 0, len(r.knowledge)+len(r.externalKnowledge))
	for _, k := range r.knowledge {
		if k.LegacyBaseline {
			knowledge = append(knowledge, k)
		}
	}
	knowledge = append(knowledge, r.externalKnowledge...)
	r.mu.RUnlock()
	type scored struct {
		entry KnowledgeEntry
		score int
	}
	list := make([]scored, 0, len(knowledge))
	for _, k := range knowledge {
		sc := 1
		if k.Topic == "technical-implementation" || k.Topic == "visual-design" {
			sc += 2
		}
		for _, tag := range k.Tags {
			tl := strings.ToLower(tag)
			if strings.Contains(query, tl) {
				sc += 4
			}
			sc += boost[tl]
		}
		list = append(list, scored{entry: k, score: sc})
	}
	sort.SliceStable(list, func(i, j int) bool {
		return list[i].score > list[j].score
	})
	if limit > len(list) {
		limit = len(list)
	}
	out := make([]KnowledgeEntry, 0, limit)
	for i := 0; i < limit; i++ {
		out = append(out, list[i].entry)
	}
	return out
}

func (r *Registry) rankCasesLegacy(query string, boost map[string]int, limit int) []CaseEntry {
	type scored struct {
		entry CaseEntry
		score int
	}
	list := make([]scored, 0, len(r.cases))
	for _, c := range r.cases {
		sc := 0
		if strings.Contains(query, strings.ToLower(c.Category)) {
			sc += 3
		}
		for _, tag := range c.Tags {
			tl := strings.ToLower(tag)
			if strings.Contains(query, tl) {
				sc += 4
			}
			sc += boost[tl]
		}
		list = append(list, scored{entry: c, score: sc})
	}
	sort.SliceStable(list, func(i, j int) bool {
		return list[i].score > list[j].score
	})
	if limit > len(list) {
		limit = len(list)
	}
	out := make([]CaseEntry, 0, limit)
	for i := 0; i < limit; i++ {
		out = append(out, list[i].entry)
	}
	return out
}

func (r *Registry) rankPrimitivesLegacy(query string, cases []CaseEntry, limit int) []PrimitiveInfo {
	caseBoost := map[string]int{}
	for _, c := range cases {
		for _, pid := range c.RecommendedPrimitives {
			caseBoost[pid] += 5
		}
	}
	type scored struct {
		entry PrimitiveInfo
		score int
	}
	list := make([]scored, 0, len(r.primitives))
	for _, p := range r.primitives {
		sc := 1 + caseBoost[p.ID]
		for _, tag := range p.Tags {
			if strings.Contains(query, strings.ToLower(tag)) {
				sc += 3
			}
		}
		list = append(list, scored{entry: p, score: sc})
	}
	sort.SliceStable(list, func(i, j int) bool {
		return list[i].score > list[j].score
	})
	if limit > len(list) {
		limit = len(list)
	}
	out := make([]PrimitiveInfo, 0, limit)
	for i := 0; i < limit; i++ {
		out = append(out, list[i].entry)
	}
	return out
}
