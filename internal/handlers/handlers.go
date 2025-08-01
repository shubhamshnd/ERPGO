package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Handlers contains all handler groups
type Handlers struct {
	db    *gorm.DB
	Web   *WebHandlers
	Admin *AdminHandlers
	Data  *DataHandlers
	API   *APIHandlers
}

// New creates a new handlers instance
func New(db *gorm.DB) *Handlers {
	h := &Handlers{
		db: db,
	}

	// Initialize handler groups
	h.Web = &WebHandlers{db: db}
	h.Admin = &AdminHandlers{db: db}
	h.Data = &DataHandlers{db: db}
	h.API = &APIHandlers{db: db}

	return h
}

// WebHandlers handles web page rendering
type WebHandlers struct {
	db *gorm.DB
}

// AdminHandlers handles admin operations
type AdminHandlers struct {
	db *gorm.DB
}

// DataHandlers handles data entry operations
type DataHandlers struct {
	db *gorm.DB
}

// APIHandlers handles API endpoints
type APIHandlers struct {
	db *gorm.DB
}

// Common response structures
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Errors  []string    `json:"errors,omitempty"`
}

type PaginatedResponse struct {
	Success    bool        `json:"success"`
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	Total      int64       `json:"total"`
	TotalPages int         `json:"total_pages"`
}

type ListResponse struct {
	Records []map[string]interface{} `json:"records"`
	Total   int64                    `json:"total"`
	Page    int                      `json:"page"`
	Limit   int                      `json:"limit"`
}

// Common validation and helper structures
type CreateEntityRequest struct {
	EntityCode          string `json:"entity_code" binding:"required,max=100"`
	EntityName          string `json:"entity_name" binding:"required,max=255"`
	ModuleID            uint   `json:"module_id" binding:"required"`
	DisplayName         string `json:"display_name" binding:"max=255"`
	Description         string `json:"description"`
	Icon                string `json:"icon" binding:"max=100"`
	IsMasterData        bool   `json:"is_master_data"`
	SupportsAttachments bool   `json:"supports_attachments"`
	SupportsComments    bool   `json:"supports_comments"`
	SupportsWorkflow    bool   `json:"supports_workflow"`
	AutoNumberFormat    string `json:"auto_number_format" binding:"max=100"`
}

type CreateFieldRequest struct {
	FieldCode          string                 `json:"field_code" binding:"required,max=100"`
	FieldName          string                 `json:"field_name" binding:"required,max=255"`
	DataType           string                 `json:"data_type" binding:"required,oneof=string text number decimal date datetime boolean lookup multiselect file formula autonumber"`
	MaxLength          *int                   `json:"max_length"`
	DecimalPlaces      *int                   `json:"decimal_places"`
	IsRequired         bool                   `json:"is_required"`
	IsUnique           bool                   `json:"is_unique"`
	IsIndexed          bool                   `json:"is_indexed"`
	DefaultValue       string                 `json:"default_value"`
	LookupEntityID     *uint                  `json:"lookup_entity_id"`
	LookupDisplayField string                 `json:"lookup_display_field"`
	ListValues         map[string]interface{} `json:"list_values"`
	ValidationRules    map[string]interface{} `json:"validation_rules"`
	HelpText           string                 `json:"help_text"`
	FieldGroup         string                 `json:"field_group"`
	SortOrder          int                    `json:"sort_order"`
}

type CreateModuleRequest struct {
	ModuleCode  string `json:"module_code" binding:"required,max=50"`
	ModuleName  string `json:"module_name" binding:"required,max=255"`
	Description string `json:"description"`
	Icon        string `json:"icon" binding:"max=100"`
	Color       string `json:"color" binding:"max=7"`
	SortOrder   int    `json:"sort_order"`
}

type CreateUserRequest struct {
	Username  string `json:"username" binding:"required,max=100"`
	Email     string `json:"email" binding:"required,email,max=255"`
	Password  string `json:"password" binding:"required,min=6"`
	FirstName string `json:"first_name" binding:"max=100"`
	LastName  string `json:"last_name" binding:"max=100"`
	IsAdmin   bool   `json:"is_admin"`
	RoleIDs   []uint `json:"role_ids"`
}

type CreateRoleRequest struct {
	RoleCode    string `json:"role_code" binding:"required,max=100"`
	RoleName    string `json:"role_name" binding:"required,max=255"`
	Description string `json:"description"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UpdateEntityRequest struct {
	EntityName          string `json:"entity_name" binding:"required,max=255"`
	DisplayName         string `json:"display_name" binding:"max=255"`
	Description         string `json:"description"`
	Icon                string `json:"icon" binding:"max=100"`
	IsMasterData        bool   `json:"is_master_data"`
	SupportsAttachments bool   `json:"supports_attachments"`
	SupportsComments    bool   `json:"supports_comments"`
	SupportsWorkflow    bool   `json:"supports_workflow"`
	AutoNumberFormat    string `json:"auto_number_format" binding:"max=100"`
	IsActive            bool   `json:"is_active"`
}

type FormBuilderData struct {
	Entity   interface{} `json:"entity"`
	Form     interface{} `json:"form"`
	Sections interface{} `json:"sections"`
	Fields   interface{} `json:"fields"`
}

// Common helper functions
func successResponse(data interface{}) Response {
	return Response{
		Success: true,
		Message: "Operation completed successfully",
		Data:    data,
	}
}

func errorResponse(message string, errors ...string) Response {
	return Response{
		Success: false,
		Message: message,
		Errors:  errors,
	}
}

func paginatedResponse(data interface{}, page, limit int, total int64) PaginatedResponse {
	totalPages := int((total + int64(limit) - 1) / int64(limit))
	
	return PaginatedResponse{
		Success:    true,
		Data:       data,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}
}

// Database column name generator
func generateColumnName(fieldCode string) string {
	// Convert field code to snake_case for database column
	result := ""
	for i, char := range fieldCode {
		if i > 0 && char >= 'A' && char <= 'Z' {
			result += "_"
		}
		result += string(char)
	}
	return result
}

// Field validation helpers
func validateDataType(dataType string) bool {
	validTypes := []string{
		"string", "text", "number", "decimal", "date", "datetime", 
		"boolean", "lookup", "multiselect", "file", "formula", "autonumber",
	}
	
	for _, validType := range validTypes {
		if dataType == validType {
			return true
		}
	}
	return false
}

func validateFieldCode(fieldCode string) bool {
	if len(fieldCode) == 0 || len(fieldCode) > 100 {
		return false
	}
	
	// Check if field code contains only valid characters (letters, numbers, underscore)
	for _, char := range fieldCode {
		if !((char >= 'A' && char <= 'Z') || 
			 (char >= 'a' && char <= 'z') || 
			 (char >= '0' && char <= '9') || 
			 char == '_') {
			return false
		}
	}
	
	return true
}

// Entity code validation
func validateEntityCode(entityCode string) bool {
	if len(entityCode) == 0 || len(entityCode) > 100 {
		return false
	}
	
	// Check if entity code contains only valid characters (letters, numbers, underscore)
	for _, char := range entityCode {
		if !((char >= 'A' && char <= 'Z') || 
			 (char >= 'a' && char <= 'z') || 
			 (char >= '0' && char <= '9') || 
			 char == '_') {
			return false
		}
	}
	
	return true
}

// Generate table name from entity code
func generateTableName(entityCode string) string {
	return "dyn_" + generateColumnName(entityCode)
}

// Common pagination helper
func getPaginationParams(c *gin.Context) (int, int) {
	page := 1
	limit := 20
	
	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}
	
	return page, limit
}

// Calculate offset for pagination
func calculateOffset(page, limit int) int {
	return (page - 1) * limit
}