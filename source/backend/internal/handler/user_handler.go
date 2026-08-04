package handler

import (
	"net/http"

	"management-app/backend/internal/handler/response"
	"management-app/backend/internal/service"

	"github.com/gin-gonic/gin"
)

// UserHandler ユーザーAPIのHTTP処理を担当します。
type UserHandler struct {
	userService *service.UserService
}

// NewUserHandler UserHandlerを生成します。
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// FindAll ユーザー一覧をJSON形式で返します。
func (h *UserHandler) FindAll(c *gin.Context) {
	users, err := h.userService.FindAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "ユーザー一覧の取得に失敗しました",
		})
		return
	}

	responses := make([]response.UserResponse, 0, len(users))

	for _, user := range users {
		responses = append(responses, response.UserResponse{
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
		})
	}

	c.JSON(http.StatusOK, responses)
}
