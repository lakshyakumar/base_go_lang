package seeds

import "github.com/base_go_lang/backend/internal/repository"

// DefaultPermissions is the build-time source of truth for every permission
// the application recognises. PermissionService.RegisterAll upserts these into
// the permissions table on every startup — adding a new permission means
// appending a row here and restarting.
//
// Removing a row here does NOT delete the row in the DB. That is intentional:
// dropping a permission silently would orphan role bindings without warning.
// Removals must be done with an explicit migration.
//
// FUTURE: project-scoped permissions (e.g. "project:<uuid>:read") are seeded
// per-project at project creation time, not here.
var DefaultPermissions = []repository.PermissionSeed{
	// ── Users ─────────────────────────────────────────────────────────────────
	{Resource: "users", Action: "list", Description: "List all users"},
	{Resource: "users", Action: "read", Description: "Read a user profile"},
	{Resource: "users", Action: "create", Description: "Create a user"},
	{Resource: "users", Action: "update", Description: "Update a user"},
	{Resource: "users", Action: "delete", Description: "Soft-delete a user"},

	// ── Roles ─────────────────────────────────────────────────────────────────
	{Resource: "roles", Action: "list", Description: "List roles"},
	{Resource: "roles", Action: "create", Description: "Create a custom role"},
	{Resource: "roles", Action: "edit", Description: "Edit a role (incl. permissions, enable/disable)"},
	{Resource: "roles", Action: "delete", Description: "Delete a custom role"},
	{Resource: "roles", Action: "assign", Description: "Assign or revoke roles on users"},

	// ── Permissions ───────────────────────────────────────────────────────────
	{Resource: "permissions", Action: "list", Description: "List all registered permissions"},

	// ── Reports (example feature permission) ──────────────────────────────────
	{Resource: "reports", Action: "view", Description: "View reports"},

	// ── Activity logs ─────────────────────────────────────────────────────────
	// Note: there is no "self" permission — /me/activities is gated by auth
	// alone, and the handler scopes the query to the caller's own user ID.
	{Resource: "activities", Action: "list", Description: "List activity logs across users (admin audit)"},
}
