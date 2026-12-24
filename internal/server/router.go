package server

import (
	"net/http"

	"github.com/tacenva/tacenva-daemon/internal/feature/accesscontrol"
	"github.com/tacenva/tacenva-daemon/internal/feature/auth"
	"github.com/tacenva/tacenva-daemon/internal/feature/backup"
	"github.com/tacenva/tacenva-daemon/internal/feature/environment"
	"github.com/tacenva/tacenva-daemon/internal/feature/environmentrecord"
	"github.com/tacenva/tacenva-daemon/internal/feature/service"
	"github.com/tacenva/tacenva-daemon/internal/feature/vault"
	"github.com/tacenva/tacenva-daemon/internal/middleware"
)

type Router struct {
	mux            *http.ServeMux
	authMiddleware *middleware.Auth
}

func NewRouter(
	authMiddleware *middleware.Auth,
	authHandler *auth.Handler,
	accessControlHandler *accesscontrol.Handler,
	vaultHandler *vault.Handler,
	serviceHandler *service.Handler,
	environmentHandler *environment.Handler,
	environmentRecordHandler *environmentrecord.Handler,
	backupHandler *backup.Handler,
) http.Handler {
	router := &Router{
		mux:            http.NewServeMux(),
		authMiddleware: authMiddleware,
	}

	router.registerHealthRoutes()
	router.registerAuthRoutes(authHandler)
	router.registerAccessControlRoutes(accessControlHandler)
	router.registerVaultRoutes(vaultHandler)
	router.registerServiceRoutes(serviceHandler)
	router.registerEnvironmentRoutes(environmentHandler)
	router.registerBackupRoutes(backupHandler)
	router.registerEnvironmentRecordRoutes(environmentRecordHandler)

	return router.mux
}

func (r *Router) handle(
	pattern string,
	handler http.HandlerFunc,
) {
	r.mux.Handle(
		pattern,
		r.authMiddleware.Authenticate(handler),
	)
}

func (r *Router) handleV2(
	pattern string,
	handler http.HandlerFunc,
) {
	r.mux.Handle(
		pattern,
		middleware.WithAPIVersion(
			r.authMiddleware.Authenticate(handler),
		),
	)
}

func (r *Router) registerHealthRoutes() {
	r.mux.HandleFunc("GET /health", func(
		w http.ResponseWriter,
		req *http.Request,
	) {
		w.WriteHeader(http.StatusNoContent)
	})
}

func (r *Router) registerAuthRoutes(
	handler *auth.Handler,
) {
	r.mux.HandleFunc( // dont use middleware
		"POST /auth/enroll",
		handler.Enroll,
	)

	r.handle(
		"QUERY /auth/",
		handler.Data,
	)
}

func (r *Router) registerAccessControlRoutes(
	handler *accesscontrol.Handler,
) {
	// Access Group
	r.handle(
		"POST /access-control/groups",
		handler.CreateGroup,
	)

	r.handle(
		"PUT /access-control/groups/{id}",
		handler.UpdateGroup,
	)

	r.handle(
		"DELETE /access-control/groups/{id}",
		handler.DeleteGroup,
	)

	r.handle(
		"GET /access-control/groups/{id}/tree",
		handler.GroupWithChildren,
	)

	// Access Unit
	r.handle(
		"POST /access-control/groups/{id}/units",
		handler.CreateUnit,
	)

	r.handle(
		"GET /access-control/groups/{id}/units",
		handler.UnitList,
	)

	r.handle(
		"PUT /access-control/units/{id}",
		handler.UpdateUnit,
	)

	r.handle(
		"DELETE /access-control/units/{id}",
		handler.DeleteUnit,
	)

	r.handle(
		"PATCH /access-control/units/{id}/revoke",
		handler.SetRevokeUnit,
	)

	// User
	r.handle(
		"PATCH /access-control/users/{id}/approve",
		handler.SetApprovalUser,
	)

	r.handle(
		"DELETE /access-control/users/{id}",
		handler.DeleteUser,
	)

	// Group
	r.handle(
		"QUERY /access-groups/public-keys",
		handler.GetPublicKeys,
	)

}

func (r *Router) registerBackupRoutes(
	handler *backup.Handler,
) {
	r.handle(
		"POST /backup",
		handler.StartBackup,
	)

	r.handle(
		"GET /backup/status",
		handler.GetBackupStatus,
	)

	r.handle(
		"GET /backup/checkpoints",
		handler.ListCheckpoints,
	)

	r.handle(
		"DELETE /backup/checkpoints/{checkpointName}",
		handler.DeleteCheckpoint,
	)

	r.handle(
		"POST /backup/checkpoints/{checkpointName}/restore",
		handler.StartRestore,
	)

	r.handle(
		"POST /backup/restore/cancel",
		handler.CancelRestore,
	)
}
