package server

import (
	"github.com/tacenva/tacenva-daemon/feature/environment"
	"github.com/tacenva/tacenva-daemon/feature/environmentrecord"
	"github.com/tacenva/tacenva-daemon/feature/service"
	"github.com/tacenva/tacpassd/feature/accesscontrol"
	"github.com/tacenva/tacpassd/feature/auth"
	"github.com/tacenva/tacpassd/feature/backup"
	"github.com/tacenva/tacpassd/feature/vault"
	"github.com/tacenva/tacpassd/middleware"
	tacpassdServer "github.com/tacenva/tacpassd/server"
)

type tacpassdRouter = tacpassdServer.Router

type Router struct {
	*tacpassdRouter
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
) *Router {
	tacpassdRouter := tacpassdServer.NewRouter(
		authMiddleware,
		authHandler,
		accessControlHandler,
		vaultHandler,
		backupHandler,
	)

	router := &Router{
		tacpassdRouter: tacpassdRouter,
	}

	router.registerServiceRoutes(serviceHandler)
	router.registerEnvironmentRoutes(environmentHandler)
	router.registerEnvironmentRecordRoutes(environmentRecordHandler)

	return router
}
