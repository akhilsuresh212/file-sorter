package api

import (
	"encoding/json"
	"file-sorter/internal/config"
	"file-sorter/internal/sorter"
	"net/http"
)

// ---------------------------------------------------------------------------
// Request / Response types
// ---------------------------------------------------------------------------

type SortRequest struct {
	Target   string `json:"target"`
	DryRun   bool   `json:"dryRun"`
	Config   string `json:"config"`   // optional path to custom config
	Override bool   `json:"override"` // use custom config exclusively
}

type SortResponse struct {
	OK      bool   `json:"ok"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

type UndoRequest struct {
	Target        string `json:"target"`
	TransactionID string `json:"transactionId"`
	DryRun        bool   `json:"dryRun"`
}

type InitRequest struct {
	Target string `json:"target"`
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeBody[T any](r *http.Request, dst *T) error {
	return json.NewDecoder(r.Body).Decode(dst)
}

// ---------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------

// HandleSort handles POST /api/sort
func HandleSort(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req SortRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	if req.Target == "" {
		req.Target = "."
	}

	cfg := &config.DefaultConfig
	if req.Config != "" {
		loaded, err := config.LoadConfig(req.Config)
		if err != nil {
			writeError(w, http.StatusBadRequest, "failed to load config: "+err.Error())
			return
		}
		cfg = loaded
	}

	if err := sorter.SortFiles(cfg, req.Target, req.DryRun); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, SortResponse{OK: true, Message: "Sort completed"})
}

// HandleUndo handles POST /api/undo
func HandleUndo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req UndoRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}
	if req.Target == "" {
		req.Target = "."
	}

	if err := sorter.Undo(req.Target, req.TransactionID, req.DryRun); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"ok": "true", "message": "Undo completed"})
}

// HandleListTransactions handles GET /api/transactions
func HandleListTransactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	target := r.URL.Query().Get("target")
	if target == "" {
		target = "."
	}

	txs, err := sorter.ListAllTransactions(target)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if txs == nil {
		txs = []*config.TransactionLog{}
	}

	writeJSON(w, http.StatusOK, txs)
}

// HandleInitConfig handles POST /api/config/init
func HandleInitConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req InitRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}
	if req.Target == "" {
		req.Target = "."
	}

	if err := config.GenerateDefaultConfig(req.Target); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"ok": "true", "message": "Config generated at " + req.Target + "/config.json"})
}

// HandlePreview handles POST /api/preview
func HandlePreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req SortRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	if req.Target == "" {
		req.Target = "."
	}

	cfg := &config.DefaultConfig
	if req.Config != "" {
		loaded, err := config.LoadConfig(req.Config)
		if err != nil {
			writeError(w, http.StatusBadRequest, "failed to load config: "+err.Error())
			return
		}
		cfg = loaded
	}

	preview, err := sorter.GetPreview(cfg, req.Target)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, preview)
}
