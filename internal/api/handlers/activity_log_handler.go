package handlers

import (
	"net/http"

	"github.com/base_go_lang/backend/internal/api/middlewares"
	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/google/uuid"
)

// activities:list is the permission that grants admin-grade access to other
// users' audit trail. Callers without it are scoped to their own log.
const (
	activityResource = "activities"
	activityAction   = "list"
)

// ActivityLogHandler serves the audit-log read endpoint.
//
// One route, one handler, scope decided per-request from the caller's
// permissions: a caller with `activities:list` sees every user's log (or one
// user's log when `?userId=` is passed); a caller without it sees only their
// own. This keeps the public surface narrow and pushes the access decision
// into the same place that resolves it for the rest of the system.
type ActivityLogHandler struct {
	activityLogService service.ActivityLogService
	permissionService  service.PermissionService
}

// NewActivityLogHandler returns an ActivityLogHandler.
func NewActivityLogHandler(
	activityLogService service.ActivityLogService,
	permissionService service.PermissionService,
) *ActivityLogHandler {
	return &ActivityLogHandler{
		activityLogService: activityLogService,
		permissionService:  permissionService,
	}
}

// ListActivities godoc
//
//	@Summary		List activity logs (scope depends on caller permission)
//	@Description	Returns audit-log entries. Callers without the `activities:list` permission see only their own activity. Callers with it (Admin / SuperAdmin) see every user's activity by default; pass `?userId=<uuid>` to scope to a single user. A non-admin caller passing `?userId` for any other user receives 403 PERMISSION_DENIED.
//	@Tags			activities
//	@Produce		json
//	@Param			userId				query		string	false	"Filter to a single user (admins only; ignored with no-op when equal to caller's own ID)"
//	@Param			limit				query		int		false	"Page size (default 20, max 100)"
//	@Param			offset				query		int		false	"Row offset (default 0)"
//	@Param			sortBy				query		string	false	"Sort column (one of: created_at, method, path, status_code)"
//	@Param			order				query		string	false	"asc | desc (default desc)"
//	@Param			f.method			query		string	false	"Contains filter on HTTP method"
//	@Param			f.path				query		string	false	"Contains filter on URL path"
//	@Param			f.request_id		query		string	false	"Contains filter on request ID"
//	@Param			dateFrom.created_at	query		string	false	"RFC3339 — created_at >= value"
//	@Param			dateTo.created_at	query		string	false	"RFC3339 — created_at <= value"
//	@Success		200	{object}	params.ListActivityLogsResponse
//	@Security	BearerAuth
//	@Router			/activities [get]
func (h *ActivityLogHandler) ListActivities(w http.ResponseWriter, r *http.Request) {
	callerID, ok := requireUserID(w, r)
	if !ok {
		return
	}

	isAdmin, err := h.permissionService.HasPermission(r.Context(), callerID, activityResource, activityAction)
	if err != nil {
		logger.Log.Errorf("ActivityLogHandler -> ListActivities: HasPermission(%s): %v", callerID, err)
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "permission check failed")
		return
	}

	targetID := callerID
	explicitTarget := false
	if raw := r.URL.Query().Get("userId"); raw != "" {
		parsed, parseErr := uuid.Parse(raw)
		if parseErr != nil {
			writeError(w, r, http.StatusBadRequest, "INVALID_ID", "invalid userId")
			return
		}
		targetID = parsed
		explicitTarget = true
	}

	// Non-admin asking for someone else's log: hard 403. Silent scoping would
	// mask misuse — the frontend would think it received the requested user's
	// data when it actually got the caller's own.
	if !isAdmin && explicitTarget && targetID != callerID {
		writeError(w, r, http.StatusForbidden, "PERMISSION_DENIED", "cannot view another user's activities")
		return
	}

	p := params.ParseFromQuery(r)

	var resp *params.ListActivityLogsResponse
	if isAdmin && !explicitTarget {
		resp, err = h.activityLogService.ListAll(r.Context(), p)
	} else {
		resp, err = h.activityLogService.ListByUserID(r.Context(), targetID, p)
	}
	if err != nil {
		logger.Log.Errorf("ActivityLogHandler -> ListActivities: %v", err)
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list activities")
		return
	}
	writeSuccess(w, r, http.StatusOK, resp)
}

// requireUserID pulls the authenticated userID from context. Emits 401 and
// returns false when it's missing or malformed.
func requireUserID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	raw := middlewares.UserIDFromContext(r.Context())
	if raw == "" {
		writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "missing authentication")
		return uuid.Nil, false
	}
	userID, err := uuid.Parse(raw)
	if err != nil {
		writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "invalid user ID in token")
		return uuid.Nil, false
	}
	return userID, true
}
