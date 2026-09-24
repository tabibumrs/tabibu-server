package repo

import "context"

// resolveVisitIncludes bulk-resolves each declared-and-requested name — an
// undeclared/unrecognized name is a client mistake, silently skipped, not
// an error. Mirrors modules/patients' own resolveIncludes exactly.
func (r *Repo) resolveVisitIncludes(ctx context.Context, names, patientIDs []string) (map[string]map[string]any, error) {
	out := map[string]map[string]any{}
	for _, name := range names {
		switch name {
		case "patient":
			patients, err := r.patients.GetPatientsByIDs(ctx, patientIDs)
			if err != nil {
				return nil, err
			}
			vals := make(map[string]any, len(patients))
			for _, p := range patients {
				vals[p.ID] = p
			}
			out["patient"] = vals
		default:
			continue
		}
	}
	return out, nil
}
