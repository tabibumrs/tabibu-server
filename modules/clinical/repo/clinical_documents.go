package repo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/tabibumrs/tabibu-server/modules/clinical/models"
	conceptsmodels "github.com/tabibumrs/tabibu-server/modules/concepts/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

// CreateClinicalDocument resolves the required concept type UUID to an
// internal id — unlike allergies/conditions/diagnoses, concept_type has no
// free-text alternative (clinical_documents.concept_type is NOT NULL), so
// this always resolves rather than optionally per resolveOptionalConcept.
func (r *Repo) CreateClinicalDocument(ctx context.Context, claims auth.Claims, patientID string, req models.CreateClinicalDocumentRequest) (models.ClinicalDocumentEntry, error) {
	conceptID, err := r.concepts.GetConceptIDByUUID(ctx, req.ConceptTypeUUID)
	if err != nil {
		return models.ClinicalDocumentEntry{}, fmt.Errorf("%w: %s", ErrConceptNotFound, req.ConceptTypeUUID)
	}

	doc := models.ClinicalDocument{
		ConceptType:    conceptID,
		PatientID:      patientID,
		EncounterID:    req.EncounterID,
		OrderID:        req.OrderID,
		DepartmentID:   req.DepartmentID,
		AuthorID:       claims.UserID,
		Title:          req.Title,
		Body:           req.Body,
		Recommendation: req.Recommendation,
		Status:         enums.ObsStatusFinal,
	}
	if err := r.db.WithContext(ctx).Create(&doc).Error; err != nil {
		return models.ClinicalDocumentEntry{}, fmt.Errorf("clinical: create clinical document: %w", err)
	}
	return r.getClinicalDocumentEntry(ctx, doc.ID)
}

// GetClinicalDocument reads back one document with its concept type name
// resolved.
func (r *Repo) GetClinicalDocument(ctx context.Context, id int64) (models.ClinicalDocumentEntry, error) {
	return r.getClinicalDocumentEntry(ctx, id)
}

var clinicalDocumentSortColumns = map[string]string{
	"created_at": "created_at",
}

// ListClinicalDocuments lists one patient's own documents, most-recent
// first — patient-scoped, same pagination shape as ListPatientConditions/
// ListAllergies.
func (r *Repo) ListClinicalDocuments(ctx context.Context, patientID string, p listquery.Params) (listquery.Page[models.ClinicalDocumentEntry], error) {
	base := r.db.WithContext(ctx).Model(&models.ClinicalDocument{}).
		Where("patient_id = ? AND voided = false", patientID)

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return listquery.Page[models.ClinicalDocumentEntry]{}, fmt.Errorf("clinical: list clinical documents: count: %w", err)
	}

	sortColumn := clinicalDocumentSortColumns[p.Sort]
	var rows []models.ClinicalDocument
	err := base.Session(&gorm.Session{}).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&rows).Error
	if err != nil {
		return listquery.Page[models.ClinicalDocumentEntry]{}, fmt.Errorf("clinical: list clinical documents: %w", err)
	}
	if len(rows) == 0 {
		return listquery.NewPage[models.ClinicalDocumentEntry](nil, total, p, models.ClinicalDocumentsSortOptions, nil), nil
	}

	ids := make([]int, len(rows))
	for i, row := range rows {
		ids[i] = row.ConceptType
	}
	names, err := r.conceptNamesByID(ctx, ids)
	if err != nil {
		return listquery.Page[models.ClinicalDocumentEntry]{}, err
	}

	entries := make([]models.ClinicalDocumentEntry, len(rows))
	for i, row := range rows {
		entries[i] = toDocumentEntry(row, names[row.ConceptType])
	}
	return listquery.NewPage(entries, total, p, models.ClinicalDocumentsSortOptions, nil), nil
}

// UpdateClinicalDocument applies only the fields req sets, then re-fetches
// the row with its concept type name resolved. ConceptType/encounter/order/
// department aren't editable here — see
// models.UpdateClinicalDocumentRequest's doc comment.
func (r *Repo) UpdateClinicalDocument(ctx context.Context, id int64, req models.UpdateClinicalDocumentRequest) (models.ClinicalDocumentEntry, error) {
	updates := map[string]any{}
	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Body != nil {
		updates["body"] = *req.Body
	}
	if req.Recommendation != nil {
		updates["recommendation"] = *req.Recommendation
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if len(updates) > 0 {
		result := r.db.WithContext(ctx).Model(&models.ClinicalDocument{}).
			Where("id = ? AND voided = false", id).
			Updates(updates)
		if result.Error != nil {
			return models.ClinicalDocumentEntry{}, fmt.Errorf("clinical: update clinical document: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return models.ClinicalDocumentEntry{}, ErrDocumentNotFound
		}
	}
	return r.getClinicalDocumentEntry(ctx, id)
}

// VoidClinicalDocument soft-deletes a document row — same voided/voided_by/
// date_voided/void_reason quartet as VoidAllergy (clinical_documents carries
// the same four columns, unlike patient_conditions).
func (r *Repo) VoidClinicalDocument(ctx context.Context, id int64, voidedBy, reason string) error {
	result := r.db.WithContext(ctx).Model(&models.ClinicalDocument{}).
		Where("id = ? AND voided = false", id).
		Updates(map[string]any{
			"voided": true, "voided_by": voidedBy, "date_voided": time.Now(), "void_reason": reason,
		})
	if result.Error != nil {
		return fmt.Errorf("clinical: void clinical document: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrDocumentNotFound
	}
	return nil
}

func (r *Repo) getClinicalDocumentEntry(ctx context.Context, id int64) (models.ClinicalDocumentEntry, error) {
	var row models.ClinicalDocument
	err := r.db.WithContext(ctx).Where("id = ? AND voided = false", id).First(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return models.ClinicalDocumentEntry{}, ErrDocumentNotFound
		}
		return models.ClinicalDocumentEntry{}, fmt.Errorf("clinical: get clinical document: %w", err)
	}
	names, err := r.conceptNamesByID(ctx, []int{row.ConceptType})
	if err != nil {
		return models.ClinicalDocumentEntry{}, err
	}
	return toDocumentEntry(row, names[row.ConceptType]), nil
}

func toDocumentEntry(d models.ClinicalDocument, ref conceptsmodels.ConceptRef) models.ClinicalDocumentEntry {
	entry := models.ClinicalDocumentEntry{
		ID:              d.ID,
		PatientID:       d.PatientID,
		EncounterID:     d.EncounterID,
		OrderID:         d.OrderID,
		DepartmentID:    d.DepartmentID,
		AuthorID:        d.AuthorID,
		ConceptTypeUUID: ref.UUID,
		ConceptTypeName: ref.Name,
		Title:           d.Title,
		Body:            d.Body,
		Recommendation:  d.Recommendation,
		Status:          d.Status,
		CreatedAt:       d.CreatedAt,
		UpdatedAt:       d.UpdatedAt,
	}
	return entry
}
