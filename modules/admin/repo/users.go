package repo

import (
	"context"
	"fmt"
	"strings"

	"github.com/tabibumrs/tabibu-server/modules/admin/models"
	personsmodels "github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var userSortColumns = map[string]string{
	"created_at": "users.created_at",
	"username":   "users.username",
}

// CreateUser takes an existing personID — creating the underlying person is
// the persons module's job, not admin's.
func (r *Repo) CreateUser(ctx context.Context, claims auth.Claims, personID, username, password string, roleID int, departmentID int64) (models.User, error) {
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
	var person personsmodels.Person
	if err := r.db.WithContext(ctx).Where("id = ? AND voided = false", user.PersonID).First(&person).Error; err != nil {
		return models.User{}, personsmodels.Person{}, fmt.Errorf("admin: get account: %w", err)
	}
	return user, person, nil
}

func (r *Repo) GetUser(ctx context.Context, id string) (models.User, error) {
	var u models.User
	err := r.db.WithContext(ctx).
		Where("id = ? AND retired = false", id).
		First(&u).Error
	if err != nil {
		return models.User{}, fmt.Errorf("admin: get user: %w", err)
	}
	return u, nil
}

func (r *Repo) GetUserByEmail(ctx context.Context, email string) (models.User, error) {
	var u models.User
	err := r.db.WithContext(ctx).
		Joins("JOIN persons ON persons.id = users.person_id").
		Where("LOWER(persons.email) = LOWER(?) AND users.retired = false AND persons.voided = false", email).
		First(&u).Error
	if err != nil {
		return models.User{}, fmt.Errorf("admin: get user by email: %w", err)
	}
	return u, nil
}

func (r *Repo) GetUserByUsername(ctx context.Context, username string) (models.User, error) {
	var u models.User
	err := r.db.WithContext(ctx).
		Where("username = ? AND retired = false", username).
		First(&u).Error
	if err != nil {
		return models.User{}, fmt.Errorf("admin: get user by username: %w", err)
	}
	return u, nil
}

func (r *Repo) listUsersQuery(filters ListUsersFilters) *gorm.DB {
	q := r.db.
		Table("users").
		Select("users.*, persons.given_name, persons.family_name, persons.email").
		Joins("JOIN persons ON persons.id = users.person_id").
		Where("users.retired = false AND persons.voided = false")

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
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return models.User{}, fmt.Errorf("admin: create user with person: %w", err)
	}

	personID := uuid.New().String()
	person := personsmodels.Person{
		ID:         personID,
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

	user := models.User{
		ID:           uuid.New().String(),
		PersonID:     personID,
		Username:     req.Username,
		PasswordHash: hash,
		RoleID:       req.RoleID,
		IsActive:     true,
		DepartmentID: req.DepartmentID,
		CreatedBy:    &claims.UserID,
	}

	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&person).Error; err != nil {
			return fmt.Errorf("insert person: %w", err)
		}
		if err := tx.Create(&user).Error; err != nil {
			return fmt.Errorf("insert user: %w", err)
		}
		return nil
	})
	if err != nil {
		return models.User{}, fmt.Errorf("admin: create user with person: %w", err)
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
