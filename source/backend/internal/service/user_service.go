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
