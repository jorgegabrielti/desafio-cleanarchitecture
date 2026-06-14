package webserver

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type route struct {
	method  string
	path    string
	handler http.HandlerFunc
}

// WebServer represents an HTTP Web Server instance wrapper around go-chi.
type WebServer struct {
	Router        chi.Router
	routes        []route
	WebServerPort string
}

// NewWebServer initializes a new WebServer instance.
func NewWebServer(serverPort string) *WebServer {
	return &WebServer{
		Router:        chi.NewRouter(),
		routes:        []route{},
		WebServerPort: serverPort,
	}
}

// AddHandler registers an HTTP handler associated to a route path and method.
func (s *WebServer) AddHandler(method string, path string, handler http.HandlerFunc) {
	s.routes = append(s.routes, route{method: method, path: path, handler: handler})
}

// Start binds route definitions, injects loggers, and listens to the target network port.
func (s *WebServer) Start() error {
	s.Router.Use(middleware.Logger)
	s.Router.Use(middleware.Recoverer)

	for _, r := range s.routes {
		switch r.method {
		case http.MethodGet:
			s.Router.Get(r.path, r.handler)
		case http.MethodPost:
			s.Router.Post(r.path, r.handler)
		}
	}

	return http.ListenAndServe(s.WebServerPort, s.Router)
}
