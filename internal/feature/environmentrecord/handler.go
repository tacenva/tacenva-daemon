package environmentrecord

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/oklog/ulid/v2"
	"github.com/tacenva/tacenva-core/config"
	"github.com/tacenva/tacenva-core/genericerror"
	"github.com/tacenva/tacenva-daemon/internal/middleware"
	"github.com/tacenva/tacenva-daemon/internal/reqmethod"
	tacvarscontract "github.com/tacenva/tacvars-core/contract"
	"github.com/tacenva/tacvars-core/environmentkey"
	"github.com/tacenva/tacvars-core/environmentrecord"
	"github.com/tacenva/tacvars-core/environmentvalue"
)

type Handler struct {
	environmentrecordService *environmentrecord.RemoteService
	sotID                    string
	serviceDir               string
}

func NewHandler(
	environmentvalueService *environmentvalue.RemoteService,
	environmentkeyService *environmentkey.RemoteService,
	cfg *config.Config,
) *Handler {
	return &Handler{
		environmentrecordService: environmentrecord.NewRemoteService(
			environmentvalueService,
			environmentkeyService,
		),
		serviceDir: cfg.ServiceDir(nil),
		sotID:      cfg.SotID,
	}
}

func parseChangeMetadata(
	r *http.Request,
) (*tacvarscontract.EnvironmentRecordChangeMetadata, error) {
	var metadata tacvarscontract.EnvironmentRecordChangeMetadata
	if err := json.NewDecoder(r.Body).Decode(&metadata); err != nil {
		return nil, err
	}

	return &metadata, nil
}

func getServiceID(
	r *http.Request,
) (string, bool) {
	serviceID := strings.TrimSpace(
		r.PathValue("serviceID"),
	)

	if serviceID == "" {
		return "", false
	}

	if _, err := ulid.Parse(serviceID); err != nil {
		return "", false
	}

	return serviceID, true
}

func getEnvironmentID(
	r *http.Request,
) (string, bool) {
	environmentID := strings.TrimSpace(
		r.PathValue("environmentID"),
	)

	if environmentID == "" {
		return "", false
	}

	if _, err := ulid.Parse(environmentID); err != nil {
		return "", false
	}

	return environmentID, true
}

func (h *Handler) Sync(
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

	serviceID, ok := getServiceID(r)
	if !ok {
		http.Error(w, "service id is required", http.StatusBadRequest)
		return
	}

	var pendingChange tacvarscontract.PendingEnvironmentRecordChange
	if err := json.NewDecoder(r.Body).Decode(&pendingChange); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	err := h.environmentrecordService.Sync(
		authorizedUser,
		h.serviceDir,
		serviceID,
		&pendingChange,
	)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// _ = json.NewEncoder(w).Encode(allowedChanges)
}

func (h *Handler) PopulateChangeCount(
	w http.ResponseWriter,
	r *http.Request,
) {
	if !reqmethod.RequireMethod(w, r, reqmethod.Query) {
		return
	}

	authorizedUser := middleware.GetauthorizedUser(r)
	if authorizedUser == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	serviceID, ok := getServiceID(r)
	if !ok {
		http.Error(w, "service id is required", http.StatusBadRequest)
		return
	}

	pendingTotalChanges, err := parseChangeMetadata(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = h.environmentrecordService.PopulateChangeCount(
		authorizedUser,
		serviceID,
		pendingTotalChanges,
	)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(pendingTotalChanges)
}

func (h *Handler) GetChangesAfter(
	w http.ResponseWriter,
	r *http.Request,
) {
	if !reqmethod.RequireMethod(w, r, reqmethod.Query) {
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

	serviceID, ok := getServiceID(r)
	if !ok {
		http.Error(w, "service id is required", http.StatusBadRequest)
		return
	}

	changes, err := h.environmentrecordService.GetChangesAfter(
		authorizedUser,
		h.serviceDir,
		serviceID,
		req,
	)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(changes)
}

func (h *Handler) handleServiceError(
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

func (h *Handler) GetRecordKeyBlob(
	w http.ResponseWriter,
	r *http.Request,
) {
	if !reqmethod.RequireMethod(w, r, http.MethodGet) {
		return
	}

	authorizedUser := middleware.GetauthorizedUser(r)
	if authorizedUser == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	serviceID, ok := getServiceID(r)
	if !ok {
		http.Error(w, "service id is required", http.StatusBadRequest)
		return
	}

	data, err := h.environmentrecordService.GetBlob(
		authorizedUser,
		h.serviceDir,
		serviceID,
		"environment_key",
	)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.WriteHeader(http.StatusOK)

	_, _ = w.Write(data)
}

func (h *Handler) StoreRecordKeyBlob(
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

	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read request body", http.StatusBadRequest)
		return
	}

	if len(data) == 0 {
		http.Error(w, "request body cannot be empty", http.StatusBadRequest)
		return
	}

	serviceID, ok := getServiceID(r)
	if !ok {
		http.Error(w, "service id is required", http.StatusBadRequest)
		return
	}

	err = h.environmentrecordService.StoreBlob(
		authorizedUser,
		h.serviceDir,
		serviceID,
		"environment_key",
		data,
	)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetRecordValueBlob(
	w http.ResponseWriter,
	r *http.Request,
) {
	if !reqmethod.RequireMethod(w, r, http.MethodGet) {
		return
	}

	authorizedUser := middleware.GetauthorizedUser(r)
	if authorizedUser == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	serviceID, ok := getServiceID(r)
	if !ok {
		http.Error(w, "service id is required", http.StatusBadRequest)
		return
	}

	environmentID, ok := getEnvironmentID(r)
	if !ok {
		http.Error(w, "environment id is required", http.StatusBadRequest)
		return
	}

	data, err := h.environmentrecordService.GetBlob(
		authorizedUser,
		h.serviceDir,
		serviceID,
		environmentID,
	)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.WriteHeader(http.StatusOK)

	_, _ = w.Write(data)
}

func (h *Handler) StoreRecordValueBlob(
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

	serviceID, ok := getServiceID(r)
	if !ok {
		http.Error(w, "service id is required", http.StatusBadRequest)
		return
	}

	environmentID, ok := getEnvironmentID(r)
	if !ok {
		http.Error(w, "environment id is required", http.StatusBadRequest)
		return
	}

	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read request body", http.StatusBadRequest)
		return
	}

	if len(data) == 0 {
		http.Error(w, "request body cannot be empty", http.StatusBadRequest)
		return
	}

	err = h.environmentrecordService.StoreBlob(
		authorizedUser,
		h.serviceDir,
		serviceID,
		environmentID,
		data,
	)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
