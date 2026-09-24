package repo

import (
	"context"
	"fmt"

	conceptsmodels "github.com/tabibumrs/tabibu-server/modules/concepts/models"
)

// conceptNamesByID resolves {uuid, preferred name} for a batch of internal
// concept ids via concepts.Service — clinical doesn't own the concepts/
// concept_names tables, so this defers to the module that does (see
// concepts.Repo.GetConceptsByIDs) instead of duplicating its join. Shared by
// any feature here needing a single concept resolved per row (patient
// conditions, clinical documents) — unlike allergies' own two-column
// allergyConceptNamesByID (allergen + reaction in one row).
func (r *Repo) conceptNamesByID(ctx context.Context, ids []int) (map[int]conceptsmodels.ConceptRef, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	refs, err := r.concepts.GetConceptsByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("clinical: resolve concept names: %w", err)
	}
	byID := make(map[int]conceptsmodels.ConceptRef, len(refs))
	for _, ref := range refs {
		byID[ref.ID] = ref
	}
	return byID, nil
}
