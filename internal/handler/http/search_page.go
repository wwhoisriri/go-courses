package http

import (
	"html/template"
	"net/http"

	"github.com/wwhoisriri/go-courses/internal/logging"
)

func (h *Handler) SearchPage(w http.ResponseWriter, r *http.Request) {
	logger := logging.RequestLogger(r.Context())

	tmpl, err := template.ParseFiles("web/templates/search.html", "web/templates/catalog_styles.html")
	if err != nil {
		logger.Error("failed to load search page", "path", r.URL.Path, "error", err)
		http.Error(w, "failed to load search page", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err = tmpl.Execute(w, nil)
	if err != nil {
		logger.Error("failed to render search page", "error", err)
	}
}
