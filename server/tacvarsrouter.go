package server

import (
	"net/http"

	"github.com/tacenva/tacenva-daemon/feature/environment"
	"github.com/tacenva/tacenva-daemon/feature/environmentrecord"
	"github.com/tacenva/tacenva-daemon/feature/service"
	"github.com/tacenva/tacpassd/middleware"
)

func (r *Router) handleV2(
	pattern string,
	handler http.HandlerFunc,
) {
	r.Mux.Handle(
		pattern,
		middleware.WithAPIVersion(
			r.AuthMiddleware.Authenticate(handler),
		),
	)
}

func (r *Router) registerServiceRoutes(
	handler *service.Handler,
) {
	// service
	r.handleV2(
		"QUERY /service/changes/count",
		handler.ServiceChangeCount,
	)

	r.handleV2(
		"QUERY /service/changes",
		handler.GetServiceChangesAfter,
	)

	r.handleV2(
		"POST /service/sync",
		handler.SyncService,
	)

	// Access Group
	r.handleV2(
		"GET /service/access-groups",
		handler.AllAccessGroup,
	)

}

func (r *Router) registerEnvironmentRoutes(
	handler *environment.Handler,
) {
	// environment
	r.handleV2(
		"QUERY /environment/changes/count",
		handler.EnvironmentChangeCount,
	)

	r.handleV2(
		"QUERY /environment/changes",
		handler.GetEnvironmentChangesAfter,
	)

	r.handleV2(
		"POST /environment/sync",
		handler.SyncEnvironment,
	)
}

func (r *Router) registerEnvironmentRecordRoutes(
	handler *environmentrecord.Handler,
) {
	r.handleV2(
		"POST /environment-record/{serviceID}/sync",
		handler.Sync,
	)

	r.handleV2(
		"QUERY /environment-record/{serviceID}/changes/count",
		handler.PopulateChangeCount,
	)

	r.handleV2(
		"QUERY /environment-record/{serviceID}/changes",
		handler.GetChangesAfter,
	)

	r.handleV2(
		"GET /environment-record/{serviceID}/key/blob",
		handler.GetRecordKeyBlob,
	)

	r.handleV2(
		"POST /environment-record/{serviceID}/key/blob",
		handler.StoreRecordKeyBlob,
	)

	r.handleV2(
		"GET /environment-record/{serviceID}/value/{environmentID}/blob",
		handler.GetRecordValueBlob,
	)

	r.handleV2(
		"POST /environment-record/{serviceID}/value/{environmentID}/blob",
		handler.StoreRecordValueBlob,
	)
}
