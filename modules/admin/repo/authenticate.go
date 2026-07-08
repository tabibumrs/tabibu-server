package repo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Nexus-Labs-254/Tabibu-Server/modules/admin/models"
	personModels "github.com/Nexus-Labs-254/Tabibu-Server/modules/persons/models"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/auth"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// lockoutThreshold and lockoutDuration are hardcoded Tabibu security policy,
// not operator configuration — see pkg/auth.PasswordMinLength for the same
// rationale.
const (
	lockoutThreshold = 5
	lockoutDuration  = 15 * time.Minute
)

// ErrAccountLocked is returned by Authenticate when the account has too many
// recent consecutive failed logins and is temporarily locked.
var ErrAccountLocked = errors.New("account locked")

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

	if user.LockedUntil != nil && user.LockedUntil.After(time.Now()) {
		return models.User{}, personModels.Person{}, fmt.Errorf("admin: authenticate: %w", ErrAccountLocked)
	}

	if err := auth.ComparePassword(user.PasswordHash, password); err != nil {
		_ = r.recordLoginFailure(ctx, user.ID) // best-effort; the login already fails either way
		return models.User{}, personModels.Person{}, fmt.Errorf("admin: authenticate: %w", err)
	}

	if user.FailedLoginAttempts > 0 || user.LockedUntil != nil {
		_ = r.ResetLoginFailures(ctx, user.ID)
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

// recordLoginFailure runs inside a row-locked transaction so concurrent
// brute-force attempts against the same account can't each read a stale
// attempt count and individually stay under the lockout threshold.
func (r *Repo) recordLoginFailure(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var u models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", userID).First(&u).Error; err != nil {
			return err
		}
		updates := map[string]any{"failed_login_attempts": u.FailedLoginAttempts + 1}
		if u.FailedLoginAttempts+1 >= lockoutThreshold {
			updates["locked_until"] = time.Now().Add(lockoutDuration)
		}
		return tx.Model(&models.User{}).Where("id = ?", userID).Updates(updates).Error
	})
}

func (r *Repo) ResetLoginFailures(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", userID).
		Updates(map[string]any{"failed_login_attempts": 0, "locked_until": nil}).Error
}
