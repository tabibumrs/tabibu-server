package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Extension struct {
	ID                uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name              string          `gorm:"uniqueIndex;not null"                          json:"name"`
	Version           string          `gorm:"not null"                                      json:"version"`
	Description       string          `json:"description"`
	Author            string          `json:"author"`
	Category          string          `gorm:"not null;default:other"                        json:"category"`
	RequiredPrivileges []string        `gorm:"type:jsonb;serializer:json;not null;default:'[]'" json:"required_privileges"`
	Status            string          `gorm:"not null;default:installed"                    json:"status"`
	IsEnabled         bool            `gorm:"not null;default:true"                         json:"is_enabled"`
	AutoUpdate        bool            `gorm:"not null;default:false"                        json:"auto_update"`
	StopGracePeriod   int             `gorm:"not null;default:30"                           json:"stop_grace_period"`
	HasUI             bool            `gorm:"not null;default:false"                        json:"has_ui"`
	UIPort            *int            `json:"ui_port,omitempty"`
	UIPath            *string         `json:"ui_path,omitempty"`
	BinaryPath        string          `gorm:"not null;default:'bin/extension'"              json:"binary_path"`
	Config            json.RawMessage `gorm:"type:jsonb;not null;default:'{}'"   json:"-"`
	SubscribeEvents   json.RawMessage `gorm:"type:jsonb;not null;default:'[]'"   json:"subscribe_events"`
	APIKeyID          *string         `json:"api_key_id,omitempty"`
	InstalledAt       time.Time       `gorm:"not null;autoCreateTime"                       json:"installed_at"`
	InstalledBy       *uuid.UUID      `json:"installed_by,omitempty"`
	LastUpdatedAt     *time.Time      `json:"last_updated_at,omitempty"`
	StoppedAt         *time.Time      `json:"stopped_at,omitempty"`
	Voided            bool            `gorm:"not null;default:false"                        json:"-"`
}

func (Extension) TableName() string { return "extensions" }
