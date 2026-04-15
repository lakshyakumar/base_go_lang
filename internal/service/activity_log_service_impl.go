package service

import (
	"context"
	"fmt"
	"time"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/google/uuid"
)

type activityLogServiceImpl struct {
	activityLogRepo repository.ActivityLogRepo
}

// NewActivityLogService constructs an ActivityLogService.
func NewActivityLogService(activityLogRepo repository.ActivityLogRepo) ActivityLogService {
	return &activityLogServiceImpl{activityLogRepo: activityLogRepo}
}

// Init / Name satisfy InitializableService. No cross-service deps.
func (s *activityLogServiceImpl) Init(_ *ServiceRegistry) {}
func (s *activityLogServiceImpl) Name() string            { return ACTIVITY_LOG_SERVICE }

func (s *activityLogServiceImpl) Record(ctx context.Context, in RecordActivityInput) error {
	log := &models.ActivityLog{
		BaseModel:  models.NewBaseModel(),
		UserID:     in.UserID,
		RequestID:  in.RequestID,
		Method:     in.Method,
		Path:       in.Path,
		StatusCode: in.StatusCode,
		IP:         in.IP,
		UserAgent:  in.UserAgent,
	}
	if err := s.activityLogRepo.InsertActivityLog(ctx, log); err != nil {
		logger.Log.Errorf("activityLogServiceImpl -> Record: %v", err)
		return fmt.Errorf("activityLogServiceImpl -> Record: %w", err)
	}
	return nil
}

func (s *activityLogServiceImpl) ListByUserID(ctx context.Context, userID uuid.UUID, p params.PaginationConditions) (*params.ListActivityLogsResponse, error) {
	list, total, err := s.activityLogRepo.GetActivityLogsByUserID(ctx, userID, p)
	if err != nil {
		return nil, fmt.Errorf("activityLogServiceImpl -> ListByUserID: %w", err)
	}
	return toListResponse(list, total, p), nil
}

func (s *activityLogServiceImpl) ListAll(ctx context.Context, p params.PaginationConditions) (*params.ListActivityLogsResponse, error) {
	list, total, err := s.activityLogRepo.GetActivityLogs(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("activityLogServiceImpl -> ListAll: %w", err)
	}
	return toListResponse(list, total, p), nil
}

func toListResponse(list []models.ActivityLog, total int64, p params.PaginationConditions) *params.ListActivityLogsResponse {
	out := make([]params.ActivityLogResponse, 0, len(list))
	for i := range list {
		out = append(out, toActivityLogResponse(&list[i]))
	}
	return &params.ListActivityLogsResponse{
		ActivityLogs: out,
		Total:        total,
		Limit:        p.ResolvedLimit(),
		Offset:       p.ResolvedOffset(),
	}
}

func toActivityLogResponse(a *models.ActivityLog) params.ActivityLogResponse {
	return params.ActivityLogResponse{
		ID:         a.ID.String(),
		UserID:     a.UserID.String(),
		RequestID:  a.RequestID,
		Method:     a.Method,
		Path:       a.Path,
		StatusCode: a.StatusCode,
		IP:         a.IP,
		UserAgent:  a.UserAgent,
		CreatedAt:  a.CreatedAt.UTC().Format(time.RFC3339),
	}
}
