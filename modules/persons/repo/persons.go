package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var personSortColumns = map[string]string{
	"created_at": "created_at",
}

// UpdatePersonRequest carries a partial update — nil fields are left
// unchanged.
type UpdatePersonRequest struct {
	GivenName          *string
	MiddleName         *string
	FamilyName         *string
	Salutation         *string
	Sex                *enums.Sex
	Birthdate          *time.Time
	BirthdateEstimated *bool
	Email              *string
	PrimaryPhone       *string
	AltPhone           *string
}

func (r *Repo) CreatePerson(ctx context.Context, claims auth.Claims, p models.Person) (models.Person, error) {
	if p.Email != nil && *p.Email != "" {
		taken, err := r.EmailExists(ctx, *p.Email, "")
		if err != nil {
			return models.Person{}, err
		}
		if taken {
			return models.Person{}, ErrEmailTaken
		}
	}

	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	p.CreatedBy = &claims.UserID
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		return models.Person{}, fmt.Errorf("persons: create: %w", err)
	}
	return p, nil
}

func (r *Repo) GetPerson(ctx context.Context, id string) (models.Person, error) {
	var p models.Person
	err := r.db.WithContext(ctx).
		Where("id = ? AND voided = false", id).
		First(&p).Error
	if err != nil {
		return models.Person{}, fmt.Errorf("persons: get: %w", err)
	}
	return p, nil
}

// matchOrCreatePerson finds a Person matching every matchOn column
// (case-insensitive for strings) or creates one; matchOn keys become raw
// SQL columns, so callers must pass only compile-time literal names, never
// request-derived input. A match is trusted as the same person rather than
// deduping strictly; empty matchOn always creates. Transactional core —
// cross-module callers use the exported MatchOrCreatePerson below.
func (r *Repo) matchOrCreatePerson(tx *gorm.DB, p models.Person, matchOn map[string]any) (models.Person, error) {
	if len(matchOn) > 0 {
		q := tx.Where("voided = false")
		for column, value := range matchOn {
			if s, ok := value.(string); ok {
				q = q.Where(fmt.Sprintf("LOWER(%s) = LOWER(?)", column), s)
			} else {
				q = q.Where(fmt.Sprintf("%s = ?", column), value)
			}
		}
		var existing models.Person
		err := q.First(&existing).Error
		switch {
		case err == nil:
			return existing, nil
		case errors.Is(err, gorm.ErrRecordNotFound):
			// fall through to create below
		default:
			return models.Person{}, fmt.Errorf("lookup existing person: %w", err)
		}
	}

	// Email has its own DB UNIQUE constraint; check explicitly (scoped to tx,
	// not r.EmailExists) so a collision returns clean ErrEmailTaken instead
	// of a raw constraint-violation error, seeing the same transactional
	// view as the insert right after it.
	if p.Email != nil && *p.Email != "" {
		var count int64
		if err := tx.Model(&models.Person{}).
			Where("LOWER(email) = LOWER(?)", *p.Email).
			Count(&count).Error; err != nil {
			return models.Person{}, fmt.Errorf("check email: %w", err)
		}
		if count > 0 {
			return models.Person{}, ErrEmailTaken
		}
	}

	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	if err := tx.Create(&p).Error; err != nil {
		return models.Person{}, fmt.Errorf("insert person: %w", err)
	}
	return p, nil
}

// MatchOrCreatePerson is the cross-module entry point (patients.Register,
// admin.CreateUserWithPerson) for matchOrCreatePerson. Runs outside any
// caller transaction — same tradeoff CreatePerson/UpdatePerson accept — so
// a failure right after a successful match/create is an accepted edge case.
func (r *Repo) MatchOrCreatePerson(ctx context.Context, p models.Person, matchOn map[string]any) (models.Person, error) {
	return r.matchOrCreatePerson(r.db.WithContext(ctx), p, matchOn)
}

// EmailExists surfaces a UNIQUE(persons.email) collision as a clean 409
// instead of a raw constraint-violation 500. Deliberately unfiltered by
// voided, matching the DB constraint — else this could say "available"
// right before the write fails.
func (r *Repo) EmailExists(ctx context.Context, email, excludePersonID string) (bool, error) {
	q := r.db.WithContext(ctx).Model(&models.Person{}).Where("LOWER(email) = LOWER(?)", email)
	if excludePersonID != "" {
		q = q.Where("id != ?", excludePersonID)
	}
	var count int64
	err := q.Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("persons: check email: %w", err)
	}
	return count > 0, nil
}

// UpdatePerson applies only the fields req sets, then re-fetches so the
// result reflects actual persisted state. The single source of truth for
// editing a person — other modules call this rather than writing to the
// persons table directly.
func (r *Repo) UpdatePerson(ctx context.Context, id string, req UpdatePersonRequest) (models.Person, error) {
	if req.Email != nil {
		taken, err := r.EmailExists(ctx, *req.Email, id)
		if err != nil {
			return models.Person{}, err
		}
		if taken {
			return models.Person{}, ErrEmailTaken
		}
	}

	updates := map[string]any{}
	if req.GivenName != nil {
		updates["given_name"] = *req.GivenName
	}
	if req.MiddleName != nil {
		updates["middle_name"] = *req.MiddleName
	}
	if req.FamilyName != nil {
		updates["family_name"] = *req.FamilyName
	}
	if req.Salutation != nil {
		updates["salutation"] = *req.Salutation
	}
	if req.Sex != nil {
		updates["sex"] = *req.Sex
	}
	if req.Birthdate != nil {
		updates["birthdate"] = *req.Birthdate
	}
	if req.BirthdateEstimated != nil {
		updates["birthdate_estimated"] = *req.BirthdateEstimated
	}
	if req.Email != nil {
		updates["email"] = *req.Email
	}
	if req.PrimaryPhone != nil {
		updates["primary_phone"] = *req.PrimaryPhone
	}
	if req.AltPhone != nil {
		updates["alt_phone"] = *req.AltPhone
	}
	if len(updates) == 0 {
		return r.GetPerson(ctx, id)
	}

	result := r.db.WithContext(ctx).Model(&models.Person{}).
		Where("id = ? AND voided = false", id).
		Updates(updates)
	if result.Error != nil {
		return models.Person{}, fmt.Errorf("persons: update person: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return models.Person{}, ErrPersonNotFound
	}
	return r.GetPerson(ctx, id)
}

func (r *Repo) listPersonsQuery(filters models.ListFilters) *gorm.DB {
	q := r.db.Where("voided = false")
	if filters.Query != "" {
		like := "%" + strings.ToLower(filters.Query) + "%"
		q = q.Where(
			"LOWER(given_name) LIKE ? OR LOWER(family_name) LIKE ? OR LOWER(email) LIKE ? OR primary_phone LIKE ?",
			like, like, like, "%"+filters.Query+"%",
		)
	}
	return q
}

func (r *Repo) ListPersons(ctx context.Context, filters models.ListFilters, p listquery.Params) (listquery.Page[models.Person], error) {
	var total int64
	if err := r.listPersonsQuery(filters).WithContext(ctx).Model(&models.Person{}).Count(&total).Error; err != nil {
		return listquery.Page[models.Person]{}, fmt.Errorf("persons: list: count: %w", err)
	}

	sortColumn := personSortColumns[p.Sort]
	var persons []models.Person
	err := r.listPersonsQuery(filters).WithContext(ctx).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&persons).Error
	if err != nil {
		return listquery.Page[models.Person]{}, fmt.Errorf("persons: list: %w", err)
	}
	return listquery.NewPage(persons, total, p, models.ListSortOptions, models.ListFilterOptions), nil
}
