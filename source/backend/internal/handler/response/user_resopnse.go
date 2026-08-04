package response

import "time"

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
