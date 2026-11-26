package web

import (
	"net/http"

	"github.com/Alp4g4/alp-etit/internal/delivery/web/views"
)

type HomeHandler struct{}

func NewHomeHandler() *HomeHandler { return &HomeHandler{} }

func (h *HomeHandler) Home(w http.ResponseWriter, r *http.Request) {
	u, _ := userFromContext(r.Context())
	vm := views.HomeView{Name: u.Name, Email: u.Email.String()}
	render(w, r, http.StatusOK, views.HomePage(vm), views.HomeContent(vm))
}
