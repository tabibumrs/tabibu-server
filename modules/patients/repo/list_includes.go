package repo

import (
	"context"
	"fmt"

	visitsmodels "github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
)

// resolveIncludes bulk-resolves each declared-and-requested name — an
// undeclared/unrecognized name is a client mistake, silently skipped
// (matches how an unrecognized filter param is already just never read
// today), not an error. One query per name, never per patient.
func (r *Repo) resolveIncludes(ctx context.Context, names, ids []string) (map[string]map[string]any, error) {
	out := map[string]map[string]any{}
	for _, name := range names {
		switch name {
		case "active_visit":
			visits, err := r.activeVisitsForPatients(ctx, ids)
			if err != nil {
				return nil, err
			}
			vals := make(map[string]any, len(visits))
			for id, v := range visits {
				vals[id] = v
			}
			out["active_visit"] = vals
		default:
			continue
		}
	}
	return out, nil
}

// activeVisitsForPatients bulk-resolves the current active visit (if any)
// for a batch of patient ids in a single query. Reuses
// modules/visits/models.Visit directly — list_patients.go's own
// listPatientsQuery already imports visitsmodels for the visit_type_id/
// department_id/visit_status/care_setting filters, so this is an
// already-established, cycle-free import (visits/models has no dependency
// back on patients), not a new one.
func (r *Repo) activeVisitsForPatients(ctx context.Context, patientIDs []string) (map[string]visitsmodels.Visit, error) {
	if len(patientIDs) == 0 {
		return map[string]visitsmodels.Visit{}, nil
	}
	var visits []visitsmodels.Visit
	err := r.db.WithContext(ctx).
		Where("patient_id IN (?) AND status = ? AND voided = false", patientIDs, enums.VisitStatusActive).
		Find(&visits).Error
	if err != nil {
		return nil, fmt.Errorf("patients: active visits for patients: %w", err)
	}
	out := make(map[string]visitsmodels.Visit, len(visits))
	for _, v := range visits {
		out[v.PatientID] = v // at most one active visit per patient — CreateVisit's own HasActiveVisit guard enforces this
	}
	return out, nil
}
