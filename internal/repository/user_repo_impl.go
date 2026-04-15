package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const pgUniqueViolation = "23505"

type userRepoImpl struct {
	db *pgxpool.Pool
}

// NewUserRepo returns a UserRepo backed by the given connection pool.
func NewUserRepo(db *pgxpool.Pool) UserRepo {
	return &userRepoImpl{db: db}
}

func (r *userRepoImpl) CreateUser(ctx context.Context, user *models.User) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO users (
			id, first_name, last_name, email, password_hash,
			status, email_status,
			phone, phone_verified, metadata,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7,
			$8, $9, $10,
			NOW(), NOW()
		)`,
		user.ID, user.FirstName, user.LastName, user.Email, user.PasswordHash,
		user.Status, user.EmailStatus,
		user.Phone, user.PhoneVerified, user.Metadata,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
			return ErrEmailAlreadyExists
		}
		logger.Log.Errorf("userRepoImpl -> CreateUser: %v", err)
		return fmt.Errorf("userRepoImpl -> CreateUser: %w", err)
	}
	return nil
}

func (r *userRepoImpl) GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var u models.User
	err := r.db.QueryRow(ctx, `
		SELECT id, first_name, last_name, email, password_hash,
		       status, email_status,
		       phone, phone_verified, last_login_at,
		       failed_login_attempts, locked_until, metadata,
		       deleted_at, created_at, updated_at
		FROM users
		WHERE id = $1 AND deleted_at IS NULL
	`, id).Scan(
		&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.PasswordHash,
		&u.Status, &u.EmailStatus,
		&u.Phone, &u.PhoneVerified, &u.LastLoginAt,
		&u.FailedLoginAttempts, &u.LockedUntil, &u.Metadata,
		&u.DeletedAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		logger.Log.Errorf("userRepoImpl -> GetUserByID: %v", err)
		return nil, fmt.Errorf("userRepoImpl -> GetUserByID: %w", err)
	}
	return &u, nil
}

func (r *userRepoImpl) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	var u models.User
	err := r.db.QueryRow(ctx, `
		SELECT id, first_name, last_name, email, password_hash,
		       status, email_status,
		       phone, phone_verified, last_login_at,
		       failed_login_attempts, locked_until, metadata,
		       deleted_at, created_at, updated_at
		FROM users
		WHERE email = $1 AND deleted_at IS NULL
	`, email).Scan(
		&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.PasswordHash,
		&u.Status, &u.EmailStatus,
		&u.Phone, &u.PhoneVerified, &u.LastLoginAt,
		&u.FailedLoginAttempts, &u.LockedUntil, &u.Metadata,
		&u.DeletedAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		logger.Log.Errorf("userRepoImpl -> GetUserByEmail: %v", err)
		return nil, fmt.Errorf("userRepoImpl -> GetUserByEmail: %w", err)
	}
	return &u, nil
}

// userAllowedColumns declares which user columns participate in filter / sort grammar.
// Adding a new filterable column = append to the relevant slice here.
var userAllowedColumns = params.AllowedColumns{
	Sortable:   []string{"updated_at", "created_at", "email", "first_name", "last_name", "status"},
	Searchable: []string{"email", "first_name", "last_name", "phone", "status"},
	DateRange:  []string{"created_at", "updated_at", "last_login_at"},
}

func (r *userRepoImpl) GetUsers(ctx context.Context, p params.PaginationConditions) ([]models.User, int64, error) {
	ap := p.Apply(userAllowedColumns)
	where := ap.WhereSQL("deleted_at IS NULL")

	var total int64
	if err := r.db.QueryRow(ctx,
		fmt.Sprintf("SELECT COUNT(*) FROM users WHERE %s", where),
		ap.FilterArgs...,
	).Scan(&total); err != nil {
		logger.Log.Errorf("userRepoImpl -> GetUsers: count query failed: %v", err)
		return nil, 0, fmt.Errorf("userRepoImpl -> GetUsers: %w", err)
	}

	tail, tailArgs := ap.TailSQL(0)
	dataArgs := append(append([]any{}, ap.FilterArgs...), tailArgs...)

	rows, err := r.db.Query(ctx, fmt.Sprintf(`
		SELECT id, first_name, last_name, email, password_hash,
		       status, email_status,
		       phone, phone_verified, last_login_at,
		       failed_login_attempts, locked_until, metadata,
		       deleted_at, created_at, updated_at
		FROM users
		WHERE %s %s
	`, where, tail), dataArgs...)
	if err != nil {
		logger.Log.Errorf("userRepoImpl -> GetUsers: query failed: %v", err)
		return nil, 0, fmt.Errorf("userRepoImpl -> GetUsers: %w", err)
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(
			&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.PasswordHash,
			&u.Status, &u.EmailStatus,
			&u.Phone, &u.PhoneVerified, &u.LastLoginAt,
			&u.FailedLoginAttempts, &u.LockedUntil, &u.Metadata,
			&u.DeletedAt, &u.CreatedAt, &u.UpdatedAt,
		); err != nil {
			logger.Log.Errorf("userRepoImpl -> GetUsers: scan failed: %v", err)
			return nil, 0, fmt.Errorf("userRepoImpl -> GetUsers: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		logger.Log.Errorf("userRepoImpl -> GetUsers: rows error: %v", err)
		return nil, 0, fmt.Errorf("userRepoImpl -> GetUsers: %w", err)
	}
	return users, total, nil
}

func (r *userRepoImpl) UpdateUser(ctx context.Context, user *models.User) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE users
		SET first_name = $2, last_name = $3, phone = $4, updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`, user.ID, user.FirstName, user.LastName, user.Phone)
	if err != nil {
		logger.Log.Errorf("userRepoImpl -> UpdateUser: %v", err)
		return fmt.Errorf("userRepoImpl -> UpdateUser: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *userRepoImpl) SoftDeleteUser(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE users
		SET deleted_at = NOW(), status = 'deleted', updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`, id)
	if err != nil {
		logger.Log.Errorf("userRepoImpl -> SoftDeleteUser: %v", err)
		return fmt.Errorf("userRepoImpl -> SoftDeleteUser: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *userRepoImpl) UpdateLoginSuccess(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users
		SET last_login_at = NOW(), failed_login_attempts = 0, updated_at = NOW()
		WHERE id = $1
	`, id)
	if err != nil {
		logger.Log.Errorf("userRepoImpl -> UpdateLoginSuccess: %v", err)
		return fmt.Errorf("userRepoImpl -> UpdateLoginSuccess: %w", err)
	}
	return nil
}

func (r *userRepoImpl) IncrementFailedLoginAttempts(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users
		SET failed_login_attempts = failed_login_attempts + 1, updated_at = NOW()
		WHERE id = $1
	`, id)
	if err != nil {
		logger.Log.Errorf("userRepoImpl -> IncrementFailedLoginAttempts: %v", err)
		return fmt.Errorf("userRepoImpl -> IncrementFailedLoginAttempts: %w", err)
	}
	return nil
}

func (r *userRepoImpl) CountUsers(ctx context.Context) (int64, error) {
	var n int64
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE deleted_at IS NULL`).Scan(&n); err != nil {
		logger.Log.Errorf("userRepoImpl -> CountUsers: %v", err)
		return 0, fmt.Errorf("userRepoImpl -> CountUsers: %w", err)
	}
	return n, nil
}

func (r *userRepoImpl) VerifyUserEmail(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE users
		SET email_status = 'verified', updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`, id)
	if err != nil {
		logger.Log.Errorf("userRepoImpl -> VerifyUserEmail: %v", err)
		return fmt.Errorf("userRepoImpl -> VerifyUserEmail: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *userRepoImpl) UpdatePasswordHash(ctx context.Context, id uuid.UUID, passwordHash string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE users
		SET password_hash = $2, updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`, id, passwordHash)
	if err != nil {
		logger.Log.Errorf("userRepoImpl -> UpdatePasswordHash: %v", err)
		return fmt.Errorf("userRepoImpl -> UpdatePasswordHash: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}
