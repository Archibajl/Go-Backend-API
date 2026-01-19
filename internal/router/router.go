package router

import (
	"net/http"
	"strings"
)

// Logger interface for logging
type Logger interface {
	Info(message string)
	Error(message string)
	Warn(message string)
}

// Route structure for routing information
type Route struct {
	Method  string
	Path    string
	Handler http.HandlerFunc
}

// Router handles HTTP routing
type Router struct {
	routes []Route
	logger Logger
}

// NewRouter creates a new router instance
func NewRouter(logger Logger) *Router {
	return &Router{
		routes: make([]Route, 0),
		logger: logger,
	}
}

// Handle registers a new route
func (r *Router) Handle(method, path string, handler http.HandlerFunc) {
	r.routes = append(r.routes, Route{
		Method:  method,
		Path:    path,
		Handler: handler,
	})
	r.logger.Info("Registered route: " + method + " " + path)
}

// ServeHTTP implements http.Handler interface
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	// Log incoming request
	r.logger.Info("Request: " + req.Method + " " + req.URL.Path)

	// Find matching route
	for _, route := range r.routes {
		if req.Method == route.Method && matchPattern(route.Path, req.URL.Path) {
			route.Handler(w, req)
			return
		}
	}

	// No route matched
	r.logger.Warn("No route found for: " + req.Method + " " + req.URL.Path)
	http.NotFound(w, req)
}

// matchPattern checks if a path matches a pattern
// Supports exact matches and wildcard patterns (e.g., /api/*)
func matchPattern(pattern, path string) bool {
	if pattern == path {
		return true
	}
	if strings.HasSuffix(pattern, "/*") {
		base := strings.TrimSuffix(pattern, "/*")
		return strings.HasPrefix(path, base)
	}
	return false
}
