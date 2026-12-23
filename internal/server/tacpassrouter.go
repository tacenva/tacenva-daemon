package server

import "github.com/tacenva/tacenva-daemon/internal/feature/vault"

func (r *Router) registerVaultRoutes(
	handler *vault.Handler,
) {
	// Vault
	r.handle(
		"GET /vault/changes/count",
		handler.VaultChangeCount,
	)

	r.handle(
		"QUERY /vault/changes/count",
		handler.VaultChangeCount,
	)

	r.handle(
		"GET /vault/changes",
		handler.GetVaultChangesAfter,
	)

	r.handle(
		"QUERY /vault/changes",
		handler.GetVaultChangesAfter,
	)

	r.handle(
		"POST /vault/sync",
		handler.SyncVault,
	)

	// Access Group
	r.handle(
		"GET /vault/access-groups",
		handler.AllAccessGroup,
	)

	// Record
	r.handle(
		"GET /vault/{vaultID}/record/blob",
		handler.GetRecordBlob,
	)

	r.handle(
		"POST /vault/{vaultID}/record/blob",
		handler.StoreRecordBlob,
	)

	r.handle(
		"GET /vault/{vaultID}/record/changes/count",
		handler.RecordChangeCount,
	)

	r.handle(
		"QUERY /vault/{vaultID}/record/changes/count",
		handler.RecordChangeCount,
	)

	r.handle(
		"GET /vault/{vaultID}/record/changes",
		handler.GetRecordChangesAfter,
	)

	r.handle(
		"QUERY /vault/{vaultID}/record/changes",
		handler.GetRecordChangesAfter,
	)

	r.handle(
		"POST /vault/{vaultID}/record/sync",
		handler.SyncRecord,
	)
}
