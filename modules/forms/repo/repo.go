package repo

import (
	"github.com/tabibumrs/tabibu-server/db"
	"gorm.io/gorm"
)

type Repository interface{}

var _ Repository = (*Repo)(nil)

type Repo struct{ db *gorm.DB }

func New(d *db.DB) *Repo { return &Repo{db: d.ORM} }
