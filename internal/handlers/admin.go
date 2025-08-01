package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"erp-system/internal/database"
	"erp-system/internal/middleware"
	"erp-system/internal/models"
)

// CreateModule creates a new module
func (h *AdminHandlers) CreateModule(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, errorResponse("Admin access required"))
		return
	}

	var req CreateModuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid request data", err.Error()))
		return
	}

	userID, _ := middleware.GetUserID(c)

	// Check if module code already exists
	var existingModule models.Module
	if err := h.db.Where("module_code = ?", req.ModuleCode).First(&existingModule).Error; err == nil {
		c.JSON(http.StatusConflict, errorResponse("Module code already exists"))
		return
	}

	module := models.Module{
		ModuleCode:  strings.ToUpper(req.ModuleCode),
		ModuleName:  req.ModuleName,
		Description: req.Description,
		Icon:        req.Icon,
		Color:       req.Color,
		SortOrder:   req.SortOrder,
		IsActive:    true,
		CreatedBy:   userID,
	}

	if err := h.db.Create(&module).Error; err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to create module", err.Error()))
		return
	}

	// Log audit
	database.LogAudit(h.db, nil, nil, "CREATE", nil, models.JSONMap{
		"module_id":   module.ID,
		"module_code": module.ModuleCode,
		"module_name": module.ModuleName,
	}, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	c.JSON(http.StatusCreated, successResponse(module))
}

// UpdateModule updates an existing module
func (h *AdminHandlers) UpdateModule(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, errorResponse("Admin access required"))
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid module ID"))
		return
	}

	var req CreateModuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid request data", err.Error()))
		return
	}

	var module models.Module
	if err := h.db.First(&module, uint(id)).Error; err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Module not found"))
		return
	}

	userID, _ := middleware.GetUserID(c)
	oldValues := models.JSONMap{
		"module_code": module.ModuleCode,
		"module_name": module.ModuleName,
		"description": module.Description,
		"icon":        module.Icon,
		"color":       module.Color,
		"sort_order":  module.SortOrder,
	}

	// Update fields
	module.ModuleName = req.ModuleName
	module.Description = req.Description
	module.Icon = req.Icon
	module.Color = req.Color
	module.SortOrder = req.SortOrder

	if err := h.db.Save(&module).Error; err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to update module", err.Error()))
		return
	}

	// Log audit
	database.LogAudit(h.db, nil, nil, "UPDATE", oldValues, models.JSONMap{
		"module_code": module.ModuleCode,
		"module_name": module.ModuleName,
		"description": module.Description,
		"icon":        module.Icon,
		"color":       module.Color,
		"sort_order":  module.SortOrder,
	}, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	c.JSON(http.StatusOK, successResponse(module))
}

// CreateEntity creates a new entity
func (h *AdminHandlers) CreateEntity(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, errorResponse("Admin access required"))
		return
	}

	var req CreateEntityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid request data", err.Error()))
		return
	}

	if !validateEntityCode(req.EntityCode) {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid entity code format"))
		return
	}

	userID, _ := middleware.GetUserID(c)

	// Check if entity code already exists in the module
	var existingEntity models.Entity
	if err := h.db.Where("module_id = ? AND entity_code = ?", req.ModuleID, req.EntityCode).First(&existingEntity).Error; err == nil {
		c.JSON(http.StatusConflict, errorResponse("Entity code already exists in this module"))
		return
	}

	// Generate table name
	tableName := generateTableName(req.EntityCode)

	entity := models.Entity{
		EntityCode:          strings.ToUpper(req.EntityCode),
		EntityName:          req.EntityName,
		ModuleID:            req.ModuleID,
		TableName:           tableName,
		DisplayName:         req.DisplayName,
		Description:         req.Description,
		Icon:                req.Icon,
		IsMasterData:        req.IsMasterData,
		SupportsAttachments: req.SupportsAttachments,
		SupportsComments:    req.SupportsComments,
		SupportsWorkflow:    req.SupportsWorkflow,
		AutoNumberFormat:    req.AutoNumberFormat,
		IsActive:            true,
		CreatedBy:           userID,
	}

	if err := h.db.Create(&entity).Error; err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to create entity", err.Error()))
		return
	}

	// Create basic fields for the entity
	if err := h.createBasicEntityFields(&entity, userID); err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to create basic fields", err.Error()))
		return
	}

	// Create default forms using the fixed function reference
	if err := h.createDefaultFormsForEntity(entity, userID); err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to create default forms", err.Error()))
		return
	}

	// TODO: Create actual database table for the entity
	// This would involve dynamic DDL generation

	// Log audit
	database.LogAudit(h.db, &entity.ID, nil, "CREATE", nil, models.JSONMap{
		"entity_id":   entity.ID,
		"entity_code": entity.EntityCode,
		"entity_name": entity.EntityName,
		"table_name":  entity.TableName,
	}, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	c.JSON(http.StatusCreated, successResponse(entity))
}

// UpdateEntity updates an existing entity
func (h *AdminHandlers) UpdateEntity(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, errorResponse("Admin access required"))
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid entity ID"))
		return
	}

	var req UpdateEntityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid request data", err.Error()))
		return
	}

	var entity models.Entity
	if err := h.db.First(&entity, uint(id)).Error; err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Entity not found"))
		return
	}

	userID, _ := middleware.GetUserID(c)
	oldValues := models.JSONMap{
		"entity_name":           entity.EntityName,
		"display_name":          entity.DisplayName,
		"description":           entity.Description,
		"icon":                  entity.Icon,
		"is_master_data":        entity.IsMasterData,
		"supports_attachments":  entity.SupportsAttachments,
		"supports_comments":     entity.SupportsComments,
		"supports_workflow":     entity.SupportsWorkflow,
		"auto_number_format":    entity.AutoNumberFormat,
		"is_active":             entity.IsActive,
	}

	// Update fields
	entity.EntityName = req.EntityName
	entity.DisplayName = req.DisplayName
	entity.Description = req.Description
	entity.Icon = req.Icon
	entity.IsMasterData = req.IsMasterData
	entity.SupportsAttachments = req.SupportsAttachments
	entity.SupportsComments = req.SupportsComments
	entity.SupportsWorkflow = req.SupportsWorkflow
	entity.AutoNumberFormat = req.AutoNumberFormat
	entity.IsActive = req.IsActive

	if err := h.db.Save(&entity).Error; err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to update entity", err.Error()))
		return
	}

	// Log audit
	database.LogAudit(h.db, &entity.ID, nil, "UPDATE", oldValues, models.JSONMap{
		"entity_name":           entity.EntityName,
		"display_name":          entity.DisplayName,
		"description":           entity.Description,
		"icon":                  entity.Icon,
		"is_master_data":        entity.IsMasterData,
		"supports_attachments":  entity.SupportsAttachments,
		"supports_comments":     entity.SupportsComments,
		"supports_workflow":     entity.SupportsWorkflow,
		"auto_number_format":    entity.AutoNumberFormat,
		"is_active":             entity.IsActive,
	}, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	c.JSON(http.StatusOK, successResponse(entity))
}

// CreateField creates a new field for an entity
func (h *AdminHandlers) CreateField(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, errorResponse("Admin access required"))
		return
	}

	entityID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid entity ID"))
		return
	}

	var req CreateFieldRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid request data", err.Error()))
		return
	}

	if !validateFieldCode(req.FieldCode) {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid field code format"))
		return
	}

	if !validateDataType(req.DataType) {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid data type"))
		return
	}

	userID, _ := middleware.GetUserID(c)

	// Check if entity exists
	var entity models.Entity
	if err := h.db.First(&entity, uint(entityID)).Error; err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Entity not found"))
		return
	}

	// Check if field code already exists in the entity
	var existingField models.EntityField
	if err := h.db.Where("entity_id = ? AND field_code = ?", entityID, req.FieldCode).First(&existingField).Error; err == nil {
		c.JSON(http.StatusConflict, errorResponse("Field code already exists in this entity"))
		return
	}

	// Generate database column name
	columnName := strings.ToLower(generateColumnName(req.FieldCode))

	field := models.EntityField{
		EntityID:           uint(entityID),
		FieldCode:          strings.ToUpper(req.FieldCode),
		FieldName:          req.FieldName,
		DatabaseColumn:     columnName,
		DataType:           req.DataType,
		MaxLength:          req.MaxLength,
		DecimalPlaces:      req.DecimalPlaces,
		IsRequired:         req.IsRequired,
		IsUnique:           req.IsUnique,
		IsIndexed:          req.IsIndexed,
		DefaultValue:       req.DefaultValue,
		LookupEntityID:     req.LookupEntityID,
		LookupDisplayField: req.LookupDisplayField,
		ListValues:         req.ListValues,
		ValidationRules:    req.ValidationRules,
		HelpText:           req.HelpText,
		FieldGroup:         req.FieldGroup,
		SortOrder:          req.SortOrder,
		IsActive:           true,
		CreatedBy:          userID,
	}

	if err := h.db.Create(&field).Error; err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to create field", err.Error()))
		return
	}

	// TODO: Add column to actual database table
	// This would involve dynamic DDL execution

	// Log audit
	database.LogAudit(h.db, &entity.ID, nil, "CREATE", nil, models.JSONMap{
		"field_id":   field.ID,
		"field_code": field.FieldCode,
		"field_name": field.FieldName,
		"data_type":  field.DataType,
	}, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	c.JSON(http.StatusCreated, successResponse(field))
}

// UpdateField updates an existing field
func (h *AdminHandlers) UpdateField(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, errorResponse("Admin access required"))
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid field ID"))
		return
	}

	var req CreateFieldRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid request data", err.Error()))
		return
	}

	var field models.EntityField
	if err := h.db.First(&field, uint(id)).Error; err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Field not found"))
		return
	}

	userID, _ := middleware.GetUserID(c)
	oldValues := models.JSONMap{
		"field_name":           field.FieldName,
		"data_type":            field.DataType,
		"max_length":           field.MaxLength,
		"decimal_places":       field.DecimalPlaces,
		"is_required":          field.IsRequired,
		"is_unique":            field.IsUnique,
		"is_indexed":           field.IsIndexed,
		"default_value":        field.DefaultValue,
		"lookup_entity_id":     field.LookupEntityID,
		"lookup_display_field": field.LookupDisplayField,
		"help_text":            field.HelpText,
		"field_group":          field.FieldGroup,
		"sort_order":           field.SortOrder,
	}

	// Update fields (cannot change field_code or data_type after creation)
	field.FieldName = req.FieldName
	field.MaxLength = req.MaxLength
	field.DecimalPlaces = req.DecimalPlaces
	field.IsRequired = req.IsRequired
	field.IsUnique = req.IsUnique
	field.IsIndexed = req.IsIndexed
	field.DefaultValue = req.DefaultValue
	field.LookupEntityID = req.LookupEntityID
	field.LookupDisplayField = req.LookupDisplayField
	field.ListValues = req.ListValues
	field.ValidationRules = req.ValidationRules
	field.HelpText = req.HelpText
	field.FieldGroup = req.FieldGroup
	field.SortOrder = req.SortOrder

	if err := h.db.Save(&field).Error; err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to update field", err.Error()))
		return
	}

	// Log audit
	database.LogAudit(h.db, &field.EntityID, nil, "UPDATE", oldValues, models.JSONMap{
		"field_name":           field.FieldName,
		"data_type":            field.DataType,
		"max_length":           field.MaxLength,
		"decimal_places":       field.DecimalPlaces,
		"is_required":          field.IsRequired,
		"is_unique":            field.IsUnique,
		"is_indexed":           field.IsIndexed,
		"default_value":        field.DefaultValue,
		"lookup_entity_id":     field.LookupEntityID,
		"lookup_display_field": field.LookupDisplayField,
		"help_text":            field.HelpText,
		"field_group":          field.FieldGroup,
		"sort_order":           field.SortOrder,
	}, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	c.JSON(http.StatusOK, successResponse(field))
}

// DeleteField soft deletes a field
func (h *AdminHandlers) DeleteField(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, errorResponse("Admin access required"))
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid field ID"))
		return
	}

	var field models.EntityField
	if err := h.db.First(&field, uint(id)).Error; err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Field not found"))
		return
	}

	userID, _ := middleware.GetUserID(c)

	// Soft delete by setting is_active to false
	field.IsActive = false
	if err := h.db.Save(&field).Error; err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to delete field", err.Error()))
		return
	}

	// Log audit
	database.LogAudit(h.db, &field.EntityID, nil, "DELETE", models.JSONMap{
		"field_id":   field.ID,
		"field_code": field.FieldCode,
		"field_name": field.FieldName,
	}, nil, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	c.JSON(http.StatusOK, successResponse(gin.H{"message": "Field deleted successfully"}))
}

// CreateForm creates a new form for an entity
func (h *AdminHandlers) CreateForm(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, errorResponse("Admin access required"))
		return
	}

	entityID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid entity ID"))
		return
	}

	var req struct {
		FormCode   string `json:"form_code" binding:"required,max=100"`
		FormName   string `json:"form_name" binding:"required,max=255"`
		FormType   string `json:"form_type" binding:"required,oneof=create edit view search list"`
		LayoutType string `json:"layout_type" binding:"required,oneof=single_column two_column tabs sections wizard"`
		IsDefault  bool   `json:"is_default"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid request data", err.Error()))
		return
	}

	userID, _ := middleware.GetUserID(c)

	// Check if entity exists
	var entity models.Entity
	if err := h.db.First(&entity, uint(entityID)).Error; err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Entity not found"))
		return
	}

	// Check if form code already exists
	var existingForm models.EntityForm
	if err := h.db.Where("form_code = ?", req.FormCode).First(&existingForm).Error; err == nil {
		c.JSON(http.StatusConflict, errorResponse("Form code already exists"))
		return
	}

	form := models.EntityForm{
		FormCode:   strings.ToUpper(req.FormCode),
		FormName:   req.FormName,
		EntityID:   uint(entityID),
		FormType:   req.FormType,
		LayoutType: req.LayoutType,
		IsDefault:  req.IsDefault,
		IsActive:   true,
		CreatedBy:  userID,
	}

	if err := h.db.Create(&form).Error; err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to create form", err.Error()))
		return
	}

	// Log audit
	database.LogAudit(h.db, &entity.ID, nil, "CREATE", nil, models.JSONMap{
		"form_id":   form.ID,
		"form_code": form.FormCode,
		"form_name": form.FormName,
		"form_type": form.FormType,
	}, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	c.JSON(http.StatusCreated, successResponse(form))
}

// UpdateForm updates an existing form
func (h *AdminHandlers) UpdateForm(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, errorResponse("Admin access required"))
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid form ID"))
		return
	}

	var req struct {
		FormName     string                 `json:"form_name" binding:"required,max=255"`
		LayoutType   string                 `json:"layout_type" binding:"required"`
		IsDefault    bool                   `json:"is_default"`
		FormSettings map[string]interface{} `json:"form_settings"`
		IsActive     bool                   `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid request data", err.Error()))
		return
	}

	var form models.EntityForm
	if err := h.db.First(&form, uint(id)).Error; err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Form not found"))
		return
	}

	userID, _ := middleware.GetUserID(c)

	// Update fields
	form.FormName = req.FormName
	form.LayoutType = req.LayoutType
	form.IsDefault = req.IsDefault
	form.FormSettings = req.FormSettings
	form.IsActive = req.IsActive

	if err := h.db.Save(&form).Error; err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to update form", err.Error()))
		return
	}

	// Log audit
	database.LogAudit(h.db, &form.EntityID, nil, "UPDATE", nil, models.JSONMap{
		"form_id":   form.ID,
		"form_name": form.FormName,
		"is_active": form.IsActive,
	}, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	c.JSON(http.StatusOK, successResponse(form))
}

// CreateUser creates a new user
func (h *AdminHandlers) CreateUser(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, errorResponse("Admin access required"))
		return
	}

	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid request data", err.Error()))
		return
	}

	// Check if username or email already exists
	var existingUser models.User
	if err := h.db.Where("username = ? OR email = ?", req.Username, req.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, errorResponse("Username or email already exists"))
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to hash password"))
		return
	}

	userID, _ := middleware.GetUserID(c)

	user := models.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		IsActive:     true,
		IsAdmin:      req.IsAdmin,
	}

	if err := h.db.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to create user", err.Error()))
		return
	}

	// Assign roles
	if len(req.RoleIDs) > 0 {
		var roles []models.Role
		if err := h.db.Where("id IN ?", req.RoleIDs).Find(&roles).Error; err == nil {
			h.db.Model(&user).Association("Roles").Replace(roles)
		}
	}

	// Log audit
	database.LogAudit(h.db, nil, nil, "CREATE", nil, models.JSONMap{
		"user_id":  user.ID,
		"username": user.Username,
		"email":    user.Email,
		"is_admin": user.IsAdmin,
	}, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	// Remove password hash from response
	user.PasswordHash = ""
	c.JSON(http.StatusCreated, successResponse(user))
}

// UpdateUser updates an existing user
func (h *AdminHandlers) UpdateUser(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, errorResponse("Admin access required"))
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid user ID"))
		return
	}

	var req struct {
		Email     string `json:"email" binding:"required,email,max=255"`
		FirstName string `json:"first_name" binding:"max=100"`
		LastName  string `json:"last_name" binding:"max=100"`
		IsActive  bool   `json:"is_active"`
		IsAdmin   bool   `json:"is_admin"`
		Password  string `json:"password"` // Optional for updates
		RoleIDs   []uint `json:"role_ids"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid request data", err.Error()))
		return
	}

	var user models.User
	if err := h.db.First(&user, uint(id)).Error; err != nil {
		c.JSON(http.StatusNotFound, errorResponse("User not found"))
		return
	}

	currentUserID, _ := middleware.GetUserID(c)

	// Check if email already exists (exclude current user)
	var existingUser models.User
	if err := h.db.Where("email = ? AND id != ?", req.Email, user.ID).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, errorResponse("Email already exists"))
		return
	}

	oldValues := models.JSONMap{
		"email":      user.Email,
		"first_name": user.FirstName,
		"last_name":  user.LastName,
		"is_active":  user.IsActive,
		"is_admin":   user.IsAdmin,
	}

	// Update fields
	user.Email = req.Email
	user.FirstName = req.FirstName
	user.LastName = req.LastName
	user.IsActive = req.IsActive
	user.IsAdmin = req.IsAdmin

	// Update password if provided
	if req.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, errorResponse("Failed to hash password"))
			return
		}
		user.PasswordHash = string(hashedPassword)
	}

	if err := h.db.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to update user", err.Error()))
		return
	}

	// Update roles
	var roles []models.Role
	if err := h.db.Where("id IN ?", req.RoleIDs).Find(&roles).Error; err == nil {
		h.db.Model(&user).Association("Roles").Replace(roles)
	}

	// Log audit
	database.LogAudit(h.db, nil, nil, "UPDATE", oldValues, models.JSONMap{
		"user_id":    user.ID,
		"email":      user.Email,
		"first_name": user.FirstName,
		"last_name":  user.LastName,
		"is_active":  user.IsActive,
		"is_admin":   user.IsAdmin,
	}, currentUserID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	// Remove password hash from response
	user.PasswordHash = ""
	c.JSON(http.StatusOK, successResponse(user))
}

// CreateRole creates a new role
func (h *AdminHandlers) CreateRole(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, errorResponse("Admin access required"))
		return
	}

	var req CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid request data", err.Error()))
		return
	}

	// Check if role code already exists
	var existingRole models.Role
	if err := h.db.Where("role_code = ?", req.RoleCode).First(&existingRole).Error; err == nil {
		c.JSON(http.StatusConflict, errorResponse("Role code already exists"))
		return
	}

	userID, _ := middleware.GetUserID(c)

	role := models.Role{
		RoleCode:     strings.ToUpper(req.RoleCode),
		RoleName:     req.RoleName,
		Description:  req.Description,
		IsSystemRole: false,
		CreatedBy:    userID,
	}

	if err := h.db.Create(&role).Error; err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to create role", err.Error()))
		return
	}

	// Log audit
	database.LogAudit(h.db, nil, nil, "CREATE", nil, models.JSONMap{
		"role_id":   role.ID,
		"role_code": role.RoleCode,
		"role_name": role.RoleName,
	}, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	c.JSON(http.StatusCreated, successResponse(role))
}

// UpdateRole updates an existing role
func (h *AdminHandlers) UpdateRole(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, errorResponse("Admin access required"))
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid role ID"))
		return
	}

	var req CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid request data", err.Error()))
		return
	}

	var role models.Role
	if err := h.db.First(&role, uint(id)).Error; err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Role not found"))
		return
	}

	// Prevent modification of system roles
	if role.IsSystemRole {
		c.JSON(http.StatusForbidden, errorResponse("Cannot modify system roles"))
		return
	}

	userID, _ := middleware.GetUserID(c)
	oldValues := models.JSONMap{
		"role_name":   role.RoleName,
		"description": role.Description,
	}

	// Update fields (role_code cannot be changed)
	role.RoleName = req.RoleName
	role.Description = req.Description

	if err := h.db.Save(&role).Error; err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to update role", err.Error()))
		return
	}

	// Log audit
	database.LogAudit(h.db, nil, nil, "UPDATE", oldValues, models.JSONMap{
		"role_id":     role.ID,
		"role_name":   role.RoleName,
		"description": role.Description,
	}, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	c.JSON(http.StatusOK, successResponse(role))
}

// Helper function to create basic fields for new entities
func (h *AdminHandlers) createBasicEntityFields(entity *models.Entity, userID uint) error {
	basicFields := []models.EntityField{
		{
			EntityID:       entity.ID,
			FieldCode:      "ID",
			FieldName:      "ID",
			DatabaseColumn: "id",
			DataType:       "autonumber",
			IsRequired:     true,
			IsUnique:       true,
			IsIndexed:      true,
			SortOrder:      0,
			IsActive:       true,
			CreatedBy:      userID,
		},
		{
			EntityID:       entity.ID,
			FieldCode:      "CREATED_AT",
			FieldName:      "Created At",
			DatabaseColumn: "created_at",
			DataType:       "datetime",
			IsRequired:     true,
			SortOrder:      998,
			IsActive:       true,
			CreatedBy:      userID,
		},
		{
			EntityID:       entity.ID,
			FieldCode:      "UPDATED_AT",
			FieldName:      "Updated At",
			DatabaseColumn: "updated_at",
			DataType:       "datetime",
			IsRequired:     true,
			SortOrder:      999,
			IsActive:       true,
			CreatedBy:      userID,
		},
	}

	// Add auto number field if specified
	if entity.AutoNumberField != "" {
		autoNumberField := models.EntityField{
			EntityID:       entity.ID,
			FieldCode:      strings.ToUpper(entity.AutoNumberField),
			FieldName:      "Auto Number",
			DatabaseColumn: strings.ToLower(entity.AutoNumberField),
			DataType:       "string",
			MaxLength:      func(i int) *int { return &i }(50),
			IsRequired:     true,
			IsUnique:       true,
			IsIndexed:      true,
			SortOrder:      1,
			IsActive:       true,
			CreatedBy:      userID,
		}
		basicFields = append([]models.EntityField{basicFields[0], autoNumberField}, basicFields[1:]...)
	}

	for _, field := range basicFields {
		if err := h.db.Create(&field).Error; err != nil {
			return fmt.Errorf("failed to create basic field %s: %w", field.FieldCode, err)
		}
	}

	// Set display field to auto number field if not set
	if entity.DisplayField == "" && entity.AutoNumberField != "" {
		entity.DisplayField = strings.ToLower(entity.AutoNumberField)
		h.db.Save(entity)
	}

	return nil
}

// createDefaultFormsForEntity creates default forms for an entity
func (h *AdminHandlers) createDefaultFormsForEntity(entity models.Entity, userID uint) error {
	formTypes := []string{"create", "edit", "view", "list"}

	for _, formType := range formTypes {
		form := models.EntityForm{
			FormCode:   fmt.Sprintf("%s_%s_FORM", entity.EntityCode, strings.ToUpper(formType)),
			FormName:   fmt.Sprintf("%s %s Form", entity.EntityName, strings.Title(formType)),
			EntityID:   entity.ID,
			FormType:   formType,
			LayoutType: "single_column",
			IsDefault:  true,
			IsActive:   true,
			CreatedBy:  userID,
		}

		if err := h.db.Create(&form).Error; err != nil {
			return fmt.Errorf("failed to create %s form: %w", formType, err)
		}

		// Create a basic section for the form
		section := models.FormSection{
			FormID:      form.ID,
			SectionCode: "BASIC_INFO",
			SectionName: "Basic Information",
			SectionType: "section",
			Columns:     1,
			SortOrder:   1,
			IsActive:    true,
		}

		if err := h.db.Create(&section).Error; err != nil {
			return fmt.Errorf("failed to create form section: %w", err)
		}

		// Add all entity fields to the form
		var fields []models.EntityField
		if err := h.db.Where("entity_id = ? AND is_active = ?", entity.ID, true).
			Order("sort_order").Find(&fields).Error; err != nil {
			return fmt.Errorf("failed to find entity fields: %w", err)
		}

		for i, field := range fields {
			fieldLayout := models.FormFieldLayout{
				FormID:     form.ID,
				FieldID:    field.ID,
				SectionID:  &section.ID,
				FieldLabel: field.FieldName,
				WidgetType: getDefaultWidgetType(field.DataType),
				IsVisible:  true,
				ColumnSpan: 1,
				RowSpan:    1,
				SortOrder:  i + 1,
			}

			// Set field-specific properties based on form type
			switch formType {
			case "view":
				fieldLayout.IsReadonly = true
			case "list":
				// Only show key fields in list view
				if field.FieldCode == "ID" || field.FieldCode == entity.DisplayField || 
				   field.FieldCode == "STATUS" || field.IsUnique {
					fieldLayout.IsVisible = true
				} else {
					fieldLayout.IsVisible = false
				}
			}

			if err := h.db.Create(&fieldLayout).Error; err != nil {
				return fmt.Errorf("failed to create field layout for %s: %w", field.FieldCode, err)
			}
		}
	}

	return nil
}

// getDefaultWidgetType returns the appropriate widget type for a data type
func getDefaultWidgetType(dataType string) string {
	switch dataType {
	case "string":
		return "input"
	case "text":
		return "textarea"
	case "number", "decimal":
		return "number"
	case "date":
		return "date"
	case "datetime":
		return "datetime"
	case "boolean":
		return "checkbox"
	case "lookup":
		return "select"
	case "multiselect":
		return "multiselect"
	default:
		return "input"
	}
}