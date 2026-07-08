// Package privileges provides the global privilege registry and built-in policy catalog.
//
// Each module calls Register() from its own privileges package init() to declare
// the privilege strings it owns. The admin module aggregates these via All() and
// AllPolicies() so the UI can display every available privilege and apply named
// policies without relying on hardcoded lists.
package privileges

import "sort"

// Info describes a single privilege string with human-readable metadata.
type Info struct {
	Privilege   string `json:"privilege"`
	Description string `json:"description"`
	Module      string `json:"module"`
}

// Policy is a named collection of privilege strings — analogous to an AWS IAM
// managed policy. Module-derived policies (Modules != nil) are resolved lazily
// against the registry so adding a new module's privileges automatically expands
// any policy that covers that module or all modules ("*").
type Policy struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Modules     []string `json:"modules,omitempty"` // non-empty = module-derived
	Privileges  []string `json:"privileges"`         // always populated in API responses
}

// policyDef is the internal definition. Module-derived policies carry Modules;
// explicit policies carry Privileges. Resolution happens at call time so the
// registry is fully populated by then.
type policyDef struct {
	name        string
	description string
	modules     []string // "*" means all registered modules; named = specific modules
	privileges  []string // used only when modules is empty
}

func (d policyDef) resolve() Policy {
	p := Policy{Name: d.name, Description: d.description, Modules: d.modules}

	if len(d.modules) == 0 {
		// Explicit privilege list — copy as-is.
		p.Privileges = d.privileges
		return p
	}

	all := len(d.modules) == 1 && d.modules[0] == "*"
	moduleSet := make(map[string]struct{}, len(d.modules))
	for _, m := range d.modules {
		moduleSet[m] = struct{}{}
	}

	seen := make(map[string]struct{})
	for _, info := range registered {
		_, inSet := moduleSet[info.Module]
		if all || inSet {
			if _, already := seen[info.Privilege]; !already {
				p.Privileges = append(p.Privileges, info.Privilege)
				seen[info.Privilege] = struct{}{}
			}
		}
	}
	sort.Strings(p.Privileges)
	return p
}

var registered []Info

// Register adds privilege descriptors to the global registry.
// Intended to be called once from each module's privileges package init().
func Register(infos ...Info) {
	registered = append(registered, infos...)
}

// All returns all registered privilege descriptors sorted by privilege string.
func All() []Info {
	out := make([]Info, len(registered))
	copy(out, registered)
	sort.Slice(out, func(i, j int) bool { return out[i].Privilege < out[j].Privilege })
	return out
}

// AllPolicies returns the built-in policy catalog with privileges resolved from
// the registry. Module-derived policies automatically reflect any newly registered
// module privileges — no manual list maintenance required.
func AllPolicies() []Policy {
	out := make([]Policy, len(builtinPolicies))
	for i, d := range builtinPolicies {
		out[i] = d.resolve()
	}
	return out
}

// GetPolicy returns the named policy with its privileges resolved, or (_, false)
// if not found.
func GetPolicy(name string) (Policy, bool) {
	for _, d := range builtinPolicies {
		if d.name == name {
			return d.resolve(), true
		}
	}
	return Policy{}, false
}

// builtinPolicies is the catalog of named policies.
//
// Module-derived policies (modules != nil) require no updates when a new module
// registers its privileges — the resolve step picks them up automatically.
// Explicit policies (modules == nil, privileges set) are used where the privilege
// set cuts across modules in a non-obvious way (e.g. read-only cross-cutting).
//
// To add a new policy, append a policyDef here. To add a new module and have
// existing module-derived policies cover it automatically, ensure the module's
// privileges package calls Register() in its init().
var builtinPolicies = []policyDef{
	{
		name:        "SystemAdministrator",
		description: "Full access across all modules — automatically includes any newly registered module privileges",
		modules:     []string{"*"},
	},
	{
		name:        "Clinician",
		description: "Clinical read/write — patients and persons (expands automatically as clinical modules register)",
		modules:     []string{"patients", "persons"},
	},
	{
		name:        "Receptionist",
		description: "Patient registration and demographics management",
		modules:     []string{"patients", "persons"},
	},
	{
		name:        "ReadOnly",
		description: "Read-only access across all modules — explicit list maintained here intentionally",
		privileges: []string{
			"admin:users:view", "admin:roles:view",
			"patients:read",
			"persons:read",
		},
	},
}
