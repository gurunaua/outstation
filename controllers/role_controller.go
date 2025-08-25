package controllers

import (
	"net/http"
	"outstation/models"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type RoleController struct {
	DB *gorm.DB
}

func NewRoleController(db *gorm.DB) *RoleController {
	return &RoleController{DB: db}
}

// @Summary Get all roles
// @Description Get list of all roles (without user information)
// @Tags roles
// @Accept json
// @Produce json
// @Success 200 {array} models.RoleResponse
// @Router /roles [get]
func (rc *RoleController) GetRoles(c *gin.Context) {
	var roles []models.Role
	result := rc.DB.Find(&roles)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch roles"})
		return
	}

	// Convert to response format
	var roleResponses []models.RoleResponse
	for _, role := range roles {
		roleResponses = append(roleResponses, models.RoleResponse{
			ID:          role.ID,
			Name:        role.Name,
			Description: role.Description,
			CreatedAt:   role.CreatedAt,
			UpdatedAt:   role.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, roleResponses)
}

// @Summary Create new role
// @Description Create a new role
// @Tags roles
// @Accept json
// @Produce json
// @Param role body models.CreateRoleRequest true "Role data"
// @Success 201 {object} models.Role
// @Router /roles [post]
func (rc *RoleController) CreateRole(c *gin.Context) {
	var req models.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	role := models.Role{
		Name:        req.Name,
		Description: req.Description,
	}

	result := rc.DB.Create(&role)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create role"})
		return
	}

	c.JSON(http.StatusCreated, role)
}

// @Summary Assign role to user
// @Description Assign a role to user (inactive by default)
// @Tags roles
// @Accept json
// @Produce json
// @Param assignment body models.AssignRoleRequest true "Role assignment data"
// @Success 201 {object} models.UserRole
// @Router /roles/assign [post]
func (rc *RoleController) AssignRole(c *gin.Context) {
	var req models.AssignRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if user exists
	var user models.User
	if err := rc.DB.First(&user, req.UserID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Check if role exists
	var role models.Role
	if err := rc.DB.First(&role, req.RoleID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Role not found"})
		return
	}

	// Check if user already has this role
	var existingUserRole models.UserRole
	if err := rc.DB.Where("user_id = ? AND role_id = ?", req.UserID, req.RoleID).First(&existingUserRole).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "User already has this role"})
		return
	}

	userRole := models.UserRole{
		UserID:   req.UserID,
		RoleID:   req.RoleID,
		IsActive: false,
	}

	result := rc.DB.Create(&userRole)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to assign role"})
		return
	}

	c.JSON(http.StatusCreated, userRole)
}

// @Summary Update active role
// @Description Set a role as active for user (deactivates other roles)
// @Tags roles
// @Accept json
// @Produce json
// @Param update body models.UpdateActiveRoleRequest true "Active role update data"
// @Success 200 {object} models.UserRole
// @Router /roles/activate [put]
func (rc *RoleController) UpdateActiveRole(c *gin.Context) {
	var req models.UpdateActiveRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Start transaction
	tx := rc.DB.Begin()

	// Deactivate all roles for this user
	if err := tx.Model(&models.UserRole{}).Where("user_id = ?", req.UserID).Update("is_active", false).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to deactivate existing roles"})
		return
	}

	// Activate the specified role
	var userRole models.UserRole
	if err := tx.Where("user_id = ? AND role_id = ?", req.UserID, req.RoleID).First(&userRole).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "User role assignment not found"})
		return
	}

	userRole.IsActive = true
	if err := tx.Save(&userRole).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to activate role"})
		return
	}

	tx.Commit()
	c.JSON(http.StatusOK, userRole)
}

// @Summary Get user roles
// @Description Get all roles for a specific user
// @Tags roles
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {array} models.UserRole
// @Router /users/{id}/roles [get]
func (rc *RoleController) GetUserRoles(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var userRoles []models.UserRole
	result := rc.DB.Preload("Role").Where("user_id = ?", userID).Find(&userRoles)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user roles"})
		return
	}

	c.JSON(http.StatusOK, userRoles)
}