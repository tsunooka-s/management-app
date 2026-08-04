package postgres

import (
	"context"
	"database/sql"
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

// FindAll 有効なユーザー一覧を取得します。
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
		WHERE active_status = 1
		ORDER BY key
	`

	users := make([]domain.User, 0)

	if err := r.db.SelectContext(ctx, &users, query); err != nil {
		return nil, fmt.Errorf("ユーザー一覧の取得に失敗しました: %w", err)
	}

	return users, nil
}

// FindByKey ユーザーキーを指定して有効なユーザーを1件取得します。
func (r *UserRepository) FindByKey(
	ctx context.Context,
	key int64,
) (*domain.User, error) {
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
		WHERE key = $1
		  AND active_status = 1
	`

	var user domain.User

	if err := r.db.GetContext(ctx, &user, query, key); err != nil {
		return nil, fmt.Errorf("ユーザー情報の取得に失敗しました: %w", err)
	}

	return &user, nil
}

// Create ユーザーを登録します。
func (r *UserRepository) Create(
	ctx context.Context,
	user *domain.User,
) (*domain.User, error) {
	const query = `
		INSERT INTO users (
			id,
			password,
			name,
			name_kana,
			email,
			comments,
			active_status,
			create_user_key,
			update_user_key
		)
		VALUES (
			$1,
			$2,
			$3,
			$4,
			$5,
			$6,
			$7,
			$8,
			$8
		)
		RETURNING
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
	`

	var createdUser domain.User

	if err := r.db.GetContext(
		ctx,
		&createdUser,
		query,
		user.ID,
		user.Password,
		user.Name,
		user.NameKana,
		user.Email,
		user.Comments,
		user.ActiveStatus,
		user.CreateUserKey,
	); err != nil {
		return nil, fmt.Errorf("ユーザーの登録に失敗しました: %w", err)
	}

	return &createdUser, nil
}

// Update ユーザー情報を更新します。
// IDは更新対象に含めません。
func (r *UserRepository) Update(
	ctx context.Context,
	user *domain.User,
) (*domain.User, error) {
	const query = `
		UPDATE users
		SET
			password = $2,
			name = $3,
			name_kana = $4,
			email = $5,
			comments = $6,
			active_status = $7,
			update_date_time = CURRENT_TIMESTAMP,
			update_user_key = $8
		WHERE key = $1
		RETURNING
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
	`

	var updatedUser domain.User

	if err := r.db.GetContext(
		ctx,
		&updatedUser,
		query,
		user.Key,
		user.Password,
		user.Name,
		user.NameKana,
		user.Email,
		user.Comments,
		user.ActiveStatus,
		user.UpdateUserKey,
	); err != nil {
		return nil, fmt.Errorf("ユーザー情報の更新に失敗しました: %w", err)
	}

	return &updatedUser, nil
}

// Delete ユーザーを論理削除します。
func (r *UserRepository) Delete(
	ctx context.Context,
	key int64,
) error {
	const query = `
		UPDATE users
		SET
			active_status = 0,
			update_date_time = CURRENT_TIMESTAMP
		WHERE key = $1
		  AND active_status = 1
	`

	result, err := r.db.ExecContext(ctx, query, key)
	if err != nil {
		return fmt.Errorf("ユーザーの削除に失敗しました: %w", err)
	}

	affectedRows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("更新件数の取得に失敗しました: %w", err)
	}

	if affectedRows == 0 {
		return fmt.Errorf("ユーザーが存在しません: %w", sql.ErrNoRows)
	}

	return nil
}
