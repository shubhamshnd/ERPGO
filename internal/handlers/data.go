package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"erp-system/internal/database"
	"erp-system/internal/middleware"
	"erp-system/internal/models"
)

// ListRecords displays a list of records for an entity
func (h *DataHandlers) ListRecords(c *gin.Context) {
	entityCode := c.Param("entity")
	
	// Get entity information
	entity, err := database.GetEntityByCode(h.db, entityCode)
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"title":   "Entity Not Found",
			"message": "The requested entity does not exist",
		})
		return
	}

	userID, _ := middleware.GetUserID(c)
	
	// Check read permission
	canRead, err := database.CheckUserPermission(h.db, userID, entity.ID, "READ")
	if err != nil || !canRead {
		c.HTML(http.StatusForbidden, "error.html", gin.H{
			"title":   "Access Denied",
			"message": "You don't have permission to view this data",
		})
		return
	}

	// Get list form for the entity
	form, err := database.GetFormForEntity(h.db, entity.ID, "list")
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"title":   "Configuration Error",
			"message": "List form not configured for this entity",
		})
		return
	}

	// Get pagination parameters
	page, limit := getPaginationParams(c)
	offset := calculateOffset(page, limit)

	// Get records using EAV pattern
	records, total, err := h.getEntityRecords(entity.ID, offset, limit, "")
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"title":   "Database Error",
			"message": "Failed to retrieve records",
		})
		return
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	// Check permissions for actions
	canCreate, _ := database.CheckUserPermission(h.db, userID, entity.ID, "CREATE")
	canUpdate, _ := database.CheckUserPermission(h.db, userID, entity.ID, "UPDATE")
	canDelete, _ := database.CheckUserPermission(h.db, userID, entity.ID, "DELETE")

	c.HTML(http.StatusOK, "data/list.html", gin.H{
		"title":       entity.GetDisplayName(),
		"entity":      entity,
		"form":        form,
		"records":     records,
		"page":        page,
		"limit":       limit,
		"total":       total,
		"total_pages": totalPages,
		"has_prev":    page > 1,
		"has_next":    page < totalPages,
		"prev_page":   page - 1,
		"next_page":   page + 1,
		"can_create":  canCreate,
		"can_update":  canUpdate,
		"can_delete":  canDelete,
	})
}

// CreateRecordForm displays the create form for a new record
func (h *DataHandlers) CreateRecordForm(c *gin.Context) {
	entityCode := c.Param("entity")
	
	entity, err := database.GetEntityByCode(h.db, entityCode)
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"title":   "Entity Not Found",
			"message": "The requested entity does not exist",
		})
		return
	}

	userID, _ := middleware.GetUserID(c)
	
	// Check create permission
	canCreate, err := database.CheckUserPermission(h.db, userID, entity.ID, "CREATE")
	if err != nil || !canCreate {
		c.HTML(http.StatusForbidden, "error.html", gin.H{
			"title":   "Access Denied",
			"message": "You don't have permission to create records",
		})
		return
	}

	// Get create form
	form, err := database.GetFormForEntity(h.db, entity.ID, "create")
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"title":   "Configuration Error",
			"message": "Create form not configured for this entity",
		})
		return
	}

	// Get lookup data for lookup fields
	lookupData, err := h.getLookupDataForForm(form)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"title":   "Data Error",
			"message": "Failed to load lookup data",
		})
		return
	}

	c.HTML(http.StatusOK, "data/create.html", gin.H{
		"title":       "Create " + entity.GetDisplayName(),
		"entity":      entity,
		"form":        form,
		"lookup_data": lookupData,
	})
}

// CreateRecord handles creation of a new record
func (h *DataHandlers) CreateRecord(c *gin.Context) {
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

	// Parse form data
	var formData map[string]interface{}
	if err := c.ShouldBindJSON(&formData); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid form data", err.Error()))
		return
	}

	// Validate required fields
	if err := h.validateRequiredFields(entity, formData); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Validation failed", err.Error()))
		return
	}

	// Create record using EAV pattern
	recordID, err := h.createEntityRecord(entity, formData, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("Failed to create record", err.Error()))
		return
	}

	// Log audit
	database.LogAudit(h.db, &entity.ID, &recordID, "CREATE", nil, models.JSONMap{
		"record_id": recordID,
		"data":      formData,
	}, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	c.JSON(http.StatusCreated, successResponse(gin.H{
		"record_id": recordID,
		"message":   "Record created successfully",
	}))
}

// ViewRecord displays a single record
func (h *DataHandlers) ViewRecord(c *gin.Context) {
	entityCode := c.Param("entity")
	recordIDStr := c.Param("id")
	
	recordID, err := strconv.ParseUint(recordIDStr, 10, 32)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{
			"title":   "Invalid Request",
			"message": "Invalid record ID",
		})
		return
	}

	entity, err := database.GetEntityByCode(h.db, entityCode)
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"title":   "Entity Not Found",
			"message": "The requested entity does not exist",
		})
		return
	}

	userID, _ := middleware.GetUserID(c)
	
	// Check read permission
	canRead, err := database.CheckUserPermission(h.db, userID, entity.ID, "READ")
	if err != nil || !canRead {
		c.HTML(http.StatusForbidden, "error.html", gin.H{
			"title":   "Access Denied",
			"message": "You don't have permission to view this record",
		})
		return
	}

	// Get view form
	form, err := database.GetFormForEntity(h.db, entity.ID, "view")
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"title":   "Configuration Error",
			"message": "View form not configured for this entity",
		})
		return
	}

	// Get record data
	record, err := h.getEntityRecord(entity.ID, uint(recordID))
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"title":   "Record Not Found",
			"message": "The requested record does not exist",
		})
		return
	}

	// Check permissions for actions
	canUpdate, _ := database.CheckUserPermission(h.db, userID, entity.ID, "UPDATE")
	canDelete, _ := database.CheckUserPermission(h.db, userID, entity.ID, "DELETE")

	// Log view audit
	recordIDUint := uint(recordID)
	database.LogAudit(h.db, &entity.ID, &recordIDUint, "VIEW", nil, nil, userID, c.ClientIP(), c.GetHeader("User-Agent"), middleware.GetSessionID(c))

	c.HTML(http.StatusOK, "data/view.html", gin.H{
		"title":      entity.GetDisplayName() + " - View",
		"entity":     entity,
		"form":       form,
		"record":     record,
		"record_id":  recordID,
		"can_update": canUpdate,
		"can_delete": canDelete,
	})
}

// EditRecordForm displays the edit form for a record
func (h *DataHandlers) EditRecordForm(c *gin.Context) {
	entityCode := c.Param("entity")
	recordIDStr := c.Param("id")
	
	recordID, err := strconv.ParseUint(recordIDStr, 10, 32)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{
			"title":   "Invalid Request",
			"message": "Invalid record ID",
		})
		return
	}

	entity, err := database.GetEntityByCode(h.db, entityCode)
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"title":   "Entity Not Found",
			"message": "The requested entity does not exist",
		})
		return
	}

	userID, _ := middleware.GetUserID(c)
	
	// Check update permission
	canUpdate, err := database.CheckUserPermission(h.db, userID, entity.ID, "UPDATE")
	if err != nil || !canUpdate {
		c.HTML(http.StatusForbidden, "error.html", gin.H{
			"title":   "Access Denied",
			"message": "You don't have permission to edit this record",
		})
		return
	}

	// Get edit form
	form, err := database.GetFormForEntity(h.db, entity.ID, "edit")
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"title":   "Configuration Error",
			"message": "Edit form not configured for this entity",
		})
		return
	}

	// Get record data
	record, err := h.getEntityRecord(entity.ID, uint(recordID))
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"title":   "Record Not Found",
			"message": "The requested record does not exist",
		})
		return
	}

	// Get lookup data for lookup fields
	lookupData, err := h.getLookupDataForForm(form)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"title":   "Data Error",
			"message": "Failed to load lookup data",
		})
		return
	}

	c.HTML(http.StatusOK, "data/edit.html", gin.H{
		"title":       entity.GetDisplayName() + " - Edit",
		"entity":      entity,
		"form":        form,
		"record":      record,
		"record_id":   recordID,
		"lookup_data": lookupData,
	})
}

// UpdateRecord handles updating an existing record
func (h *DataHandlers) UpdateRecord(c *gin.Context) {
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

	// Parse form data
	var formData map[string]interface{}
	if err := c.ShouldBindJSON(&formData); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Invalid form data", err.Error()))
		return
	}

	// Get existing record for audit
	oldRecord, err := h.getEntityRecord(entity.ID, uint(recordID))
	if err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Record not found"))
		return
	}

	// Validate required fields
	if err := h.validateRequiredFields(entity, formData); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("Validation failed", err.Error()))
		return
	}

	// Update record using EAV pattern
	if err := h.updateEntityRecord(entity, uint(recordID), formData, userID); err != nil {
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

	c.JSON(http.StatusOK, successResponse(gin.H{
		"record_id": recordID,
		"message":   "Record updated successfully",
	}))
}

// DeleteRecord handles deletion of a record
func (h *DataHandlers) DeleteRecord(c *gin.Context) {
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

	// Get record for audit before deletion
	record, err := h.getEntityRecord(entity.ID, uint(recordID))
	if err != nil {
		c.JSON(http.StatusNotFound, errorResponse("Record not found"))
		return
	}

	// Soft delete the record by updating status
	if err := h.deleteEntityRecord(entity.ID, uint(recordID), userID); err != nil {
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

// Helper functions for EAV data management

// getEntityRecords retrieves records for an entity using EAV pattern
func (h *DataHandlers) getEntityRecords(entityID uint, offset, limit int, filter string) ([]map[string]interface{}, int64, error) {
	// Get total count
	var total int64
	countQuery := h.db.Model(&models.EntityRecord{}).Where("entity_id = ? AND status != ?", entityID, "deleted")
	if filter != "" {
		countQuery = countQuery.Where("display_name LIKE ?", "%"+filter+"%")
	}
	countQuery.Count(&total)

	// Get records
	var entityRecords []models.EntityRecord
	query := h.db.Where("entity_id = ? AND status != ?", entityID, "deleted").
		Offset(offset).Limit(limit).Order("created_at DESC")
	
	if filter != "" {
		query = query.Where("display_name LIKE ?", "%"+filter+"%")
	}
	
	if err := query.Find(&entityRecords).Error; err != nil {
		return nil, 0, err
	}

	// Convert to map format with field data
	var records []map[string]interface{}
	for _, record := range entityRecords {
		recordData, err := h.getEntityRecord(entityID, record.RecordID)
		if err != nil {
			continue
		}
		
		recordData["id"] = record.RecordID
		recordData["record_guid"] = record.RecordGUID
		recordData["status"] = record.Status
		recordData["created_at"] = record.CreatedAt
		recordData["updated_at"] = record.UpdatedAt
		
		records = append(records, recordData)
	}

	return records, total, nil
}

// getEntityRecord retrieves a single record with all field data
func (h *DataHandlers) getEntityRecord(entityID, recordID uint) (map[string]interface{}, error) {
	var entityData []models.EntityData
	if err := h.db.Preload("Field").Where("entity_id = ? AND record_id = ?", entityID, recordID).Find(&entityData).Error; err != nil {
		return nil, err
	}

	record := make(map[string]interface{})
	
	for _, data := range entityData {
		fieldCode := data.Field.FieldCode
		
		switch data.Field.DataType {
		case "string", "text":
			record[fieldCode] = data.StringValue
		case "number", "decimal":
			record[fieldCode] = data.NumberValue
		case "date":
			record[fieldCode] = data.DateValue
		case "datetime":
			record[fieldCode] = data.DatetimeValue
		case "boolean":
			record[fieldCode] = data.BooleanValue
		case "lookup":
			record[fieldCode] = data.LookupRecordID
			// Also include display value for lookup
			if data.LookupRecordID != nil && data.Field.LookupEntity != nil {
				if displayValue, err := h.getLookupDisplayValue(data.Field.LookupEntity.ID, *data.LookupRecordID, data.Field.LookupDisplayField); err == nil {
					record[fieldCode+"_display"] = displayValue
				}
			}
		case "file":
			record[fieldCode] = data.FilePath
		default:
			record[fieldCode] = data.StringValue
		}
	}

	return record, nil
}

// createEntityRecord creates a new record using EAV pattern
func (h *DataHandlers) createEntityRecord(entity *models.Entity, formData map[string]interface{}, userID uint) (uint, error) {
	// Start transaction
	tx := h.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Get next record ID for this entity
	var lastRecord models.EntityRecord
	var recordID uint = 1
	if err := tx.Where("entity_id = ?", entity.ID).Order("record_id DESC").First(&lastRecord).Error; err == nil {
		recordID = lastRecord.RecordID + 1
	}

	// Create entity record header
	record := models.EntityRecord{
		EntityID:    entity.ID,
		RecordID:    recordID,
		RecordGUID:  uuid.New().String(),
		Status:      "active",
		CreatedBy:   userID,
	}

	if err := tx.Create(&record).Error; err != nil {
		tx.Rollback()
		return 0, err
	}

	// Create field data
	for _, field := range entity.Fields {
		if !field.IsActive {
			continue
		}

		value, exists := formData[field.FieldCode]
		if !exists && field.DefaultValue != "" {
			value = field.DefaultValue
		}

		if value == nil || value == "" {
			if field.IsRequired {
				tx.Rollback()
				return 0, fmt.Errorf("required field %s is missing", field.FieldName)
			}
			continue
		}

		entityData := models.EntityData{
			EntityID:  entity.ID,
			RecordID:  recordID,
			FieldID:   field.ID,
			CreatedBy: userID,
		}

		// Set value based on field type
		switch field.DataType {
		case "string", "text":
			entityData.StringValue = fmt.Sprintf("%v", value)
		case "number", "decimal":
			if floatVal, ok := value.(float64); ok {
				entityData.NumberValue = &floatVal
			}
		case "date", "datetime":
			if timeStr, ok := value.(string); ok {
				if parsedTime, err := time.Parse("2006-01-02T15:04:05Z", timeStr); err == nil {
					if field.DataType == "date" {
						entityData.DateValue = &parsedTime
					} else {
						entityData.DatetimeValue = &parsedTime
					}
				}
			}
		case "boolean":
			if boolVal, ok := value.(bool); ok {
				entityData.BooleanValue = &boolVal
			}
		case "lookup":
			if lookupID, ok := value.(float64); ok {
				lookupUint := uint(lookupID)
				entityData.LookupRecordID = &lookupUint
			}
		default:
			entityData.StringValue = fmt.Sprintf("%v", value)
		}

		if err := tx.Create(&entityData).Error; err != nil {
			tx.Rollback()
			return 0, err
		}
	}

	// Update display name
	if entity.DisplayField != "" {
		if displayValue, exists := formData[strings.ToUpper(entity.DisplayField)]; exists {
			record.DisplayName = fmt.Sprintf("%v", displayValue)
			tx.Save(&record)
		}
	}

	tx.Commit()
	return recordID, nil
}

// updateEntityRecord updates an existing record using EAV pattern
func (h *DataHandlers) updateEntityRecord(entity *models.Entity, recordID uint, formData map[string]interface{}, userID uint) error {
	tx := h.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Update or create field data
	for _, field := range entity.Fields {
		if !field.IsActive || field.FieldCode == "ID" || field.FieldCode == "CREATED_AT" {
			continue // Skip system fields
		}

		value, exists := formData[field.FieldCode]
		
		// Find existing data
		var entityData models.EntityData
		err := tx.Where("entity_id = ? AND record_id = ? AND field_id = ?", entity.ID, recordID, field.ID).First(&entityData).Error
		
		if err != nil && err != gorm.ErrRecordNotFound {
			tx.Rollback()
			return err
		}

		if err == gorm.ErrRecordNotFound {
			// Create new data entry
			entityData = models.EntityData{
				EntityID:  entity.ID,
				RecordID:  recordID,
				FieldID:   field.ID,
				CreatedBy: userID,
			}
		} else {
			// Update existing entry
			entityData.UpdatedBy = &userID
		}

		// Clear previous values
		entityData.StringValue = ""
		entityData.NumberValue = nil
		entityData.DateValue = nil
		entityData.DatetimeValue = nil
		entityData.BooleanValue = nil
		entityData.LookupRecordID = nil

		if exists && value != nil && value != "" {
			// Set value based on field type
			switch field.DataType {
			case "string", "text":
				entityData.StringValue = fmt.Sprintf("%v", value)
			case "number", "decimal":
				if floatVal, ok := value.(float64); ok {
					entityData.NumberValue = &floatVal
				}
			case "date", "datetime":
				if timeStr, ok := value.(string); ok {
					if parsedTime, err := time.Parse("2006-01-02T15:04:05Z", timeStr); err == nil {
						if field.DataType == "date" {
							entityData.DateValue = &parsedTime
						} else {
							entityData.DatetimeValue = &parsedTime
						}
					}
				}
			case "boolean":
				if boolVal, ok := value.(bool); ok {
					entityData.BooleanValue = &boolVal
				}
			case "lookup":
				if lookupID, ok := value.(float64); ok {
					lookupUint := uint(lookupID)
					entityData.LookupRecordID = &lookupUint
				}
			default:
				entityData.StringValue = fmt.Sprintf("%v", value)
			}
		}

		if err := tx.Save(&entityData).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	// Update record header
	var record models.EntityRecord
	if err := tx.Where("entity_id = ? AND record_id = ?", entity.ID, recordID).First(&record).Error; err != nil {
		tx.Rollback()
		return err
	}

	record.UpdatedBy = &userID
	if entity.DisplayField != "" {
		if displayValue, exists := formData[strings.ToUpper(entity.DisplayField)]; exists {
			record.DisplayName = fmt.Sprintf("%v", displayValue)
		}
	}

	if err := tx.Save(&record).Error; err != nil {
		tx.Rollback()
		return err
	}

	tx.Commit()
	return nil
}

// deleteEntityRecord soft deletes a record
func (h *DataHandlers) deleteEntityRecord(entityID, recordID, userID uint) error {
	var record models.EntityRecord
	if err := h.db.Where("entity_id = ? AND record_id = ?", entityID, recordID).First(&record).Error; err != nil {
		return err
	}

	record.Status = "deleted"
	record.UpdatedBy = &userID
	
	return h.db.Save(&record).Error
}

// validateRequiredFields validates that all required fields have values
func (h *DataHandlers) validateRequiredFields(entity *models.Entity, formData map[string]interface{}) error {
	for _, field := range entity.Fields {
		if !field.IsActive || !field.IsRequired {
			continue
		}

		value, exists := formData[field.FieldCode]
		if !exists || value == nil || value == "" {
			return fmt.Errorf("required field '%s' is missing or empty", field.FieldName)
		}
	}
	return nil
}

// getLookupDataForForm retrieves lookup data for all lookup fields in a form
func (h *DataHandlers) getLookupDataForForm(form *models.EntityForm) (map[string][]map[string]interface{}, error) {
	lookupData := make(map[string][]map[string]interface{})

	for _, fieldLayout := range form.FieldLayouts {
		if fieldLayout.Field.DataType == "lookup" && fieldLayout.Field.LookupEntityID != nil {
			lookupRecords, err := h.getLookupRecords(*fieldLayout.Field.LookupEntityID, fieldLayout.Field.LookupDisplayField)
			if err != nil {
				return nil, err
			}
			lookupData[fieldLayout.Field.FieldCode] = lookupRecords
		}
	}

	return lookupData, nil
}

// getLookupRecords retrieves records for lookup fields
func (h *DataHandlers) getLookupRecords(entityID uint, displayField string) ([]map[string]interface{}, error) {
	records, _, err := h.getEntityRecords(entityID, 0, 1000, "") // Get up to 1000 lookup records
	if err != nil {
		return nil, err
	}

	var lookupRecords []map[string]interface{}
	for _, record := range records {
		lookupRecord := map[string]interface{}{
			"id":    record["id"],
			"value": record["id"],
			"label": record[strings.ToUpper(displayField)],
		}
		lookupRecords = append(lookupRecords, lookupRecord)
	}

	return lookupRecords, nil
}

// getLookupDisplayValue gets the display value for a lookup field
func (h *DataHandlers) getLookupDisplayValue(entityID, recordID uint, displayField string) (string, error) {
	record, err := h.getEntityRecord(entityID, recordID)
	if err != nil {
		return "", err
	}

	if value, exists := record[strings.ToUpper(displayField)]; exists {
		return fmt.Sprintf("%v", value), nil
	}

	return "", fmt.Errorf("display field not found")
}