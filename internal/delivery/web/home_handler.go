package web

import (
	"net/http"

	"github.com/Alp4g4/alp-etit/internal/delivery/web/views"
)

// HomeHandler is a placeholder authenticated page, just enough to prove the
// login flow works end to end; it has no use case of its own.
type HomeHandler struct{}

func NewHomeHandler() *HomeHandler { return &HomeHandler{} }

func (h *HomeHandler) Home(w http.ResponseWriter, r *http.Request) {
	u, _ := userFromContext(r.Context())
	vm := views.HomeView{Name: u.Name, Email: u.Email.String()}
	render(w, r, http.StatusOK, views.HomePage(vm), views.HomeContent(vm))
}
