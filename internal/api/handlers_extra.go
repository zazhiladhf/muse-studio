package api

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"

	"muse-studio/internal/account"
	"muse-studio/internal/asset"
	authpkg "muse-studio/internal/auth"
	"muse-studio/internal/project"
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
	if proxies == nil {
		proxies = []proxy.Proxy{}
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
	if prompts == nil {
		prompts = []prompt.Prompt{}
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
	if cats == nil {
		cats = []string{}
	}
	writeJSON(w, http.StatusOK, cats)
}

// --- Projects ---

func (h *handlers) listProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := h.projMgr.List(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if projects == nil {
		projects = []project.Project{}
	}
	writeJSON(w, http.StatusOK, projects)
}

func (h *handlers) getProject(w http.ResponseWriter, r *http.Request) {
	p, err := h.projMgr.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		if err == project.ErrNotFound {
			writeErr(w, http.StatusNotFound, "project not found")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *handlers) createProject(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
		AccountID   *string `json:"accountId"`
		PromptID    *string `json:"promptId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad json")
		return
	}
	if req.Name == "" {
		writeErr(w, http.StatusBadRequest, "name required")
		return
	}

	p, err := h.projMgr.Create(r.Context(), project.Project{
		Name:        req.Name,
		Description: req.Description,
		AccountID:   req.AccountID,
		PromptID:    req.PromptID,
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (h *handlers) updateProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
		Status      *string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad json")
		return
	}

	patch := project.ProjectPatch{
		Name:        req.Name,
		Description: req.Description,
		Status:      req.Status,
	}

	if err := h.projMgr.Update(r.Context(), id, patch); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	p, err := h.projMgr.Get(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusNotFound, "project not found")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *handlers) deleteProject(w http.ResponseWriter, r *http.Request) {
	if err := h.projMgr.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handlers) projectAssets(w http.ResponseWriter, r *http.Request) {
	assets, err := h.assetStore.List(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, assets)
}

func (h *handlers) generate(w http.ResponseWriter, r *http.Request) {
	// TODO: call Muse API (image/video generation)
	writeJSON(w, http.StatusAccepted, map[string]any{"status": "generating"})
}

// --- Assets ---

func (h *handlers) listAssets(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project")
	assets, err := h.assetStore.List(r.Context(), projectID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if assets == nil {
		assets = []asset.Asset{}
	}
	writeJSON(w, http.StatusOK, assets)
}

func (h *handlers) getAsset(w http.ResponseWriter, r *http.Request) {
	a, err := h.assetStore.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		if err == asset.ErrNotFound {
			writeErr(w, http.StatusNotFound, "asset not found")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *handlers) updateAsset(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req struct {
		Rating    *int    `json:"rating"`
		PostedURL *string `json:"postedUrl"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad json")
		return
	}

	patch := asset.AssetPatch{
		Rating:    req.Rating,
		PostedURL: req.PostedURL,
	}

	if err := h.assetStore.Update(r.Context(), id, patch); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	a, err := h.assetStore.Get(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusNotFound, "asset not found")
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *handlers) deleteAsset(w http.ResponseWriter, r *http.Request) {
	if err := h.assetStore.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handlers) assetFile(w http.ResponseWriter, r *http.Request) {
	f, a, err := h.assetStore.Open(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "asset not found")
		return
	}
	defer f.Close()

	w.Header().Set("Content-Type", a.Mime)
	w.Header().Set("Content-Disposition", `inline; filename="`+a.Filename+`"`)
	io.Copy(w, f)
}

func (h *handlers) assetThumbnail(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}

// --- Auth (device flow) ---

// deviceStart kicks off the OAuth device flow.
// Returns user_code + verification_uri so the frontend can show it.
func (h *handlers) deviceStart(w http.ResponseWriter, r *http.Request) {
	da, err := authpkg.StartDeviceFlow(r.Context())
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}

	interval := da.Interval
	if interval <= 0 {
		interval = 5
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"deviceCode":              da.DeviceCode,
		"userCode":                da.UserCode,
		"verificationUri":         da.VerificationURI,
		"verificationUriComplete": da.VerificationURIComplete,
		"expiresIn":               da.ExpiresIn,
		"interval":                interval,
	})
}

// devicePoll checks if the user approved the device flow.
// If approved, creates an account with the access_token.
func (h *handlers) devicePoll(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DeviceCode string `json:"deviceCode"`
		Name       string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad json")
		return
	}
	if req.DeviceCode == "" {
		writeErr(w, http.StatusBadRequest, "deviceCode required")
		return
	}

	token, err := authpkg.PollDeviceToken(r.Context(), req.DeviceCode)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}

	// Still pending — user hasn't approved yet
	if token == nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "pending",
		})
		return
	}

	// Approved — create account
	name := req.Name
	if name == "" {
		name = "Akun " + token.AccessToken[:8]
	}

	created, err := h.accMgr.Create(r.Context(), account.Account{
		Name:        name,
		AccessToken: token.AccessToken,
		AuthMethod:  "device",
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "approved",
		"account": created,
	})
}

// --- System ---

func (h *handlers) exportBackup(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}

func (h *handlers) importBackup(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}
