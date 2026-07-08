package repo

import (
	"context"

	"github.com/Nexus-Labs-254/Tabibu-Server/db"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/persons/models"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/auth"
	"gorm.io/gorm"
)

type Repository interface {
	CreatePerson(ctx context.Context, claims auth.Claims, p models.Person) (models.Person, error)
	GetPerson(ctx context.Context, id string) (models.Person, error)
	ListPersons(ctx context.Context, query string) ([]models.Person, error)
}

var _ Repository = (*Repo)(nil)

type Repo struct{ db *gorm.DB }

func New(d *db.DB) *Repo { return &Repo{db: d.ORM} }
