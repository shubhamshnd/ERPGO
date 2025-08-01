package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// Base model with common fields
type BaseModel struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// User represents system users
type User struct {
	BaseModel
	Username     string    `gorm:"uniqueIndex;size:100;not null" json:"username"`
	Email        string    `gorm:"uniqueIndex;size:255;not null" json:"email"`
	PasswordHash string    `gorm:"size:255;not null" json:"-"`
	FirstName    string    `gorm:"size:100" json:"first_name"`
	LastName     string    `gorm:"size:100" json:"last_name"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	IsAdmin      bool      `gorm:"default:false" json:"is_admin"`
	LastLogin    *time.Time `json:"last_login"`
	
	// Relationships
	Roles []Role `gorm:"many2many:user_roles;" json:"roles,omitempty"`
}

// Role represents user roles
type Role struct {
	BaseModel
	RoleCode     string `gorm:"uniqueIndex;size:100;not null" json:"role_code"`
	RoleName     string `gorm:"size:255;not null" json:"role_name"`
	Description  string `gorm:"type:text" json:"description"`
	IsSystemRole bool   `gorm:"default:false" json:"is_system_role"`
	CreatedBy    uint   `json:"created_by"`
	
	// Relationships
	Users             []User             `gorm:"many2many:user_roles;" json:"users,omitempty"`
	ModulePermissions []ModulePermission `gorm:"foreignKey:RoleID" json:"module_permissions,omitempty"`
	EntityPermissions []EntityPermission `gorm:"foreignKey:RoleID" json:"entity_permissions,omitempty"`
	FieldPermissions  []FieldPermission  `gorm:"foreignKey:RoleID" json:"field_permissions,omitempty"`
}

// Module represents system modules
type Module struct {
	BaseModel
	ModuleCode  string `gorm:"uniqueIndex;size:50;not null" json:"module_code"`
	ModuleName  string `gorm:"size:255;not null" json:"module_name"`
	Description string `gorm:"type:text" json:"description"`
	Icon        string `gorm:"size:100" json:"icon"`
	Color       string `gorm:"size:7" json:"color"` // Hex color
	SortOrder   int    `gorm:"default:0" json:"sort_order"`
	IsActive    bool   `gorm:"default:true" json:"is_active"`
	CreatedBy   uint   `json:"created_by"`
	
	// Relationships
	Entities          []Entity           `gorm:"foreignKey:ModuleID" json:"entities,omitempty"`
	ModulePermissions []ModulePermission `gorm:"foreignKey:ModuleID" json:"permissions,omitempty"`
}

// Entity represents dynamic entities (tables)
type Entity struct {
	BaseModel
	EntityCode          string `gorm:"size:100;not null" json:"entity_code"`
	EntityName          string `gorm:"size:255;not null" json:"entity_name"`
	ModuleID            uint   `gorm:"not null" json:"module_id"`
	TableName           string `gorm:"uniqueIndex;size:100;not null" json:"table_name"`
	DisplayName         string `gorm:"size:255" json:"display_name"`
	Description         string `gorm:"type:text" json:"description"`
	Icon                string `gorm:"size:100" json:"icon"`
	IsMasterData        bool   `gorm:"default:false" json:"is_master_data"`
	SupportsAttachments bool   `gorm:"default:false" json:"supports_attachments"`
	SupportsComments    bool   `gorm:"default:false" json:"supports_comments"`
	SupportsWorkflow    bool   `gorm:"default:false" json:"supports_workflow"`
	AutoNumberField     string `gorm:"size:100" json:"auto_number_field"`
	AutoNumberFormat    string `gorm:"size:100" json:"auto_number_format"`
	DisplayField        string `gorm:"size:100" json:"display_field"`
	IsActive            bool   `gorm:"default:true" json:"is_active"`
	CreatedBy           uint   `json:"created_by"`
	
	// Relationships
	Module            Module              `gorm:"foreignKey:ModuleID" json:"module,omitempty"`
	Fields            []EntityField       `gorm:"foreignKey:EntityID" json:"fields,omitempty"`
	Forms             []EntityForm        `gorm:"foreignKey:EntityID" json:"forms,omitempty"`
	EntityPermissions []EntityPermission  `gorm:"foreignKey:EntityID" json:"permissions,omitempty"`
}

// EntityField represents dynamic fields
type EntityField struct {
	BaseModel
	EntityID         uint         `gorm:"not null" json:"entity_id"`
	FieldCode        string       `gorm:"size:100;not null" json:"field_code"`
	FieldName        string       `gorm:"size:255;not null" json:"field_name"`
	DatabaseColumn   string       `gorm:"size:100;not null" json:"database_column"`
	DataType         string       `gorm:"size:50;not null" json:"data_type"` // string, number, date, etc.
	MaxLength        *int         `json:"max_length"`
	DecimalPlaces    *int         `json:"decimal_places"`
	IsRequired       bool         `gorm:"default:false" json:"is_required"`
	IsUnique         bool         `gorm:"default:false" json:"is_unique"`
	IsIndexed        bool         `gorm:"default:false" json:"is_indexed"`
	DefaultValue     string       `gorm:"type:text" json:"default_value"`
	LookupEntityID   *uint        `json:"lookup_entity_id"`
	LookupDisplayField string     `gorm:"size:100" json:"lookup_display_field"`
	ListValues       JSONMap      `gorm:"type:text" json:"list_values"`
	FormulaExpression string      `gorm:"type:text" json:"formula_expression"`
	ValidationRules  JSONMap      `gorm:"type:text" json:"validation_rules"`
	HelpText         string       `gorm:"type:text" json:"help_text"`
	FieldGroup       string       `gorm:"size:100" json:"field_group"`
	SortOrder        int          `gorm:"default:0" json:"sort_order"`
	IsActive         bool         `gorm:"default:true" json:"is_active"`
	CreatedBy        uint         `json:"created_by"`
	
	// Relationships
	Entity           Entity           `gorm:"foreignKey:EntityID" json:"entity,omitempty"`
	LookupEntity     *Entity          `gorm:"foreignKey:LookupEntityID" json:"lookup_entity,omitempty"`
	FieldPermissions []FieldPermission `gorm:"foreignKey:FieldID" json:"permissions,omitempty"`
}

// EntityForm represents form layouts
type EntityForm struct {
	BaseModel
	FormCode     string  `gorm:"uniqueIndex;size:100;not null" json:"form_code"`
	FormName     string  `gorm:"size:255;not null" json:"form_name"`
	EntityID     uint    `gorm:"not null" json:"entity_id"`
	FormType     string  `gorm:"size:50;not null" json:"form_type"` // create, edit, view, search, list
	LayoutType   string  `gorm:"size:50;default:single_column" json:"layout_type"`
	IsDefault    bool    `gorm:"default:false" json:"is_default"`
	FormSettings JSONMap `gorm:"type:text" json:"form_settings"`
	IsActive     bool    `gorm:"default:true" json:"is_active"`
	CreatedBy    uint    `json:"created_by"`
	
	// Relationships
	Entity       Entity        `gorm:"foreignKey:EntityID" json:"entity,omitempty"`
	Sections     []FormSection `gorm:"foreignKey:FormID" json:"sections,omitempty"`
	FieldLayouts []FormFieldLayout `gorm:"foreignKey:FormID" json:"field_layouts,omitempty"`
}

// FormSection represents form sections/tabs
type FormSection struct {
	BaseModel
	FormID          uint    `gorm:"not null" json:"form_id"`
	SectionCode     string  `gorm:"size:100;not null" json:"section_code"`
	SectionName     string  `gorm:"size:255;not null" json:"section_name"`
	SectionType     string  `gorm:"size:50;default:section" json:"section_type"`
	ParentSectionID *uint   `json:"parent_section_id"`
	Columns         int     `gorm:"default:1" json:"columns"`
	IsCollapsible   bool    `gorm:"default:false" json:"is_collapsible"`
	IsCollapsed     bool    `gorm:"default:false" json:"is_collapsed"`
	ConditionalDisplay JSONMap `gorm:"type:text" json:"conditional_display"`
	SortOrder       int     `gorm:"default:0" json:"sort_order"`
	IsActive        bool    `gorm:"default:true" json:"is_active"`
	
	// Relationships
	Form            EntityForm `gorm:"foreignKey:FormID" json:"form,omitempty"`
	ParentSection   *FormSection `gorm:"foreignKey:ParentSectionID" json:"parent_section,omitempty"`
	ChildSections   []FormSection `gorm:"foreignKey:ParentSectionID" json:"child_sections,omitempty"`
}

// FormFieldLayout represents field layout in forms
type FormFieldLayout struct {
	BaseModel
	FormID          uint    `gorm:"not null" json:"form_id"`
	FieldID         uint    `gorm:"not null" json:"field_id"`
	SectionID       *uint   `json:"section_id"`
	FieldLabel      string  `gorm:"size:255" json:"field_label"`
	FieldType       string  `gorm:"size:50" json:"field_type"`
	WidgetType      string  `gorm:"size:50" json:"widget_type"`
	IsRequired      *bool   `json:"is_required"`
	IsReadonly      bool    `gorm:"default:false" json:"is_readonly"`
	IsVisible       bool    `gorm:"default:true" json:"is_visible"`
	ColumnSpan      int     `gorm:"default:1" json:"column_span"`
	RowSpan         int     `gorm:"default:1" json:"row_span"`
	SortOrder       int     `gorm:"default:0" json:"sort_order"`
	FieldSettings   JSONMap `gorm:"type:text" json:"field_settings"`
	ValidationRules JSONMap `gorm:"type:text" json:"validation_rules"`
	ConditionalLogic JSONMap `gorm:"type:text" json:"conditional_logic"`
	HelpText        string  `gorm:"type:text" json:"help_text"`
	Placeholder     string  `gorm:"size:255" json:"placeholder"`
	
	// Relationships
	Form    EntityForm  `gorm:"foreignKey:FormID" json:"form,omitempty"`
	Field   EntityField `gorm:"foreignKey:FieldID" json:"field,omitempty"`
	Section *FormSection `gorm:"foreignKey:SectionID" json:"section,omitempty"`
}

// EntityRelationship represents relationships between entities
type EntityRelationship struct {
	BaseModel
	RelationshipName   string `gorm:"size:255;not null" json:"relationship_name"`
	ParentEntityID     uint   `gorm:"not null" json:"parent_entity_id"`
	ChildEntityID      uint   `gorm:"not null" json:"child_entity_id"`
	RelationshipType   string `gorm:"size:50;not null" json:"relationship_type"` // one_to_many, many_to_many, lookup
	ForeignKeyField    string `gorm:"size:100" json:"foreign_key_field"`
	JunctionTableName  string `gorm:"size:100" json:"junction_table_name"`
	CascadeDelete      bool   `gorm:"default:false" json:"cascade_delete"`
	IsActive           bool   `gorm:"default:true" json:"is_active"`
	CreatedBy          uint   `json:"created_by"`
	
	// Relationships
	ParentEntity Entity `gorm:"foreignKey:ParentEntityID" json:"parent_entity,omitempty"`
	ChildEntity  Entity `gorm:"foreignKey:ChildEntityID" json:"child_entity,omitempty"`
}

// Permission models
type ModulePermission struct {
	BaseModel
	RoleID       uint `gorm:"not null" json:"role_id"`
	ModuleID     uint `gorm:"not null" json:"module_id"`
	CanAccess    bool `gorm:"default:true" json:"can_access"`
	CanConfigure bool `gorm:"default:false" json:"can_configure"`
	
	// Relationships
	Role   Role   `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Module Module `gorm:"foreignKey:ModuleID" json:"module,omitempty"`
}

type EntityPermission struct {
	BaseModel
	RoleID                 uint   `gorm:"not null" json:"role_id"`
	EntityID               uint   `gorm:"not null" json:"entity_id"`
	CanCreate              bool   `gorm:"default:false" json:"can_create"`
	CanRead                bool   `gorm:"default:false" json:"can_read"`
	CanUpdate              bool   `gorm:"default:false" json:"can_update"`
	CanDelete              bool   `gorm:"default:false" json:"can_delete"`
	CanExport              bool   `gorm:"default:false" json:"can_export"`
	RecordFilterCondition  string `gorm:"type:text" json:"record_filter_condition"`
	
	// Relationships
	Role   Role   `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Entity Entity `gorm:"foreignKey:EntityID" json:"entity,omitempty"`
}

type FieldPermission struct {
	BaseModel
	RoleID  uint `gorm:"not null" json:"role_id"`
	FieldID uint `gorm:"not null" json:"field_id"`
	CanRead bool `gorm:"default:true" json:"can_read"`
	CanEdit bool `gorm:"default:true" json:"can_edit"`
	
	// Relationships
	Role  Role        `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Field EntityField `gorm:"foreignKey:FieldID" json:"field,omitempty"`
}

// Master Data models
type MasterCategory struct {
	BaseModel
	CategoryCode     string `gorm:"uniqueIndex;size:100;not null" json:"category_code"`
	CategoryName     string `gorm:"size:255;not null" json:"category_name"`
	Description      string `gorm:"type:text" json:"description"`
	SupportsHierarchy bool  `gorm:"default:false" json:"supports_hierarchy"`
	HierarchyLevels  int    `gorm:"default:1" json:"hierarchy_levels"`
	CodeFormat       string `gorm:"size:100" json:"code_format"`
	IsSystemCategory bool   `gorm:"default:false" json:"is_system_category"`
	CreatedBy        uint   `json:"created_by"`
	
	// Relationships
	Items      []MasterDataItem      `gorm:"foreignKey:CategoryID" json:"items,omitempty"`
	Attributes []MasterDataAttribute `gorm:"foreignKey:CategoryID" json:"attributes,omitempty"`
}

type MasterDataItem struct {
	BaseModel
	CategoryID     uint    `gorm:"not null" json:"category_id"`
	ItemCode       string  `gorm:"size:100;not null" json:"item_code"`
	ItemName       string  `gorm:"size:255;not null" json:"item_name"`
	ParentItemID   *uint   `json:"parent_item_id"`
	HierarchyPath  string  `gorm:"size:1000" json:"hierarchy_path"`
	HierarchyLevel int     `gorm:"default:0" json:"hierarchy_level"`
	AdditionalData JSONMap `gorm:"type:text" json:"additional_data"`
	IsActive       bool    `gorm:"default:true" json:"is_active"`
	EffectiveFrom  *time.Time `json:"effective_from"`
	EffectiveTo    *time.Time `json:"effective_to"`
	CreatedBy      uint    `json:"created_by"`
	UpdatedBy      *uint   `json:"updated_by"`
	
	// Relationships
	Category     MasterCategory  `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	ParentItem   *MasterDataItem `gorm:"foreignKey:ParentItemID" json:"parent_item,omitempty"`
	ChildItems   []MasterDataItem `gorm:"foreignKey:ParentItemID" json:"child_items,omitempty"`
	Values       []MasterDataValue `gorm:"foreignKey:ItemID" json:"values,omitempty"`
}

type MasterDataAttribute struct {
	BaseModel
	CategoryID    uint    `gorm:"not null" json:"category_id"`
	AttributeCode string  `gorm:"size:100;not null" json:"attribute_code"`
	AttributeName string  `gorm:"size:255;not null" json:"attribute_name"`
	DataType      string  `gorm:"size:50;not null" json:"data_type"` // string, number, date, boolean, list
	IsRequired    bool    `gorm:"default:false" json:"is_required"`
	ListValues    JSONMap `gorm:"type:text" json:"list_values"`
	DefaultValue  string  `gorm:"type:text" json:"default_value"`
	SortOrder     int     `gorm:"default:0" json:"sort_order"`
	
	// Relationships
	Category MasterCategory  `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Values   []MasterDataValue `gorm:"foreignKey:AttributeID" json:"values,omitempty"`
}

type MasterDataValue struct {
	ItemID       uint       `gorm:"primaryKey" json:"item_id"`
	AttributeID  uint       `gorm:"primaryKey" json:"attribute_id"`
	StringValue  string     `gorm:"type:text" json:"string_value"`
	NumberValue  *float64   `json:"number_value"`
	DateValue    *time.Time `json:"date_value"`
	BooleanValue *bool      `json:"boolean_value"`
	
	// Relationships
	Item      MasterDataItem      `gorm:"foreignKey:ItemID" json:"item,omitempty"`
	Attribute MasterDataAttribute `gorm:"foreignKey:AttributeID" json:"attribute,omitempty"`
}

// Dynamic data storage models
type EntityRecord struct {
	BaseModel
	EntityID     uint   `gorm:"not null" json:"entity_id"`
	RecordID     uint   `gorm:"not null" json:"record_id"`
	RecordGUID   string `gorm:"uniqueIndex;size:36;not null" json:"record_guid"`
	DisplayName  string `gorm:"size:255" json:"display_name"`
	Status       string `gorm:"size:50;default:active" json:"status"`
	WorkflowState string `gorm:"size:100" json:"workflow_state"`
	CreatedBy    uint   `json:"created_by"`
	UpdatedBy    *uint  `json:"updated_by"`
	
	// Relationships
	Entity Entity `gorm:"foreignKey:EntityID" json:"entity,omitempty"`
	Data   []EntityData `gorm:"foreignKey:EntityID,RecordID;references:EntityID,RecordID" json:"data,omitempty"`
}

type EntityData struct {
	BaseModel
	EntityID        uint       `gorm:"not null" json:"entity_id"`
	RecordID        uint       `gorm:"not null" json:"record_id"`
	FieldID         uint       `gorm:"not null" json:"field_id"`
	StringValue     string     `gorm:"type:text" json:"string_value"`
	NumberValue     *float64   `json:"number_value"`
	DateValue       *time.Time `json:"date_value"`
	DatetimeValue   *time.Time `json:"datetime_value"`
	BooleanValue    *bool      `json:"boolean_value"`
	JSONValue       JSONMap    `gorm:"type:text" json:"json_value"`
	FilePath        string     `gorm:"size:500" json:"file_path"`
	LookupRecordID  *uint      `json:"lookup_record_id"`
	VersionNumber   int        `gorm:"default:1" json:"version_number"`
	CreatedBy       uint       `json:"created_by"`
	UpdatedBy       *uint      `json:"updated_by"`
	
	// Relationships
	Entity Entity      `gorm:"foreignKey:EntityID" json:"entity,omitempty"`
	Field  EntityField `gorm:"foreignKey:FieldID" json:"field,omitempty"`
	Record EntityRecord `gorm:"foreignKey:EntityID,RecordID;references:EntityID,RecordID" json:"record,omitempty"`
}

// Audit and tracking models
type AuditLog struct {
	BaseModel
	EntityID     *uint   `json:"entity_id"`
	RecordID     *uint   `json:"record_id"`
	ActionType   string  `gorm:"size:50;not null" json:"action_type"` // CREATE, UPDATE, DELETE, VIEW
	FieldChanges JSONMap `gorm:"type:text" json:"field_changes"`
	OldValues    JSONMap `gorm:"type:text" json:"old_values"`
	NewValues    JSONMap `gorm:"type:text" json:"new_values"`
	UserID       uint    `gorm:"not null" json:"user_id"`
	IPAddress    string  `gorm:"size:45" json:"ip_address"`
	UserAgent    string  `gorm:"type:text" json:"user_agent"`
	SessionID    string  `gorm:"size:100" json:"session_id"`
	
	// Relationships
	Entity *Entity `gorm:"foreignKey:EntityID" json:"entity,omitempty"`
	User   User    `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type FileAttachment struct {
	BaseModel
	EntityID     uint   `gorm:"not null" json:"entity_id"`
	RecordID     uint   `gorm:"not null" json:"record_id"`
	FieldID      *uint  `json:"field_id"`
	FileName     string `gorm:"size:255;not null" json:"file_name"`
	OriginalName string `gorm:"size:255;not null" json:"original_name"`
	FilePath     string `gorm:"size:500;not null" json:"file_path"`
	FileSize     int64  `gorm:"not null" json:"file_size"`
	MimeType     string `gorm:"size:100" json:"mime_type"`
	FileHash     string `gorm:"size:64" json:"file_hash"`
	IsActive     bool   `gorm:"default:true" json:"is_active"`
	UploadedBy   uint   `json:"uploaded_by"`
	
	// Relationships
	Entity Entity       `gorm:"foreignKey:EntityID" json:"entity,omitempty"`
	Field  *EntityField `gorm:"foreignKey:FieldID" json:"field,omitempty"`
	User   User         `gorm:"foreignKey:UploadedBy" json:"user,omitempty"`
}

type RecordComment struct {
	BaseModel
	EntityID        uint   `gorm:"not null" json:"entity_id"`
	RecordID        uint   `gorm:"not null" json:"record_id"`
	CommentText     string `gorm:"type:text;not null" json:"comment_text"`
	IsPrivate       bool   `gorm:"default:false" json:"is_private"`
	ParentCommentID *uint  `json:"parent_comment_id"`
	CreatedBy       uint   `json:"created_by"`
	
	// Relationships
	Entity        Entity         `gorm:"foreignKey:EntityID" json:"entity,omitempty"`
	User          User           `gorm:"foreignKey:CreatedBy" json:"user,omitempty"`
	ParentComment *RecordComment `gorm:"foreignKey:ParentCommentID" json:"parent_comment,omitempty"`
	Replies       []RecordComment `gorm:"foreignKey:ParentCommentID" json:"replies,omitempty"`
}

// System configuration
type SystemConfiguration struct {
	BaseModel
	ConfigGroup  string  `gorm:"size:100;not null" json:"config_group"`
	ConfigKey    string  `gorm:"size:100;not null" json:"config_key"`
	ConfigValue  string  `gorm:"type:text" json:"config_value"`
	DataType     string  `gorm:"size:50;default:string" json:"data_type"`
	Description  string  `gorm:"type:text" json:"description"`
	IsSystemConfig bool  `gorm:"default:false" json:"is_system_config"`
	UpdatedBy    *uint   `json:"updated_by"`
	
	// Relationships
	User *User `gorm:"foreignKey:UpdatedBy" json:"user,omitempty"`
}

// Custom JSON type for handling JSON fields
type JSONMap map[string]interface{}

func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

func (j *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	
	return json.Unmarshal(bytes, j)
}

// Helper methods for User
func (u *User) GetFullName() string {
	if u.FirstName != "" && u.LastName != "" {
		return u.FirstName + " " + u.LastName
	}
	if u.FirstName != "" {
		return u.FirstName
	}
	return u.Username
}

func (u *User) HasRole(roleCode string) bool {
	for _, role := range u.Roles {
		if role.RoleCode == roleCode {
			return true
		}
	}
	return false
}

// Helper methods for Entity
func (e *Entity) GetDisplayName() string {
	if e.DisplayName != "" {
		return e.DisplayName
	}
	return e.EntityName
}

func (e *Entity) GetActiveFields() []EntityField {
	var activeFields []EntityField
	for _, field := range e.Fields {
		if field.IsActive {
			activeFields = append(activeFields, field)
		}
	}
	return activeFields
}

// Helper methods for EntityField
func (f *EntityField) GetDisplayName() string {
	return f.FieldName
}

func (f *EntityField) IsLookupField() bool {
	return f.DataType == "lookup" && f.LookupEntityID != nil
}

func (f *EntityField) IsRequiredField() bool {
	return f.IsRequired
}

// Helper methods for EntityForm
func (f *EntityForm) GetActiveSections() []FormSection {
	var activeSections []FormSection
	for _, section := range f.Sections {
		if section.IsActive {
			activeSections = append(activeSections, section)
		}
	}
	return activeSections
}