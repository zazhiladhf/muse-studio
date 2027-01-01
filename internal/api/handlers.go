package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"muse-studio/internal/account"
	"muse-studio/internal/asset"
	"muse-studio/internal/db"
	"muse-studio/internal/project"
	"muse-studio/internal/prompt"
	"muse-studio/internal/proxy"
)

type handlers struct {
	accMgr     *account.Manager
	proxyMgr   *proxy.Manager
	promptLib  *prompt.Library
	projMgr    *project.Manager
	assetStore *asset.Store
	db         *db.DB
}

// writeJSON sends v as JSON with the given status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

// writeErr sends an error message.
func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (h *handlers) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   nowUnix(),
	})
}

func (h *handlers) listAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := h.accMgr.List(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if accounts == nil {
		accounts = []account.Account{}
	}
	writeJSON(w, http.StatusOK, accounts)
}

func (h *handlers) getAccount(w http.ResponseWriter, r *http.Request) {
	a, err := h.accMgr.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		if err == account.ErrNotFound {
			writeErr(w, http.StatusNotFound, "account not found")
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, a)
}

type createAccountReq struct {
	Name        string  `json:"name"`
	Email       *string `json:"email"`
	AccessToken string  `json:"access_token"`
	APIKey      *string `json:"api_key"`
	AuthMethod  string  `json:"auth_method"`
	ProxyID     *string `json:"proxy_id"`
}

func (h *handlers) createAccount(w http.ResponseWriter, r *http.Request) {
	var req createAccountReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad json")
		return
	}
	if req.Name == "" {
		writeErr(w, http.StatusBadRequest, "name required")
		return
	}

	a := account.Account{
		Name:        req.Name,
		Email:       req.Email,
		AccessToken: req.AccessToken,
		APIKey:      req.APIKey,
		AuthMethod:  req.AuthMethod,
		ProxyID:     req.ProxyID,
	}
	if a.AuthMethod == "" {
		a.AuthMethod = "device"
	}

	created, err := h.accMgr.Create(r.Context(), a)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

type updateAccountReq struct {
	Name        *string `json:"name"`
	ProxyID     *string `json:"proxy_id"`
	AccessToken *string `json:"access_token"`
	APIKey      *string `json:"api_key"`
}

func (h *handlers) updateAccount(w http.ResponseWriter, r *http.Request) {
	var req updateAccountReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad json")
		return
	}

	patch := account.AccountPatch{
		Name:        req.Name,
		ProxyID:     req.ProxyID,
		AccessToken: req.AccessToken,
		APIKey:      req.APIKey,
	}

	id := chi.URLParam(r, "id")
	if err := h.accMgr.Update(r.Context(), id, patch); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	a, err := h.accMgr.Get(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusNotFound, "account not found")
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *handlers) deleteAccount(w http.ResponseWriter, r *http.Request) {
	if err := h.accMgr.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handlers) activateAccount(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.accMgr.Activate(r.Context(), id); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"active": id})
}

func (h *handlers) refreshAccount(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	snap, err := h.accMgr.RefreshQuota(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, snap)
}

func (h *handlers) quotaSummary(w http.ResponseWriter, r *http.Request) {
	s, err := h.accMgr.QuotaSummary(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s)
}

func nowUnix() int64 {
	return timeNow().Unix()
}

// --- Handlers tambahan ada di handlers_extra.go ---
