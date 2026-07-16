package repo

import (
	"context"
	"errors"

	"github.com/tabibumrs/tabibu-server/db"
	"github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

type Repository interface {
	CreatePerson(ctx context.Context, claims auth.Claims, p models.Person) (models.Person, error)
	GetPerson(ctx context.Context, id string) (models.Person, error)
	ListPersons(ctx context.Context, filters models.ListFilters, p listquery.Params) (listquery.Page[models.Person], error)
	VoidPerson(ctx context.Context, id, voidedBy, reason string) error

	CreatePersonAddress(ctx context.Context, personID string, addr models.PersonAddress) (models.PersonAddress, error)
	ListPersonAddresses(ctx context.Context, personID string, p listquery.Params) (listquery.Page[models.PersonAddress], error)
	VoidPersonAddress(ctx context.Context, id int64) error

	CreateNextOfKin(ctx context.Context, claims auth.Claims, personID string, req models.NextOfKinRequest) (models.NextOfKinResult, error)

	CreatePersonAttribute(ctx context.Context, personID, attributeTypeName, value string) (models.PersonAttribute, error)
	ListPersonAttributes(ctx context.Context, personID string, p listquery.Params) (listquery.Page[models.PersonAttribute], error)
	VoidPersonAttribute(ctx context.Context, id int64) error
}

// ErrUnknownAttributeType is returned when an attribute_type name doesn't
// match any seeded person_attribute_types row.
var ErrUnknownAttributeType = errors.New("persons: unknown attribute type")

// ErrUnknownRelationshipType is returned if the seeded "Next of Kin"
// relationship_types row is somehow missing (should never happen once
// migration 000009 has run).
var ErrUnknownRelationshipType = errors.New("persons: unknown relationship type")

// ErrPersonNotFound is returned by VoidPerson when the target row doesn't
// exist or is already voided.
var ErrPersonNotFound = errors.New("persons: person not found")

// ErrAddressNotFound is returned by VoidPersonAddress when the target row
// doesn't exist or is already voided.
var ErrAddressNotFound = errors.New("persons: address not found")

// ErrAttributeNotFound is returned by VoidPersonAttribute when the target
// row doesn't exist or is already voided.
var ErrAttributeNotFound = errors.New("persons: attribute not found")

var _ Repository = (*Repo)(nil)

type Repo struct{ db *gorm.DB }

func New(d *db.DB) *Repo { return &Repo{db: d.ORM} }
