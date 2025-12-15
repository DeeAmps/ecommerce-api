// Package features - Feature Flags
//
// Chapter 17: Modular Architecture
// ================================
// Feature flag system for gradual rollouts

package features

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// Flag represents a feature flag
type Flag struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Enabled     bool      `json:"enabled"`
	Percentage  int       `json:"percentage"` // 0-100 for gradual rollout
	UserIDs     []string  `json:"user_ids"`   // Specific users
	Rules       []Rule    `json:"rules"`      // Advanced rules
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Rule represents an advanced feature flag rule
type Rule struct {
	Attribute string   `json:"attribute"` // e.g., "role", "country"
	Operator  string   `json:"operator"`  // e.g., "equals", "in", "contains"
	Values    []string `json:"values"`
}

// FlagManager manages feature flags
type FlagManager struct {
	redis  *redis.Client
	prefix string
	cache  map[string]*Flag
	mu     sync.RWMutex
}

// NewFlagManager creates a new flag manager
func NewFlagManager(redisClient *redis.Client) *FlagManager {
	fm := &FlagManager{
		redis:  redisClient,
		prefix: "feature_flags:",
		cache:  make(map[string]*Flag),
	}

	// Start background cache refresh
	go fm.refreshCachePeriodically()

	return fm
}

// refreshCachePeriodically refreshes the cache every minute
func (fm *FlagManager) refreshCachePeriodically() {
	ticker := time.NewTicker(time.Minute)
	for range ticker.C {
		fm.RefreshCache(context.Background())
	}
}

// RefreshCache refreshes the local cache from Redis
func (fm *FlagManager) RefreshCache(ctx context.Context) error {
	keys, err := fm.redis.Keys(ctx, fm.prefix+"*").Result()
	if err != nil {
		return err
	}

	newCache := make(map[string]*Flag)
	for _, key := range keys {
		data, err := fm.redis.Get(ctx, key).Bytes()
		if err != nil {
			continue
		}

		var flag Flag
		if err := json.Unmarshal(data, &flag); err != nil {
			continue
		}

		flagName := key[len(fm.prefix):]
		newCache[flagName] = &flag
	}

	fm.mu.Lock()
	fm.cache = newCache
	fm.mu.Unlock()

	return nil
}

// CreateFlag creates a new feature flag
func (fm *FlagManager) CreateFlag(ctx context.Context, flag *Flag) error {
	flag.CreatedAt = time.Now()
	flag.UpdatedAt = time.Now()

	data, err := json.Marshal(flag)
	if err != nil {
		return err
	}

	key := fm.prefix + flag.Name
	if err := fm.redis.Set(ctx, key, data, 0).Err(); err != nil {
		return err
	}

	fm.mu.Lock()
	fm.cache[flag.Name] = flag
	fm.mu.Unlock()

	return nil
}

// UpdateFlag updates a feature flag
func (fm *FlagManager) UpdateFlag(ctx context.Context, flag *Flag) error {
	flag.UpdatedAt = time.Now()

	data, err := json.Marshal(flag)
	if err != nil {
		return err
	}

	key := fm.prefix + flag.Name
	if err := fm.redis.Set(ctx, key, data, 0).Err(); err != nil {
		return err
	}

	fm.mu.Lock()
	fm.cache[flag.Name] = flag
	fm.mu.Unlock()

	return nil
}

// DeleteFlag deletes a feature flag
func (fm *FlagManager) DeleteFlag(ctx context.Context, name string) error {
	key := fm.prefix + name
	if err := fm.redis.Del(ctx, key).Err(); err != nil {
		return err
	}

	fm.mu.Lock()
	delete(fm.cache, name)
	fm.mu.Unlock()

	return nil
}

// GetFlag retrieves a feature flag
func (fm *FlagManager) GetFlag(ctx context.Context, name string) (*Flag, bool) {
	fm.mu.RLock()
	flag, ok := fm.cache[name]
	fm.mu.RUnlock()

	if ok {
		return flag, true
	}

	// Try Redis
	key := fm.prefix + name
	data, err := fm.redis.Get(ctx, key).Bytes()
	if err != nil {
		return nil, false
	}

	var f Flag
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, false
	}

	fm.mu.Lock()
	fm.cache[name] = &f
	fm.mu.Unlock()

	return &f, true
}

// ListFlags returns all feature flags
func (fm *FlagManager) ListFlags(ctx context.Context) []*Flag {
	fm.mu.RLock()
	defer fm.mu.RUnlock()

	flags := make([]*Flag, 0, len(fm.cache))
	for _, flag := range fm.cache {
		flags = append(flags, flag)
	}
	return flags
}

// IsEnabled checks if a feature is enabled for a user
func (fm *FlagManager) IsEnabled(ctx context.Context, name string, userCtx *UserContext) bool {
	flag, ok := fm.GetFlag(ctx, name)
	if !ok {
		return false
	}

	// If globally disabled
	if !flag.Enabled {
		return false
	}

	// Check specific user IDs
	if userCtx != nil && len(flag.UserIDs) > 0 {
		for _, id := range flag.UserIDs {
			if id == userCtx.UserID {
				return true
			}
		}
	}

	// Check percentage rollout
	if flag.Percentage > 0 && flag.Percentage < 100 {
		if userCtx != nil {
			// Use user ID for consistent hashing
			hash := hashUserID(userCtx.UserID)
			return hash%100 < flag.Percentage
		}
		return false
	}

	// Check rules
	if len(flag.Rules) > 0 && userCtx != nil {
		for _, rule := range flag.Rules {
			if !evaluateRule(rule, userCtx) {
				return false
			}
		}
	}

	return flag.Enabled
}

// UserContext provides context for feature flag evaluation
type UserContext struct {
	UserID     string
	Role       string
	Country    string
	Attributes map[string]string
}

// NewUserContext creates a new user context
func NewUserContext(userID uuid.UUID, role string) *UserContext {
	return &UserContext{
		UserID:     userID.String(),
		Role:       role,
		Attributes: make(map[string]string),
	}
}

// hashUserID creates a consistent hash from user ID
func hashUserID(userID string) int {
	hash := 0
	for _, c := range userID {
		hash = 31*hash + int(c)
	}
	if hash < 0 {
		hash = -hash
	}
	return hash
}

// evaluateRule evaluates a single rule
func evaluateRule(rule Rule, ctx *UserContext) bool {
	var value string

	switch rule.Attribute {
	case "role":
		value = ctx.Role
	case "country":
		value = ctx.Country
	default:
		value = ctx.Attributes[rule.Attribute]
	}

	switch rule.Operator {
	case "equals":
		for _, v := range rule.Values {
			if value == v {
				return true
			}
		}
		return false
	case "in":
		for _, v := range rule.Values {
			if value == v {
				return true
			}
		}
		return false
	case "not_in":
		for _, v := range rule.Values {
			if value == v {
				return false
			}
		}
		return true
	default:
		return false
	}
}

// ============================================================
// HELPER FUNCTIONS
// ============================================================

// Enabled is a shortcut for checking if a feature is enabled
func (fm *FlagManager) Enabled(ctx context.Context, name string) bool {
	return fm.IsEnabled(ctx, name, nil)
}

// EnabledForUser checks if a feature is enabled for a specific user
func (fm *FlagManager) EnabledForUser(ctx context.Context, name string, userID uuid.UUID, role string) bool {
	return fm.IsEnabled(ctx, name, NewUserContext(userID, role))
}

// ============================================================
// COMMON FEATURE FLAGS
// ============================================================

// Common feature flag names
const (
	FlagNewCheckoutFlow   = "new_checkout_flow"
	FlagNewSearchEngine   = "new_search_engine"
	FlagRecommendations   = "recommendations"
	FlagDarkMode          = "dark_mode"
	FlagBetaFeatures      = "beta_features"
	FlagMaintenanceMode   = "maintenance_mode"
	FlagNewPaymentGateway = "new_payment_gateway"
)

