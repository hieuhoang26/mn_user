package controller

import (
	"demo/config"
	"demo/dto"
	"demo/model"
	"demo/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetAllUsers godoc
// @Summary      Get list of users (with pagination)
// @Description  Get all users with optional pagination parameters
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        page   query int false "Page number" default(1)
// @Param        limit  query int false "Items per page" default(10)
// @Success      200 {object} dto.PageResponse[[]model.User]
// @Failure      400 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /user/list [get]
func GetAllUsers(c *gin.Context) {
	var paging dto.PageRequest

	if err := c.ShouldBindQuery(&paging); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set defaults if not provided
	paging.SetDefaults()

	offset := (paging.Page - 1) * paging.Limit

	var users []model.User
	var total int64

	query := config.DB.Model(&model.User{})
	// Đếm tổng record
	if err := query.Count(&total).Error; err != nil {
		dto.ErrorResponse(c, http.StatusInternalServerError, "Failed to count users", err)
		return
	}

	// Lấy danh sách user
	if err := query.Offset(offset).Limit(paging.Limit).Find(&users).Error; err != nil {
		dto.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch users", err)
		return
	}

	// Tính tổng số trang
	totalPages := (total + int64(paging.Limit) - 1) / int64(paging.Limit)

	// Generic paging response
	pagingResponse := dto.PageResponse[[]model.User]{
		Page:  paging.Page,
		Limit: paging.Limit,
		Total: totalPages,
		Items: users,
	}

	c.JSON(http.StatusOK, pagingResponse)
}

// CreateUser godoc
// @Summary      Register a new user
// @Description  Create a new user with name, email, password, etc.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body dto.UserCreateReq true "User Create Request"
// @Success      201 {object} model.User
// @Failure      400 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /auth/register [post]
func CreateUser(c *gin.Context) {
	var req dto.UserCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Hash password before saving
	hashed, err := utils.HashPassword(req.Password)
	if err != nil {
		dto.ErrorResponse(c, http.StatusInternalServerError, "Failed to hash password", err)
		return
	}

	user := model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashed,
		DOB:      req.DOB,
		Avatar:   req.Avatar,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		dto.ErrorResponse(c, http.StatusInternalServerError, "Failed to create user", err)
		return
	}

	dto.SuccessResponse(c, http.StatusCreated, "User created successfully", user)
}

// Login godoc
// @Summary      Login and get JWT token
// @Description  Authenticate a user by email and password
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body dto.LoginRequest true "Login Request"
// @Success      200 {object} map[string]interface{} "token"
// @Failure      400 {object} map[string]string
// @Failure      401 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /auth/login [post]
func Login(c *gin.Context) {
	// type loginReq struct {
	// 	Email    string `json:"email" binding:"required,email"`
	// 	Password string `json:"password" binding:"required"`
	// }

	// var req loginReq
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	var user model.User
	if err := config.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		dto.ErrorResponse(c, http.StatusUnauthorized, "Invalid email or password", err)
		return
	}

	if !utils.CheckPasswordHash(user.Password, req.Password) {
		dto.ErrorResponse(c, http.StatusUnauthorized, "Invalid email or password", nil)
		return
	}

	// Generate JWT using utils
	token, err := utils.GenerateToken(user.Id)
	if err != nil {
		dto.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate token", err)
		return
	}

	dto.SuccessResponse(c, http.StatusOK, "Login successful", gin.H{"token": token})
}

// GetUser godoc
// @Summary      Get user by ID
// @Description  Get a specific user by their ID
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        id   path int true "User ID"
// @Success      200 {object} model.User
// @Failure      404 {object} map[string]string
// @Router       /user/{id} [get]
func GetUser(c *gin.Context) {
	id := c.Param("id")
	var user model.User

	if err := config.DB.First(&user, id).Error; err != nil {
		dto.ErrorResponse(c, http.StatusNotFound, "User not found", err)
		return
	}

	dto.SuccessResponse(c, http.StatusOK, "User fetched successfully", user)
}

// UpdateUser godoc
// @Summary      Update user information
// @Description  Update user fields such as name, email, DOB, or avatar
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        id   path int true "User ID"
// @Param        request body dto.UserUpdateReq true "Update User Request"
// @Success      200 {object} model.User
// @Failure      400 {object} map[string]string
// @Failure      404 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /user/{id} [put]
func UpdateUser(c *gin.Context) {
	id := c.Param("id")

	var user model.User
	if err := config.DB.First(&user, id).Error; err != nil {
		dto.ErrorResponse(c, http.StatusNotFound, "User not found", err)
		return
	}

	var req dto.UserUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if !req.DOB.IsZero() {
		user.DOB = req.DOB
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}

	if err := config.DB.Save(&user).Error; err != nil {
		dto.ErrorResponse(c, http.StatusInternalServerError, "Failed to update user", err)
		return
	}

	c.JSON(http.StatusOK, user)
}

// DeleteUser godoc
// @Summary      Delete a user
// @Description  Delete a user by ID
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        id   path int true "User ID"
// @Success      200 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /user/{id} [delete]
func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	if err := config.DB.Delete(&model.User{}, id).Error; err != nil {
		dto.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete user", err)
		return
	}
	dto.SuccessResponse[any](c, http.StatusOK, "User deleted successfully", nil)
}
