package repo

import (
	"context"
	"fmt"

	"github.com/Nexus-Labs-254/Tabibu-Server/modules/admin/models"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/auth"
	"github.com/google/uuid"
)

// CreateUser takes an existing personID — creating the underlying person is
// the persons module's job, not admin's.
func (r *Repo) CreateUser(ctx context.Context, personID, username, password string, roleID int, departmentID int64) (models.User, error) {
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
	}

	if err := r.db.WithContext(ctx).Create(&user).Error; err != nil {
		return models.User{}, fmt.Errorf("admin: create user: %w", err)
	}
	return user, nil
}
