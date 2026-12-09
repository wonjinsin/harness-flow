package httpadapter

import (
	"log/slog"
	"net/http"
	"path"
	"strings"

	"example.com/architecture-handbook/internal/adapter/in/http/handler"
	httpmw "example.com/architecture-handbook/internal/adapter/in/http/middleware"
	inport "example.com/architecture-handbook/internal/core/port/in"
	"example.com/architecture-handbook/internal/pkg/httpresponse"
)

func NewRouter(userUseCase inport.UserUseCase, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	healthController := handler.NewHealthController()
	mux.HandleFunc("GET /healthz", healthController.Check)

	userController := handler.NewUserController(userUseCase)
	mux.HandleFunc("POST /users", userController.CreateUser)
	mux.HandleFunc("GET /users", userController.ListUsers)
	mux.HandleFunc("GET /users/{id}", userController.GetUser)
	return httpmw.RequestLogger(logger)(httpmw.Recoverer(routeErrors(mux)))
}

// routeErrors answers a request without a route with the envelope instead of ServeMux's text. A path
// ServeMux would redirect to its cleaned form gets 404, so nothing redirects implicitly.
func routeErrors(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		canonical := r.URL.EscapedPath() == cleanPath(r.URL.EscapedPath())
		if _, pattern := mux.Handler(r); canonical && pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}
		var allowed []string
		for _, method := range []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE"} {
			if _, pattern := mux.Handler(&http.Request{Method: method, URL: r.URL, Host: r.Host}); pattern != "" {
				allowed = append(allowed, method)
			}
		}
		if !canonical || len(allowed) == 0 {
			body := httpresponse.Body{Message: "Route not found"}
			httpresponse.Respond(w, r, http.StatusNotFound, body)
			return
		}
		w.Header().Set("Allow", strings.Join(allowed, ", "))
		body := httpresponse.Body{Message: "Method not allowed"}
		httpresponse.Respond(w, r, http.StatusMethodNotAllowed, body)
	})
}

// cleanPath is the form ServeMux redirects other paths to: no "." or ".." segment or doubled slash,
// with any trailing slash kept.
func cleanPath(p string) string {
	if p == "" || p[0] != '/' {
		p = "/" + p
	}
	cleaned := path.Clean(p)
	if strings.HasSuffix(p, "/") && cleaned != "/" {
		cleaned += "/"
	}
	return cleaned
}
