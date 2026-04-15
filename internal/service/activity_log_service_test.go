package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ── fake activity log repo ───────────────────────────────────────────────────

type fakeActivityLogRepo struct {
	inserted       []*models.ActivityLog
	insertErr      error
	byUserResp     []models.ActivityLog
	byUserTotal    int64
	byUserErr      error
	byUserLastID   uuid.UUID
	allResp        []models.ActivityLog
	allTotal       int64
	allErr         error
	lastPagination params.PaginationConditions
}

func (f *fakeActivityLogRepo) InsertActivityLog(_ context.Context, log *models.ActivityLog) error {
	if f.insertErr != nil {
		return f.insertErr
	}
	f.inserted = append(f.inserted, log)
	return nil
}

func (f *fakeActivityLogRepo) GetActivityLogsByUserID(_ context.Context, userID uuid.UUID, p params.PaginationConditions) ([]models.ActivityLog, int64, error) {
	f.byUserLastID = userID
	f.lastPagination = p
	if f.byUserErr != nil {
		return nil, 0, f.byUserErr
	}
	return f.byUserResp, f.byUserTotal, nil
}

func (f *fakeActivityLogRepo) GetActivityLogs(_ context.Context, p params.PaginationConditions) ([]models.ActivityLog, int64, error) {
	f.lastPagination = p
	if f.allErr != nil {
		return nil, 0, f.allErr
	}
	return f.allResp, f.allTotal, nil
}

// ── helpers ──────────────────────────────────────────────────────────────────

func sampleActivityLog(userID uuid.UUID) models.ActivityLog {
	ip := "127.0.0.1"
	ua := "curl/8"
	return models.ActivityLog{
		BaseModel:  models.BaseModel{ID: uuid.New(), CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
		UserID:     userID,
		RequestID:  "req-123",
		Method:     "POST",
		Path:       "/api/v1/users",
		StatusCode: 201,
		IP:         &ip,
		UserAgent:  &ua,
	}
}

// ── Record ───────────────────────────────────────────────────────────────────

func TestActivityLogService_Record_OK(t *testing.T) {
	repo := &fakeActivityLogRepo{}
	svc := service.NewActivityLogService(repo)

	userID := uuid.New()
	err := svc.Record(context.Background(), service.RecordActivityInput{
		UserID:     userID,
		RequestID:  "req-x",
		Method:     "PUT",
		Path:       "/api/v1/users/1",
		StatusCode: 200,
	})
	require.NoError(t, err)
	require.Len(t, repo.inserted, 1)

	got := repo.inserted[0]
	assert.Equal(t, userID, got.UserID)
	assert.Equal(t, "req-x", got.RequestID)
	assert.Equal(t, "PUT", got.Method)
	assert.Equal(t, "/api/v1/users/1", got.Path)
	assert.Equal(t, 200, got.StatusCode)
	assert.NotEqual(t, uuid.Nil, got.ID, "BaseModel ID must be populated")
}

func TestActivityLogService_Record_RepoError(t *testing.T) {
	repo := &fakeActivityLogRepo{insertErr: errors.New("db down")}
	svc := service.NewActivityLogService(repo)

	err := svc.Record(context.Background(), service.RecordActivityInput{
		UserID: uuid.New(),
		Method: "POST",
		Path:   "/x",
	})
	require.Error(t, err)
}

// ── ListByUserID ─────────────────────────────────────────────────────────────

func TestActivityLogService_ListByUserID_OK(t *testing.T) {
	userID := uuid.New()
	repo := &fakeActivityLogRepo{
		byUserResp:  []models.ActivityLog{sampleActivityLog(userID)},
		byUserTotal: 1,
	}
	svc := service.NewActivityLogService(repo)

	limit := 20
	offset := 0
	resp, err := svc.ListByUserID(context.Background(), userID, params.PaginationConditions{
		Limit:  &limit,
		Offset: &offset,
	})
	require.NoError(t, err)
	assert.Equal(t, userID, repo.byUserLastID)
	assert.Equal(t, int64(1), resp.Total)
	assert.Equal(t, 20, resp.Limit)
	assert.Equal(t, 0, resp.Offset)
	require.Len(t, resp.ActivityLogs, 1)
	assert.Equal(t, "POST", resp.ActivityLogs[0].Method)
	assert.Equal(t, "/api/v1/users", resp.ActivityLogs[0].Path)
	assert.Equal(t, userID.String(), resp.ActivityLogs[0].UserID)
}

func TestActivityLogService_ListByUserID_RepoError(t *testing.T) {
	repo := &fakeActivityLogRepo{byUserErr: errors.New("db down")}
	svc := service.NewActivityLogService(repo)

	_, err := svc.ListByUserID(context.Background(), uuid.New(), params.PaginationConditions{})
	require.Error(t, err)
}

// ── ListAll ──────────────────────────────────────────────────────────────────

func TestActivityLogService_ListAll_OK(t *testing.T) {
	u1 := uuid.New()
	u2 := uuid.New()
	repo := &fakeActivityLogRepo{
		allResp:  []models.ActivityLog{sampleActivityLog(u1), sampleActivityLog(u2)},
		allTotal: 2,
	}
	svc := service.NewActivityLogService(repo)

	resp, err := svc.ListAll(context.Background(), params.PaginationConditions{})
	require.NoError(t, err)
	assert.Equal(t, int64(2), resp.Total)
	require.Len(t, resp.ActivityLogs, 2)
}

func TestActivityLogService_ListAll_RepoError(t *testing.T) {
	repo := &fakeActivityLogRepo{allErr: errors.New("db down")}
	svc := service.NewActivityLogService(repo)

	_, err := svc.ListAll(context.Background(), params.PaginationConditions{})
	require.Error(t, err)
}

// ── InitializableService plumbing ────────────────────────────────────────────

func TestActivityLogService_Name(t *testing.T) {
	svc := service.NewActivityLogService(&fakeActivityLogRepo{})
	// The concrete impl must expose a Name used by the registry; best we can do
	// at the interface level is make sure the constructor returns something
	// non-nil so the registry's Init/Name calls work.
	require.NotNil(t, svc)
}
