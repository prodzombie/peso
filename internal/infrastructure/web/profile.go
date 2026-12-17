package web

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"peso/internal/infrastructure/middleware"
)

func profileNameError(name string) string {
	if name == "" {
		return "Inserisci il tuo nome."
	}
	if utf8.RuneCountInString(name) > 100 {
		return "Usa al massimo 100 caratteri per il nome."
	}
	return ""
}

func (h *Handlers) Profile(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	data := struct {
		UserID, Name, Email, Error string
		Saved                      bool
	}{UserID: u.ID().String(), Name: u.Name(), Email: u.Email(), Saved: r.Method == "GET" && r.URL.Query().Get("saved") == "1"}
	if r.Method == "POST" {
		data.Name = strings.TrimSpace(r.PostFormValue("name"))
		data.Error = profileNameError(data.Name)
		if data.Error == "" {
			if err := h.profiles.UpdateName(u.ID(), data.Name); err != nil {
				writeError(h.logger, w, r, http.StatusInternalServerError, "Impossibile salvare il nome", err)
				return
			}
			http.Redirect(w, r, r.URL.EscapedPath()+"?saved=1", http.StatusSeeOther)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
	}
	if err := h.templates.ExecuteTemplate(w, "profile.html", data); err != nil {
		writeError(h.logger, w, r, http.StatusInternalServerError, "Template error", err)
	}
}
