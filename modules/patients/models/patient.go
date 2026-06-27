package models

import "time"

type Patient struct {
	ID         string     `json:"id"`
	GivenName  string     `json:"given_name"`
	MiddleName string     `json:"middle_name,omitempty"`
	FamilyName string     `json:"family_name"`
	Salutation string     `json:"salutation,omitempty"`
	Sex        string     `json:"sex"`
	Birthdate  *time.Time `json:"birthdate,omitempty"`
	BloodGroup *string    `json:"blood_group,omitempty"`
	Phone      string     `json:"primary_phone,omitempty"`
	AltPhone   string     `json:"alt_phone,omitempty"`
	Email      string     `json:"email,omitempty"`
}

type RegisterRequest struct {
	GivenName  string `json:"given_name"`
	MiddleName string `json:"middle_name"`
	FamilyName string `json:"family_name"`
	Salutation string `json:"salutation"`
	Sex        string `json:"sex"`
	Birthdate  string `json:"birthdate"`
	BloodGroup string `json:"blood_group"`
	Phone      string `json:"primary_phone"`
	AltPhone   string `json:"alt_phone"`
	Email      string `json:"email"`
}
