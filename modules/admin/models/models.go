package models

import (
	"encoding/json"
	"time"
)

// GORM tags are present on these domain models because each one maps 1:1 to its
// DB table with no transformation needed (§13 of design.md).

type Installation struct {
	ID            int     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	SchemaVersion string  `json:"schema_version" gorm:"column:schema_version"`
	AppVersion    string  `json:"app_version" gorm:"column:app_version"`
	FacilityName  *string `json:"facility_name,omitempty" gorm:"column:facility_name"`
	KmhflCode     *string `json:"kmhfl_code,omitempty" gorm:"column:kmhfl_code"`
	County        *string `json:"county,omitempty" gorm:"column:county"`
	SubCounty     *string `json:"sub_county,omitempty" gorm:"column:sub_county"`
	// Country is free text (not ISO 3166 validated) — same latitude as
	// County/SubCounty. CurrencyCode is an ISO 4217 code (e.g. "KES",
	// "USD") — the frontend's Price component (Intl.NumberFormat) takes it
	// directly, with no separate symbol/decimal-places field needed.
	Country      *string         `json:"country,omitempty" gorm:"column:country"`
	CurrencyCode *string         `json:"currency_code,omitempty" gorm:"column:currency_code"`
	InstalledAt  time.Time       `json:"installed_at" gorm:"column:installed_at;autoCreateTime"`
	InstalledBy  string          `json:"installed_by" gorm:"column:installed_by"`
	Extra        json.RawMessage `json:"extra" gorm:"column:extra;serializer:json"`
}

func (Installation) TableName() string { return "installations" }

type User struct {
	ID                  string     `json:"id" gorm:"primaryKey;column:id;type:uuid"`
	PersonID            string     `json:"person_id" gorm:"column:person_id;type:uuid"`
	Username            string     `json:"username" gorm:"column:username"`
	PasswordHash        string     `json:"password_hash" gorm:"column:password_hash"`
	RoleID              int        `json:"role_id" gorm:"column:role_id"`
	IsActive            bool       `json:"is_active" gorm:"column:is_active"`
	DepartmentID        int64      `json:"department_id" gorm:"column:department_id"`
	Specialty           *int       `json:"specialty,omitempty" gorm:"column:specialty"`
	CreatedAt           time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	CreatedBy           *string    `json:"created_by,omitempty" gorm:"column:created_by;type:uuid"`
	Retired             bool       `json:"retired" gorm:"column:retired"`
	RetiredBy           *string    `json:"retired_by,omitempty" gorm:"column:retired_by;type:uuid"`
	DateRetired         *time.Time `json:"date_retired,omitempty" gorm:"column:date_retired"`
	RetireReason        *string    `json:"retire_reason,omitempty" gorm:"column:retire_reason"`
	FailedLoginAttempts int        `json:"failed_login_attempts" gorm:"column:failed_login_attempts"`
	LockedUntil         *time.Time `json:"locked_until,omitempty" gorm:"column:locked_until"`
}

func (User) TableName() string { return "users" }

// Redact clears fields that must never leave the server — the password hash
// and failed-login counter. LockedUntil is kept: it's not sensitive, and a
// client can use it to render "account locked until <time>". Call Redact on
// any User headed for a client, wherever that send happens (login response,
// account lookup, realtime broadcast, any future endpoint that returns a
// User).
func (u *User) Redact() {
	u.PasswordHash = ""
	u.FailedLoginAttempts = 0
}

type UserSettings struct {
	UserID    string          `json:"user_id" gorm:"primaryKey;column:user_id;type:uuid"`
	Settings  json.RawMessage `json:"settings" gorm:"column:settings;serializer:json"`
	CreatedAt time.Time       `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt *time.Time      `json:"updated_at,omitempty" gorm:"column:updated_at;autoUpdateTime"`
}

func (UserSettings) TableName() string { return "user_settings" }

type Role struct {
	ID           int        `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	Name         string     `json:"name" gorm:"column:name"`
	RoleGroup    string     `json:"role_group" gorm:"column:role_group"`
	Description  *string    `json:"description,omitempty" gorm:"column:description"`
	Retired      bool       `json:"retired" gorm:"column:retired"`
	RetiredBy    *string    `json:"retired_by,omitempty" gorm:"column:retired_by;type:uuid"`
	DateRetired  *time.Time `json:"date_retired,omitempty" gorm:"column:date_retired"`
	RetireReason *string    `json:"retire_reason,omitempty" gorm:"column:retire_reason"`
}

func (Role) TableName() string { return "roles" }

type RolePrivilege struct {
	RoleID    int    `json:"role_id" gorm:"primaryKey;column:role_id"`
	Privilege string `json:"privilege" gorm:"primaryKey;column:privilege"`
}

func (RolePrivilege) TableName() string { return "role_privileges" }

type Station struct {
	ID            int64  `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	DepartmentID  int64  `json:"department_id" gorm:"column:department_id"`
	Name          string `json:"name" gorm:"column:name"`
	StationNumber string `json:"station_number" gorm:"column:station_number"`
	IsActive      bool   `json:"is_active" gorm:"column:is_active"`
}

func (Station) TableName() string { return "stations" }

type Department struct {
	ID                 int64     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	Name               string    `json:"name" gorm:"column:name"`
	Code               string    `json:"code" gorm:"column:code"`
	DepartmentGroup    string    `json:"department_group" gorm:"column:department_group"`
	Classification     *string   `json:"classification,omitempty" gorm:"column:classification"`
	ParentDepartmentID *int64    `json:"parent_department_id,omitempty" gorm:"column:parent_department_id"`
	DepartmentHeadID   *string   `json:"department_head_id,omitempty" gorm:"column:department_head_id;type:uuid"`
	ContactPhone       *string   `json:"contact_phone,omitempty" gorm:"column:contact_phone"`
	ContactEmail       *string   `json:"contact_email,omitempty" gorm:"column:contact_email"`
	Description        *string   `json:"description,omitempty" gorm:"column:description"`
	DisplayOrder       int       `json:"display_order" gorm:"column:display_order"`
	IsActive           bool      `json:"is_active" gorm:"column:is_active"`
	CreatedAt          time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	CreatedBy          *string   `json:"created_by,omitempty" gorm:"column:created_by;type:uuid"`
	Retired            bool      `json:"retired" gorm:"column:retired"`
}

func (Department) TableName() string { return "departments" }

type Device struct {
	ID               int64   `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	DeviceIdentifier string  `json:"device_identifier" gorm:"column:device_identifier"`
	DeviceName       string  `json:"device_name" gorm:"column:device_name"`
	Platform         string  `json:"platform" gorm:"column:platform"`
	LastIPAddress    *string `json:"last_ip_address,omitempty" gorm:"column:last_ip_address"`
	StationID        int64   `json:"station_id" gorm:"column:station_id"`
	DepartmentID     int64   `json:"department_id" gorm:"column:department_id"`
}

func (Device) TableName() string { return "devices" }

type AuditLog struct {
	ID          int64           `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	EntityTable string          `json:"table_name" gorm:"column:table_name"`
	RowID       string          `json:"row_id" gorm:"column:row_id"`
	Action      string          `json:"action" gorm:"column:action"`
	PerformedBy *string         `json:"performed_by,omitempty" gorm:"column:performed_by;type:uuid"`
	PerformedAt time.Time       `json:"performed_at" gorm:"column:performed_at;autoCreateTime"`
	IPAddress   *string         `json:"ip_address,omitempty" gorm:"column:ip_address"`
	OldValues   json.RawMessage `json:"old_values,omitempty" gorm:"column:old_values;serializer:json"`
	NewValues   json.RawMessage `json:"new_values,omitempty" gorm:"column:new_values;serializer:json"`
	Success     bool            `json:"success" gorm:"column:success"`
	Notes       *string         `json:"notes,omitempty" gorm:"column:notes"`
}

func (AuditLog) TableName() string { return "audit_logs" }

// RestrictedResource and ResourceAccessGrant back the generic record-level ACL.
// They answer "which specific rows are visible", orthogonal to roles/role_privileges
// answering "who can do what". resource_id is text since the underlying PK type
// varies across tables (uuid for patients, bigint for orders, etc).

type RestrictedResource struct {
	ID            int64     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	ResourceTable string    `json:"resource_table" gorm:"column:resource_table"`
	ResourceID    string    `json:"resource_id" gorm:"column:resource_id"`
	RestrictedBy  string    `json:"restricted_by" gorm:"column:restricted_by;type:uuid"`
	CreatedAt     time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
}

func (RestrictedResource) TableName() string { return "restricted_resources" }

type ResourceAccessGrant struct {
	ID            int64     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	ResourceTable string    `json:"resource_table" gorm:"column:resource_table"`
	ResourceID    string    `json:"resource_id" gorm:"column:resource_id"`
	UserID        string    `json:"user_id" gorm:"column:user_id;type:uuid"`
	GrantedBy     string    `json:"granted_by" gorm:"column:granted_by;type:uuid"`
	CreatedAt     time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
}

func (ResourceAccessGrant) TableName() string { return "resource_access_grants" }

// BackupRecord is the manifest row for a single DB or log backup written to
// the ObjectStore — Kind distinguishes "db" from "log". Retention sweeps
// query on (Kind, CreatedAt) to find rows past the configured retention
// window (index backs this).
type BackupRecord struct {
	ID        int64     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	Kind      string    `json:"kind" gorm:"column:kind"`
	Key       string    `json:"key" gorm:"column:key"`
	SizeBytes int64     `json:"size_bytes" gorm:"column:size_bytes"`
	Status    string    `json:"status" gorm:"column:status"`
	Error     *string   `json:"error,omitempty" gorm:"column:error"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
}

func (BackupRecord) TableName() string { return "backup_records" }
