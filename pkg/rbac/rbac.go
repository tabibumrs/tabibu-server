package rbac

import (
	"context"
	"fmt"
	"slices"
)

// PrivilegeViewRestricted lets a role see every restricted record platform-wide
// without needing an explicit per-record grant — the "admin, but checked"
// capability that sits between an explicit grant and the super_admin bypass.
const PrivilegeViewRestricted = "acl:view_restricted"

// Store is the minimal persistence contract Checker needs. modules/admin's
// repo implements this structurally — rbac never imports modules/admin.
type Store interface {
	GetRolePrivileges(ctx context.Context, roleID int) ([]string, error)
	IsResourceRestricted(ctx context.Context, table, id string) (bool, error)
	HasResourceGrant(ctx context.Context, table, id, userID string) (bool, error)
}

// Checker is the single decision point for both privilege checks and
// record-level visibility. It contains no SQL — Store supplies the data,
// Checker supplies the policy.
type Checker struct{ store Store }

func New(store Store) *Checker { return &Checker{store: store} }

func (c *Checker) HasPrivilege(ctx context.Context, roleID int, privilege string) (bool, error) {
	privs, err := c.store.GetRolePrivileges(ctx, roleID)
	if err != nil {
		return false, fmt.Errorf("rbac: has privilege: %w", err)
	}
	return slices.Contains(privs, privilege), nil
}

// ListPrivileges returns all privilege strings granted to a role.
func (c *Checker) ListPrivileges(ctx context.Context, roleID int) ([]string, error) {
	privs, err := c.store.GetRolePrivileges(ctx, roleID)
	if err != nil {
		return nil, fmt.Errorf("rbac: list privileges: %w", err)
	}
	return privs, nil
}

// CanAccessResource decides record-level visibility for any (table, id) pair.
// super_admin always passes; an unrestricted resource is visible to anyone;
// a restricted one requires an explicit grant or the PrivilegeViewRestricted
// privilege on the caller's role.
func (c *Checker) CanAccessResource(ctx context.Context, userID string, roleID int, isSuperAdmin bool, table, id string) (bool, error) {
	if isSuperAdmin {
		return true, nil
	}

	restricted, err := c.store.IsResourceRestricted(ctx, table, id)
	if err != nil {
		return false, fmt.Errorf("rbac: can access resource: %w", err)
	}
	if !restricted {
		return true, nil
	}

	granted, err := c.store.HasResourceGrant(ctx, table, id, userID)
	if err != nil {
		return false, fmt.Errorf("rbac: can access resource: %w", err)
	}
	if granted {
		return true, nil
	}

	return c.HasPrivilege(ctx, roleID, PrivilegeViewRestricted)
}
