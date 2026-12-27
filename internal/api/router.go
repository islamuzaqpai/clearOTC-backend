package api

import (
	"ClearOTC/internal/api/handler"
	"ClearOTC/internal/api/httpx"
	"net/http"
)

type HTTPRouter struct {
	Handler http.Handler
}

func (H HTTPRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	H.Handler.ServeHTTP(w, r)
}

func NewRouter(userHandler *handler.UserHandler) *HTTPRouter {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", handler.HealthCheck)
	mux.Handle("POST /users/register", httpx.ErrorMiddleware(userHandler.Register))
	mux.Handle("POST /users/login", httpx.ErrorMiddleware(userHandler.Login))

	return &HTTPRouter{Handler: mux}
}
