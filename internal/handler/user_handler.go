package handler

import (
	"errors"

	"gin-learning-api/internal/domain"
	"gin-learning-api/internal/response"
	"gin-learning-api/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service *service.UserService
}

func NewUserHandler(s *service.UserService) *UserHandler {
	return &UserHandler{service: s}
}

type userRequest struct {
	Name  string `json:"name" binding:"required,min=2,max=100"`
	Email string `json:"email" binding:"required,email, max=255"`
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req userRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, "Invalid request body", http.StatusBadRequest)
		return
	}
	user, err := h.service.CreateUser(req.Name, req.Email)
	if err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			response.ErrorResponse(c, "Invalid user input", http.StatusBadRequest)
			return
		}
		response.InternalServerErrorResponse(c, "Failed to create user")
		return
	}
	response.SuccessResponse(c, "User created successfully", user, http.StatusCreated)

}
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	users, err := h.service.FindAllUsers()
	if err != nil {
		response.InternalServerErrorResponse(c, "Failed to fetch users")
		return

	}
	response.SuccessResponse(c, "Users fetched succussfully", users, http.StatusOK)

}
func (h *UserHandler) GetUserByID(c *gin.Context) {
	id, ok := parseUserID(c)
	if !ok {
		response.ErrorResponse(c, "Invalid user ID", http.StatusBadRequest)
		return
	}
	user, err := h.service.FindUserByID(id)
	if errors.Is(err, service.ErrUserNotFound) || (err == nil && user == nil) {
		response.ErrorResponse(c, "User not found", http.StatusNotFound)
		return

	}
	if err != nil {
		response.InternalServerErrorResponse(c, "Failed to fetch user")
		return
	}
	response.SuccessResponse(c, "User fetched successfully", user, http.StatusOK)
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, ok := parseUserID(c)
	if !ok {
		response.ErrorResponse(c, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var req userRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, "Invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.service.UpdateUser(&domain.User{
		ID:    id,
		Name:  req.Name,
		Email: req.Email,
	})
	if err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			response.ErrorResponse(c, "Invalid user input", http.StatusBadRequest)
			return
		}
		if errors.Is(err, service.ErrUserNotFound) {
			response.ErrorResponse(c, "User not found", http.StatusNotFound)
			return
		}
		response.InternalServerErrorResponse(c, "Failed to update user")
		return
	}
	response.SuccessResponse(c, "User updated successfully", user, http.StatusOK)
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, ok := parseUserID(c)
	if !ok {
		response.ErrorResponse(c, "Invalid user ID", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteUser(id); err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			response.ErrorResponse(c, "User not found", http.StatusNotFound)
			return
		}
		response.InternalServerErrorResponse(c, "Failed to delete user")
		return
	}
	response.SuccessResponse(c, "User deleted successfully", nil, http.StatusOK)
}

func parseUserID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		return 0, false
	}
	return uint(id), true
}
