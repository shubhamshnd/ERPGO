package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"erp-system/internal/database"
	"erp-system/internal/middleware"
	"erp-system/internal/models"
)

// Home renders the main dashboard page
func (h *WebHandlers) Home(c *gin.Context) {
	session := sessions.Default(c)
	userID := session.Get("user_id")
	
	if userID == nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	// Get user info
	var user models.User
	if err := h.db.Preload("Roles").First(&user, userID).Error; err != nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	// Get available modules for user
	var modules []models.Module
	query := h.db.Where("is_active = ?", true).Order("sort_order")
	
	if !user.IsAdmin {
		// Filter modules based on user permissions
		query = query.Joins("JOIN module_permissions mp ON modules.id = mp.module_id").
			Joins("JOIN user_roles ur ON ur.role_id = mp.role_id").
			Where("ur.user_id = ? AND mp.can_access = ?", user.ID, true)
	}
	
	if err := query.Find(&modules).Error; err != nil {
		modules = []models.Module{}
	}

	c.HTML(http.StatusOK, "home.html", gin.H{
		"title":    "ERP System Dashboard",
		"user":     user,
		"modules":  modules,
		"is_admin": user.IsAdmin,
	})
}

// LoginPage renders the login page
func (h *WebHandlers) LoginPage(c *gin.Context) {
	// Check if already logged in
	session := sessions.Default(c)
	if userID := session.Get("user_id"); userID != nil {
		c.Redirect(http.StatusFound, "/")
		return
	}

	c.HTML(http.StatusOK, "login.html", gin.H{
		"title": "Login - ERP System",
	})
}

// Login handles user authentication
func (h *WebHandlers) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBind(&req); err != nil {
		c.HTML(http.StatusBadRequest, "login.html", gin.H{
			"title": "Login - ERP System",
			"error": "Please provide username and password",
		})
		return
	}

	// Find user
	var user models.User
	if err := h.db.Preload("Roles").Where("username = ? AND is_active = ?", req.Username, true).First(&user).Error; err != nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"title": "Login - ERP System",
			"error": "Invalid username or password",
		})
		return
	}

	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"title": "Login - ERP System",
			"error": "Invalid username or password",
		})
		return
	}

	// Update last login
	now := time.Now()
	user.LastLogin = &now
	h.db.Save(&user)

	// Create session
	session := sessions.Default(c)
	session.Set("user_id", user.ID)
	session.Set("username", user.Username)
	session.Set("is_admin", user.IsAdmin)
	session.Set("full_name", user.GetFullName())
	session.Set("session_id", generateSessionID())
	session.Save()

	// Log audit
	database.LogAudit(h.db, nil, nil, "LOGIN", nil, nil, user.ID, c.ClientIP(), c.GetHeader("User-Agent"), session.Get("session_id").(string))

	c.Redirect(http.StatusFound, "/")
}

// Logout handles user logout
func (h *WebHandlers) Logout(c *gin.Context) {
	session := sessions.Default(c)
	
	// Log audit before clearing session
	if userID := session.Get("user_id"); userID != nil {
		database.LogAudit(h.db, nil, nil, "LOGOUT", nil, nil, userID.(uint), c.ClientIP(), c.GetHeader("User-Agent"), session.Get("session_id").(string))
	}
	
	session.Clear()
	session.Save()
	
	c.Redirect(http.StatusFound, "/login")
}

// ModulesPage renders the modules management page
func (h *WebHandlers) ModulesPage(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.HTML(http.StatusForbidden, "error.html", gin.H{
			"title":   "Access Denied",
			"message": "Admin access required",
		})
		return
	}

	var modules []models.Module
	if err := h.db.Where("is_active = ?", true).Order("sort_order").Find(&modules).Error; err != nil {
		modules = []models.Module{}
	}

	c.HTML(http.StatusOK, "admin/modules.html", gin.H{
		"title":   "Module Management",
		"modules": modules,
	})
}

// CreateModulePage renders the create module form
func (h *WebHandlers) CreateModulePage(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.HTML(http.StatusForbidden, "error.html", gin.H{
			"title":   "Access Denied",
			"message": "Admin access required",
		})
		return
	}

	c.HTML(http.StatusOK, "admin/create_module.html", gin.H{
		"title": "Create Module",
	})
}

// EditModulePage renders the edit module form
func (h *WebHandlers) EditModulePage(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.HTML(http.StatusForbidden, "error.html", gin.H{
			"title":   "Access Denied",
			"message": "Admin access required",
		})
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{
			"title":   "Invalid Request",
			"message": "Invalid module ID",
		})
		return
	}

	var module models.Module
	if err := h.db.First(&module, uint(id)).Error; err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"title":   "Not Found",
			"message": "Module not found",
		})
		return
	}

	c.HTML(http.StatusOK, "admin/edit_module.html", gin.H{
		"title":  "Edit Module",
		"module": module,
	})
}

// EntitiesPage renders the entities management page
func (h *WebHandlers) EntitiesPage(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.HTML(http.StatusForbidden, "error.html", gin.H{
			"title":   "Access Denied",
			"message": "Admin access required",
		})
		return
	}

	var entities []models.Entity
	if err := h.db.Preload("Module").Where("is_active = ?", true).Order("module_id, entity_name").Find(&entities).Error; err != nil {
		entities = []models.Entity{}
	}

	c.HTML(http.StatusOK, "admin/entities.html", gin.H{
		"title":    "Entity Management",
		"entities": entities,
	})
}

// CreateEntityPage renders the create entity form
func (h *WebHandlers) CreateEntityPage(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.HTML(http.StatusForbidden, "error.html", gin.H{
			"title":   "Access Denied",
			"message": "Admin access required",
		})
		return
	}

	var modules []models.Module
	if err := h.db.Where("is_active = ?", true).Order("sort_order").Find(&modules).Error; err != nil {
		modules = []models.Module{}
	}

	c.HTML(http.StatusOK, "admin/create_entity.html", gin.H{
		"title":   "Create Entity",
		"modules": modules,
	})
}

// EditEntityPage renders the edit entity form
func (h *WebHandlers) EditEntityPage(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.HTML(http.StatusForbidden, "error.html", gin.H{
			"title":   "Access Denied",
			"message": "Admin access required",
		})
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{
			"title":   "Invalid Request",
			"message": "Invalid entity ID",
		})
		return
	}

	var entity models.Entity
	if err := h.db.Preload("Module").First(&entity, uint(id)).Error; err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"title":   "Not Found",
			"message": "Entity not found",
		})
		return
	}

	var modules []models.Module
	if err := h.db.Where("is_active = ?", true).Order("sort_order").Find(&modules).Error; err != nil {
		modules = []models.Module{}
	}

	c.HTML(http.StatusOK, "admin/edit_entity.html", gin.H{
		"title":   "Edit Entity",
		"entity":  entity,
		"modules": modules,
	})
}

// EntityFieldsPage renders the entity fields management page
func (h *WebHandlers) EntityFieldsPage(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.HTML(http.StatusForbidden, "error.html", gin.H{
			"title":   "Access Denied",
			"message": "Admin access required",
		})
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{
			"title":   "Invalid Request",
			"message": "Invalid entity ID",
		})
		return
	}

	var entity models.Entity
	if err := h.db.Preload("Module").Preload("Fields", "is_active = ?", true).First(&entity, uint(id)).Error; err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"title":   "Not Found",
			"message": "Entity not found",
		})
		return
	}

	// Get lookup entities for field creation
	var lookupEntities []models.Entity
	h.db.Where("is_active = ? AND id != ?", true, entity.ID).Order("entity_name").Find(&lookupEntities)

	c.HTML(http.StatusOK, "admin/entity_fields.html", gin.H{
		"title":           "Manage Fields - " + entity.EntityName,
		"entity":          entity,
		"fields":          entity.Fields,
		"lookup_entities": lookupEntities,
		"data_types":      getDataTypes(),
	})
}

// EntityFormsPage renders the entity forms management page
func (h *WebHandlers) EntityFormsPage(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.HTML(http.StatusForbidden, "error.html", gin.H{
			"title":   "Access Denied",
			"message": "Admin access required",
		})
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{
			"title":   "Invalid Request",
			"message": "Invalid entity ID",
		})
		return
	}

	var entity models.Entity
	if err := h.db.Preload("Module").Preload("Forms", "is_active = ?", true).First(&entity, uint(id)).Error; err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"title":   "Not Found",
			"message": "Entity not found",
		})
		return
	}

	c.HTML(http.StatusOK, "admin/entity_forms.html", gin.H{
		"title":  "Manage Forms - " + entity.EntityName,
		"entity": entity,
		"forms":  entity.Forms,
	})
}

// FormBuilderPage renders the form builder interface
func (h *WebHandlers) FormBuilderPage(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.HTML(http.StatusForbidden, "error.html", gin.H{
			"title":   "Access Denied",
			"message": "Admin access required",
		})
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{
			"title":   "Invalid Request",
			"message": "Invalid form ID",
		})
		return
	}

	var form models.EntityForm
	if err := h.db.Preload("Entity.Fields", "is_active = ?", true).
		Preload("Sections", "is_active = ?", true).
		Preload("FieldLayouts.Field").
		Preload("FieldLayouts.Section").
		First(&form, uint(id)).Error; err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"title":   "Not Found",
			"message": "Form not found",
		})
		return
	}

	c.HTML(http.StatusOK, "admin/form_builder.html", gin.H{
		"title": "Form Builder - " + form.FormName,
		"form":  form,
		"entity": form.Entity,
		"sections": form.Sections,
		"field_layouts": form.FieldLayouts,
		"available_fields": form.Entity.Fields,
	})
}

// UsersPage renders the users management page
func (h *WebHandlers) UsersPage(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.HTML(http.StatusForbidden, "error.html", gin.H{
			"title":   "Access Denied",
			"message": "Admin access required",
		})
		return
	}

	page, limit := getPaginationParams(c)
	offset := calculateOffset(page, limit)

	var users []models.User
	var total int64

	h.db.Model(&models.User{}).Count(&total)
	
	if err := h.db.Preload("Roles").Offset(offset).Limit(limit).Order("created_at DESC").Find(&users).Error; err != nil {
		users = []models.User{}
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	c.HTML(http.StatusOK, "admin/users.html", gin.H{
		"title":       "User Management",
		"users":       users,
		"page":        page,
		"limit":       limit,
		"total":       total,
		"total_pages": totalPages,
		"has_prev":    page > 1,
		"has_next":    page < totalPages,
		"prev_page":   page - 1,
		"next_page":   page + 1,
	})
}

// CreateUserPage renders the create user form
func (h *WebHandlers) CreateUserPage(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.HTML(http.StatusForbidden, "error.html", gin.H{
			"title":   "Access Denied",
			"message": "Admin access required",
		})
		return
	}

	var roles []models.Role
	if err := h.db.Order("role_name").Find(&roles).Error; err != nil {
		roles = []models.Role{}
	}

	c.HTML(http.StatusOK, "admin/create_user.html", gin.H{
		"title": "Create User",
		"roles": roles,
	})
}

// EditUserPage renders the edit user form
func (h *WebHandlers) EditUserPage(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.HTML(http.StatusForbidden, "error.html", gin.H{
			"title":   "Access Denied",
			"message": "Admin access required",
		})
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{
			"title":   "Invalid Request",
			"message": "Invalid user ID",
		})
		return
	}

	var user models.User
	if err := h.db.Preload("Roles").First(&user, uint(id)).Error; err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"title":   "Not Found",
			"message": "User not found",
		})
		return
	}

	var roles []models.Role
	if err := h.db.Order("role_name").Find(&roles).Error; err != nil {
		roles = []models.Role{}
	}

	// Get user's role IDs for form
	userRoleIDs := make([]uint, len(user.Roles))
	for i, role := range user.Roles {
		userRoleIDs[i] = role.ID
	}

	c.HTML(http.StatusOK, "admin/edit_user.html", gin.H{
		"title":         "Edit User",
		"user":          user,
		"roles":         roles,
		"user_role_ids": userRoleIDs,
	})
}

// RolesPage renders the roles management page
func (h *WebHandlers) RolesPage(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.HTML(http.StatusForbidden, "error.html", gin.H{
			"title":   "Access Denied",
			"message": "Admin access required",
		})
		return
	}

	var roles []models.Role
	if err := h.db.Order("role_name").Find(&roles).Error; err != nil {
		roles = []models.Role{}
	}

	c.HTML(http.StatusOK, "admin/roles.html", gin.H{
		"title": "Role Management",
		"roles": roles,
	})
}

// Helper functions

func generateSessionID() string {
	return strconv.FormatInt(time.Now().UnixNano(), 36)
}

func getDataTypes() []map[string]string {
	return []map[string]string{
		{"value": "string", "label": "Text (Short)"},
		{"value": "text", "label": "Text (Long)"},
		{"value": "number", "label": "Number (Integer)"},
		{"value": "decimal", "label": "Number (Decimal)"},
		{"value": "date", "label": "Date"},
		{"value": "datetime", "label": "Date & Time"},
		{"value": "boolean", "label": "Yes/No"},
		{"value": "lookup", "label": "Lookup (Reference)"},
		{"value": "multiselect", "label": "Multiple Selection"},
		{"value": "file", "label": "File Upload"},
		{"value": "formula", "label": "Calculated Field"},
		{"value": "autonumber", "label": "Auto Number"},
	}
}