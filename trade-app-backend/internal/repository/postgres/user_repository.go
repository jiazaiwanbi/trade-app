package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	authdomain "github.com/jiazaiwanbi/second-hand-platform/internal/domain/auth"
	userdomain "github.com/jiazaiwanbi/second-hand-platform/internal/domain/user"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) Create(ctx context.Context, user userdomain.User) (userdomain.User, error) {
	query := `
		INSERT INTO users (email, password_hash, nickname, bio, role, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, email, password_hash, nickname, bio, role, status, created_at, updated_at
	`

	created, err := scanUser(r.pool.QueryRow(ctx, query, user.Email, user.PasswordHash, user.Nickname, user.Bio, user.Role, user.Status))
	if err != nil {
		if isUniqueViolation(err) {
			return userdomain.User{}, authdomain.ErrEmailAlreadyExists
		}
		return userdomain.User{}, fmt.Errorf("insert user: %w", err)
	}
	return created, nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (userdomain.User, error) {
	query := `
		SELECT id, email, password_hash, nickname, bio, role, status, created_at, updated_at
		FROM users
		WHERE email = $1
	`
	user, err := scanUser(r.pool.QueryRow(ctx, query, email))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return userdomain.User{}, userdomain.ErrUserNotFound
		}
		return userdomain.User{}, fmt.Errorf("find user by email: %w", err)
	}
	return user, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id int64) (userdomain.User, error) {
	query := `
		SELECT id, email, password_hash, nickname, bio, role, status, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	user, err := scanUser(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return userdomain.User{}, userdomain.ErrUserNotFound
		}
		return userdomain.User{}, fmt.Errorf("find user by id: %w", err)
	}
	return user, nil
}

func (r *UserRepository) UpdateProfile(ctx context.Context, id int64, nickname string, bio string) (userdomain.User, error) {
	query := `
		UPDATE users
		SET nickname = $2, bio = $3, updated_at = NOW()
		WHERE id = $1
		RETURNING id, email, password_hash, nickname, bio, role, status, created_at, updated_at
	`
	user, err := scanUser(r.pool.QueryRow(ctx, query, id, nickname, bio))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return userdomain.User{}, userdomain.ErrUserNotFound
		}
		return userdomain.User{}, fmt.Errorf("update profile: %w", err)
	}
	return user, nil
}

func (r *UserRepository) UpdateStatus(ctx context.Context, id int64, status userdomain.Status) (userdomain.User, error) {
	query := `
		UPDATE users
		SET status = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING id, email, password_hash, nickname, bio, role, status, created_at, updated_at
	`
	user, err := scanUser(r.pool.QueryRow(ctx, query, id, status))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return userdomain.User{}, userdomain.ErrUserNotFound
		}
		return userdomain.User{}, fmt.Errorf("update user status: %w", err)
	}
	return user, nil
}

func (r *UserRepository) List(ctx context.Context, page int, pageSize int) ([]userdomain.User, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, email, password_hash, nickname, bio, role, status, created_at, updated_at
		FROM users
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	items := make([]userdomain.User, 0)
	for rows.Next() {
		item, err := scanUser(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan user: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate users: %w", err)
	}
	return items, total, nil
}

func scanUser(row interface{ Scan(dest ...any) error }) (userdomain.User, error) {
	var user userdomain.User
	var role string
	var status string
	var createdAt time.Time
	var updatedAt time.Time
	if err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Nickname, &user.Bio, &role, &status, &createdAt, &updatedAt); err != nil {
		return userdomain.User{}, err
	}
	user.Role = userdomain.Role(role)
	user.Status = userdomain.Status(status)
	user.CreatedAt = createdAt
	user.UpdatedAt = updatedAt
	return user, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
