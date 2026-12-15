package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/tabibumrs/tabibu-server/modules/admin/models"
	personsmodels "github.com/tabibumrs/tabibu-server/modules/persons/models"
	personsrepo "github.com/tabibumrs/tabibu-server/modules/persons/repo"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var (
	// ErrUsernameTaken/ErrEmailTaken are returned by any repo method that would
	// otherwise violate the DB's UNIQUE(users.username)/UNIQUE(persons.email)
	// constraints — checked up front so callers get a clean 409 via errors.Is
	// instead of a raw constraint-violation 500.
	ErrUsernameTaken = errors.New("admin: username already taken")
	ErrEmailTaken    = errors.New("admin: email already in use")

	// ErrInvalidUserLookup is returned by GetUser when filters doesn't set
	// exactly one of ID/Email/Username — an ambiguous or empty lookup.
	ErrInvalidUserLookup = errors.New("admin: exactly one of id, email, or username must be set")

	// ErrUserNotFound is returned by UpdateUser/RetireUser when the target row
	// doesn't exist (or, for RetireUser, was already retired) — lets the handler
	// layer distinguish "not found" from a generic internal error via errors.Is,
	// matching modules/patients/repo's ErrPatientNotFound convention.
	ErrUserNotFound = errors.New("admin: user not found")
)

var userSortColumns = map[string]string{
	"created_at": "users.created_at",
	"username":   "users.username",
}

// GetUserFilters selects exactly one lookup key for GetUser — the single
// repo method backing GET /admin/users/:id (default) and the same route
// with ?by=email/?by=username (see handlers.GetUser), replacing what used
// to be three separate repo methods/routes/handlers for the same "fetch one
// user" operation.
type GetUserFilters struct {
	ID       string
	Email    string
	Username string
}

// UsernameExists checks for a collision against the DB's UNIQUE(username)
// constraint before insert/update, so a duplicate surfaces as a clean 409
// instead of a raw constraint-violation 500. Deliberately unfiltered by
// retired — the DB constraint itself doesn't filter by retired either, so a
// filtered check here could say "available" right before the real insert
// fails.
func (r *Repo) UsernameExists(ctx context.Context, username, excludeUserID string) (bool, error) {
	q := r.db.WithContext(ctx).Model(&models.User{}).Where("username = ?", username)
	if excludeUserID != "" {
		q = q.Where("id != ?", excludeUserID)
	}
	var count int64
	err := q.Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("admin: check username: %w", err)
	}
	return count > 0, nil
}

// EmailExists checks for a collision against persons.email's UNIQUE
// constraint — persons.EmailExists owns the actual query, admin just
// translates the user id call sites already have into the person id that
// module needs. Takes a user id (not a person id) to exclude, since call
// sites already have the user id from the URL/claims and would otherwise
// need a separate person lookup themselves.
func (r *Repo) EmailExists(ctx context.Context, email, excludeUserID string) (bool, error) {
	excludePersonID := ""
	if excludeUserID != "" {
		var u models.User
		if err := r.db.WithContext(ctx).Select("person_id").Where("id = ?", excludeUserID).First(&u).Error; err != nil {
			return false, fmt.Errorf("admin: check email: %w", err)
		}
		excludePersonID = u.PersonID
	}
	return r.persons.EmailExists(ctx, email, excludePersonID)
}

// CreateUser takes an existing personID — creating the underlying person is
// the persons module's job, not admin's.
func (r *Repo) CreateUser(ctx context.Context, claims auth.Claims, personID, username, password string, roleID int, departmentID int64) (models.User, error) {
	taken, err := r.UsernameExists(ctx, username, "")
	if err != nil {
		return models.User{}, err
	}
	if taken {
		return models.User{}, ErrUsernameTaken
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return models.User{}, fmt.Errorf("admin: create user: %w", err)
	}

	user := models.User{
		ID:           uuid.New().String(),
		PersonID:     personID,
		Username:     username,
		PasswordHash: hash,
		RoleID:       roleID,
		IsActive:     true,
		DepartmentID: departmentID,
		CreatedBy:    &claims.UserID,
	}

	if err := r.db.WithContext(ctx).Create(&user).Error; err != nil {
		return models.User{}, fmt.Errorf("admin: create user: %w", err)
	}
	return user, nil
}

func (r *Repo) GetAccount(ctx context.Context, id string) (models.User, personsmodels.Person, error) {
	var user models.User
	if err := r.db.WithContext(ctx).Where("id = ? AND retired = false", id).First(&user).Error; err != nil {
		return models.User{}, personsmodels.Person{}, fmt.Errorf("admin: get account: %w", err)
	}
	person, err := r.persons.GetPerson(ctx, user.PersonID)
	if err != nil {
		return models.User{}, personsmodels.Person{}, fmt.Errorf("admin: get account: %w", err)
	}
	return user, person, nil
}

func (r *Repo) GetUser(ctx context.Context, filters GetUserFilters) (models.User, error) {
	set := 0
	for _, v := range []string{filters.ID, filters.Email, filters.Username} {
		if v != "" {
			set++
		}
	}
	if set != 1 {
		return models.User{}, ErrInvalidUserLookup
	}

	q := r.db.WithContext(ctx).Where("users.retired = false")
	switch {
	case filters.ID != "":
		q = q.Where("users.id = ?", filters.ID)
	case filters.Username != "":
		q = q.Where("users.username = ?", filters.Username)
	case filters.Email != "":
		q = q.Joins("JOIN persons ON persons.id = users.person_id").
			Where("LOWER(persons.email) = LOWER(?) AND persons.voided = false", filters.Email)
	}

	var u models.User
	if err := q.First(&u).Error; err != nil {
		return models.User{}, fmt.Errorf("admin: get user: %w", err)
	}
	return u, nil
}

// IncludeRetired gates both sides of the join consistently: retiring a user
// is frequently paired with voiding the underlying person, so including one
// without the other would silently hide rows the caller explicitly asked to
// see.
func (r *Repo) listUsersQuery(filters ListUsersFilters) *gorm.DB {
	q := r.db.
		Table("users").
		Select("users.*, persons.given_name, persons.family_name, persons.email, persons.photo_url").
		Joins("JOIN persons ON persons.id = users.person_id")

	if !filters.IncludeRetired {
		q = q.Where("users.retired = false AND persons.voided = false")
	}

	if filters.Query != "" {
		like := "%" + strings.ToLower(filters.Query) + "%"
		q = q.Where(
			"LOWER(persons.given_name) LIKE ? OR LOWER(persons.family_name) LIKE ? OR LOWER(users.username) LIKE ? OR LOWER(persons.email) LIKE ?",
			like, like, like, like,
		)
	}
	if filters.RoleID != 0 {
		q = q.Where("users.role_id = ?", filters.RoleID)
	}
	if filters.PersonID != "" {
		q = q.Where("users.person_id = ?", filters.PersonID)
	}
	return q
}

func (r *Repo) ListUsers(ctx context.Context, filters ListUsersFilters, p listquery.Params) (listquery.Page[UserWithPerson], error) {
	var total int64
	if err := r.listUsersQuery(filters).WithContext(ctx).Count(&total).Error; err != nil {
		return listquery.Page[UserWithPerson]{}, fmt.Errorf("admin: list users: count: %w", err)
	}

	sortColumn := userSortColumns[p.Sort]
	var users []UserWithPerson
	err := r.listUsersQuery(filters).WithContext(ctx).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&users).Error
	if err != nil {
		return listquery.Page[UserWithPerson]{}, fmt.Errorf("admin: list users: %w", err)
	}
	return listquery.NewPage(users, total, p, ListUsersSortOptions, ListUsersFilterOptions), nil
}

func (r *Repo) CreateUserWithPerson(ctx context.Context, claims auth.Claims, req CreateUserWithPersonRequest) (models.User, error) {
	taken, err := r.UsernameExists(ctx, req.Username, "")
	if err != nil {
		return models.User{}, err
	}
	if taken {
		return models.User{}, ErrUsernameTaken
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return models.User{}, fmt.Errorf("admin: create user with person: %w", err)
	}

	person := personsmodels.Person{
		GivenName:  req.GivenName,
		FamilyName: req.FamilyName,
		Salutation: req.Salutation,
		Sex:        req.Sex,
		CreatedBy:  &claims.UserID,
	}
	if req.Email != "" {
		person.Email = &req.Email
	}
	if req.PrimaryPhone != "" {
		person.PrimaryPhone = &req.PrimaryPhone
	}

	// Match on email alone — it's the one identifier that actually matters
	// for "is this the same person" here (given_name/family_name/sex are
	// far less reliable for staff, who may share names). An empty matchOn
	// (no email supplied) always creates, since there's nothing reliable to
	// dedupe against.
	matchOn := map[string]any{}
	if req.Email != "" {
		matchOn["email"] = req.Email
	}

	// persons.MatchOrCreatePerson owns the persons table (and its own
	// email-uniqueness check) — admin never writes to it directly. This can
	// no longer join the user insert below in one DB transaction (a
	// cross-module Service call can't join a caller's GORM transaction,
	// same tradeoff UpdateUser's doc comment already accepts) — a
	// user-insert failure right after a successful person-match/create is
	// the unlikely edge case traded for a clean module boundary.
	createdPerson, err := r.persons.MatchOrCreatePerson(ctx, person, matchOn)
	if err != nil {
		if errors.Is(err, personsrepo.ErrEmailTaken) {
			return models.User{}, ErrEmailTaken
		}
		return models.User{}, fmt.Errorf("admin: create user with person: match or create person: %w", err)
	}

	user := models.User{
		ID:           uuid.New().String(),
		PersonID:     createdPerson.ID,
		Username:     req.Username,
		PasswordHash: hash,
		RoleID:       req.RoleID,
		IsActive:     true,
		DepartmentID: req.DepartmentID,
		CreatedBy:    &claims.UserID,
	}
	if err := r.db.WithContext(ctx).Create(&user).Error; err != nil {
		return models.User{}, fmt.Errorf("admin: create user with person: insert user: %w", err)
	}
	return user, nil
}

func (r *Repo) ResetPassword(ctx context.Context, userID, currentPassword, newPassword string, bypass bool) error {
	if !bypass {
		var u models.User
		if err := r.db.WithContext(ctx).Where("id = ?", userID).First(&u).Error; err != nil {
			return fmt.Errorf("admin: reset password: user not found")
		}
		if err := auth.ComparePassword(u.PasswordHash, currentPassword); err != nil {
			return fmt.Errorf("admin: reset password: current password is incorrect")
		}
	}
	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("admin: reset password: %w", err)
	}
	result := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", userID).
		Update("password_hash", hash)
	if result.Error != nil {
		return fmt.Errorf("admin: reset password: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("admin: reset password: user not found")
	}
	return nil
}

func (r *Repo) SetUserActive(ctx context.Context, userID string, active bool) error {
	result := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", userID).
		Update("is_active", active)
	if result.Error != nil {
		return fmt.Errorf("admin: set user active: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("admin: set user active: user not found")
	}
	return nil
}

// UpdateUser applies only the fields req sets on the users table itself,
// then (when req.Person is set) forwards the person fields to
// persons.Service.UpdatePerson — that module owns the persons table, admin
// doesn't touch it directly. This means the two writes are no longer one
// atomic DB transaction (a cross-module Service call can't join a caller's
// GORM transaction); a person-update failure right after a successful
// user-update is the accepted, very unlikely edge case traded for a clean
// module boundary.
func (r *Repo) UpdateUser(ctx context.Context, id string, req UpdateUserRequest) (models.User, personsmodels.Person, error) {
	var user models.User
	if err := r.db.WithContext(ctx).Where("id = ? AND retired = false", id).First(&user).Error; err != nil {
		return models.User{}, personsmodels.Person{}, ErrUserNotFound
	}

	if req.Username != nil {
		taken, err := r.UsernameExists(ctx, *req.Username, id)
		if err != nil {
			return models.User{}, personsmodels.Person{}, err
		}
		if taken {
			return models.User{}, personsmodels.Person{}, ErrUsernameTaken
		}
	}
	userUpdates := map[string]any{}
	if req.Username != nil {
		userUpdates["username"] = *req.Username
	}
	if req.RoleID != nil {
		userUpdates["role_id"] = *req.RoleID
	}
	if req.DepartmentID != nil {
		userUpdates["department_id"] = *req.DepartmentID
	}
	if req.Specialty != nil {
		userUpdates["specialty"] = *req.Specialty
	}
	if len(userUpdates) > 0 {
		if err := r.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", id).Updates(userUpdates).Error; err != nil {
			return models.User{}, personsmodels.Person{}, fmt.Errorf("admin: update user: %w", err)
		}
	}

	var person personsmodels.Person
	if req.Person != nil {
		p, err := r.persons.UpdatePerson(ctx, user.PersonID, *req.Person)
		if err != nil {
			if errors.Is(err, personsrepo.ErrEmailTaken) {
				return models.User{}, personsmodels.Person{}, ErrEmailTaken
			}
			return models.User{}, personsmodels.Person{}, fmt.Errorf("admin: update user: update person: %w", err)
		}
		person = p
	} else {
		p, err := r.persons.GetPerson(ctx, user.PersonID)
		if err != nil {
			return models.User{}, personsmodels.Person{}, fmt.Errorf("admin: update user: %w", err)
		}
		person = p
	}

	updatedUser, err := r.GetUser(ctx, GetUserFilters{ID: id})
	if err != nil {
		return models.User{}, personsmodels.Person{}, err
	}
	return updatedUser, person, nil
}

// RetireUser soft-deletes a user row. RowsAffected == 0 means the row either
// doesn't exist or was already retired — both surface as ErrUserNotFound
// rather than a generic success, since a second retire on an already-retired
// row should 404, not silently succeed (mirrors modules/patients/repo's
// VoidPatient).
func (r *Repo) RetireUser(ctx context.Context, id, retiredBy, reason string) error {
	result := r.db.WithContext(ctx).Model(&models.User{}).
		Where("id = ? AND retired = false", id).
		Updates(map[string]any{
			"retired": true, "retired_by": retiredBy, "date_retired": time.Now(), "retire_reason": reason,
		})
	if result.Error != nil {
		return fmt.Errorf("admin: retire user: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}
