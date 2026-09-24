package repo

import (
	"context"
	"fmt"
	"strings"

	"github.com/tabibumrs/tabibu-server/modules/concepts/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

func (r *Repo) GetConceptIDByUUID(ctx context.Context, uuid string) (int, error) {
	var c models.Concept
	if err := r.db.WithContext(ctx).Where("uuid = ? AND retired = false", uuid).First(&c).Error; err != nil {
		return 0, fmt.Errorf("concepts: get concept id by uuid: %w", err)
	}
	return c.ID, nil
}

// GetConceptsByIDs resolves {uuid, preferred name} for a batch of internal
// concept ids in one query — the cross-module read path for another
// module's own concept-id-to-display-name lookups (see ConceptRef's own
// doc comment), so nothing outside this package needs its own
// concepts/concept_names join.
func (r *Repo) GetConceptsByIDs(ctx context.Context, ids []int) ([]models.ConceptRef, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var refs []models.ConceptRef
	err := r.db.WithContext(ctx).
		Table(`"concepts" AS c`).
		Select(`c.id AS id, c.uuid AS uuid, cn.name AS name`).
		Joins(`JOIN "concept_names" cn ON cn.concept_id = c.id AND cn.locale_preferred = true AND cn.voided = false`).
		Where("c.id IN (?)", ids).
		Scan(&refs).Error
	if err != nil {
		return nil, fmt.Errorf("concepts: get concepts by ids: %w", err)
	}
	return refs, nil
}

var conceptSetMemberSortColumns = map[string]string{
	"sort_weight": "cs.sort_weight",
}

// conceptSetMembersQuery is built fresh for both the Count and the Scan so
// GORM's chain-mutation doesn't leak conditions from one into the other.
func (r *Repo) conceptSetMembersQuery(setUUID string) *gorm.DB {
	return r.db.
		Table(`"concept_sets" AS cs`).
		Joins(`JOIN "concepts" set_c ON set_c.id = cs.set_concept`).
		Joins(`JOIN "concepts" c ON c.id = cs.member_concept`).
		Joins(`JOIN "concept_names" cn ON cn.concept_id = c.id AND cn.locale_preferred = true AND cn.voided = false`).
		Joins(`JOIN "concept_datatypes" cd ON cd.id = c.datatype_id`).
		Joins(`LEFT JOIN "concept_numerics" num ON num.id = c.id`).
		Where("set_c.uuid = ? AND c.retired = false", setUUID)
}

// ListConceptSetMembers returns the current members of the concept set
// identified by setUUID (e.g. the "Vital Signs" ConvSet), each with its
// preferred name, datatype, and numeric range/units if it has one — generic
// over any concept set, not vitals-specific.
func (r *Repo) ListConceptSetMembers(ctx context.Context, setUUID string, p listquery.Params) (listquery.Page[models.ConceptSetMember], error) {
	var total int64
	if err := r.conceptSetMembersQuery(setUUID).WithContext(ctx).Count(&total).Error; err != nil {
		return listquery.Page[models.ConceptSetMember]{}, fmt.Errorf("concepts: list concept set members: count: %w", err)
	}

	sortColumn := conceptSetMemberSortColumns[p.Sort]
	var members []models.ConceptSetMember
	err := r.conceptSetMembersQuery(setUUID).WithContext(ctx).
		Select(`
			c.uuid AS uuid,
			cn.name AS name,
			cd.name AS datatype,
			num.units AS units,
			num.low_absolute AS low_absolute,
			num.low_critical AS low_critical,
			num.low_normal AS low_normal,
			num.hi_normal AS hi_normal,
			num.hi_critical AS hi_critical,
			num.hi_absolute AS hi_absolute,
			COALESCE(num.allow_decimal, false) AS allow_decimal,
			cs.sort_weight AS sort_weight
		`).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Scan(&members).Error
	if err != nil {
		return listquery.Page[models.ConceptSetMember]{}, fmt.Errorf("concepts: list concept set members: %w", err)
	}
	return listquery.NewPage(members, total, p, nil, nil), nil
}

// listConceptsQuery is built fresh for both the Count and the Scan. cn.voided
// = false on the preferred-name join is the same fix applied to
// conceptSetMembersQuery above — a voided/superseded name must never surface
// in a browse/search result.
func (r *Repo) listConceptsQuery(filters models.ListConceptsFilters) *gorm.DB {
	q := r.db.
		Table(`"concepts" AS c`).
		Joins(`JOIN "concept_names" cn ON cn.concept_id = c.id AND cn.locale_preferred = true AND cn.voided = false`).
		Joins(`JOIN "concept_classes" cc ON cc.id = c.concept_class_id`).
		Joins(`JOIN "concept_datatypes" cd ON cd.id = c.datatype_id`)

	if !filters.IncludeRetired {
		q = q.Where("c.retired = false")
	}
	if filters.Query != "" {
		like := "%" + strings.ToLower(filters.Query) + "%"
		q = q.Where("LOWER(cn.name) LIKE ?", like)
	}
	if filters.ClassID != 0 {
		q = q.Where("c.concept_class_id = ?", filters.ClassID)
	}
	if filters.DatatypeID != 0 {
		q = q.Where("c.datatype_id = ?", filters.DatatypeID)
	}
	return q
}

var conceptSortColumns = map[string]string{
	"name":       "cn.name",
	"created_at": "c.created_at",
}

// ListConcepts browses/searches the concept dictionary for management UIs —
// generic over any concept, not tied to a specific set like
// ListConceptSetMembers.
func (r *Repo) ListConcepts(ctx context.Context, filters models.ListConceptsFilters, p listquery.Params) (listquery.Page[models.ConceptListItem], error) {
	var total int64
	if err := r.listConceptsQuery(filters).WithContext(ctx).Count(&total).Error; err != nil {
		return listquery.Page[models.ConceptListItem]{}, fmt.Errorf("concepts: list concepts: count: %w", err)
	}

	sortColumn := conceptSortColumns[p.Sort]
	var items []models.ConceptListItem
	err := r.listConceptsQuery(filters).WithContext(ctx).
		Select(`
			c.id AS id,
			c.uuid AS uuid,
			cn.name AS name,
			cc.id AS class_id,
			cc.name AS class_name,
			cd.id AS datatype_id,
			cd.name AS datatype,
			c.is_set AS is_set,
			c.retired AS retired
		`).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Scan(&items).Error
	if err != nil {
		return listquery.Page[models.ConceptListItem]{}, fmt.Errorf("concepts: list concepts: %w", err)
	}
	return listquery.NewPage(items, total, p, models.ListConceptsSortOptions, models.ListConceptsFilterOptions), nil
}

var conceptClassSortColumns = map[string]string{
	"name": "name",
}

func (r *Repo) listConceptClassesQuery(filters models.ListConceptClassesFilters) *gorm.DB {
	q := r.db.Model(&models.ConceptClass{})
	if !filters.IncludeRetired {
		q = q.Where("retired = false")
	}
	if filters.Query != "" {
		like := "%" + strings.ToLower(filters.Query) + "%"
		q = q.Where("LOWER(name) LIKE ? OR LOWER(description) LIKE ?", like, like)
	}
	return q
}

// ListConceptClasses lists the concept_classes catalog — reference data for
// populating a "filter by class" control in a concept-management UI.
func (r *Repo) ListConceptClasses(ctx context.Context, filters models.ListConceptClassesFilters, p listquery.Params) (listquery.Page[models.ConceptClass], error) {
	var total int64
	if err := r.listConceptClassesQuery(filters).WithContext(ctx).Count(&total).Error; err != nil {
		return listquery.Page[models.ConceptClass]{}, fmt.Errorf("concepts: list concept classes: count: %w", err)
	}

	sortColumn := conceptClassSortColumns[p.Sort]
	var classes []models.ConceptClass
	err := r.listConceptClassesQuery(filters).WithContext(ctx).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&classes).Error
	if err != nil {
		return listquery.Page[models.ConceptClass]{}, fmt.Errorf("concepts: list concept classes: %w", err)
	}
	return listquery.NewPage(classes, total, p, models.ListConceptClassesSortOptions, models.ListConceptClassesFilterOptions), nil
}

var conceptDatatypeSortColumns = map[string]string{
	"name": "name",
}

// ListConceptDatatypes lists the concept_datatypes catalog — a small, fixed
// set (see the comment on models.ListConceptDatatypesSortOptions).
func (r *Repo) ListConceptDatatypes(ctx context.Context, p listquery.Params) (listquery.Page[models.ConceptDatatype], error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&models.ConceptDatatype{}).Count(&total).Error; err != nil {
		return listquery.Page[models.ConceptDatatype]{}, fmt.Errorf("concepts: list concept datatypes: count: %w", err)
	}

	sortColumn := conceptDatatypeSortColumns[p.Sort]
	var datatypes []models.ConceptDatatype
	err := r.db.WithContext(ctx).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&datatypes).Error
	if err != nil {
		return listquery.Page[models.ConceptDatatype]{}, fmt.Errorf("concepts: list concept datatypes: %w", err)
	}
	return listquery.NewPage(datatypes, total, p, models.ListConceptDatatypesSortOptions, nil), nil
}
