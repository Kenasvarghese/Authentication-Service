package server

import (
	"net/http"

	"html/template"

	"github.com/go-chi/chi/v5"
)

var templates = template.Must(template.ParseGlob("./templates/*.html"))

type feHandler struct {
	basePath string
}

func feRoutes(r chi.Router, basePath string) {
	h := &feHandler{
		basePath: basePath,
	}
	r.Get("/", h.ProfilePage)
	r.Get("/login", h.LoginPage)
	r.Get("/profile", h.ProfilePage)
	r.Get("/profile/edit", h.ProfileEditPage)
	r.Get("/signup", h.SignupPage)
}

func (h *feHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	if err := templates.ExecuteTemplate(w, "login.html", map[string]string{
		"BasePath": h.basePath,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *feHandler) ProfilePage(w http.ResponseWriter, r *http.Request) {
	if err := templates.ExecuteTemplate(w, "profile.html", map[string]string{
		"BasePath": h.basePath,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *feHandler) ProfileEditPage(w http.ResponseWriter, r *http.Request) {
	if err := templates.ExecuteTemplate(w, "profile_form.html", map[string]string{
		"BasePath": h.basePath,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *feHandler) SignupPage(w http.ResponseWriter, r *http.Request) {
	if err := templates.ExecuteTemplate(w, "signup.html", map[string]string{
		"BasePath": h.basePath,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
