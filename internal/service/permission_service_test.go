package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// permissionDeps wires the same four collaborators PermissionService needs.
// Reuses fakes from role_service_test.go.
type permissionDeps struct {
	perms *fakePermissionRepo
	rp    *fakeRolePermissionRepo
	ur    *fakeUserRoleRepoForRole
	cache service.PermissionCache
}

func newPermissionDeps() *permissionDeps {
	return &permissionDeps{
		perms: newFakePermissionRepo(),
		rp:    newFakeRolePermissionRepo(),
		ur:    newFakeUserRoleRepoForRole(),
		cache: service.NewInMemoryPermissionCache(5 * time.Minute),
	}
}

func (d *permissionDeps) build() service.PermissionService {
	return service.NewPermissionService(d.perms, d.rp, d.ur, d.cache)
}

// fakeUserRoleRepoForRole only stubs role slugs at zero — for PermissionService
// tests we need to control what GetEnabledRoleSlugsByUserID and
// GetEnabledRoleIDsByUserID return. Wrap the existing fake.
type permissionUserRoleRepo struct {
	*fakeUserRoleRepoForRole
	slugs   []string
	roleIDs []uuid.UUID
}

func (f *permissionUserRoleRepo) GetEnabledRoleSlugsByUserID(_ context.Context, _ uuid.UUID) ([]string, error) {
	return f.slugs, nil
}

func (f *permissionUserRoleRepo) GetEnabledRoleIDsByUserID(_ context.Context, _ uuid.UUID) ([]uuid.UUID, error) {
	return f.roleIDs, nil
}

func TestPermissionService_ResolveUserPermissions_SuperAdminBypass(t *testing.T) {
	d := newPermissionDeps()
	d.ur = &fakeUserRoleRepoForRole{
		usersByRole: map[uuid.UUID][]uuid.UUID{},
		assigned:    map[uuid.UUID]map[uuid.UUID]struct{}{},
	}
	wrapper := &permissionUserRoleRepo{
		fakeUserRoleRepoForRole: d.ur,
		slugs:                   []string{models.RoleSlugSuperAdmin},
	}
	svc := service.NewPermissionService(d.perms, d.rp, wrapper, d.cache)

	set, err := svc.ResolveUserPermissions(context.Background(), uuid.New())

	require.NoError(t, err)
	_, ok := set["*"]
	assert.True(t, ok, "SuperAdmin should resolve to wildcard sentinel")
}

func TestPermissionService_HasPermission_SuperAdmin(t *testing.T) {
	d := newPermissionDeps()
	wrapper := &permissionUserRoleRepo{
		fakeUserRoleRepoForRole: newFakeUserRoleRepoForRole(),
		slugs:                   []string{models.RoleSlugSuperAdmin},
	}
	svc := service.NewPermissionService(d.perms, d.rp, wrapper, d.cache)

	ok, err := svc.HasPermission(context.Background(), uuid.New(), "anything", "atall")

	require.NoError(t, err)
	assert.True(t, ok)
}

func TestPermissionService_HasPermission_DeniedForUnknownPerm(t *testing.T) {
	d := newPermissionDeps()
	uid := uuid.New()
	d.cache.Set(uid, service.PermissionSet{"users:read": {}})

	wrapper := &permissionUserRoleRepo{
		fakeUserRoleRepoForRole: newFakeUserRoleRepoForRole(),
		slugs:                   []string{"editor"},
	}
	svc := service.NewPermissionService(d.perms, d.rp, wrapper, d.cache)

	ok, err := svc.HasPermission(context.Background(), uid, "users", "delete")

	require.NoError(t, err)
	assert.False(t, ok)
}

func TestPermissionService_ResolveUserPermissions_CachesResult(t *testing.T) {
	d := newPermissionDeps()
	uid := uuid.New()
	preset := service.PermissionSet{"reports:view": {}}
	d.cache.Set(uid, preset)

	svc := service.NewPermissionService(d.perms, d.rp, newFakeUserRoleRepoForRole(), d.cache)

	got, err := svc.ResolveUserPermissions(context.Background(), uid)

	require.NoError(t, err)
	assert.Equal(t, preset, got, "cached entry should be returned directly")
}
