package handler

import (
	"net/http"

	"example.com/architecture-handbook/internal/pkg/httpresponse"
)

// HealthController reports that the process serves requests; it checks no dependency.
type HealthController struct{}

func NewHealthController() *HealthController {
	return &HealthController{}
}

func (*HealthController) Check(w http.ResponseWriter, r *http.Request) {
	httpresponse.Respond(w, r, http.StatusOK, httpresponse.Body{Message: "OK"})
}
