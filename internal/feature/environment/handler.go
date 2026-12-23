package environment

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/tacenva/tacenva-core/config"
	tacenvacontract "github.com/tacenva/tacenva-core/contract"
	"github.com/tacenva/tacenva-core/genericerror"
	"github.com/tacenva/tacenva-daemon/internal/middleware"
	"github.com/tacenva/tacenva-daemon/internal/reqmethod"
	tacvarscontract "github.com/tacenva/tacvars-core/contract"
	"github.com/tacenva/tacvars-core/environment"
)

type Handler struct {
	environmentSerice *environment.SotService
	serviceDir        string
	sotID             string
}

func NewHandler(
	environmentSerice *environment.SotService,
	cfg *config.Config,
) *Handler {
	return &Handler{
		environmentSerice: environmentSerice,
		serviceDir:        cfg.ServiceDir(nil),
		sotID:             cfg.SotID,
	}
}

func parseChangeMetadata(
	r *http.Request,
) (*tacenvacontract.ChangeMetadata, error) {
	var metadata tacenvacontract.ChangeMetadata
	if err := json.NewDecoder(r.Body).Decode(&metadata); err != nil {
		return nil, err
	}

	return &metadata, nil
}

func parseChangeID(
	r *http.Request,
) (string, error) {
	var changeID string
	var metadata tacenvacontract.ChangeMetadata
	if err := json.NewDecoder(r.Body).Decode(&metadata); err != nil {
		return "", err
	}

	changeID = metadata.ChangeID

	return changeID, nil
}

func (h *Handler) SyncEnvironment(
	w http.ResponseWriter,
	r *http.Request,
) {
	if !reqmethod.RequireMethod(w, r, http.MethodPost) {
		return
	}

	authorizedUser := middleware.GetauthorizedUser(r)
	if authorizedUser == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var pendingChange tacvarscontract.PendingEnvironmentChange
	if err := json.NewDecoder(r.Body).Decode(&pendingChange); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	allowedChanges, err := h.environmentSerice.Sync(
		authorizedUser,
		&pendingChange,
	)
	if err != nil {
		h.handleEnvironmentError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(allowedChanges)
}

func (h *Handler) EnvironmentChangeCount(
	w http.ResponseWriter,
	r *http.Request,
) {
	if !reqmethod.RequireMethod(w, r, http.MethodGet, reqmethod.Query) {
		return
	}

	authorizedUser := middleware.GetauthorizedUser(r)
	if authorizedUser == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	startChangeID, err := parseChangeID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	pendingTotalChanges, err := h.environmentSerice.GetChangeCount(
		authorizedUser,
		startChangeID,
	)
	if err != nil {
		h.handleEnvironmentError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(pendingTotalChanges)
}

func (h *Handler) GetEnvironmentChangesAfter(
	w http.ResponseWriter,
	r *http.Request,
) {
	if !reqmethod.RequireMethod(w, r, http.MethodGet, reqmethod.Query) {
		return
	}

	authorizedUser := middleware.GetauthorizedUser(r)
	if authorizedUser == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	req, err := parseChangeMetadata(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	changes, err := h.environmentSerice.GetChangesAfter(
		authorizedUser,
		req,
	)
	if err != nil {
		h.handleEnvironmentError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(changes)
}

func (h *Handler) handleEnvironmentError(
	w http.ResponseWriter,
	err error,
) {
	log.Printf("err: %s", err)
	switch {
	case errors.Is(err, genericerror.ErrPermissionDenied):
		http.Error(w, "forbidden", http.StatusForbidden)

	// case errors.Is(err, genericerror):
	// 	http.Error(
	// 		w,
	// 		"service not found",
	// 		http.StatusNotFound,
	// 	)

	// case errors.Is(err, errormessage.ErrNameEmpty):
	// 	http.Error(
	// 		w,
	// 		"service name cannot be empty",
	// 		http.StatusBadRequest,
	// 	)

	default:
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func getEnvironmentID(
	r *http.Request,
) (string, bool) {
	serviceID := strings.TrimSpace(
		r.PathValue("serviceID"),
	)

	if serviceID == "" {
		return "", false
	}

	return serviceID, true
}
