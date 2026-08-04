package request

// UserKeyRequest URLからユーザーキーを受け取ります。
type UserKeyRequest struct {
	Key int64 `uri:"key" binding:"required,gt=0"`
}

// CreateUserRequest ユーザー登録リクエストです。
type CreateUserRequest struct {
	ID            string  `json:"id" binding:"required,max=20"`
	Password      string  `json:"password" binding:"required,max=255"`
	Name          string  `json:"name" binding:"required,max=100"`
	NameKana      *string `json:"name_kana" binding:"omitempty,max=100"`
	Email         string  `json:"email" binding:"required,email,max=255"`
	Comments      *string `json:"comments" binding:"omitempty,max=300"`
	ActiveStatus  *int16  `json:"active_status" binding:"omitempty,oneof=0 1"`
	CreateUserKey *int64  `json:"create_user_key" binding:"omitempty,gt=0"`
}

// UpdateUserRequest ユーザー更新リクエストです。
type UpdateUserRequest struct {
	Password      string  `json:"password" binding:"required,max=255"`
	Name          string  `json:"name" binding:"required,max=100"`
	NameKana      *string `json:"name_kana" binding:"omitempty,max=100"`
	Email         string  `json:"email" binding:"required,email,max=255"`
	Comments      *string `json:"comments" binding:"omitempty,max=300"`
	ActiveStatus  int16   `json:"active_status" binding:"oneof=0 1"`
	UpdateUserKey *int64  `json:"update_user_key" binding:"omitempty,gt=0"`
}
