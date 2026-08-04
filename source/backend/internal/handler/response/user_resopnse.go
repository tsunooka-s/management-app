package response

import (
	"time"

	"management-app/backend/internal/domain"
)

// UserResponse ユーザー情報のレスポンスです。
type UserResponse struct {
	Key            int64     `json:"key"`
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	NameKana       *string   `json:"name_kana"`
	Email          string    `json:"email"`
	Comments       *string   `json:"comments"`
	ActiveStatus   int16     `json:"active_status"`
	CreateDateTime time.Time `json:"create_date_time"`
	CreateUserKey  *int64    `json:"create_user_key"`
	UpdateDateTime time.Time `json:"update_date_time"`
	UpdateUserKey  *int64    `json:"update_user_key"`
}

// NewUserResponse EntityをレスポンスDTOへ変換します。
func NewUserResponse(user domain.User) UserResponse {
	return UserResponse{
		Key:            user.Key,
		ID:             user.ID,
		Name:           user.Name,
		NameKana:       user.NameKana,
		Email:          user.Email,
		Comments:       user.Comments,
		ActiveStatus:   user.ActiveStatus,
		CreateDateTime: user.CreateDateTime,
		CreateUserKey:  user.CreateUserKey,
		UpdateDateTime: user.UpdateDateTime,
		UpdateUserKey:  user.UpdateUserKey,
	}
}

// NewUserResponses Entity一覧をレスポンスDTO一覧へ変換します。
func NewUserResponses(users []domain.User) []UserResponse {
	responses := make([]UserResponse, 0, len(users))

	for _, user := range users {
		responses = append(responses, NewUserResponse(user))
	}

	return responses
}
