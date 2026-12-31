package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// --- Proxies ---

func (h *handlers) listProxies(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	writeJSON(w, http.StatusOK, []any{})
}

func (h *handlers) createProxy(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string  `json:"name"`
		Host     string  `json:"host"`
		Port     int     `json:"port"`
		Username *string `json:"username"`
		Password *string `json:"password"`
		Region   *string `json:"region"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad json")
		return
	}
	if req.Name == "" || req.Host == "" || req.Port == 0 {
		writeErr(w, http.StatusBadRequest, "name, host, port required")
		return
	}
	// TODO: insert
	writeJSON(w, http.StatusCreated, req)
}

func (h *handlers) updateProxy(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"id": chi.URLParam(r, "id")})
}

func (h *handlers) deleteProxy(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (h *handlers) checkProxy(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"latencyMs": 0})
}

func (h *handlers) proxyHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, []any{})
}

// --- Prompts ---

func (h *handlers) listPrompts(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	writeJSON(w, http.StatusOK, []any{})
}

func (h *handlers) getPrompt(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"id": chi.URLParam(r, "id")})
}

func (h *handlers) createPrompt(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusCreated, map[string]any{"id": "new"})
}

func (h *handlers) updatePrompt(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"id": chi.URLParam(r, "id")})
}

func (h *handlers) deletePrompt(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (h *handlers) usePrompt(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (h *handlers) promptCategories(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, []string{"affiliate", "hook", "cta", "review", "unboxing"})
}

// --- Projects ---

func (h *handlers) listProjects(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, []any{})
}

func (h *handlers) getProject(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"id": chi.URLParam(r, "id")})
}

func (h *handlers) createProject(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusCreated, map[string]any{"id": "new"})
}

func (h *handlers) updateProject(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"id": chi.URLParam(r, "id")})
}

func (h *handlers) deleteProject(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (h *handlers) projectAssets(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, []any{})
}

func (h *handlers) generate(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusAccepted, map[string]any{"status": "generating"})
}

// --- Assets ---

func (h *handlers) getAsset(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"id": chi.URLParam(r, "id")})
}

func (h *handlers) updateAsset(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"id": chi.URLParam(r, "id")})
}

func (h *handlers) deleteAsset(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (h *handlers) assetFile(w http.ResponseWriter, r *http.Request) {
	// TODO: serve file dari file store
	w.WriteHeader(http.StatusNotImplemented)
}

func (h *handlers) assetThumbnail(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}

// --- System ---

func (h *handlers) exportBackup(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}

func (h *handlers) importBackup(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}
