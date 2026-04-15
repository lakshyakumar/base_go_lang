package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ── repository fakes (role-domain) ───────────────────────────────────────────

type fakeRoleRepo struct {
	byID         map[uuid.UUID]*models.Role
	bySlug       map[string]*models.Role
	createErr    error
	getByIDErr   error
	getBySlugErr error
	updateErr    error
	enabledErr   error
	deleteErr    error
}

func newFakeRoleRepo() *fakeRoleRepo {
	return &fakeRoleRepo{
		byID:   map[uuid.UUID]*models.Role{},
		bySlug: map[string]*models.Role{},
	}
}

func (f *fakeRoleRepo) addRole(r *models.Role) {
	f.byID[r.ID] = r
	f.bySlug[r.Slug] = r
}

func (f *fakeRoleRepo) CreateRole(_ context.Context, r *models.Role) error {
	if f.createErr != nil {
		return f.createErr
	}
	if _, exists := f.bySlug[r.Slug]; exists {
		return repository.ErrRoleSlugExists
	}
	f.addRole(r)
	return nil
}

func (f *fakeRoleRepo) GetRoleByID(_ context.Context, id uuid.UUID) (*models.Role, error) {
	if f.getByIDErr != nil {
		return nil, f.getByIDErr
	}
	r, ok := f.byID[id]
	if !ok {
		return nil, repository.ErrRoleNotFound
	}
	return r, nil
}

func (f *fakeRoleRepo) GetRoleBySlug(_ context.Context, slug string) (*models.Role, error) {
	if f.getBySlugErr != nil {
		return nil, f.getBySlugErr
	}
	r, ok := f.bySlug[slug]
	if !ok {
		return nil, repository.ErrRoleNotFound
	}
	return r, nil
}

func (f *fakeRoleRepo) GetRoles(_ context.Context, _ params.PaginationConditions) ([]models.Role, int64, error) {
	out := make([]models.Role, 0, len(f.byID))
	for _, r := range f.byID {
		out = append(out, *r)
	}
	return out, int64(len(out)), nil
}

func (f *fakeRoleRepo) UpdateRole(_ context.Context, r *models.Role) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	if _, ok := f.byID[r.ID]; !ok {
		return repository.ErrRoleNotFound
	}
	f.byID[r.ID] = r
	f.bySlug[r.Slug] = r
	return nil
}

func (f *fakeRoleRepo) SetRoleEnabled(_ context.Context, id uuid.UUID, enabled bool) error {
	if f.enabledErr != nil {
		return f.enabledErr
	}
	r, ok := f.byID[id]
	if !ok {
		return repository.ErrRoleNotFound
	}
	r.Enabled = enabled
	return nil
}

func (f *fakeRoleRepo) DeleteRole(_ context.Context, id uuid.UUID) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	r, ok := f.byID[id]
	if !ok {
		return repository.ErrRoleNotFound
	}
	delete(f.byID, id)
	delete(f.bySlug, r.Slug)
	return nil
}

type fakePermissionRepo struct {
	byKey map[string]*models.Permission
}

func newFakePermissionRepo() *fakePermissionRepo {
	return &fakePermissionRepo{byKey: map[string]*models.Permission{}}
}

func (f *fakePermissionRepo) UpsertMany(_ context.Context, _ []repository.PermissionSeed) error {
	return nil
}

func (f *fakePermissionRepo) GetPermissionByResourceAction(_ context.Context, resource, action string) (*models.Permission, error) {
	if p, ok := f.byKey[resource+":"+action]; ok {
		return p, nil
	}
	return nil, repository.ErrPermissionNotFound
}

func (f *fakePermissionRepo) GetPermissions(_ context.Context, _ params.PaginationConditions) ([]models.Permission, int64, error) {
	out := make([]models.Permission, 0, len(f.byKey))
	for _, p := range f.byKey {
		out = append(out, *p)
	}
	return out, int64(len(out)), nil
}

func (f *fakePermissionRepo) GetPermissionsByIDs(_ context.Context, _ []uuid.UUID) ([]models.Permission, error) {
	out := make([]models.Permission, 0, len(f.byKey))
	for _, p := range f.byKey {
		out = append(out, *p)
	}
	return out, nil
}

func (f *fakePermissionRepo) addPermission(resource, action string) *models.Permission {
	p := &models.Permission{
		BaseModel: models.NewBaseModel(),
		Resource:  resource,
		Action:    action,
	}
	f.byKey[resource+":"+action] = p
	return p
}

type fakeRolePermissionRepo struct {
	byRole map[uuid.UUID][]uuid.UUID
}

func newFakeRolePermissionRepo() *fakeRolePermissionRepo {
	return &fakeRolePermissionRepo{byRole: map[uuid.UUID][]uuid.UUID{}}
}

func (f *fakeRolePermissionRepo) ReplaceRolePermissions(_ context.Context, roleID uuid.UUID, permissionIDs []uuid.UUID) error {
	f.byRole[roleID] = append([]uuid.UUID(nil), permissionIDs...)
	return nil
}

func (f *fakeRolePermissionRepo) GetPermissionsByRoleIDs(_ context.Context, _ []uuid.UUID) ([]models.Permission, error) {
	return nil, nil
}

func (f *fakeRolePermissionRepo) GetPermissionIDsByRoleID(_ context.Context, roleID uuid.UUID) ([]uuid.UUID, error) {
	return f.byRole[roleID], nil
}

type fakeUserRoleRepoForRole struct {
	usersByRole map[uuid.UUID][]uuid.UUID
	assigned    map[uuid.UUID]map[uuid.UUID]struct{}
	assignErr   error
	revokeErr   error
}

func newFakeUserRoleRepoForRole() *fakeUserRoleRepoForRole {
	return &fakeUserRoleRepoForRole{
		usersByRole: map[uuid.UUID][]uuid.UUID{},
		assigned:    map[uuid.UUID]map[uuid.UUID]struct{}{},
	}
}

func (f *fakeUserRoleRepoForRole) AssignRole(_ context.Context, ur *models.UserRole) error {
	if f.assignErr != nil {
		return f.assignErr
	}
	if _, ok := f.assigned[ur.UserID]; !ok {
		f.assigned[ur.UserID] = map[uuid.UUID]struct{}{}
	}
	if _, dup := f.assigned[ur.UserID][ur.RoleID]; dup {
		return repository.ErrUserRoleExists
	}
	f.assigned[ur.UserID][ur.RoleID] = struct{}{}
	f.usersByRole[ur.RoleID] = append(f.usersByRole[ur.RoleID], ur.UserID)
	return nil
}

func (f *fakeUserRoleRepoForRole) RevokeRole(_ context.Context, userID, roleID uuid.UUID) error {
	if f.revokeErr != nil {
		return f.revokeErr
	}
	if _, ok := f.assigned[userID][roleID]; !ok {
		return repository.ErrUserRoleNotFound
	}
	delete(f.assigned[userID], roleID)
	return nil
}

func (f *fakeUserRoleRepoForRole) GetRolesByUserID(_ context.Context, _ uuid.UUID) ([]models.Role, error) {
	return nil, nil
}

func (f *fakeUserRoleRepoForRole) GetEnabledRoleSlugsByUserID(_ context.Context, _ uuid.UUID) ([]string, error) {
	return nil, nil
}

func (f *fakeUserRoleRepoForRole) GetEnabledRoleIDsByUserID(_ context.Context, _ uuid.UUID) ([]uuid.UUID, error) {
	return nil, nil
}

func (f *fakeUserRoleRepoForRole) GetUserIDsByRoleID(_ context.Context, roleID uuid.UUID) ([]uuid.UUID, error) {
	return f.usersByRole[roleID], nil
}

// fakeAppConfigService satisfies AppConfigService for RoleService's
// ApplyConfigToggles. Only GetAppConfigByKey is exercised here.
type fakeAppConfigForRole struct {
	values map[string]string
}

func (f *fakeAppConfigForRole) GetAllAppConfigs(_ context.Context) (*params.ListAppConfigsResponse, error) {
	return nil, nil
}
func (f *fakeAppConfigForRole) GetAppConfigByKey(_ context.Context, key string) (string, error) {
	if v, ok := f.values[key]; ok {
		return v, nil
	}
	return "", errors.New("not found")
}
func (f *fakeAppConfigForRole) SetAppConfig(_ context.Context, _, _ string) error { return nil }
func (f *fakeAppConfigForRole) SyncFromEnv(_ context.Context) error               { return nil }

// ── helpers ──────────────────────────────────────────────────────────────────

type roleDeps struct {
	roles *fakeRoleRepo
	perms *fakePermissionRepo
	rp    *fakeRolePermissionRepo
	ur    *fakeUserRoleRepoForRole
	users *fakeUserRepo
	cfg   *fakeAppConfigForRole
	cache service.PermissionCache
}

func newRoleDeps() *roleDeps {
	return &roleDeps{
		roles: newFakeRoleRepo(),
		perms: newFakePermissionRepo(),
		rp:    newFakeRolePermissionRepo(),
		ur:    newFakeUserRoleRepoForRole(),
		users: &fakeUserRepo{},
		cfg:   &fakeAppConfigForRole{values: map[string]string{}},
		cache: service.NewInMemoryPermissionCache(0), // 0 TTL → entries always considered expired; fine for invalidation-only tests
	}
}

func (d *roleDeps) build() service.RoleService {
	return service.NewRoleService(d.roles, d.rp, d.ur, d.perms, d.users, d.cfg, d.cache)
}

// ── tests ────────────────────────────────────────────────────────────────────

func TestRoleService_CreateRole_Success(t *testing.T) {
	d := newRoleDeps()
	d.perms.addPermission("users", "list")

	resp, err := d.build().CreateRole(context.Background(), &params.CreateRoleRequest{
		Slug:        "Editor",
		Name:        "Editor",
		Permissions: []string{"users:list"},
	})

	require.NoError(t, err)
	assert.Equal(t, "editor", resp.Slug, "slug should be normalised to lowercase")
	assert.False(t, resp.IsSystem)
	assert.True(t, resp.Enabled)
	assert.Len(t, resp.Permissions, 1)
}

func TestRoleService_CreateRole_DuplicateSlug(t *testing.T) {
	d := newRoleDeps()
	d.roles.addRole(&models.Role{
		BaseModel: models.NewBaseModel(),
		Slug:      "editor",
		Name:      "Editor",
	})

	_, err := d.build().CreateRole(context.Background(), &params.CreateRoleRequest{
		Slug: "editor",
		Name: "Editor",
	})

	require.ErrorIs(t, err, repository.ErrRoleSlugExists)
}

func TestRoleService_CreateRole_UnknownPermission(t *testing.T) {
	d := newRoleDeps()

	_, err := d.build().CreateRole(context.Background(), &params.CreateRoleRequest{
		Slug:        "editor",
		Name:        "Editor",
		Permissions: []string{"nonexistent:perm"},
	})

	require.ErrorIs(t, err, service.ErrUnknownPermission)
}

func TestRoleService_DeleteRole_BlockedOnSystemRole(t *testing.T) {
	d := newRoleDeps()
	systemRole := &models.Role{
		BaseModel: models.NewBaseModel(),
		Slug:      models.RoleSlugSuperAdmin,
		Name:      "SuperAdmin",
		IsSystem:  true,
		Enabled:   true,
	}
	d.roles.addRole(systemRole)

	err := d.build().DeleteRole(context.Background(), systemRole.ID.String())

	require.ErrorIs(t, err, service.ErrCannotModifySystemRole)
}

func TestRoleService_UpdateRole_BlockedOnSystemRole(t *testing.T) {
	d := newRoleDeps()
	systemRole := &models.Role{
		BaseModel: models.NewBaseModel(),
		Slug:      models.RoleSlugUser,
		Name:      "User",
		IsSystem:  true,
		Enabled:   true,
	}
	d.roles.addRole(systemRole)

	newName := "Renamed"
	_, err := d.build().UpdateRole(context.Background(), systemRole.ID.String(), &params.UpdateRoleRequest{
		Name: &newName,
	})

	require.ErrorIs(t, err, service.ErrCannotModifySystemRole)
}

func TestRoleService_DisableRole_BlockedOnDefaultUserRole(t *testing.T) {
	d := newRoleDeps()
	userRole := &models.Role{
		BaseModel: models.NewBaseModel(),
		Slug:      models.RoleSlugUser,
		Name:      "User",
		IsSystem:  true,
		Enabled:   true,
	}
	d.roles.addRole(userRole)

	err := d.build().DisableRole(context.Background(), userRole.ID.String())

	require.ErrorIs(t, err, service.ErrCannotDisableDefaultRole)
}

func TestRoleService_AssignDefaultRole_FirstUserGetsSuperAdmin(t *testing.T) {
	d := newRoleDeps()
	superAdmin := &models.Role{
		BaseModel: models.NewBaseModel(),
		Slug:      models.RoleSlugSuperAdmin,
		Name:      "Super Admin",
		IsSystem:  true,
		Enabled:   true,
	}
	d.roles.addRole(superAdmin)
	d.users.count = 1 // CreateUser already inserted; this is the very first signup
	uid := uuid.New()

	err := d.build().AssignDefaultRole(context.Background(), uid)

	require.NoError(t, err)
	_, ok := d.ur.assigned[uid][superAdmin.ID]
	assert.True(t, ok, "first user should be assigned SuperAdmin")
}

func TestRoleService_AssignDefaultRole_SubsequentUsersGetMerchant(t *testing.T) {
	d := newRoleDeps()
	merchant := &models.Role{
		BaseModel: models.NewBaseModel(),
		Slug:      models.RoleSlugMerchant,
		Name:      "Merchant",
		IsSystem:  true,
		Enabled:   true,
	}
	d.roles.addRole(merchant)
	d.users.count = 5 // existing users in the system
	uid := uuid.New()

	err := d.build().AssignDefaultRole(context.Background(), uid)

	require.NoError(t, err)
	_, ok := d.ur.assigned[uid][merchant.ID]
	assert.True(t, ok, "subsequent users should be assigned Merchant")
}

func TestRoleService_SeedSystemRoles_CreatesAllFourIdempotently(t *testing.T) {
	d := newRoleDeps()
	// Every permission referenced by the seeded role bindings must exist.
	for _, p := range []struct{ res, act string }{
		{"users", "list"}, {"users", "read"}, {"users", "update"},
		{"roles", "list"}, {"roles", "edit"},
		{"permissions", "list"},
		{"reports", "view"},
		{"activities", "list"},
	} {
		d.perms.addPermission(p.res, p.act)
	}
	svc := d.build()

	// First run — creates all four.
	require.NoError(t, svc.SeedSystemRoles(context.Background()))
	for _, slug := range []string{
		models.RoleSlugSuperAdmin,
		models.RoleSlugAdmin,
		models.RoleSlugMerchant,
		models.RoleSlugUser,
	} {
		_, err := d.roles.GetRoleBySlug(context.Background(), slug)
		require.NoError(t, err, "expected slug %s to be seeded", slug)
	}

	// Second run — must be a no-op.
	require.NoError(t, svc.SeedSystemRoles(context.Background()))
	assert.Len(t, d.roles.byID, 4, "must remain exactly 4 roles after re-seed")
}

func TestRoleService_ApplyConfigToggles_DisablesByConfig(t *testing.T) {
	d := newRoleDeps()
	editor := &models.Role{
		BaseModel: models.NewBaseModel(),
		Slug:      "editor",
		Name:      "Editor",
		Enabled:   true,
	}
	d.roles.addRole(editor)
	d.cfg.values["role.editor.enabled"] = "false"

	require.NoError(t, d.build().ApplyConfigToggles(context.Background()))

	got, _ := d.roles.GetRoleByID(context.Background(), editor.ID)
	assert.False(t, got.Enabled, "editor role should have been disabled by config")
}

func TestRoleService_ApplyConfigToggles_NeverDisablesUserRole(t *testing.T) {
	d := newRoleDeps()
	userRole := &models.Role{
		BaseModel: models.NewBaseModel(),
		Slug:      models.RoleSlugUser,
		Name:      "User",
		IsSystem:  true,
		Enabled:   true,
	}
	d.roles.addRole(userRole)
	d.cfg.values["role.user.enabled"] = "false" // attempt to disable

	require.NoError(t, d.build().ApplyConfigToggles(context.Background()))

	got, _ := d.roles.GetRoleByID(context.Background(), userRole.ID)
	assert.True(t, got.Enabled, "default User role must NOT be disabled via config")
}
