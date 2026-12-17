package handler

import (
	"net/http"
	"news_app/internal/service/domain"
)

type TagHandler struct {
	tags TagService
}

func NewTagHandler(tags TagService) *TagHandler {
	return &TagHandler{tags: tags}
}

// POST /tags
func (h *TagHandler) CreateTag(w http.ResponseWriter, r *http.Request) {
	var ti domain.TagInput
	if err := decodeJSON(r, &ti); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.tags.CreateTag(r.Context(), ti); err != nil {
		writeDomainError(w, err)
		return
	}

	w.WriteHeader(http.StatusCreated) // 201
}

// GET /tags/{id}
func (h *TagHandler) GetTag(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	tag, err := h.tags.GetTag(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, tag) // 200
}

// PUT /tags/{id}
func (h *TagHandler) UpdateTag(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var ti domain.TagInput
	if err := decodeJSON(r, &ti); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.tags.UpdateTag(r.Context(), id, ti); err != nil {
		writeDomainError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent) // 204
}

// DELETE /tags/{id}
func (h *TagHandler) DeleteTag(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.tags.DeleteTag(r.Context(), id); err != nil {
		writeDomainError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent) // 204
}
