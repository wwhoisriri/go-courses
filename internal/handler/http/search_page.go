package http

import (
	"html/template"
	"log/slog"
	"net/http"
)

func (h *Handler) SearchPage(w http.ResponseWriter, _ *http.Request) {
	tmpl, err := template.ParseFiles("html/template/search.html", "html/template/catalog_styles.html")
	if err != nil {
		http.Error(w, "failed to load search page", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err = tmpl.Execute(w, nil)
	if err != nil {
		slog.Error("failed to render search page", "error", err)
	}
}
