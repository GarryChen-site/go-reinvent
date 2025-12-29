package reHttp

import (
	"context"
	"errors"
	"iter"
	"log/slog"
	"net/http"
	"os/signal"
	"slices"
	"syscall"
	"time"
)

type HandlerFunc func(*Context)

// RouteRegistrar defines the contract for registering routes and groups
type RouteRegistrar interface {
	registerRoute(method string, pattern string, handler HandlerFunc)
	registerGroup(group *RouteGroup)
}

type RouteGroup struct {
	prefix      string
	middlewares []HandlerFunc
	parent      *RouteGroup
	registrar   RouteRegistrar
}

type Engine struct {
	rootGroup *RouteGroup
	router    *router
	groups    []*RouteGroup
}

// Ensure Engine implements RouteRegistrar
var _ RouteRegistrar = (*Engine)(nil)

func (e *Engine) registerRoute(method string, pattern string, handler HandlerFunc) {
	e.router.addRoute(method, pattern, handler)
}

func (e *Engine) registerGroup(group *RouteGroup) {
	e.groups = append(e.groups, group)
}

func New() *Engine {
	engine := &Engine{router: newRouter()}
	engine.rootGroup = &RouteGroup{registrar: engine}
	engine.groups = []*RouteGroup{engine.rootGroup}
	return engine
}

// Delegate route methods to rootGroup for convenience
func (e *Engine) GET(pattern string, handler HandlerFunc) {
	e.rootGroup.GET(pattern, handler)
}

func (e *Engine) POST(pattern string, handler HandlerFunc) {
	e.rootGroup.POST(pattern, handler)
}

func (e *Engine) Group(prefix string) *RouteGroup {
	return e.rootGroup.Group(prefix)
}

func (group *RouteGroup) Group(prefix string) *RouteGroup {
	newGroup := &RouteGroup{
		prefix:    group.prefix + prefix,
		parent:    group,
		registrar: group.registrar,
	}
	group.registrar.registerGroup(newGroup)
	return newGroup
}

func (group *RouteGroup) Use(middlewares ...HandlerFunc) {
	group.middlewares = append(group.middlewares, middlewares...)
}

func (group *RouteGroup) addRoute(method string, pattern string, handler HandlerFunc) {
	pattern = group.prefix + pattern
	group.registrar.registerRoute(method, pattern, handler)
	slog.Info("Route registered", "method", method, "pattern", pattern)
}

func (group *RouteGroup) GET(pattern string, handler HandlerFunc) {
	group.addRoute("GET", pattern, handler)
}

func (group *RouteGroup) POST(pattern string, handler HandlerFunc) {
	group.addRoute("POST", pattern, handler)
}

func (e *Engine) Run(addr string) error {
	server := &http.Server{
		Addr:    addr,
		Handler: e,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Graceful shutdown
	go func() {
		// block until a signal is received
		<-ctx.Done()

		slog.Info("Shutting down server...")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			slog.Error("Server shutdown failed", "error", err)
		}
	}()

	slog.Info("Server starting", "addr", addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("Server failed", "error", err)
		return err
	}
	slog.Info("Server stopped")
	return nil
}

// MiddlewaresForPath returns an iterator over all middlewares that match the given path
func (e *Engine) MiddlewaresForPath(path string) iter.Seq[HandlerFunc] {
	return func(yield func(HandlerFunc) bool) {
		for _, group := range e.groups {
			if len(path) >= len(group.prefix) && path[:len(group.prefix)] == group.prefix {
				for _, mw := range group.middlewares {
					if !yield(mw) {
						return
					}
				}
			}
		}
	}
}

func (e *Engine) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	middlewares := slices.Collect(e.MiddlewaresForPath(req.URL.Path))
	c := newContext(w, req)
	c.handlers = middlewares
	e.router.handle(c)
}
