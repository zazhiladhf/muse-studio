package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"muse-studio/internal/prompt"
	"muse-studio/internal/proxy"
)

// --- Proxies ---

func (h *handlers) listProxies(w http.ResponseWriter, r *http.Request) {
	proxies, err := h.proxyMgr.List(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, proxies)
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

	p, err := h.proxyMgr.Create(r.Context(), proxy.Proxy{
		Name:     req.Name,
		Host:     req.Host,
		Port:     req.Port,
		Username: req.Username,
		Password: req.Password,
		Region:   req.Region,
		IsActive: true,
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (h *handlers) updateProxy(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req struct {
		Name     *string `json:"name"`
		Host     *string `json:"host"`
		Port     *int    `json:"port"`
		IsActive *bool   `json:"isActive"`
		Region   *string `json:"region"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad json")
		return
	}

	patch := proxy.ProxyPatch{
		Name:     req.Name,
		Host:     req.Host,
		Port:     req.Port,
		IsActive: req.IsActive,
		Region:   req.Region,
	}

	if err := h.proxyMgr.Update(r.Context(), id, patch); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	p, err := h.proxyMgr.Get(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusNotFound, "proxy not found")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *handlers) deleteProxy(w http.ResponseWriter, r *http.Request) {
	if err := h.proxyMgr.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handlers) checkProxy(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	latency, err := h.proxyMgr.Check(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"latencyMs": latency})
}

func (h *handlers) proxyHealth(w http.ResponseWriter, r *http.Request) {
	latencies := h.proxyMgr.CheckAll(r.Context())
	writeJSON(w, http.StatusOK, latencies)
}

// --- Prompts ---

func (h *handlers) listPrompts(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	prompts, err := h.promptLib.List(r.Context(), category)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, prompts)
}

func (h *handlers) getPrompt(w http.ResponseWriter, r *http.Request) {
	p, err := h.promptLib.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		if err == prompt.ErrNotFound {
			writeErr(w, http.StatusNotFound, "prompt not found")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *handlers) createPrompt(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title     string   `json:"title"`
		Body      string   `json:"body"`
		Category  string   `json:"category"`
		Variables []string `json:"variables"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad json")
		return
	}
	if req.Title == "" || req.Body == "" {
		writeErr(w, http.StatusBadRequest, "title and body required")
		return
	}

	p, err := h.promptLib.Create(r.Context(), prompt.Prompt{
		Title:     req.Title,
		Body:      req.Body,
		Category:  req.Category,
		Variables: req.Variables,
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (h *handlers) updatePrompt(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req struct {
		Title     *string   `json:"title"`
		Body      *string   `json:"body"`
		Category  *string   `json:"category"`
		Variables []string  `json:"variables"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad json")
		return
	}

	patch := prompt.PromptPatch{
		Title:     req.Title,
		Body:      req.Body,
		Category:  req.Category,
		Variables: req.Variables,
	}

	if err := h.promptLib.Update(r.Context(), id, patch); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	p, err := h.promptLib.Get(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusNotFound, "prompt not found")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *handlers) deletePrompt(w http.ResponseWriter, r *http.Request) {
	if err := h.promptLib.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handlers) usePrompt(w http.ResponseWriter, r *http.Request) {
	if err := h.promptLib.Use(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handlers) promptCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := h.promptLib.Categories(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cats)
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
