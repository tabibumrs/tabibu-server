package repo

import (
	"context"
	"fmt"

	"github.com/Nexus-Labs-254/Tabibu-Server/modules/admin/models"
	personModels "github.com/Nexus-Labs-254/Tabibu-Server/modules/persons/models"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/auth"
)

// Authenticate verifies credentials and returns the user plus their email
// (joined from persons, since admin owns users but not persons). The caller
// compares the email against the configured super_admin email — that
// decision is the handler's job, not this method's.
func (r *Repo) Authenticate(ctx context.Context, username, password string) (models.User, personModels.Person, error) {
	var user models.User
	err := r.db.WithContext(ctx).
		Where("username = ? AND is_active = true AND retired = false", username).
		First(&user).Error
	if err != nil {
		return models.User{}, personModels.Person{}, fmt.Errorf("admin: authenticate: %w", err)
	}

	if err := auth.ComparePassword(user.PasswordHash, password); err != nil {
		return models.User{}, personModels.Person{}, fmt.Errorf("admin: authenticate: %w", err)
	}

	var person personModels.Person
	err = r.db.WithContext(ctx).
		Where("id = ? AND voided = false", user.PersonID).
		First(&person).Error
	if err != nil {
		return models.User{}, personModels.Person{}, fmt.Errorf("admin: authenticate: get person: %w", err)
	}

	return user, person, nil
}
