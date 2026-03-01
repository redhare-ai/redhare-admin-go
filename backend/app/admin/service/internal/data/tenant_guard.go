package data

import (
	"context"
	"reflect"
	"strings"

	entgo "entgo.io/ent"
	"entgo.io/ent/dialect/sql"

	"redhare-admin/app/admin/service/internal/data/ent"
	"redhare-admin/app/admin/service/internal/data/ent/membership"
	appAuth "redhare-admin/pkg/middleware/auth"
)

var tenantScopedEntityTypes = map[string]struct{}{
	"ApiAuditLog":              {},
	"DataAccessAuditLog":       {},
	"DictEntry":                {},
	"DictEntryI18n":            {},
	"DictType":                 {},
	"DictTypeI18n":             {},
	"File":                     {},
	"InternalMessage":          {},
	"InternalMessageCategory":  {},
	"InternalMessageRecipient": {},
	"LoginAuditLog":            {},
	"LoginPolicy":              {},
	"Membership":               {},
	"MembershipOrgUnit":        {},
	"MembershipPosition":       {},
	"MembershipRole":           {},
	"OperationAuditLog":        {},
	"OrgUnit":                  {},
	"PermissionAuditLog":       {},
	"PolicyEvaluationLog":      {},
	"Position":                 {},
	"Role":                     {},
	"RoleMetadata":             {},
	"RolePermission":           {},
	"Task":                     {},
	"User":                     {},
	"UserCredential":           {},
	"UserOrgUnit":              {},
	"UserPosition":             {},
	"UserRole":                 {},
}

func applyTenantGuards(client *ent.Client) {
	if client == nil {
		return
	}
	client.Intercept(tenantQueryInterceptor())
	client.Use(tenantMutationGuardHook())
}

func tenantQueryInterceptor() entgo.Interceptor {
	return entgo.InterceptFunc(func(next entgo.Querier) entgo.Querier {
		return entgo.QuerierFunc(func(ctx context.Context, q entgo.Query) (entgo.Value, error) {
			operator, err := appAuth.FromContext(ctx)
			if err != nil || operator == nil || operator.GetTenantId() == 0 {
				return next.Query(ctx, q)
			}

			if !isTenantScopedQuery(q) {
				return next.Query(ctx, q)
			}

			appendTenantPredicateToQuery(q, operator.GetTenantId())

			return next.Query(ctx, q)
		})
	})
}

func tenantMutationGuardHook() entgo.Hook {
	return func(next entgo.Mutator) entgo.Mutator {
		return entgo.MutateFunc(func(ctx context.Context, m entgo.Mutation) (entgo.Value, error) {
			operator, err := appAuth.FromContext(ctx)
			if err != nil || operator == nil || operator.GetTenantId() == 0 {
				return next.Mutate(ctx, m)
			}

			if !isTenantScopedMutation(m) {
				return next.Mutate(ctx, m)
			}

			tenantID := operator.GetTenantId()

			switch op := m.Op(); {
			case op.Is(entgo.OpCreate):
				if value, exists := m.Field(membership.FieldTenantID); exists {
					if parsed, ok := parseTenantFieldValue(value); ok && parsed != 0 && parsed != tenantID {
						return nil, appAuth.ErrUnauthorizedTenantAccess
					}
				}
				if setter, ok := m.(interface{ SetTenantID(uint32) }); ok {
					setter.SetTenantID(tenantID)
				} else if err = m.SetField(membership.FieldTenantID, tenantID); err != nil {
					return nil, err
				}

			case op.Is(entgo.OpUpdate | entgo.OpUpdateOne | entgo.OpDelete | entgo.OpDeleteOne):
				if scopedMutation, ok := m.(interface{ WhereP(...func(*sql.Selector)) }); ok {
					scopedMutation.WhereP(func(s *sql.Selector) {
						s.Where(sql.EQ(s.C(membership.FieldTenantID), tenantID))
					})
				}

				if op.Is(entgo.OpUpdate | entgo.OpUpdateOne) {
					if value, exists := m.Field(membership.FieldTenantID); exists {
						if parsed, ok := parseTenantFieldValue(value); ok && parsed != 0 && parsed != tenantID {
							return nil, appAuth.ErrUnauthorizedTenantAccess
						}
					}
				}
			}

			return next.Mutate(ctx, m)
		})
	}
}

func isTenantScopedQuery(q entgo.Query) bool {
	entityType := parseEntityTypeFromQuery(q)
	if entityType == "" {
		return false
	}
	_, ok := tenantScopedEntityTypes[entityType]
	return ok
}

func parseEntityTypeFromQuery(q entgo.Query) string {
	queryType := reflect.TypeOf(q)
	if queryType == nil {
		return ""
	}

	name := queryType.String()
	if idx := strings.LastIndex(name, "."); idx >= 0 {
		name = name[idx+1:]
	}
	name = strings.TrimPrefix(name, "*")
	if !strings.HasSuffix(name, "Query") {
		return ""
	}
	return strings.TrimSuffix(name, "Query")
}

func isTenantScopedMutation(m entgo.Mutation) bool {
	if m == nil {
		return false
	}
	_, ok := tenantScopedEntityTypes[m.Type()]
	return ok
}

func parseTenantFieldValue(v any) (uint32, bool) {
	switch value := v.(type) {
	case uint8:
		return uint32(value), true
	case uint16:
		return uint32(value), true
	case uint32:
		return value, true
	case uint64:
		return uint32(value), true
	case int8:
		return uint32(value), value >= 0
	case int16:
		return uint32(value), value >= 0
	case int32:
		return uint32(value), value >= 0
	case int:
		return uint32(value), value >= 0
	case int64:
		return uint32(value), value >= 0
	case *uint32:
		if value == nil {
			return 0, false
		}
		return *value, true
	}
	return 0, false
}

func appendTenantPredicateToQuery(q entgo.Query, tenantID uint32) {
	queryValue := reflect.ValueOf(q)
	modifyMethod := queryValue.MethodByName("Modify")
	if !modifyMethod.IsValid() || modifyMethod.Kind() != reflect.Func {
		return
	}

	modifyType := modifyMethod.Type()
	if !modifyType.IsVariadic() || modifyType.NumIn() != 1 {
		return
	}

	modifierFuncType := modifyType.In(0).Elem()
	selectorPtrType := reflect.TypeOf((*sql.Selector)(nil))
	if modifierFuncType.Kind() != reflect.Func || modifierFuncType.NumIn() < 1 || modifierFuncType.In(0) != selectorPtrType {
		return
	}

	baseFunc := func(s *sql.Selector) {
		s.Where(sql.EQ(s.C(membership.FieldTenantID), tenantID))
	}
	modifierFuncValue := reflect.ValueOf(baseFunc)

	if modifierFuncValue.Type() != modifierFuncType {
		if modifierFuncValue.Type().ConvertibleTo(modifierFuncType) {
			modifierFuncValue = modifierFuncValue.Convert(modifierFuncType)
		} else {
			modifierFuncValue = reflect.MakeFunc(modifierFuncType, func(args []reflect.Value) []reflect.Value {
				selector := args[0].Interface().(*sql.Selector)
				baseFunc(selector)
				return nil
			})
		}
	}

	modifierSlice := reflect.MakeSlice(reflect.SliceOf(modifierFuncType), 1, 1)
	modifierSlice.Index(0).Set(modifierFuncValue)
	modifyMethod.CallSlice([]reflect.Value{modifierSlice})
}
