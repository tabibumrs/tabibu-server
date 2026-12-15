package models

import "time"

// File is one stored upload. URL is derived (never stored): the stable,
// auth-gated content route, relative to the server root so a client resolves
// it against whichever backend address it is connected to.
type File struct {
	ID            string    `json:"id" gorm:"primaryKey;column:id;type:uuid;default:gen_random_uuid()"`
	ResourceTable string    `json:"resource_table" gorm:"column:resource_table"`
	ResourceID    string    `json:"resource_id" gorm:"column:resource_id"`
	Kind          string    `json:"kind" gorm:"column:kind"`
	ObjectKey     string    `json:"-" gorm:"column:object_key"`
	FileName      *string   `json:"file_name,omitempty" gorm:"column:file_name"`
	ContentType   string    `json:"content_type" gorm:"column:content_type"`
	SizeBytes     int64     `json:"size_bytes" gorm:"column:size_bytes"`
	Width         *int      `json:"width,omitempty" gorm:"column:width"`
	Height        *int      `json:"height,omitempty" gorm:"column:height"`
	Caption       *string   `json:"caption,omitempty" gorm:"column:caption"`
	DisplayOrder  int       `json:"display_order" gorm:"column:display_order"`
	IsPrimary     bool      `json:"is_primary" gorm:"column:is_primary"`
	UploadedBy    *string   `json:"uploaded_by,omitempty" gorm:"column:uploaded_by;type:uuid"`
	CreatedAt     time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	Voided        bool      `json:"-" gorm:"column:voided"`
	URL           string    `json:"url" gorm:"-"`
	IsImage       bool      `json:"is_image" gorm:"-"`
}

func (File) TableName() string { return "files" }

// UpdateFileRequest is a partial update; nil fields are left unchanged.
type UpdateFileRequest struct {
	Caption      *string `json:"caption"`
	FileName     *string `json:"file_name"`
	DisplayOrder *int    `json:"display_order"`
	IsPrimary    *bool   `json:"is_primary"`
}

// NewFile is a validated upload, ready to persist: the handler has already
// checked the resource/kind against the registry and resolved the content
// type, so the repo only stores the bytes and records the row.
type NewFile struct {
	ResourceTable string
	ResourceID    string
	Kind          string
	// Single voids every live file of Kind on the resource first (avatar, logo).
	Single      bool
	FileName    string
	Caption     string
	IsPrimary   bool
	UploadedBy  string
	ContentType string
	Ext         string
	Width       *int
	Height      *int
	Data        []byte
}
