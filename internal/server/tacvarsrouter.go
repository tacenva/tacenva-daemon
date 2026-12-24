package server

import (
	"github.com/tacenva/tacenva-daemon/internal/feature/environment"
	"github.com/tacenva/tacenva-daemon/internal/feature/environmentrecord"
	"github.com/tacenva/tacenva-daemon/internal/feature/service"
)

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
		"QUERY /environment-record/changes/count",
		handler.PopulateChangeCount,
	)

	r.handleV2(
		"QUERY /environment-record/changes",
		handler.GetChangesAfter,
	)

	r.handleV2(
		"POST /environment-record/sync",
		handler.Sync,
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
