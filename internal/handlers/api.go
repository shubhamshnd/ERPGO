package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"erp-system/internal/database"
	"erp-system/internal/middleware"
	"erp-system/internal/models"
)

// GetRecords returns paginated records for an entity
func (h *APIHandlers) GetRecords(c *gin.Context) {
	entityCode := c.Param("entity")
	
	entity, err := database.GetEntityByCode(h.db, entityCode)
	if err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Entity not found"))
		return
	}

	userID, _ := middleware.GetUserID(c)
	
	// Check read permission
	canRead, err := database.CheckUserPermission(h.db, userID, entity.ID, "READ")
	if err != nil || !canRead {
		c.JSON(http.StatusForbidden, errorResponse("Permission denied"))
		return
	}

	// Get pagination and filter parameters
	page, limit := getPaginationParams(c)
	offset := calculateOffset(page, limit)
	filter := c.Query("filter")
	sortBy := c.Query("sort_by")
	sortOrder := c.Query("sort_order")

	// Get records
	records, total, err := h.getFilteredRecords(entity.ID, offset, limit, filter, sortBy, sortOrder)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to retrieve records", err.Error()))
		return
	}

	c.JSON(http.StatusOK, paginatedResponse(records, page, limit, total))
}

// GetRecord returns a single record by ID
func (h *APIHandlers) GetRecord(c *gin.Context) {
	entityCode := c.Param("entity")
	recordIDStr := c.Param("id")
	
	recordID, err := strconv.ParseUint(recordIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid record ID"))
		return
	}

	entity, err := database.GetEntityByCode(h.db, entityCode)
	if err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Entity not found"))
		return
	}

	userID, _ := middleware.GetUserID(c)
	
	// Check read permission
	canRead, err := database.CheckUserPermission(h.db, userID, entity.ID, "READ")
	if err != nil || !canRead {
		c.JSON(http.StatusForbidden, errorResponse("Permission denied"))
		return
	}

	// Get record data using data handlers helper
	dataHandler := &DataHandlers{db: h.db}
	record, err := dataHandler.getEntityRecord(entity.ID, uint(recordID))
	if err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Record not found"))
		return
	}

	// Log view audit
	recordIDUint := uint(recordID)
	database.LogAudit(h.db, &entity.ID, &recordIDUint, "VIEW", nil, nil, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	c.JSON(http.StatusOK, successResponse(record))
}

// CreateRecord creates a new record via API
func (h *APIHandlers) CreateRecord(c *gin.Context) {
	entityCode := c.Param("entity")
	
	entity, err := database.GetEntityByCode(h.db, entityCode)
	if err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Entity not found"))
		return
	}

	userID, _ := middleware.GetUserID(c)
	
	// Check create permission
	canCreate, err := database.CheckUserPermission(h.db, userID, entity.ID, "CREATE")
	if err != nil || !canCreate {
		c.JSON(http.StatusForbidden, errorResponse("Permission denied"))
		return
	}

	var formData map[string]interface{}
	if err := c.ShouldBindJSON(&formData); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid JSON data", err.Error()))
		return
	}

	// Use data handlers for creation
	dataHandler := &DataHandlers{db: h.db}
	
	// Validate required fields
	if err := dataHandler.validateRequiredFields(entity, formData); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Validation failed", err.Error()))
		return
	}

	// Create record
	recordID, err := dataHandler.createEntityRecord(entity, formData, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to create record", err.Error()))
		return
	}

	// Log audit
	database.LogAudit(h.db, &entity.ID, &recordID, "CREATE", nil, models.JSONMap{
		"record_id": recordID,
		"data":      formData,
	}, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	// Return created record
	record, err := dataHandler.getEntityRecord(entity.ID, recordID)
	if err != nil {
		c.JSON(http.StatusCreated, successResponse(gin.H{
			"record_id": recordID,
			"message":   "Record created successfully",
		}))
		return
	}

	c.JSON(http.StatusCreated, successResponse(record))
}

// UpdateRecord updates an existing record via API
func (h *APIHandlers) UpdateRecord(c *gin.Context) {
	entityCode := c.Param("entity")
	recordIDStr := c.Param("id")
	
	recordID, err := strconv.ParseUint(recordIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid record ID"))
		return
	}

	entity, err := database.GetEntityByCode(h.db, entityCode)
	if err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Entity not found"))
		return
	}

	userID, _ := middleware.GetUserID(c)
	
	// Check update permission
	canUpdate, err := database.CheckUserPermission(h.db, userID, entity.ID, "UPDATE")
	if err != nil || !canUpdate {
		c.JSON(http.StatusForbidden, errorResponse("Permission denied"))
		return
	}

	var formData map[string]interface{}
	if err := c.ShouldBindJSON(&formData); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid JSON data", err.Error()))
		return
	}

	// Use data handlers for update
	dataHandler := &DataHandlers{db: h.db}
	
	// Get existing record for audit
	oldRecord, err := dataHandler.getEntityRecord(entity.ID, uint(recordID))
	if err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Record not found"))
		return
	}

	// Validate required fields
	if err := dataHandler.validateRequiredFields(entity, formData); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Validation failed", err.Error()))
		return
	}

	// Update record
	if err := dataHandler.updateEntityRecord(entity, uint(recordID), formData, userID); err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to update record", err.Error()))
		return
	}

	// Log audit
	recordIDUint := uint(recordID)
	database.LogAudit(h.db, &entity.ID, &recordIDUint, "UPDATE", models.JSONMap{
		"old_data": oldRecord,
	}, models.JSONMap{
		"new_data": formData,
	}, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	// Return updated record
	updatedRecord, err := dataHandler.getEntityRecord(entity.ID, uint(recordID))
	if err != nil {
		c.JSON(http.StatusOK, successResponse(gin.H{
			"record_id": recordID,
			"message":   "Record updated successfully",
		}))
		return
	}

	c.JSON(http.StatusOK, successResponse(updatedRecord))
}

// DeleteRecord deletes a record via API
func (h *APIHandlers) DeleteRecord(c *gin.Context) {
	entityCode := c.Param("entity")
	recordIDStr := c.Param("id")
	
	recordID, err := strconv.ParseUint(recordIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid record ID"))
		return
	}

	entity, err := database.GetEntityByCode(h.db, entityCode)
	if err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Entity not found"))
		return
	}

	userID, _ := middleware.GetUserID(c)
	
	// Check delete permission
	canDelete, err := database.CheckUserPermission(h.db, userID, entity.ID, "DELETE")
	if err != nil || !canDelete {
		c.JSON(http.StatusForbidden, errorResponse("Permission denied"))
		return
	}

	// Use data handlers for deletion
	dataHandler := &DataHandlers{db: h.db}
	
	// Get record for audit before deletion
	record, err := dataHandler.getEntityRecord(entity.ID, uint(recordID))
	if err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Record not found"))
		return
	}

	// Delete record
	if err := dataHandler.deleteEntityRecord(entity.ID, uint(recordID), userID); err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to delete record", err.Error()))
		return
	}

	// Log audit
	recordIDUint := uint(recordID)
	database.LogAudit(h.db, &entity.ID, &recordIDUint, "DELETE", models.JSONMap{
		"deleted_data": record,
	}, nil, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	c.JSON(http.StatusOK, successResponse(gin.H{
		"message": "Record deleted successfully",
	}))
}

// GetLookupData returns lookup data for an entity
func (h *APIHandlers) GetLookupData(c *gin.Context) {
	entityCode := c.Param("entity")
	
	entity, err := database.GetEntityByCode(h.db, entityCode)
	if err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Entity not found"))
		return
	}

	userID, _ := middleware.GetUserID(c)
	
	// Check read permission
	canRead, err := database.CheckUserPermission(h.db, userID, entity.ID, "READ")
	if err != nil || !canRead {
		c.JSON(http.StatusForbidden, errorResponse("Permission denied"))
		return
	}

	// Get lookup records
	dataHandler := &DataHandlers{db: h.db}
	displayField := entity.DisplayField
	if displayField == "" {
		displayField = "id"
	}

	lookupRecords, err := dataHandler.getLookupRecords(entity.ID, displayField)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to get lookup data", err.Error()))
		return
	}

	c.JSON(http.StatusOK, successResponse(lookupRecords))
}

// GetMasterData returns master data for a category
func (h *APIHandlers) GetMasterData(c *gin.Context) {
	categoryCode := c.Param("category")
	
	var category models.MasterCategory
	if err := h.db.Where("category_code = ?", strings.ToUpper(categoryCode)).First(&category).Error; err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Master data category not found"))
		return
	}

	var items []models.MasterDataItem
	if err := h.db.Where("category_id = ? AND is_active = ?", category.ID, true).
		Order("hierarchy_level, item_name").Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to get master data", err.Error()))
		return
	}

	// Convert to lookup format
	var masterData []map[string]interface{}
	for _, item := range items {
		masterData = append(masterData, map[string]interface{}{
			"id":              item.ID,
			"code":            item.ItemCode,
			"name":            item.ItemName,
			"value":           item.ItemCode,
			"label":           item.ItemName,
			"hierarchy_level": item.HierarchyLevel,
			"parent_id":       item.ParentItemID,
			"additional_data": item.AdditionalData,
		})
	}

	c.JSON(http.StatusOK, successResponse(masterData))
}

// GetEntitySchema returns the schema information for an entity
func (h *APIHandlers) GetEntitySchema(c *gin.Context) {
	entityCode := c.Param("entity")
	
	entity, err := database.GetEntityByCode(h.db, entityCode)
	if err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Entity not found"))
		return
	}

	userID, _ := middleware.GetUserID(c)
	
	// Check read permission
	canRead, err := database.CheckUserPermission(h.db, userID, entity.ID, "READ")
	if err != nil || !canRead {
		c.JSON(http.StatusForbidden, errorResponse("Permission denied"))
		return
	}

	// Get field permissions for current user
	fieldPermissions := make(map[uint]map[string]bool)
	if !middleware.IsAdmin(c) {
		// Get user's roles
		var user models.User
		if err := h.db.Preload("Roles").First(&user, userID).Error; err == nil {
			for _, role := range user.Roles {
				var permissions []models.FieldPermission
				h.db.Where("role_id = ?", role.ID).Find(&permissions)
				
				for _, perm := range permissions {
					if fieldPermissions[perm.FieldID] == nil {
						fieldPermissions[perm.FieldID] = make(map[string]bool)
					}
					fieldPermissions[perm.FieldID]["can_read"] = perm.CanRead
					fieldPermissions[perm.FieldID]["can_edit"] = perm.CanEdit
				}
			}
		}
	}

	// Build field schema with permissions
	var fields []map[string]interface{}
	for _, field := range entity.Fields {
		fieldSchema := map[string]interface{}{
			"id":                   field.ID,
			"field_code":           field.FieldCode,
			"field_name":           field.FieldName,
			"database_column":      field.DatabaseColumn,
			"data_type":            field.DataType,
			"max_length":           field.MaxLength,
			"decimal_places":       field.DecimalPlaces,
			"is_required":          field.IsRequired,
			"is_unique":            field.IsUnique,
			"default_value":        field.DefaultValue,
			"lookup_entity_id":     field.LookupEntityID,
			"lookup_display_field": field.LookupDisplayField,
			"list_values":          field.ListValues,
			"validation_rules":     field.ValidationRules,
			"help_text":            field.HelpText,
			"field_group":          field.FieldGroup,
			"sort_order":           field.SortOrder,
		}

		// Add permissions (default to true for admin users)
		if middleware.IsAdmin(c) {
			fieldSchema["can_read"] = true
			fieldSchema["can_edit"] = true
		} else {
			if perms, exists := fieldPermissions[field.ID]; exists {
				fieldSchema["can_read"] = perms["can_read"]
				fieldSchema["can_edit"] = perms["can_edit"]
			} else {
				// Default permissions if not explicitly set
				fieldSchema["can_read"] = true
				fieldSchema["can_edit"] = true
			}
		}

		fields = append(fields, fieldSchema)
	}

	schema := map[string]interface{}{
		"entity": map[string]interface{}{
			"id":                   entity.ID,
			"entity_code":          entity.EntityCode,
			"entity_name":          entity.EntityName,
			"table_name":           entity.TableName,
			"display_name":         entity.GetDisplayName(),
			"description":          entity.Description,
			"icon":                 entity.Icon,
			"is_master_data":       entity.IsMasterData,
			"supports_attachments": entity.SupportsAttachments,
			"supports_comments":    entity.SupportsComments,
			"supports_workflow":    entity.SupportsWorkflow,
			"display_field":        entity.DisplayField,
		},
		"fields": fields,
	}

	c.JSON(http.StatusOK, successResponse(schema))
}

// GetFormLayout returns the form layout for an entity
func (h *APIHandlers) GetFormLayout(c *gin.Context) {
	entityCode := c.Param("entity")
	formType := c.Param("type")
	
	entity, err := database.GetEntityByCode(h.db, entityCode)
	if err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Entity not found"))
		return
	}

	userID, _ := middleware.GetUserID(c)
	
	// Check read permission
	canRead, err := database.CheckUserPermission(h.db, userID, entity.ID, "READ")
	if err != nil || !canRead {
		c.JSON(http.StatusForbidden, errorResponse("Permission denied"))
		return
	}

	// Get form
	form, err := database.GetFormForEntity(h.db, entity.ID, formType)
	if err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Form not found for entity"))
		return
	}

	// Build form layout response
	formLayout := map[string]interface{}{
		"form": map[string]interface{}{
			"id":           form.ID,
			"form_code":    form.FormCode,
			"form_name":    form.FormName,
			"form_type":    form.FormType,
			"layout_type":  form.LayoutType,
			"form_settings": form.FormSettings,
		},
		"sections":      form.Sections,
		"field_layouts": form.FieldLayouts,
	}

	c.JSON(http.StatusOK, successResponse(formLayout))
}

// Helper functions

// getFilteredRecords retrieves records with filtering and sorting
func (h *APIHandlers) getFilteredRecords(entityID uint, offset, limit int, filter, sortBy, sortOrder string) ([]map[string]interface{}, int64, error) {
	// For now, use the basic getEntityRecords from DataHandlers
	// In a full implementation, this would include proper filtering and sorting
	dataHandler := &DataHandlers{db: h.db}
	return dataHandler.getEntityRecords(entityID, offset, limit, filter)
}

// Bulk operations

// BulkCreateRecords creates multiple records at once
func (h *APIHandlers) BulkCreateRecords(c *gin.Context) {
	entityCode := c.Param("entity")
	
	entity, err := database.GetEntityByCode(h.db, entityCode)
	if err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Entity not found"))
		return
	}

	userID, _ := middleware.GetUserID(c)
	
	// Check create permission
	canCreate, err := database.CheckUserPermission(h.db, userID, entity.ID, "CREATE")
	if err != nil || !canCreate {
		c.JSON(http.StatusForbidden, errorResponse("Permission denied"))
		return
	}

	var bulkData []map[string]interface{}
	if err := c.ShouldBindJSON(&bulkData); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid JSON data", err.Error()))
		return
	}

	if len(bulkData) == 0 {
		c.JSON(http.StatusBadRequest, errorResponse("No data provided"))
		return
	}

	if len(bulkData) > 100 {
		c.JSON(http.StatusBadRequest, errorResponse("Maximum 100 records allowed per bulk operation"))
		return
	}

	dataHandler := &DataHandlers{db: h.db}
	var createdRecords []uint
	var errors []string

	// Process each record
	for i, formData := range bulkData {
		// Validate required fields
		if err := dataHandler.validateRequiredFields(entity, formData); err != nil {
			errors = append(errors, fmt.Sprintf("Record %d: %s", i+1, err.Error()))
			continue
		}

		// Create record
		recordID, err := dataHandler.createEntityRecord(entity, formData, userID)
		if err != nil {
			errors = append(errors, fmt.Sprintf("Record %d: %s", i+1, err.Error()))
			continue
		}

		createdRecords = append(createdRecords, recordID)
	}

	// Log audit for bulk create
	database.LogAudit(h.db, &entity.ID, nil, "BULK_CREATE", nil, models.JSONMap{
		"created_count": len(createdRecords),
		"error_count":   len(errors),
		"record_ids":    createdRecords,
	}, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	response := gin.H{
		"created_count": len(createdRecords),
		"record_ids":    createdRecords,
		"success":       len(errors) == 0,
	}

	if len(errors) > 0 {
		response["errors"] = errors
		response["error_count"] = len(errors)
	}

	if len(createdRecords) == 0 {
		c.JSON(http.StatusBadRequest, errorResponse("No records created", errors...))
	} else if len(errors) > 0 {
		c.JSON(http.StatusPartialContent, Response{
			Success: false,
			Message: "Partial success - some records failed to create",
			Data:    response,
			Errors:  errors,
		})
	} else {
		c.JSON(http.StatusCreated, successResponse(response))
	}
}

// BulkUpdateRecords updates multiple records at once
func (h *APIHandlers) BulkUpdateRecords(c *gin.Context) {
	entityCode := c.Param("entity")
	
	entity, err := database.GetEntityByCode(h.db, entityCode)
	if err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Entity not found"))
		return
	}

	userID, _ := middleware.GetUserID(c)
	
	// Check update permission
	canUpdate, err := database.CheckUserPermission(h.db, userID, entity.ID, "UPDATE")
	if err != nil || !canUpdate {
		c.JSON(http.StatusForbidden, errorResponse("Permission denied"))
		return
	}

	var bulkData []struct {
		ID   uint                   `json:"id" binding:"required"`
		Data map[string]interface{} `json:"data" binding:"required"`
	}

	if err := c.ShouldBindJSON(&bulkData); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid JSON data", err.Error()))
		return
	}

	if len(bulkData) == 0 {
		c.JSON(http.StatusBadRequest, errorResponse("No data provided"))
		return
	}

	if len(bulkData) > 100 {
		c.JSON(http.StatusBadRequest, errorResponse("Maximum 100 records allowed per bulk operation"))
		return
	}

	dataHandler := &DataHandlers{db: h.db}
	var updatedRecords []uint
	var errors []string

	// Process each record
	for i, updateData := range bulkData {
		// Validate required fields
		if err := dataHandler.validateRequiredFields(entity, updateData.Data); err != nil {
			errors = append(errors, fmt.Sprintf("Record %d: %s", i+1, err.Error()))
			continue
		}

		// Update record
		if err := dataHandler.updateEntityRecord(entity, updateData.ID, updateData.Data, userID); err != nil {
			errors = append(errors, fmt.Sprintf("Record %d: %s", i+1, err.Error()))
			continue
		}

		updatedRecords = append(updatedRecords, updateData.ID)
	}

	// Log audit for bulk update
	database.LogAudit(h.db, &entity.ID, nil, "BULK_UPDATE", nil, models.JSONMap{
		"updated_count": len(updatedRecords),
		"error_count":   len(errors),
		"record_ids":    updatedRecords,
	}, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	response := gin.H{
		"updated_count": len(updatedRecords),
		"record_ids":    updatedRecords,
		"success":       len(errors) == 0,
	}

	if len(errors) > 0 {
		response["errors"] = errors
		response["error_count"] = len(errors)
	}

	if len(updatedRecords) == 0 {
		c.JSON(http.StatusBadRequest, errorResponse("No records updated", errors...))
	} else if len(errors) > 0 {
		c.JSON(http.StatusPartialContent, Response{
			Success: false,
			Message: "Partial success - some records failed to update",
			Data:    response,
			Errors:  errors,
		})
	} else {
		c.JSON(http.StatusOK, successResponse(response))
	}
}

// Export functionality

// ExportRecords exports records in various formats
func (h *APIHandlers) ExportRecords(c *gin.Context) {
	entityCode := c.Param("entity")
	format := c.Query("format") // csv, excel, json
	
	if format == "" {
		format = "csv"
	}

	entity, err := database.GetEntityByCode(h.db, entityCode)
	if err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Entity not found"))
		return
	}

	userID, _ := middleware.GetUserID(c)
	
	// Check export permission
	canExport, err := database.CheckUserPermission(h.db, userID, entity.ID, "EXPORT")
	if err != nil || !canExport {
		c.JSON(http.StatusForbidden, errorResponse("Export permission denied"))
		return
	}

	// Get all records (up to a reasonable limit)
	dataHandler := &DataHandlers{db: h.db}
	records, _, err := dataHandler.getEntityRecords(entity.ID, 0, 10000, "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to retrieve records for export", err.Error()))
		return
	}

	// Log audit
	database.LogAudit(h.db, &entity.ID, nil, "EXPORT", nil, models.JSONMap{
		"format":       format,
		"record_count": len(records),
	}, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	switch format {
	case "json":
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s_export.json", entity.EntityCode))
		c.JSON(http.StatusOK, gin.H{
			"entity":  entity.EntityCode,
			"records": records,
			"exported_at": time.Now(),
		})
	case "csv":
		// TODO: Implement CSV export
		c.JSON(http.StatusNotImplemented, errorResponse("CSV export not yet implemented"))
	case "excel":
		// TODO: Implement Excel export
		c.JSON(http.StatusNotImplemented, errorResponse("Excel export not yet implemented"))
	default:
		c.JSON(http.StatusBadRequest, errorResponse("Unsupported export format"))
	}
}