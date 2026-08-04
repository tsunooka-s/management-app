package service

import (
	"context"

	"management-app/backend/internal/domain"
	"management-app/backend/internal/repository/postgres"
)

// UserService ユーザーに関する業務ロジックを提供します。
type UserService struct {
	userRepository *postgres.UserRepository
}

// NewUserService UserServiceを生成します。
func NewUserService(userRepository *postgres.UserRepository) *UserService {
	return &UserService{
		userRepository: userRepository,
	}
}

// FindAll ユーザー一覧を取得します。
func (s *UserService) FindAll(ctx context.Context) ([]domain.User, error) {
	return s.userRepository.FindAll(ctx)
}

// FindByKey ユーザーキーを指定して1件取得します。
func (s *UserService) FindByKey(
	ctx context.Context,
	key int64,
) (*domain.User, error) {
	return s.userRepository.FindByKey(ctx, key)
}

// Create ユーザーを登録します。
func (s *UserService) Create(
	ctx context.Context,
	user *domain.User,
) (*domain.User, error) {
	if user.ActiveStatus == 0 {
		user.ActiveStatus = 1
	}

	return s.userRepository.Create(ctx, user)
}

// Update ユーザー情報を更新します。
func (s *UserService) Update(
	ctx context.Context,
	user *domain.User,
) (*domain.User, error) {
	return s.userRepository.Update(ctx, user)
}

// Delete ユーザーを論理削除します。
func (s *UserService) Delete(
	ctx context.Context,
	key int64,
) error {
	return s.userRepository.Delete(ctx, key)
}
