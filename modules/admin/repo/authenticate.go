package repo

import (
	"context"
	"fmt"

	"github.com/Nexus-Labs-254/Tabibu-Server/modules/admin/models"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/auth"
)

// Authenticate verifies credentials and returns the user plus their email
// (joined from persons, since admin owns users but not persons). The caller
// compares the email against the configured super_admin email — that
// decision is the handler's job, not this method's.
func (r *Repo) Authenticate(ctx context.Context, username, password string) (models.User, string, error) {
	var user models.User
	err := r.db.WithContext(ctx).
		Where("username = ? AND is_active = true AND retired = false", username).
		First(&user).Error
	if err != nil {
		return models.User{}, "", fmt.Errorf("admin: authenticate: %w", err)
	}

	if err := auth.ComparePassword(user.PasswordHash, password); err != nil {
		return models.User{}, "", fmt.Errorf("admin: authenticate: %w", err)
	}

	var email string
	err = r.db.WithContext(ctx).
		Table("persons").
		Select("email").
		Where("id = ?", user.PersonID).
		Scan(&email).Error
	if err != nil {
		return models.User{}, "", fmt.Errorf("admin: authenticate: get email: %w", err)
	}

	return user, email, nil
}
