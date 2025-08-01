package database

import (
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"erp-system/internal/models"
)

// AutoMigrate runs all database migrations
func AutoMigrate(db *gorm.DB) error {
	log.Println("Running database migrations...")

	// Core system tables
	err := db.AutoMigrate(
		&models.User{},
		&models.Role{},
		&models.Module{},
		&models.Entity{},
		&models.EntityField{},
		&models.EntityForm{},
		&models.FormSection{},
		&models.FormFieldLayout{},
		&models.EntityRelationship{},
		&models.ModulePermission{},
		&models.EntityPermission{},
		&models.FieldPermission{},
		&models.MasterCategory{},
		&models.MasterDataItem{},
		&models.MasterDataAttribute{},
		&models.MasterDataValue{},
		&models.EntityRecord{},
		&models.EntityData{},
		&models.AuditLog{},
		&models.FileAttachment{},
		&models.RecordComment{},
		&models.SystemConfiguration{},
	)

	if err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	// Create indexes for better performance
	if err := createIndexes(db); err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}

	log.Println("Database migrations completed successfully")
	return nil
}

// createIndexes creates additional database indexes for performance
func createIndexes(db *gorm.DB) error {
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_modules_active ON modules(is_active, sort_order)",
		"CREATE INDEX IF NOT EXISTS idx_entities_module ON entities(module_id, is_active)",
		"CREATE INDEX IF NOT EXISTS idx_entity_fields_entity ON entity_fields(entity_id, is_active, sort_order)",
		"CREATE INDEX IF NOT EXISTS idx_entity_data_record ON entity_data(entity_id, record_id)",
		"CREATE INDEX IF NOT EXISTS idx_entity_data_lookup ON entity_data(lookup_record_id)",
		"CREATE INDEX IF NOT EXISTS idx_audit_log_entity_record ON audit_log(entity_id, record_id)",
		"CREATE INDEX IF NOT EXISTS idx_audit_log_user_date ON audit_log(user_id, created_at)",
		"CREATE INDEX IF NOT EXISTS idx_master_data_hierarchy ON master_data_items(category_id, parent_item_id)",
		"CREATE INDEX IF NOT EXISTS idx_master_data_active ON master_data_items(category_id, is_active)",
	}

	for _, index := range indexes {
		if err := db.Exec(index).Error; err != nil {
			log.Printf("Warning: Failed to create index: %s - %v", index, err)
		}
	}

	return nil
}

// SeedInitialData creates initial system data
func SeedInitialData(db *gorm.DB) error {
	log.Println("Seeding initial data...")

	// Check if admin user already exists
	var adminUser models.User
	if err := db.Where("username = ?", "admin").First(&adminUser).Error; err == nil {
		log.Println("Initial data already exists, skipping seed")
		return nil
	}

	// Create admin user
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	admin := models.User{
		Username:     "admin",
		Email:        "admin@company.com",
		PasswordHash: string(hashedPassword),
		FirstName:    "System",
		LastName:     "Administrator",
		IsActive:     true,
		IsAdmin:      true,
	}

	if err := db.Create(&admin).Error; err != nil {
		return fmt.Errorf("failed to create admin user: %w", err)
	}

	// Create system roles
	roles := []models.Role{
		{
			RoleCode:     "SYSTEM_ADMIN",
			RoleName:     "System Administrator",
			Description:  "Full system access and configuration rights",
			IsSystemRole: true,
			CreatedBy:    admin.ID,
		},
		{
			RoleCode:     "MODULE_ADMIN",
			RoleName:     "Module Administrator",
			Description:  "Can configure modules and entities",
			IsSystemRole: true,
			CreatedBy:    admin.ID,
		},
		{
			RoleCode:     "DATA_ENTRY",
			RoleName:     "Data Entry User",
			Description:  "Can create and edit records",
			IsSystemRole: true,
			CreatedBy:    admin.ID,
		},
		{
			RoleCode:     "READ_ONLY",
			RoleName:     "Read Only User",
			Description:  "Can only view records",
			IsSystemRole: true,
			CreatedBy:    admin.ID,
		},
	}

	for _, role := range roles {
		if err := db.Create(&role).Error; err != nil {
			return fmt.Errorf("failed to create role %s: %w", role.RoleCode, err)
		}
	}

	// Assign admin role to admin user
	var adminRole models.Role
	if err := db.Where("role_code = ?", "SYSTEM_ADMIN").First(&adminRole).Error; err != nil {
		return fmt.Errorf("failed to find admin role: %w", err)
	}

	admin.Roles = []models.Role{adminRole}
	if err := db.Model(&admin).Association("Roles").Replace(admin.Roles); err != nil {
		return fmt.Errorf("failed to assign admin role: %w", err)
	}

	// Create initial system modules
	modules := []models.Module{
		{
			ModuleCode:  "SYSTEM",
			ModuleName:  "System Administration",
			Description: "Core system configuration and user management",
			Icon:        "sap-icon://settings",
			Color:       "#0073e6",
			SortOrder:   1,
			IsActive:    true,
			CreatedBy:   admin.ID,
		},
		{
			ModuleCode:  "MASTER_DATA",
			ModuleName:  "Master Data",
			Description: "Master data management and configuration",
			Icon:        "sap-icon://database",
			Color:       "#107e3e",
			SortOrder:   2,
			IsActive:    true,
			CreatedBy:   admin.ID,
		},
	}

	for _, module := range modules {
		if err := db.Create(&module).Error; err != nil {
			return fmt.Errorf("failed to create module %s: %w", module.ModuleCode, err)
		}
	}

	// Create initial master data categories
	categories := []models.MasterCategory{
		{
			CategoryCode:     "STATUS_VALUES",
			CategoryName:     "Status Values",
			Description:      "Common status values used across the system",
			SupportsHierarchy: false,
			HierarchyLevels:  1,
			IsSystemCategory: true,
			CreatedBy:        admin.ID,
		},
		{
			CategoryCode:     "PRIORITY_LEVELS",
			CategoryName:     "Priority Levels",
			Description:      "Priority levels for tasks and records",
			SupportsHierarchy: false,
			HierarchyLevels:  1,
			IsSystemCategory: true,
			CreatedBy:        admin.ID,
		},
	}

	for _, category := range categories {
		if err := db.Create(&category).Error; err != nil {
			return fmt.Errorf("failed to create master category %s: %w", category.CategoryCode, err)
		}
	}

	// Create master data items for status values
	var statusCategory models.MasterCategory
	if err := db.Where("category_code = ?", "STATUS_VALUES").First(&statusCategory).Error; err != nil {
		return fmt.Errorf("failed to find status category: %w", err)
	}

	statusItems := []models.MasterDataItem{
		{
			CategoryID:     statusCategory.ID,
			ItemCode:       "ACTIVE",
			ItemName:       "Active",
			HierarchyLevel: 0,
			IsActive:       true,
			CreatedBy:      admin.ID,
		},
		{
			CategoryID:     statusCategory.ID,
			ItemCode:       "INACTIVE",
			ItemName:       "Inactive",
			HierarchyLevel: 0,
			IsActive:       true,
			CreatedBy:      admin.ID,
		},
		{
			CategoryID:     statusCategory.ID,
			ItemCode:       "PENDING",
			ItemName:       "Pending",
			HierarchyLevel: 0,
			IsActive:       true,
			CreatedBy:      admin.ID,
		},
		{
			CategoryID:     statusCategory.ID,
			ItemCode:       "COMPLETED",
			ItemName:       "Completed",
			HierarchyLevel: 0,
			IsActive:       true,
			CreatedBy:      admin.ID,
		},
	}

	for _, item := range statusItems {
		if err := db.Create(&item).Error; err != nil {
			return fmt.Errorf("failed to create status item %s: %w", item.ItemCode, err)
		}
	}

	// Create priority level items
	var priorityCategory models.MasterCategory
	if err := db.Where("category_code = ?", "PRIORITY_LEVELS").First(&priorityCategory).Error; err != nil {
		return fmt.Errorf("failed to find priority category: %w", err)
	}

	priorityItems := []models.MasterDataItem{
		{
			CategoryID:     priorityCategory.ID,
			ItemCode:       "LOW",
			ItemName:       "Low Priority",
			HierarchyLevel: 0,
			IsActive:       true,
			CreatedBy:      admin.ID,
		},
		{
			CategoryID:     priorityCategory.ID,
			ItemCode:       "MEDIUM",
			ItemName:       "Medium Priority",
			HierarchyLevel: 0,
			IsActive:       true,
			CreatedBy:      admin.ID,
		},
		{
			CategoryID:     priorityCategory.ID,
			ItemCode:       "HIGH",
			ItemName:       "High Priority",
			HierarchyLevel: 0,
			IsActive:       true,
			CreatedBy:      admin.ID,
		},
		{
			CategoryID:     priorityCategory.ID,
			ItemCode:       "CRITICAL",
			ItemName:       "Critical Priority",
			HierarchyLevel: 0,
			IsActive:       true,
			CreatedBy:      admin.ID,
		},
	}

	for _, item := range priorityItems {
		if err := db.Create(&item).Error; err != nil {
			return fmt.Errorf("failed to create priority item %s: %w", item.ItemCode, err)
		}
	}

	// Create system configuration defaults
	configs := []models.SystemConfiguration{
		{
			ConfigGroup:    "SYSTEM",
			ConfigKey:      "COMPANY_NAME",
			ConfigValue:    "ERP System",
			DataType:       "string",
			Description:    "Company name displayed in the system",
			IsSystemConfig: true,
		},
		{
			ConfigGroup:    "SYSTEM",
			ConfigKey:      "TIMEZONE",
			ConfigValue:    "UTC",
			DataType:       "string",
			Description:    "Default system timezone",
			IsSystemConfig: true,
		},
		{
			ConfigGroup:    "SYSTEM",
			ConfigKey:      "DATE_FORMAT",
			ConfigValue:    "DD/MM/YYYY",
			DataType:       "string",
			Description:    "Default date format",
			IsSystemConfig: true,
		},
		{
			ConfigGroup:    "SYSTEM",
			ConfigKey:      "RECORDS_PER_PAGE",
			ConfigValue:    "20",
			DataType:       "number",
			Description:    "Default number of records per page",
			IsSystemConfig: true,
		},
	}

	for _, config := range configs {
		if err := db.Create(&config).Error; err != nil {
			return fmt.Errorf("failed to create system config %s: %w", config.ConfigKey, err)
		}
	}

	log.Printf("Initial data seeded successfully. Admin user created with username: %s, password: admin123", admin.Username)
	return nil
}

// CreateSampleModule creates a sample module with entities for demonstration
func CreateSampleModule(db *gorm.DB, userID uint) error {
	log.Println("Creating sample vessel operations module...")

	// Create Vessel Operations Module
	module := models.Module{
		ModuleCode:  "VESSEL_OPS",
		ModuleName:  "Vessel Operations",
		Description: "Complete vessel operations management system",
		Icon:        "sap-icon://flight",
		Color:       "#0073e6",
		SortOrder:   10,
		IsActive:    true,
		CreatedBy:   userID,
	}

	if err := db.Create(&module).Error; err != nil {
		return fmt.Errorf("failed to create vessel operations module: %w", err)
	}

	// Create Vessel entity
	vesselEntity := models.Entity{
		EntityCode:          "VESSELS",
		EntityName:          "Vessels",
		ModuleID:            module.ID,
		TableName:           "dyn_vessels",
		DisplayName:         "Vessel Master",
		Description:         "Master data for vessels",
		Icon:                "sap-icon://shipping-status",
		IsMasterData:        true,
		SupportsAttachments: true,
		SupportsComments:    true,
		AutoNumberField:     "vessel_code",
		AutoNumberFormat:    "VES-{####}",
		DisplayField:        "vessel_name",
		IsActive:            true,
		CreatedBy:           userID,
	}

	if err := db.Create(&vesselEntity).Error; err != nil {
		return fmt.Errorf("failed to create vessel entity: %w", err)
	}

	// Create Vessel Call entity
	vesselCallEntity := models.Entity{
		EntityCode:          "VESSEL_CALLS",
		EntityName:          "Vessel Calls",
		ModuleID:            module.ID,
		TableName:           "dyn_vessel_calls",
		DisplayName:         "Vessel Calls",
		Description:         "Track vessel arrivals and departures",
		Icon:                "sap-icon://calendar",
		IsMasterData:        false,
		SupportsAttachments: true,
		SupportsComments:    true,
		AutoNumberField:     "call_number",
		AutoNumberFormat:    "CALL-{YYYY}-{#####}",
		DisplayField:        "call_number",
		IsActive:            true,
		CreatedBy:           userID,
	}

	if err := db.Create(&vesselCallEntity).Error; err != nil {
		return fmt.Errorf("failed to create vessel call entity: %w", err)
	}

	// Create fields for Vessel entity
	vesselFields := []models.EntityField{
		{
			EntityID:       vesselEntity.ID,
			FieldCode:      "VESSEL_CODE",
			FieldName:      "Vessel Code",
			DatabaseColumn: "vessel_code",
			DataType:       "string",
			MaxLength:      func(i int) *int { return &i }(20),
			IsRequired:     true,
			IsUnique:       true,
			IsIndexed:      true,
			SortOrder:      1,
			IsActive:       true,
			CreatedBy:      userID,
		},
		{
			EntityID:       vesselEntity.ID,
			FieldCode:      "VESSEL_NAME",
			FieldName:      "Vessel Name",
			DatabaseColumn: "vessel_name",
			DataType:       "string",
			MaxLength:      func(i int) *int { return &i }(255),
			IsRequired:     true,
			SortOrder:      2,
			IsActive:       true,
			CreatedBy:      userID,
		},
		{
			EntityID:       vesselEntity.ID,
			FieldCode:      "IMO_NUMBER",
			FieldName:      "IMO Number",
			DatabaseColumn: "imo_number",
			DataType:       "string",
			MaxLength:      func(i int) *int { return &i }(10),
			IsUnique:       true,
			SortOrder:      3,
			IsActive:       true,
			CreatedBy:      userID,
		},
		{
			EntityID:       vesselEntity.ID,
			FieldCode:      "VESSEL_TYPE",
			FieldName:      "Vessel Type",
			DatabaseColumn: "vessel_type",
			DataType:       "string",
			MaxLength:      func(i int) *int { return &i }(100),
			SortOrder:      4,
			IsActive:       true,
			CreatedBy:      userID,
		},
		{
			EntityID:       vesselEntity.ID,
			FieldCode:      "LENGTH",
			FieldName:      "Length (m)",
			DatabaseColumn: "length_meters",
			DataType:       "number",
			DecimalPlaces:  func(i int) *int { return &i }(2),
			SortOrder:      5,
			IsActive:       true,
			CreatedBy:      userID,
		},
		{
			EntityID:       vesselEntity.ID,
			FieldCode:      "STATUS",
			FieldName:      "Status",
			DatabaseColumn: "status",
			DataType:       "string",
			DefaultValue:   "ACTIVE",
			SortOrder:      6,
			IsActive:       true,
			CreatedBy:      userID,
		},
	}

	for _, field := range vesselFields {
		if err := db.Create(&field).Error; err != nil {
			return fmt.Errorf("failed to create vessel field %s: %w", field.FieldCode, err)
		}
	}

	// Create fields for Vessel Call entity
	vesselCallFields := []models.EntityField{
		{
			EntityID:           vesselCallEntity.ID,
			FieldCode:          "CALL_NUMBER",
			FieldName:          "Call Number",
			DatabaseColumn:     "call_number",
			DataType:           "string",
			MaxLength:          func(i int) *int { return &i }(50),
			IsRequired:         true,
			IsUnique:           true,
			IsIndexed:          true,
			SortOrder:          1,
			IsActive:           true,
			CreatedBy:          userID,
		},
		{
			EntityID:           vesselCallEntity.ID,
			FieldCode:          "VESSEL_ID",
			FieldName:          "Vessel",
			DatabaseColumn:     "vessel_id",
			DataType:           "lookup",
			LookupEntityID:     &vesselEntity.ID,
			LookupDisplayField: "vessel_name",
			IsRequired:         true,
			SortOrder:          2,
			IsActive:           true,
			CreatedBy:          userID,
		},
		{
			EntityID:       vesselCallEntity.ID,
			FieldCode:      "ETA",
			FieldName:      "Estimated Arrival",
			DatabaseColumn: "eta",
			DataType:       "datetime",
			IsRequired:     true,
			SortOrder:      3,
			IsActive:       true,
			CreatedBy:      userID,
		},
		{
			EntityID:       vesselCallEntity.ID,
			FieldCode:      "ETD",
			FieldName:      "Estimated Departure",
			DatabaseColumn: "etd",
			DataType:       "datetime",
			SortOrder:      4,
			IsActive:       true,
			CreatedBy:      userID,
		},
		{
			EntityID:       vesselCallEntity.ID,
			FieldCode:      "ATA",
			FieldName:      "Actual Arrival",
			DatabaseColumn: "ata",
			DataType:       "datetime",
			SortOrder:      5,
			IsActive:       true,
			CreatedBy:      userID,
		},
		{
			EntityID:       vesselCallEntity.ID,
			FieldCode:      "ATD",
			FieldName:      "Actual Departure",
			DatabaseColumn: "atd",
			DataType:       "datetime",
			SortOrder:      6,
			IsActive:       true,
			CreatedBy:      userID,
		},
		{
			EntityID:       vesselCallEntity.ID,
			FieldCode:      "STATUS",
			FieldName:      "Call Status",
			DatabaseColumn: "call_status",
			DataType:       "string",
			DefaultValue:   "SCHEDULED",
			IsRequired:     true,
			SortOrder:      7,
			IsActive:       true,
			CreatedBy:      userID,
		},
		{
			EntityID:       vesselCallEntity.ID,
			FieldCode:      "BERTH",
			FieldName:      "Berth",
			DatabaseColumn: "berth",
			DataType:       "string",
			MaxLength:      func(i int) *int { return &i }(50),
			SortOrder:      8,
			IsActive:       true,
			CreatedBy:      userID,
		},
	}

	for _, field := range vesselCallFields {
		if err := db.Create(&field).Error; err != nil {
			return fmt.Errorf("failed to create vessel call field %s: %w", field.FieldCode, err)
		}
	}

	// Create default forms for entities
	if err := createDefaultForms(db, vesselEntity, userID); err != nil {
		return fmt.Errorf("failed to create vessel forms: %w", err)
	}

	if err := createDefaultForms(db, vesselCallEntity, userID); err != nil {
		return fmt.Errorf("failed to create vessel call forms: %w", err)
	}

	// Create relationship between vessels and vessel calls
	relationship := models.EntityRelationship{
		RelationshipName: "Vessel to Calls",
		ParentEntityID:   vesselEntity.ID,
		ChildEntityID:    vesselCallEntity.ID,
		RelationshipType: "one_to_many",
		ForeignKeyField:  "vessel_id",
		CascadeDelete:    false,
		IsActive:         true,
		CreatedBy:        userID,
	}

	if err := db.Create(&relationship).Error; err != nil {
		return fmt.Errorf("failed to create vessel relationship: %w", err)
	}

	log.Println("Sample vessel operations module created successfully")
	return nil
}

// createDefaultForms creates default forms for an entity
func createDefaultForms(db *gorm.DB, entity models.Entity, userID uint) error {
	formTypes := []string{"create", "edit", "view", "list"}

	for _, formType := range formTypes {
		form := models.EntityForm{
			FormCode:   fmt.Sprintf("%s_%s_FORM", entity.EntityCode, formType),
			FormName:   fmt.Sprintf("%s %s Form", entity.EntityName, formType),
			EntityID:   entity.ID,
			FormType:   formType,
			LayoutType: "single_column",
			IsDefault:  true,
			IsActive:   true,
			CreatedBy:  userID,
		}

		if err := db.Create(&form).Error; err != nil {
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

		if err := db.Create(&section).Error; err != nil {
			return fmt.Errorf("failed to create form section: %w", err)
		}

		// Add all entity fields to the form
		var fields []models.EntityField
		if err := db.Where("entity_id = ? AND is_active = ?", entity.ID, true).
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

			if err := db.Create(&fieldLayout).Error; err != nil {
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

// LogAudit creates an audit log entry
func LogAudit(db *gorm.DB, entityID, recordID *uint, actionType string, oldValues, newValues models.JSONMap, userID uint, ipAddress, userAgent, sessionID string) error {
	audit := models.AuditLog{
		EntityID:   entityID,
		RecordID:   recordID,
		ActionType: actionType,
		OldValues:  oldValues,
		NewValues:  newValues,
		UserID:     userID,
		IPAddress:  ipAddress,
		UserAgent:  userAgent,
		SessionID:  sessionID,
	}

	return db.Create(&audit).Error
}

// GetEntityByCode retrieves an entity by its code
func GetEntityByCode(db *gorm.DB, entityCode string) (*models.Entity, error) {
	var entity models.Entity
	err := db.Preload("Module").Preload("Fields", "is_active = ?", true).
		Where("entity_code = ? AND is_active = ?", entityCode, true).
		First(&entity).Error
	
	if err != nil {
		return nil, err
	}
	
	return &entity, nil
}

// GetFormForEntity retrieves a form for an entity by type
func GetFormForEntity(db *gorm.DB, entityID uint, formType string) (*models.EntityForm, error) {
	var form models.EntityForm
	err := db.Preload("Sections", "is_active = ?", true).
		Preload("FieldLayouts.Field").
		Preload("FieldLayouts.Section").
		Where("entity_id = ? AND form_type = ? AND is_active = ?", entityID, formType, true).
		First(&form).Error
	
	if err != nil {
		return nil, err
	}
	
	return &form, nil
}

// CheckUserPermission checks if a user has permission to perform an action on an entity
func CheckUserPermission(db *gorm.DB, userID, entityID uint, action string) (bool, error) {
	// Admin users have all permissions
	var user models.User
	if err := db.First(&user, userID).Error; err != nil {
		return false, err
	}
	
	if user.IsAdmin {
		return true, nil
	}

	// Check role-based permissions
	var count int64
	query := db.Table("entity_permissions ep").
		Joins("JOIN user_roles ur ON ur.role_id = ep.role_id").
		Where("ur.user_id = ? AND ep.entity_id = ?", userID, entityID)

	switch action {
	case "CREATE":
		query = query.Where("ep.can_create = ?", true)
	case "READ":
		query = query.Where("ep.can_read = ?", true)
	case "UPDATE":
		query = query.Where("ep.can_update = ?", true)
	case "DELETE":
		query = query.Where("ep.can_delete = ?", true)
	case "EXPORT":
		query = query.Where("ep.can_export = ?", true)
	default:
		return false, fmt.Errorf("unknown action: %s", action)
	}

	if err := query.Count(&count).Error; err != nil {
		return false, err
	}

	return count > 0, nil
}