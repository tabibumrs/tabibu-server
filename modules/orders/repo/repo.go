package repo

import (
	"github.com/Nexus-Labs-254/Tabibu-Server/db"
	"gorm.io/gorm"
)

type Repository interface{}

var _ Repository = (*Repo)(nil)

type Repo struct{ db *gorm.DB }

func New(d *db.DB) *Repo { return &Repo{db: d.ORM} }
