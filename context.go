package chi

import (
	"context"
)

// RouteContext returns the chi routing context from the request context.
func RouteContext(ctx context.Context) *Context {
	val := ctx.Value(RouteCtxKey)
	if val == nil {
		return nil
	}
	return val.(*Context)
}