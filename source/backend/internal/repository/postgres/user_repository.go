package postgres

import (
	"context"
	"fmt"

	"management-app/backend/internal/domain"

	"github.com/jmoiron/sqlx"
)

// UserRepository usersテーブルのデータ操作を担当します。
type UserRepository struct {
	db *sqlx.DB
}

// NewUserRepository UserRepositoryを生成します。
func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

// FindAll ユーザー一覧を取得します。
func (r *UserRepository) FindAll(ctx context.Context) ([]domain.User, error) {
	const query = `
		SELECT
			key,
			id,
			password,
			name,
			name_kana,
			email,
			comments,
			active_status,
			create_date_time,
			create_user_key,
			update_date_time,
			update_user_key
		FROM users
		ORDER BY key
	`

	users := make([]domain.User, 0)

	if err := r.db.SelectContext(ctx, &users, query); err != nil {
		return nil, fmt.Errorf("ユーザー一覧の取得に失敗しました: %w", err)
	}

	return users, nil
}
