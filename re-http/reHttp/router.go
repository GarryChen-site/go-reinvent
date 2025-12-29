package reHttp

import (
	"net/http"
	"slices"
	"strings"
	"sync"
)

// Go 1.21+: Use slices.Contains for HTTP method validation
var validMethods = []string{"GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS"}

type router struct {
	roots    map[string]*node
	handlers map[string]HandlerFunc
	mu       sync.RWMutex
}

func newRouter() *router {
	return &router{
		roots:    make(map[string]*node),
		handlers: make(map[string]HandlerFunc),
	}
}

func parsePattern(pattern string) []string {
	vs := strings.Split(pattern, "/")

	// Go 1.21+: Use slices.Grow for capacity hint
	parts := make([]string, 0, len(vs))
	for _, item := range vs {
		if item != "" {
			parts = append(parts, item)
			if item[0] == '*' {
				break
			}
		}
	}
	return parts
}

func (r *router) addRoute(method string, path string, handler HandlerFunc) {
	// Go 1.21+: Use slices.Contains for validation
	if !slices.Contains(validMethods, method) {
		panic("invalid HTTP method: " + method)
	}

	parts := parsePattern(path)

	key := method + "-" + path
	r.mu.Lock()
	defer r.mu.Unlock()

	_, ok := r.roots[method]
	if !ok {
		r.roots[method] = &node{}
	}
	r.roots[method].insert(path, parts, 0)
	r.handlers[key] = handler
}

func (r *router) getRoute(method string, path string) (*node, map[string]string) {
	searchParts := parsePattern(path)
	params := make(map[string]string)
	root, ok := r.roots[method]
	if !ok {
		return nil, nil
	}

	n := root.search(searchParts, 0)
	if n != nil {
		parts := parsePattern(n.pattern)
		// Go 1.22+: Range over integers
		for idx := range min(len(parts), len(searchParts)) {
			part := parts[idx]
			if part[0] == ':' {
				params[part[1:]] = searchParts[idx]
			} else if part[0] == '*' && len(part) > 1 {
				params[part[1:]] = strings.Join(searchParts[idx:], "/")
				break
			}
		}
		return n, params
	}

	return nil, nil
}

func (r *router) getRoutes(method string) []*node {
	r.mu.RLock()
	defer r.mu.RUnlock()
	root, ok := r.roots[method]
	if !ok {
		return nil
	}
	// Pre-allocate with reasonable capacity
	nodes := make([]*node, 0, 16)
	root.travel(&nodes)
	return nodes
}

func (r *router) handle(c *Context) {
	n, params := r.getRoute(c.Method, c.Path)
	if n != nil {
		key := c.Method + "-" + n.pattern
		c.Params = params
		if handler, ok := r.handlers[key]; ok {
			c.handlers = append(c.handlers, handler)
		}
	} else {
		c.handlers = append(c.handlers, func(c *Context) {
			c.String(http.StatusNotFound, "404 NOT FOUND: %s\n", c.Path)
		})
	}
	c.Next()
}
