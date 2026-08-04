package domain

import "time"

// User ユーザー情報
type User struct {
	Key            int64     `db:"key"`
	ID             string    `db:"id"`
	Password       string    `db:"password"`
	Name           string    `db:"name"`
	NameKana       *string   `db:"name_kana"`
	Email          string    `db:"email"`
	Comments       *string   `db:"comments"`
	ActiveStatus   int16     `db:"active_status"`
	CreateDateTime time.Time `db:"create_date_time"`
	CreateUserKey  *int64    `db:"create_user_key"`
	UpdateDateTime time.Time `db:"update_date_time"`
	UpdateUserKey  *int64    `db:"update_user_key"`
}
