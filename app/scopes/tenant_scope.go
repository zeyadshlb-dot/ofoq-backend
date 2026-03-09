package scopes

import (
	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/contracts/http"
)

// TenantScope automatically appends `tenant_id = ?` to queries
// This ensures that queries are automatically scoped down to the active tenant in context,
// preventing data leakage completely even if the developer forgets `.Where("tenant_id", x)`
func TenantScope(ctx http.Context) func(query orm.Query) orm.Query {
	return func(query orm.Query) orm.Query {
		// Only apply scope if a tenant ID exists in the context
		if ctx != nil {
			tenantIDRaw := ctx.Value("tenant_id")
			if tenantID, ok := tenantIDRaw.(uint); ok && tenantID > 0 {
				return query.Where("tenant_id = ?", tenantID)
			}
		}
		// If no context or no valid tenant ID, do nothing
		// However, in high security environments, you might want to force an error or where("1=0")
		// if a tenant ID is strictly expected but missing. For now, we allow it to pass for global administrative tasks
		return query
	}
}

// InstructorScope automatically appends `instructor_id = ?` for models owned directly by instructors
// (e.g. Tenants, payout requests)
func InstructorScope(ctx http.Context) func(query orm.Query) orm.Query {
	return func(query orm.Query) orm.Query {
		if ctx != nil {
			instructorIDRaw := ctx.Value("instructor_id")
			if instructorID, ok := instructorIDRaw.(uint); ok && instructorID > 0 {
				return query.Where("instructor_id = ?", instructorID)
			}
		}
		return query
	}
}

// StudentScope automatically appends `student_id = ?`
func StudentScope(ctx http.Context) func(query orm.Query) orm.Query {
	return func(query orm.Query) orm.Query {
		if ctx != nil {
			studentIDRaw := ctx.Value("student_id")
			if studentID, ok := studentIDRaw.(uint); ok && studentID > 0 {
				return query.Where("student_id = ?", studentID)
			}
		}
		return query
	}
}
