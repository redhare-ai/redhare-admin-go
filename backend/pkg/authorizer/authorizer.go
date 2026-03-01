package authorizer

import (
	"context"
	"sync"

	"redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"
	conf "redhare-admin/pkg/conf/v1"
)

// PolicyMap stores authorization policies.
type PolicyMap map[string]any

// Engine is a lightweight in-process authorization engine abstraction.
type Engine interface {
	Name() string
	SetPolicies(ctx context.Context, policies PolicyMap, _ any) error
}

type memoryEngine struct {
	name     string
	mu       sync.RWMutex
	policies PolicyMap
}

func newMemoryEngine(name string) *memoryEngine {
	if name == "" {
		name = "noop"
	}
	return &memoryEngine{name: name, policies: make(PolicyMap)}
}

// Name implements the Name method.
func (e *memoryEngine) Name() string { return e.name }

// SetPolicies implements the SetPolicies method.
func (e *memoryEngine) SetPolicies(_ context.Context, policies PolicyMap, _ any) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.policies = policies
	return nil
}

// Authorizer 权限管理器
type Authorizer struct {
	log *log.Helper

	engine   Engine
	provider Provider
}

// NewAuthorizer creates a new instance.
func NewAuthorizer(
	ctx *bootstrap.Context,
	provider Provider,
) *Authorizer {
	a := &Authorizer{
		provider: provider,
	}
	if ctx == nil {
		a.log = log.NewHelper(log.DefaultLogger)
		a.log.Warn("bootstrap context is nil")
		a.engine = newMemoryEngine("noop")
		return a
	}
	a.log = ctx.NewLoggerHelper("authorizer")

	engineType := "noop"
	if cfg := ctx.GetConfig(); cfg != nil && cfg.Authz != nil {
		engineType = cfg.Authz.GetType()
		if engineType == "" {
			engineType = "noop"
		}
	}

	a.init(ctx.Context(), &conf.Authorization{Type: engineType})
	return a
}

func (a *Authorizer) init(_ context.Context, cfg *conf.Authorization) {
	if cfg == nil {
		a.engine = newMemoryEngine("noop")
		return
	}
	a.engine = newMemoryEngine(cfg.GetType())
}

// Engine implements the Engine method.
func (a *Authorizer) Engine() Engine {
	return a.engine
}

// ResetPolicies 重置策略
// Name implements the Name method.

// SetPolicies implements the SetPolicies method.

// NewAuthorizer creates a new instance.

// Engine implements the Engine method.

func (a *Authorizer) ResetPolicies(ctx context.Context) error {
	if a.provider == nil {
		return nil
	}
	result, err := a.provider.ProvidePolicies(ctx)
	if err != nil {
		a.log.Errorf("provide authorizer data error: %v", err)
		return err
	}

	policies := make(PolicyMap, len(result))
	for roleCode, rules := range result {
		policies[roleCode] = rules
	}

	if a.engine == nil {
		a.engine = newMemoryEngine("noop")
	}
	if err = a.engine.SetPolicies(ctx, policies, nil); err != nil {
		a.log.Errorf("set policies error: %v", err)
		return err
	}

	a.log.Infof("reloaded policy rules [%d] successfully for engine: %s", len(policies), a.engine.Name())
	return nil
}
