package chi

import (
	"net/http"
)

// ServeHTTP is the main entry point for the router.
func (mx *Mux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rctx := mx.pool.Get().(*Context)
	rctx.reset()
	rctx.Routes = mx

	r = r.WithContext(context.WithValue(r.Context(), RouteCtxKey, rctx))

	// ... existing routing logic ...

	// Ensure we put the context back only after the request is fully processed
	defer mx.pool.Put(rctx)

	// ...
}