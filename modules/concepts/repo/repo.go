package repo

import (
	"context"

	"github.com/tabibumrs/tabibu-server/db"
	"github.com/tabibumrs/tabibu-server/modules/concepts/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

// UpsertResult reports how many rows an Upsert* call wrote and which input
// rows it dropped because a referenced uuid/name couldn't be resolved
// against classes/datatypes/concepts/reference-terms already seeded in a
// prior stage or a prior batch. Skips are not treated as errors — the
// caller (the CLI) surfaces them as warnings without aborting an otherwise
// good batch. A real DB/transaction failure still returns a non-nil error.
type UpsertResult struct {
	Upserted int
	Skipped  []string
}

type Repository interface {
	UpsertConceptClasses(ctx context.Context, rows []models.BundleConceptClass) (UpsertResult, error)
	UpsertConceptDatatypes(ctx context.Context, rows []models.BundleConceptDatatype) (UpsertResult, error)
	UpsertConcepts(ctx context.Context, claims auth.Claims, rows []models.BundleConcept) (UpsertResult, error)
	UpsertConceptReferenceSources(ctx context.Context, rows []models.BundleConceptReferenceSource) (UpsertResult, error)
	UpsertConceptReferenceTerms(ctx context.Context, rows []models.BundleConceptReferenceTerm) (UpsertResult, error)
	UpsertConceptNames(ctx context.Context, rows []models.BundleConceptName) (UpsertResult, error)
	UpsertConceptDescriptions(ctx context.Context, rows []models.BundleConceptDescription) (UpsertResult, error)
	UpsertConceptNumerics(ctx context.Context, rows []models.BundleConceptNumeric) (UpsertResult, error)
	UpsertConceptAnswers(ctx context.Context, rows []models.BundleConceptAnswer) (UpsertResult, error)
	UpsertConceptSets(ctx context.Context, rows []models.BundleConceptSet) (UpsertResult, error)
	UpsertConceptReferenceMaps(ctx context.Context, rows []models.BundleConceptReferenceMap) (UpsertResult, error)

	GetConceptIDByUUID(ctx context.Context, uuid string) (int, error)
	GetConceptsByIDs(ctx context.Context, ids []int) ([]models.ConceptRef, error)
	ListConceptSetMembers(ctx context.Context, setUUID string, p listquery.Params) (listquery.Page[models.ConceptSetMember], error)
	ListConcepts(ctx context.Context, filters models.ListConceptsFilters, p listquery.Params) (listquery.Page[models.ConceptListItem], error)
	ListConceptClasses(ctx context.Context, filters models.ListConceptClassesFilters, p listquery.Params) (listquery.Page[models.ConceptClass], error)
	ListConceptDatatypes(ctx context.Context, p listquery.Params) (listquery.Page[models.ConceptDatatype], error)
}

var _ Repository = (*Repo)(nil)

type Repo struct{ db *gorm.DB }

func New(d *db.DB) *Repo { return &Repo{db: d.ORM} }
