package handler

import (
	"database/sql"
	"errors"
	"log"
	"net/http"

	"management-app/backend/internal/domain"
	"management-app/backend/internal/handler/request"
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

// FindAll ユーザー一覧を返します。
func (h *UserHandler) FindAll(c *gin.Context) {
	users, err := h.userService.FindAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "ユーザー一覧の取得に失敗しました",
		})
		return
	}

	c.JSON(http.StatusOK, response.NewUserResponses(users))
}

// FindByKey ユーザーキーを指定して1件返します。
func (h *UserHandler) FindByKey(c *gin.Context) {
	var uri request.UserKeyRequest

	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "ユーザーキーが不正です",
		})
		return
	}

	user, err := h.userService.FindByKey(c.Request.Context(), uri.Key)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "ユーザーが存在しません",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "ユーザー情報の取得に失敗しました",
		})
		return
	}

	c.JSON(http.StatusOK, response.NewUserResponse(*user))
}

// Create ユーザーを登録します。
func (h *UserHandler) Create(c *gin.Context) {
	var req request.CreateUserRequest

	// リクエストJSONを取得
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("ユーザー登録リクエストエラー: %v", err)

		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	// 有効状態の初期値を設定
	activeStatus := int16(1)
	if req.ActiveStatus != nil {
		activeStatus = *req.ActiveStatus
	}

	// ドメインモデルを生成
	user := &domain.User{
		ID:            req.ID,
		Password:      req.Password,
		Name:          req.Name,
		NameKana:      req.NameKana,
		Email:         req.Email,
		Comments:      req.Comments,
		ActiveStatus:  activeStatus,
		CreateUserKey: req.CreateUserKey,
	}

	// ユーザーを登録
	createdUser, err := h.userService.Create(c.Request.Context(), user)
	if err != nil {
		log.Printf("ユーザー登録エラー: %v", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	// 登録したユーザーを返却
	c.JSON(http.StatusCreated, response.NewUserResponse(*createdUser))
}

// Update ユーザー情報を更新します。
func (h *UserHandler) Update(c *gin.Context) {
	var uri request.UserKeyRequest
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "ユーザーキーが不正です",
		})
		return
	}

	var req request.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "リクエスト内容が不正です",
		})
		return
	}

	user := &domain.User{
		Key:           uri.Key,
		Password:      req.Password,
		Name:          req.Name,
		NameKana:      req.NameKana,
		Email:         req.Email,
		Comments:      req.Comments,
		ActiveStatus:  req.ActiveStatus,
		UpdateUserKey: req.UpdateUserKey,
	}

	updatedUser, err := h.userService.Update(c.Request.Context(), user)
	if err != nil {
		log.Printf("ユーザー更新エラー: %+v", err)

		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "ユーザーが存在しません",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "ユーザー情報の更新に失敗しました",
		})
		return
	}

	c.JSON(http.StatusOK, response.NewUserResponse(*updatedUser))
}

// Delete ユーザーを論理削除します。
func (h *UserHandler) Delete(c *gin.Context) {
	var uri request.UserKeyRequest

	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "ユーザーキーが不正です",
		})
		return
	}

	if err := h.userService.Delete(c.Request.Context(), uri.Key); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "ユーザーが存在しません",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "ユーザーの削除に失敗しました",
		})
		return
	}

	c.Status(http.StatusNoContent)
}
