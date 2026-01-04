package reHttp

import (
	"context"
	"errors"
	"html/template"
	"iter"
	"log/slog"
	"net/http"
	"os/signal"
	"path"
	"slices"
	"syscall"
	"time"
)

type HandlerFunc func(*Context)

// RouterRegistrar defines the contract for registering routes and groups
type RouterRegistrar interface {
	registerRoute(method string, pattern string, handler HandlerFunc)
	registerGroup(group *RouterGroup)
}

type RouterGroup struct {
	prefix      string
	middlewares []HandlerFunc
	parent      *RouterGroup
	registrar   RouterRegistrar
}

type Engine struct {
	rootGroup     *RouterGroup
	router        *router
	groups        []*RouterGroup
	htmlTemplates *template.Template
	funcMap       template.FuncMap
}

// Ensure Engine implements RouteRegistrar
var _ RouterRegistrar = (*Engine)(nil)

func (e *Engine) registerRoute(method string, pattern string, handler HandlerFunc) {
	e.router.addRoute(method, pattern, handler)
}

func (e *Engine) registerGroup(group *RouterGroup) {
	e.groups = append(e.groups, group)
}

func New() *Engine {
	engine := &Engine{router: newRouter()}
	engine.rootGroup = &RouterGroup{registrar: engine}
	engine.groups = []*RouterGroup{engine.rootGroup}
	return engine
}

func Default() *Engine {
	engine := New()
	engine.rootGroup.Use(Logger(), Recovery())
	return engine
}

// Delegate route methods to rootGroup for convenience
func (e *Engine) GET(pattern string, handler HandlerFunc) {
	e.rootGroup.GET(pattern, handler)
}

func (e *Engine) POST(pattern string, handler HandlerFunc) {
	e.rootGroup.POST(pattern, handler)
}

func (e *Engine) Group(prefix string) *RouterGroup {
	return e.rootGroup.Group(prefix)
}

func (group *RouterGroup) Group(prefix string) *RouterGroup {
	newGroup := &RouterGroup{
		prefix:    group.prefix + prefix,
		parent:    group,
		registrar: group.registrar,
	}
	group.registrar.registerGroup(newGroup)
	return newGroup
}

func (group *RouterGroup) Use(middlewares ...HandlerFunc) {
	group.middlewares = append(group.middlewares, middlewares...)
}

func (group *RouterGroup) addRoute(method string, pattern string, handler HandlerFunc) {
	pattern = group.prefix + pattern
	group.registrar.registerRoute(method, pattern, handler)
	slog.Info("Route registered", "method", method, "pattern", pattern)
}

func (group *RouterGroup) GET(pattern string, handler HandlerFunc) {
	group.addRoute("GET", pattern, handler)
}

func (group *RouterGroup) POST(pattern string, handler HandlerFunc) {
	group.addRoute("POST", pattern, handler)
}

func (e *Engine) Static(relativePath string, root string) {
	e.rootGroup.Static(relativePath, root)
}

func (group *RouterGroup) createStaticHandler(relativePath string, fs http.FileSystem) HandlerFunc {
	absolutePath := path.Join(group.prefix, relativePath)
	fileServer := http.StripPrefix(absolutePath, http.FileServer(fs))
	return func(c *Context) {
		file := c.Param("filepath")
		if _, err := fs.Open(file); err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		fileServer.ServeHTTP(c.Writer, c.Req)
	}
}

func (group *RouterGroup) Static(relativePath string, root string) {
	handler := group.createStaticHandler(relativePath, http.Dir(root))
	urlPattern := path.Join(relativePath, "/*filepath")
	group.GET(urlPattern, handler)
}

func (e *Engine) SetFuncMap(funcMap template.FuncMap) {
	e.funcMap = funcMap
}

func (e *Engine) LoadHTMLGlob(pattern string) {
	e.htmlTemplates = template.Must(template.New("").Funcs(e.funcMap).ParseGlob(pattern))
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
	c.engine = e
	e.router.handle(c)
}
