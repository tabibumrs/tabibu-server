package repo

import (
	"context"

	"github.com/Nexus-Labs-254/Tabibu-Server/db"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients/models"
	"gorm.io/gorm"
)

// Repository is the single source of truth for patient data operations.
// Service in the patients package is a direct alias of this interface,
// so any method added here is automatically part of the cross-module contract.
type Repository interface {
	Register(ctx context.Context, req models.RegisterRequest) (models.Patient, error)
	GetPatient(ctx context.Context, id string) (models.Patient, error)
}

var _ Repository = (*Repo)(nil) // compile-time: Repo must implement Repository

type Repo struct {
	db *gorm.DB
}

func New(d *db.DB) *Repo {
	return &Repo{db: d.ORM}
}
