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
	// MatchOrCreatePerson reuses an existing, non-voided Person matching
	// every column in matchOn instead of always inserting a new row — see
	// the persons/repo.go implementation's own doc comment for the matching
	// rules and the SQL-injection caveat on matchOn's keys.
	MatchOrCreatePerson(ctx context.Context, p models.Person, matchOn map[string]any) (models.Person, error)
	GetPerson(ctx context.Context, id string) (models.Person, error)
	ListPersons(ctx context.Context, filters models.ListFilters, p listquery.Params) (listquery.Page[models.Person], error)
	VoidPerson(ctx context.Context, id, voidedBy, reason string) error
	UpdatePerson(ctx context.Context, id string, req UpdatePersonRequest) (models.Person, error)
	EmailExists(ctx context.Context, email, excludePersonID string) (bool, error)

	CreatePersonAddress(ctx context.Context, personID string, addr models.PersonAddress) (models.PersonAddress, error)
	ListPersonAddresses(ctx context.Context, personID string, p listquery.Params) (listquery.Page[models.PersonAddress], error)
	UpdateAddress(ctx context.Context, id int64, req models.UpdateAddressRequest) (models.PersonAddress, error)
	VoidPersonAddress(ctx context.Context, id int64) error

	CreateNextOfKin(ctx context.Context, claims auth.Claims, personID string, req models.NextOfKinRequest) (models.NextOfKinResult, error)
	UpdateRelationship(ctx context.Context, id int64, req models.UpdateRelationshipRequest) (models.Relationship, error)
	// ListRelationships lists relationships involving personID. direction
	// "as_subject" returns this person's own next-of-kin (person_a =
	// personID); "as_kin" returns relationships where this person is listed
	// as someone else's kin (person_b = personID). Either way the "other"
	// person's summary fields are joined in.
	ListRelationships(ctx context.Context, personID string, direction string, p listquery.Params) (listquery.Page[models.RelationshipWithPerson], error)

	CreatePersonAttribute(ctx context.Context, personID, attributeTypeName, value string) (models.PersonAttribute, error)
	ListPersonAttributes(ctx context.Context, personID string, p listquery.Params) (listquery.Page[models.PersonAttribute], error)
	UpdateAttribute(ctx context.Context, id int64, req models.UpdateAttributeRequest) (models.PersonAttribute, error)
	VoidPersonAttribute(ctx context.Context, id int64) error

	ListAttributeTypes(ctx context.Context, filters models.ListAttributeTypesFilters, p listquery.Params) (listquery.Page[models.PersonAttributeType], error)
	GetAttributeType(ctx context.Context, id int) (models.PersonAttributeType, error)
	CreateAttributeType(ctx context.Context, req models.CreateAttributeTypeRequest) (models.PersonAttributeType, error)
	UpdateAttributeType(ctx context.Context, id int, req models.UpdateAttributeTypeRequest) (models.PersonAttributeType, error)
	RetireAttributeType(ctx context.Context, id int) error

	ListRelationshipTypes(ctx context.Context, filters models.ListRelationshipTypesFilters, p listquery.Params) (listquery.Page[models.RelationshipType], error)
	GetRelationshipType(ctx context.Context, id int) (models.RelationshipType, error)
	CreateRelationshipType(ctx context.Context, req models.CreateRelationshipTypeRequest) (models.RelationshipType, error)
	UpdateRelationshipType(ctx context.Context, id int, req models.UpdateRelationshipTypeRequest) (models.RelationshipType, error)
	RetireRelationshipType(ctx context.Context, id int) error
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

// ErrEmailTaken is returned by UpdatePerson when req.Email would otherwise
// violate the DB's UNIQUE(persons.email) constraint — checked internally so
// every caller (this module's own handler, admin's UpdateUser, patients'
// UpdatePatient) gets the same guarantee for free instead of each
// re-implementing the same EmailExists pre-check.
var ErrEmailTaken = errors.New("persons: email already taken")

// ErrAddressNotFound is returned by VoidPersonAddress when the target row
// doesn't exist or is already voided.
var ErrAddressNotFound = errors.New("persons: address not found")

// ErrAttributeNotFound is returned by VoidPersonAttribute when the target
// row doesn't exist or is already voided.
var ErrAttributeNotFound = errors.New("persons: attribute not found")

var _ Repository = (*Repo)(nil)

type Repo struct{ db *gorm.DB }

func New(d *db.DB) *Repo { return &Repo{db: d.ORM} }
