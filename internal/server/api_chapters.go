package server

import (
	"net/http"

	"github.com/wesen/wasm-wasi-go-textbook/internal/content"
)

func (s *srv) handleChaptersIndex(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, content.BuildIndex(s.chapters))
}

func (s *srv) handleChapterGet(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	ch := content.BySlug(s.chapters, slug)
	if ch == nil {
		writeErr(w, http.StatusNotFound, "no such chapter")
		return
	}
	writeJSON(w, http.StatusOK, ch)
}
