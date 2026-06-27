package repo

import (
	"time"

	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients/models"
)

type personModel struct {
	ID         string     `gorm:"primaryKey;column:id;type:uuid"`
	GivenName  string     `gorm:"column:given_name"`
	MiddleName string     `gorm:"column:middle_name"`
	FamilyName string     `gorm:"column:family_name"`
	Salutation string     `gorm:"column:salutation"`
	Sex        string     `gorm:"column:sex"`
	Birthdate  *time.Time `gorm:"column:birthdate"`
	Phone      string     `gorm:"column:primary_phone"`
	AltPhone   string     `gorm:"column:alt_phone"`
	Email      string     `gorm:"column:email"`
	Voided     bool       `gorm:"column:voided;default:false"`
	CreatedAt  time.Time  `gorm:"column:created_at;autoCreateTime"`
}

func (personModel) TableName() string { return "persons" }

type patientModel struct {
	ID         string      `gorm:"primaryKey;column:id;type:uuid"`
	BloodGroup *string     `gorm:"column:blood_group"`
	Voided     bool        `gorm:"column:voided;default:false"`
	CreatedAt  time.Time   `gorm:"column:created_at;autoCreateTime"`
	Person     personModel `gorm:"foreignKey:ID;references:ID"`
}

func (patientModel) TableName() string { return "patients" }

func toPatient(p patientModel, pr personModel) models.Patient {
	return models.Patient{
		ID:         p.ID,
		GivenName:  pr.GivenName,
		MiddleName: pr.MiddleName,
		FamilyName: pr.FamilyName,
		Salutation: pr.Salutation,
		Sex:        pr.Sex,
		Birthdate:  pr.Birthdate,
		BloodGroup: p.BloodGroup,
		Phone:      pr.Phone,
		AltPhone:   pr.AltPhone,
		Email:      pr.Email,
	}
}
