package grpccli

import "context"

// ctxUserID extracts user id from context (placeholder).
// Replace with real auth middleware injection.
func ctxUserID(ctx context.Context) string {
	if v := ctx.Value("user_id"); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
