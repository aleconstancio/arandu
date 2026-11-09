package variants

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sort"
	"sync"
	"time"
)

// MemoryStore is an in-process Store. It is safe for concurrent use and keeps
// every group, variant and fusion result until the process exits.
type MemoryStore struct {
	mu           sync.RWMutex
	now          func() time.Time
	groups       map[string]*groupRecord
	variantIndex map[string]string
	fusionIndex  map[string]string
}

type groupRecord struct {
	group    VariantGroup
	variants []Variant
	fusions  []FusionResult
}

// NewMemoryStore creates an empty store. Use WithClock to make timestamps
// deterministic in tests.
func NewMemoryStore(opts ...Option) *MemoryStore {
	s := &MemoryStore{
		now:          time.Now,
		groups:       make(map[string]*groupRecord),
		variantIndex: make(map[string]string),
		fusionIndex:  make(map[string]string),
	}
	for _, opt := range opts {
		opt(s)
	}
	if s.now == nil {
		s.now = time.Now
	}
	return s
}

// CreateGroup implements Store.
func (s *MemoryStore) CreateGroup(_ context.Context, req *CreateGroupRequest) (*VariantGroup, error) {
	if req == nil {
		return nil, fmt.Errorf("%w: request is required", ErrInvalidGroup)
	}
	scope := Scope{TenantID: req.TenantID, WorkspaceID: req.WorkspaceID}
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	if req.BudgetCents < 0 {
		return nil, fmt.Errorf("%w: group budget cannot be negative", ErrInvalidGroup)
	}
	if len(req.Variants) == 0 {
		return nil, fmt.Errorf("%w: at least one variant is required", ErrInvalidGroup)
	}

	seenRuns := make(map[string]struct{}, len(req.Variants))
	seenLabels := make(map[string]struct{}, len(req.Variants))
	for i := range req.Variants {
		variant := &req.Variants[i]
		if variant.RunID == "" {
			return nil, fmt.Errorf("%w: variant %d needs a run id", ErrInvalidVariant, i)
		}
		if variant.Label == "" {
			return nil, fmt.Errorf("%w: variant %d needs a label", ErrInvalidVariant, i)
		}
		if variant.Model == "" {
			return nil, fmt.Errorf("%w: variant %q needs a model", ErrInvalidVariant, variant.Label)
		}
		if variant.BudgetCents < 0 {
			return nil, fmt.Errorf("%w: variant %q budget cannot be negative", ErrInvalidVariant, variant.Label)
		}
		if _, ok := seenRuns[variant.RunID]; ok {
			return nil, fmt.Errorf("%w: run %q", ErrDuplicateVariant, variant.RunID)
		}
		if _, ok := seenLabels[variant.Label]; ok {
			return nil, fmt.Errorf("%w: label %q", ErrDuplicateVariant, variant.Label)
		}
		seenRuns[variant.RunID] = struct{}{}
		seenLabels[variant.Label] = struct{}{}
	}

	groupID, err := randomID("vgrp_")
	if err != nil {
		return nil, err
	}
	now := s.now()
	group := VariantGroup{
		ID:          groupID,
		TenantID:    req.TenantID,
		WorkspaceID: req.WorkspaceID,
		WorkID:      req.WorkID,
		Label:       req.Label,
		Status:      StatusPending,
		BudgetCents: req.BudgetCents,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	variants := make([]Variant, len(req.Variants))
	for i := range req.Variants {
		variantID, idErr := randomID("var_")
		if idErr != nil {
			return nil, idErr
		}
		request := &req.Variants[i]
		variants[i] = Variant{
			ID:          variantID,
			GroupID:     groupID,
			TenantID:    req.TenantID,
			WorkspaceID: req.WorkspaceID,
			Label:       request.Label,
			RunID:       request.RunID,
			Status:      StatusPending,
			Provider:    request.Provider,
			Model:       request.Model,
			Prompt:      request.Prompt,
			Tools:       append([]string(nil), request.Tools...),
			BudgetCents: request.BudgetCents,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	groupKey := groupStorageKey(scope, groupID)
	record := &groupRecord{group: group, variants: variants}
	s.groups[groupKey] = record
	for i := range variants {
		s.variantIndex[variantStorageKey(scope, variants[i].ID)] = groupKey
	}

	return cloneGroup(&group), nil
}

// GetGroup implements Store.
func (s *MemoryStore) GetGroup(_ context.Context, scope Scope, groupID string) (*VariantGroup, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	if groupID == "" {
		return nil, fmt.Errorf("%w: group id is required", ErrInvalidGroup)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	record, err := s.lookupGroup(scope, groupID)
	if err != nil {
		return nil, err
	}
	return cloneGroup(&record.group), nil
}

// ListGroups implements Store.
func (s *MemoryStore) ListGroups(_ context.Context, scope Scope) ([]VariantGroup, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	groups := make([]VariantGroup, 0, len(s.groups))
	for _, record := range s.groups {
		if record.group.TenantID != scope.TenantID || record.group.WorkspaceID != scope.WorkspaceID {
			continue
		}
		groups = append(groups, *cloneGroup(&record.group))
	}
	sort.Slice(groups, func(i, j int) bool {
		if !groups[i].CreatedAt.Equal(groups[j].CreatedAt) {
			return groups[i].CreatedAt.Before(groups[j].CreatedAt)
		}
		return groups[i].ID < groups[j].ID
	})
	return groups, nil
}

// GetVariant implements Store.
func (s *MemoryStore) GetVariant(_ context.Context, scope Scope, variantID string) (*Variant, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	if variantID == "" {
		return nil, fmt.Errorf("%w: variant id is required", ErrInvalidVariant)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	_, variant, err := s.lookupVariant(scope, variantID)
	if err != nil {
		return nil, err
	}
	return cloneVariant(variant), nil
}

// ListVariants implements Store.
func (s *MemoryStore) ListVariants(_ context.Context, scope Scope, groupID string) ([]Variant, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	if groupID == "" {
		return nil, fmt.Errorf("%w: group id is required", ErrInvalidGroup)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	record, err := s.lookupGroup(scope, groupID)
	if err != nil {
		return nil, err
	}
	variants := make([]Variant, len(record.variants))
	for i := range record.variants {
		variants[i] = *cloneVariant(&record.variants[i])
	}
	return variants, nil
}

// StartVariant implements Store.
func (s *MemoryStore) StartVariant(_ context.Context, scope Scope, variantID string) (*Variant, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	if variantID == "" {
		return nil, fmt.Errorf("%w: variant id is required", ErrInvalidVariant)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	record, variant, err := s.lookupVariant(scope, variantID)
	if err != nil {
		return nil, err
	}
	switch variant.Status {
	case StatusRunning:
		return cloneVariant(variant), nil
	case StatusPending:
		now := s.now()
		variant.Status = StatusRunning
		variant.UpdatedAt = now
		record.group.Status = deriveGroupStatus(record.variants)
		record.group.UpdatedAt = now
		return cloneVariant(variant), nil
	default:
		return nil, fmt.Errorf("%w: cannot start %s variant", ErrVariantTerminal, variant.Status)
	}
}

// CompleteVariant implements Store.
func (s *MemoryStore) CompleteVariant(
	_ context.Context,
	scope Scope,
	variantID string,
	outcome VariantOutcome,
) (*Variant, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	if variantID == "" {
		return nil, fmt.Errorf("%w: variant id is required", ErrInvalidVariant)
	}
	if !terminalVariantStatus(outcome.Status) {
		return nil, fmt.Errorf("%w: outcome status %q is not terminal", ErrInvalidVariant, outcome.Status)
	}
	if outcome.CostCents < 0 {
		return nil, fmt.Errorf("%w: cost cannot be negative", ErrInvalidVariant)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	record, variant, err := s.lookupVariant(scope, variantID)
	if err != nil {
		return nil, err
	}
	if variant.Status.Terminal() {
		return nil, fmt.Errorf("%w: cannot complete %s variant", ErrVariantTerminal, variant.Status)
	}

	now := s.now()
	variant.Status = outcome.Status
	variant.CostCents = outcome.CostCents
	variant.Outputs = cloneOutputs(outcome.Outputs)
	variant.Error = outcome.Error
	variant.UpdatedAt = now
	record.group.Status = deriveGroupStatus(record.variants)
	record.group.UpdatedAt = now

	return cloneVariant(variant), nil
}

// CancelVariant implements Store.
func (s *MemoryStore) CancelVariant(_ context.Context, scope Scope, variantID string) (*Variant, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	if variantID == "" {
		return nil, fmt.Errorf("%w: variant id is required", ErrInvalidVariant)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	record, variant, err := s.lookupVariant(scope, variantID)
	if err != nil {
		return nil, err
	}
	if variant.Status == StatusCanceled {
		return cloneVariant(variant), nil
	}
	if variant.Status.Terminal() {
		return nil, fmt.Errorf("%w: cannot cancel %s variant", ErrVariantTerminal, variant.Status)
	}

	now := s.now()
	variant.Status = StatusCanceled
	variant.UpdatedAt = now
	record.group.Status = deriveGroupStatus(record.variants)
	record.group.UpdatedAt = now

	return cloneVariant(variant), nil
}

// CancelGroup implements Store. It only cancels variants that have not
// settled, so successful and failed variants keep their outcomes.
func (s *MemoryStore) CancelGroup(_ context.Context, scope Scope, groupID string) ([]Variant, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	if groupID == "" {
		return nil, fmt.Errorf("%w: group id is required", ErrInvalidGroup)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	record, err := s.lookupGroup(scope, groupID)
	if err != nil {
		return nil, err
	}
	now := s.now()
	changed := false
	for i := range record.variants {
		variant := &record.variants[i]
		if variant.Status == StatusPending || variant.Status == StatusRunning {
			variant.Status = StatusCanceled
			variant.UpdatedAt = now
			changed = true
		}
	}
	if changed {
		record.group.Status = deriveGroupStatus(record.variants)
		record.group.UpdatedAt = now
	}

	variants := make([]Variant, len(record.variants))
	for i := range record.variants {
		variants[i] = *cloneVariant(&record.variants[i])
	}
	return variants, nil
}

// Compare implements Store.
func (s *MemoryStore) Compare(_ context.Context, scope Scope, groupID string) (*Comparison, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	if groupID == "" {
		return nil, fmt.Errorf("%w: group id is required", ErrInvalidGroup)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	record, err := s.lookupGroup(scope, groupID)
	if err != nil {
		return nil, err
	}
	variants := make([]Variant, len(record.variants))
	for i := range record.variants {
		variants[i] = *cloneVariant(&record.variants[i])
	}
	comparison := Compare(record.group.ID, variants)
	comparison.TenantID = record.group.TenantID
	comparison.WorkspaceID = record.group.WorkspaceID
	return comparison, nil
}

// Fuse implements Store.
func (s *MemoryStore) Fuse(_ context.Context, req *FusionRequest) (*FusionResult, error) {
	if req == nil {
		return nil, fmt.Errorf("%w: request is required", ErrInvalidFusion)
	}
	scope := Scope{TenantID: req.TenantID, WorkspaceID: req.WorkspaceID}
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	if req.GroupID == "" {
		return nil, fmt.Errorf("%w: group id is required", ErrInvalidFusion)
	}
	if len(req.ParentIDs) < 2 {
		return nil, fmt.Errorf("%w: at least two parents are required", ErrInvalidFusion)
	}
	seen := make(map[string]struct{}, len(req.ParentIDs))
	for _, parentID := range req.ParentIDs {
		if parentID == "" {
			return nil, fmt.Errorf("%w: parent id is required", ErrInvalidFusion)
		}
		if _, ok := seen[parentID]; ok {
			return nil, fmt.Errorf("%w: repeated parent %q", ErrInvalidFusion, parentID)
		}
		seen[parentID] = struct{}{}
	}

	fusionID, err := randomID("fus_")
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	record, err := s.lookupGroup(scope, req.GroupID)
	if err != nil {
		return nil, err
	}
	parents := make([]FusionParent, len(req.ParentIDs))
	for i, parentID := range req.ParentIDs {
		variant, findErr := findVariant(record, parentID)
		if findErr != nil {
			return nil, findErr
		}
		if variant.Status != StatusSucceeded {
			return nil, fmt.Errorf(
				"%w: parent %q is %s",
				ErrInvalidFusion, parentID, variant.Status,
			)
		}
		parents[i] = FusionParent{
			VariantID: variant.ID,
			RunID:     variant.RunID,
			Label:     variant.Label,
			Status:    variant.Status,
			Provider:  variant.Provider,
			Model:     variant.Model,
			Prompt:    variant.Prompt,
			CostCents: variant.CostCents,
			Outputs:   cloneOutputs(variant.Outputs),
		}
	}

	now := s.now()
	fusion := FusionResult{
		ID:          fusionID,
		TenantID:    req.TenantID,
		WorkspaceID: req.WorkspaceID,
		GroupID:     req.GroupID,
		Label:       req.Label,
		Parents:     parents,
		Outputs:     cloneOutputs(req.Outputs),
		Note:        req.Note,
		CreatedAt:   now,
	}
	record.fusions = append(record.fusions, fusion)
	record.group.UpdatedAt = now
	s.fusionIndex[fusionStorageKey(scope, fusionID)] = groupStorageKey(scope, req.GroupID)

	return cloneFusion(&fusion), nil
}

// GetFusion implements Store.
func (s *MemoryStore) GetFusion(_ context.Context, scope Scope, fusionID string) (*FusionResult, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	if fusionID == "" {
		return nil, fmt.Errorf("%w: fusion id is required", ErrInvalidFusion)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	groupKey, ok := s.fusionIndex[fusionStorageKey(scope, fusionID)]
	if !ok {
		return nil, ErrFusionNotFound
	}
	record, ok := s.groups[groupKey]
	if !ok {
		return nil, ErrFusionNotFound
	}
	for i := range record.fusions {
		if record.fusions[i].ID == fusionID {
			return cloneFusion(&record.fusions[i]), nil
		}
	}
	return nil, ErrFusionNotFound
}

// ListFusions implements Store.
func (s *MemoryStore) ListFusions(_ context.Context, scope Scope, groupID string) ([]FusionResult, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	if groupID == "" {
		return nil, fmt.Errorf("%w: group id is required", ErrInvalidGroup)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	record, err := s.lookupGroup(scope, groupID)
	if err != nil {
		return nil, err
	}
	fusions := make([]FusionResult, len(record.fusions))
	for i := range record.fusions {
		fusions[i] = *cloneFusion(&record.fusions[i])
	}
	return fusions, nil
}

func (s *MemoryStore) lookupGroup(scope Scope, groupID string) (*groupRecord, error) {
	record, ok := s.groups[groupStorageKey(scope, groupID)]
	if !ok {
		return nil, ErrGroupNotFound
	}
	return record, nil
}

func (s *MemoryStore) lookupVariant(scope Scope, variantID string) (*groupRecord, *Variant, error) {
	groupKey, ok := s.variantIndex[variantStorageKey(scope, variantID)]
	if !ok {
		return nil, nil, ErrVariantNotFound
	}
	record, ok := s.groups[groupKey]
	if !ok {
		return nil, nil, ErrVariantNotFound
	}
	variant, err := findVariant(record, variantID)
	if err != nil {
		return nil, nil, err
	}
	return record, variant, nil
}

func findVariant(record *groupRecord, variantID string) (*Variant, error) {
	for i := range record.variants {
		if record.variants[i].ID == variantID {
			return &record.variants[i], nil
		}
	}
	return nil, ErrVariantNotFound
}

func deriveGroupStatus(variants []Variant) Status {
	if len(variants) == 0 {
		return StatusPending
	}

	var pending, running, succeeded, canceled int
	for i := range variants {
		switch variants[i].Status {
		case StatusPending:
			pending++
		case StatusRunning:
			running++
		case StatusSucceeded:
			succeeded++
		case StatusCanceled:
			canceled++
		}
	}

	if pending == len(variants) {
		return StatusPending
	}
	if pending > 0 || running > 0 {
		return StatusRunning
	}
	if succeeded == len(variants) {
		return StatusSucceeded
	}
	if succeeded == 0 {
		if canceled == len(variants) {
			return StatusCanceled
		}
		return StatusFailed
	}
	return StatusPartial
}

func terminalVariantStatus(status Status) bool {
	switch status {
	case StatusSucceeded, StatusFailed, StatusCanceled:
		return true
	default:
		return false
	}
}

func groupStorageKey(scope Scope, groupID string) string {
	return scopeStorageKey(scope) + "\x00" + groupID
}

func variantStorageKey(scope Scope, variantID string) string {
	return scopeStorageKey(scope) + "\x00" + variantID
}

func fusionStorageKey(scope Scope, fusionID string) string {
	return scopeStorageKey(scope) + "\x00" + fusionID
}

func scopeStorageKey(scope Scope) string {
	return scope.TenantID + "\x00" + scope.WorkspaceID
}

func randomID(prefix string) (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("generate %s id: %w", prefix, err)
	}
	return prefix + hex.EncodeToString(raw[:]), nil
}
