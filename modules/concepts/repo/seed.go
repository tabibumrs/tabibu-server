package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/concepts/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ---- shared helpers --------------------------------------------------

// distinct returns xs with duplicates removed, order preserved.
func distinct(xs []string) []string {
	seen := make(map[string]struct{}, len(xs))
	out := make([]string, 0, len(xs))
	for _, x := range xs {
		if _, ok := seen[x]; !ok {
			seen[x] = struct{}{}
			out = append(out, x)
		}
	}
	return out
}

func resolveClassIDs(tx *gorm.DB, names []string) (map[string]int, error) {
	if len(names) == 0 {
		return map[string]int{}, nil
	}
	var rows []models.ConceptClass
	if err := tx.Where("name IN ?", names).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("resolve concept classes: %w", err)
	}
	out := make(map[string]int, len(rows))
	for _, r := range rows {
		out[r.Name] = r.ID
	}
	return out, nil
}

func resolveDatatypeIDs(tx *gorm.DB, names []string) (map[string]int, error) {
	if len(names) == 0 {
		return map[string]int{}, nil
	}
	var rows []models.ConceptDatatype
	if err := tx.Where("name IN ?", names).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("resolve concept datatypes: %w", err)
	}
	out := make(map[string]int, len(rows))
	for _, r := range rows {
		out[r.Name] = r.ID
	}
	return out, nil
}

func resolveReferenceSourceIDs(tx *gorm.DB, names []string) (map[string]int, error) {
	if len(names) == 0 {
		return map[string]int{}, nil
	}
	var rows []models.ConceptReferenceSource
	if err := tx.Where("name IN ?", names).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("resolve concept reference sources: %w", err)
	}
	out := make(map[string]int, len(rows))
	for _, r := range rows {
		out[r.Name] = r.ID
	}
	return out, nil
}

// resolveConceptIDs maps concept_uuid -> concepts.id. Shared by every
// downstream table (names, descriptions, answers, sets, numerics,
// reference maps) since they all reference concepts purely by uuid.
func resolveConceptIDs(tx *gorm.DB, uuids []string) (map[string]int, error) {
	if len(uuids) == 0 {
		return map[string]int{}, nil
	}
	var rows []struct {
		ID   int
		UUID string
	}
	err := tx.Model(&models.Concept{}).Select("id, uuid").Where("uuid IN ?", uuids).Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("resolve concepts: %w", err)
	}
	out := make(map[string]int, len(rows))
	for _, r := range rows {
		out[r.UUID] = r.ID
	}
	return out, nil
}

// resolveReferenceTermIDs maps "source_name\x00code" -> concept_reference_terms.id.
// Joining crt to crs and returning each matched row's own source_name/code
// pair (rather than checking every code against every source independently)
// avoids cross-product ambiguity when the same code exists under multiple
// sources.
func resolveReferenceTermIDs(tx *gorm.DB, sourceNames, codes []string) (map[string]int, error) {
	if len(sourceNames) == 0 || len(codes) == 0 {
		return map[string]int{}, nil
	}
	var rows []struct {
		ID         int
		SourceName string
		Code       string
	}
	err := tx.Table(`"concept_reference_terms" AS crt`).
		Select(`crt.id AS id, crs.name AS source_name, crt.code AS code`).
		Joins(`JOIN "concept_reference_sources" crs ON crs.id = crt.concept_source_id`).
		Where("crs.name IN ? AND crt.code IN ?", sourceNames, codes).
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("resolve concept reference terms: %w", err)
	}
	out := make(map[string]int, len(rows))
	for _, r := range rows {
		out[r.SourceName+"\x00"+r.Code] = r.ID
	}
	return out, nil
}

// ---- concept_classes / concept_datatypes / concept_reference_sources ----
// (trivial — no resolution, name is the natural key)

func (r *Repo) UpsertConceptClasses(ctx context.Context, rows []models.BundleConceptClass) (UpsertResult, error) {
	if len(rows) == 0 {
		return UpsertResult{}, nil
	}
	dbRows := make([]models.ConceptClass, len(rows))
	for i, row := range rows {
		dbRows[i] = models.ConceptClass{Name: row.Name}
	}
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "name"}}, DoNothing: true}).
		Create(&dbRows).Error
	if err != nil {
		return UpsertResult{}, fmt.Errorf("concepts: upsert concept classes: %w", err)
	}
	return UpsertResult{Upserted: len(dbRows)}, nil
}

func (r *Repo) UpsertConceptDatatypes(ctx context.Context, rows []models.BundleConceptDatatype) (UpsertResult, error) {
	if len(rows) == 0 {
		return UpsertResult{}, nil
	}
	dbRows := make([]models.ConceptDatatype, len(rows))
	for i, row := range rows {
		dbRows[i] = models.ConceptDatatype{Name: row.Name}
	}
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "name"}}, DoNothing: true}).
		Create(&dbRows).Error
	if err != nil {
		return UpsertResult{}, fmt.Errorf("concepts: upsert concept datatypes: %w", err)
	}
	return UpsertResult{Upserted: len(dbRows)}, nil
}

func (r *Repo) UpsertConceptReferenceSources(ctx context.Context, rows []models.BundleConceptReferenceSource) (UpsertResult, error) {
	if len(rows) == 0 {
		return UpsertResult{}, nil
	}
	dbRows := make([]models.ConceptReferenceSource, len(rows))
	for i, row := range rows {
		dbRows[i] = models.ConceptReferenceSource{Name: row.Name}
	}
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "name"}}, DoNothing: true}).
		Create(&dbRows).Error
	if err != nil {
		return UpsertResult{}, fmt.Errorf("concepts: upsert concept reference sources: %w", err)
	}
	return UpsertResult{Upserted: len(dbRows)}, nil
}

// ---- concepts (resolves concept_class + datatype names -> ids) ----------

func (r *Repo) UpsertConcepts(ctx context.Context, claims auth.Claims, rows []models.BundleConcept) (UpsertResult, error) {
	if len(rows) == 0 {
		return UpsertResult{}, nil
	}
	var userID *string
	if claims.UserID != "" {
		userID = &claims.UserID
	}
	var classNames, datatypeNames []string
	for _, row := range rows {
		classNames = append(classNames, row.ConceptClass)
		datatypeNames = append(datatypeNames, row.Datatype)
	}
	classNames = distinct(classNames)
	datatypeNames = distinct(datatypeNames)

	var result UpsertResult
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		classIDs, err := resolveClassIDs(tx, classNames)
		if err != nil {
			return err
		}
		datatypeIDs, err := resolveDatatypeIDs(tx, datatypeNames)
		if err != nil {
			return err
		}

		// Keyed by uuid (the ON CONFLICT target) — Postgres's ON CONFLICT DO
		// UPDATE errors ("cannot affect row a second time") if the same
		// batch contains two rows resolving to the same target row, so
		// de-duplicate before Create; last occurrence in the batch wins.
		byUUID := make(map[string]models.Concept, len(rows))
		for _, row := range rows {
			classID, ok := classIDs[row.ConceptClass]
			if !ok {
				result.Skipped = append(result.Skipped, row.UUID+" (unknown concept_class "+row.ConceptClass+")")
				continue
			}
			datatypeID, ok := datatypeIDs[row.Datatype]
			if !ok {
				result.Skipped = append(result.Skipped, row.UUID+" (unknown datatype "+row.Datatype+")")
				continue
			}
			version := row.Version
			byUUID[row.UUID] = models.Concept{
				UUID:           row.UUID,
				ConceptClassID: classID,
				DatatypeID:     datatypeID,
				IsSet:          row.IsSet,
				Version:        &version,
				Retired:        row.Retired,
				RetireReason:   row.RetireReason,
				CreatedBy:      userID,
				UpdatedBy:      userID,
			}
		}
		if len(byUUID) == 0 {
			return nil
		}
		dbRows := make([]models.Concept, 0, len(byUUID))
		for _, v := range byUUID {
			dbRows = append(dbRows, v)
		}
		err = tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "uuid"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"concept_class_id", "datatype_id", "is_set", "version", "retired", "retire_reason", "updated_by",
			}),
		}).Create(&dbRows).Error
		if err != nil {
			return err
		}
		result.Upserted = len(dbRows)
		return nil
	})
	if err != nil {
		return UpsertResult{}, fmt.Errorf("concepts: upsert concepts: %w", err)
	}
	return result, nil
}

// ---- concept_reference_terms (resolves source_name -> concept_reference_sources.id) ----

func (r *Repo) UpsertConceptReferenceTerms(ctx context.Context, rows []models.BundleConceptReferenceTerm) (UpsertResult, error) {
	if len(rows) == 0 {
		return UpsertResult{}, nil
	}
	var sourceNames []string
	for _, row := range rows {
		sourceNames = append(sourceNames, row.SourceName)
	}
	sourceNames = distinct(sourceNames)

	var result UpsertResult
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		sourceIDs, err := resolveReferenceSourceIDs(tx, sourceNames)
		if err != nil {
			return err
		}
		// Keyed by (source_name, code) — see UpsertConcepts's comment on why.
		byKey := make(map[string]models.ConceptReferenceTerm, len(rows))
		for _, row := range rows {
			sourceID, ok := sourceIDs[row.SourceName]
			if !ok {
				result.Skipped = append(result.Skipped, row.SourceName+"/"+row.Code+" (unknown reference source)")
				continue
			}
			byKey[row.SourceName+"\x00"+row.Code] = models.ConceptReferenceTerm{
				ConceptSourceID: sourceID, Code: row.Code, Name: row.Name, Retired: row.Retired,
			}
		}
		if len(byKey) == 0 {
			return nil
		}
		dbRows := make([]models.ConceptReferenceTerm, 0, len(byKey))
		for _, v := range byKey {
			dbRows = append(dbRows, v)
		}
		err = tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "concept_source_id"}, {Name: "code"}},
			DoUpdates: clause.AssignmentColumns([]string{"name", "retired"}),
		}).Create(&dbRows).Error
		if err != nil {
			return err
		}
		result.Upserted = len(dbRows)
		return nil
	})
	if err != nil {
		return UpsertResult{}, fmt.Errorf("concepts: upsert concept reference terms: %w", err)
	}
	return result, nil
}

// ---- concept_names (resolves concept_uuid -> concepts.id) ---------------

func (r *Repo) UpsertConceptNames(ctx context.Context, rows []models.BundleConceptName) (UpsertResult, error) {
	if len(rows) == 0 {
		return UpsertResult{}, nil
	}
	var uuids []string
	for _, row := range rows {
		uuids = append(uuids, row.ConceptUUID)
	}
	uuids = distinct(uuids)

	var result UpsertResult
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		conceptIDs, err := resolveConceptIDs(tx, uuids)
		if err != nil {
			return err
		}
		// Keyed by (concept_id, name, locale) — see UpsertConcepts's comment.
		byKey := make(map[string]models.ConceptName, len(rows))
		for _, row := range rows {
			id, ok := conceptIDs[row.ConceptUUID]
			if !ok {
				result.Skipped = append(result.Skipped, row.ConceptUUID+" (unknown concept, name="+row.Name+")")
				continue
			}
			key := fmt.Sprintf("%d\x00%s\x00%s", id, row.Name, row.Locale)
			byKey[key] = models.ConceptName{
				ConceptID: id, Name: row.Name, Locale: row.Locale,
				LocalePreferred: row.LocalePreferred, NameType: row.NameType, Voided: row.Voided,
			}
		}
		if len(byKey) == 0 {
			return nil
		}
		dbRows := make([]models.ConceptName, 0, len(byKey))
		for _, v := range byKey {
			dbRows = append(dbRows, v)
		}
		err = tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "concept_id"}, {Name: "name"}, {Name: "locale"}},
			DoUpdates: clause.AssignmentColumns([]string{"locale_preferred", "name_type", "voided"}),
		}).Create(&dbRows).Error
		if err != nil {
			return err
		}
		result.Upserted = len(dbRows)
		return nil
	})
	if err != nil {
		return UpsertResult{}, fmt.Errorf("concepts: upsert concept names: %w", err)
	}
	return result, nil
}

// ---- concept_descriptions (resolves concept_uuid -> concepts.id) --------

func (r *Repo) UpsertConceptDescriptions(ctx context.Context, rows []models.BundleConceptDescription) (UpsertResult, error) {
	if len(rows) == 0 {
		return UpsertResult{}, nil
	}
	var uuids []string
	for _, row := range rows {
		uuids = append(uuids, row.ConceptUUID)
	}
	uuids = distinct(uuids)

	var result UpsertResult
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		conceptIDs, err := resolveConceptIDs(tx, uuids)
		if err != nil {
			return err
		}
		// Keyed by (concept_id, locale) — see UpsertConcepts's comment.
		byKey := make(map[string]models.ConceptDescription, len(rows))
		for _, row := range rows {
			id, ok := conceptIDs[row.ConceptUUID]
			if !ok {
				result.Skipped = append(result.Skipped, row.ConceptUUID+" (unknown concept, description skipped)")
				continue
			}
			key := fmt.Sprintf("%d\x00%s", id, row.Locale)
			byKey[key] = models.ConceptDescription{
				ConceptID: id, Description: row.Description, Locale: row.Locale, Voided: row.Voided,
			}
		}
		if len(byKey) == 0 {
			return nil
		}
		dbRows := make([]models.ConceptDescription, 0, len(byKey))
		for _, v := range byKey {
			dbRows = append(dbRows, v)
		}
		err = tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "concept_id"}, {Name: "locale"}},
			DoUpdates: clause.AssignmentColumns([]string{"description", "voided"}),
		}).Create(&dbRows).Error
		if err != nil {
			return err
		}
		result.Upserted = len(dbRows)
		return nil
	})
	if err != nil {
		return UpsertResult{}, fmt.Errorf("concepts: upsert concept descriptions: %w", err)
	}
	return result, nil
}

// ---- concept_answers (resolves both concept_uuid and answer_concept_uuid) ----

func (r *Repo) UpsertConceptAnswers(ctx context.Context, rows []models.BundleConceptAnswer) (UpsertResult, error) {
	if len(rows) == 0 {
		return UpsertResult{}, nil
	}
	var uuids []string
	for _, row := range rows {
		uuids = append(uuids, row.ConceptUUID, row.AnswerConceptUUID)
	}
	uuids = distinct(uuids)

	var result UpsertResult
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		conceptIDs, err := resolveConceptIDs(tx, uuids)
		if err != nil {
			return err
		}
		// Keyed by (concept_id, answer_concept) — see UpsertConcepts's comment.
		byKey := make(map[string]models.ConceptAnswer, len(rows))
		for _, row := range rows {
			conceptID, ok := conceptIDs[row.ConceptUUID]
			if !ok {
				result.Skipped = append(result.Skipped, row.ConceptUUID+" (unknown concept)")
				continue
			}
			answerID, ok := conceptIDs[row.AnswerConceptUUID]
			if !ok {
				result.Skipped = append(result.Skipped, row.AnswerConceptUUID+" (unknown answer concept)")
				continue
			}
			key := fmt.Sprintf("%d\x00%d", conceptID, answerID)
			byKey[key] = models.ConceptAnswer{
				ConceptID: conceptID, AnswerConcept: answerID, SortWeight: row.SortWeight,
			}
		}
		if len(byKey) == 0 {
			return nil
		}
		dbRows := make([]models.ConceptAnswer, 0, len(byKey))
		for _, v := range byKey {
			dbRows = append(dbRows, v)
		}
		err = tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "concept_id"}, {Name: "answer_concept"}},
			DoUpdates: clause.AssignmentColumns([]string{"sort_weight"}),
		}).Create(&dbRows).Error
		if err != nil {
			return err
		}
		result.Upserted = len(dbRows)
		return nil
	})
	if err != nil {
		return UpsertResult{}, fmt.Errorf("concepts: upsert concept answers: %w", err)
	}
	return result, nil
}

// ---- concept_sets (resolves both set_concept_uuid and member_concept_uuid) ----

func (r *Repo) UpsertConceptSets(ctx context.Context, rows []models.BundleConceptSet) (UpsertResult, error) {
	if len(rows) == 0 {
		return UpsertResult{}, nil
	}
	var uuids []string
	for _, row := range rows {
		uuids = append(uuids, row.SetConceptUUID, row.MemberConceptUUID)
	}
	uuids = distinct(uuids)

	var result UpsertResult
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		conceptIDs, err := resolveConceptIDs(tx, uuids)
		if err != nil {
			return err
		}
		// Keyed by (set_concept, member_concept) — see UpsertConcepts's comment.
		byKey := make(map[string]models.ConceptSet, len(rows))
		for _, row := range rows {
			setID, ok := conceptIDs[row.SetConceptUUID]
			if !ok {
				result.Skipped = append(result.Skipped, row.SetConceptUUID+" (unknown set concept)")
				continue
			}
			memberID, ok := conceptIDs[row.MemberConceptUUID]
			if !ok {
				result.Skipped = append(result.Skipped, row.MemberConceptUUID+" (unknown member concept)")
				continue
			}
			key := fmt.Sprintf("%d\x00%d", setID, memberID)
			byKey[key] = models.ConceptSet{
				SetConcept: setID, MemberConcept: memberID, SortWeight: row.SortWeight,
			}
		}
		if len(byKey) == 0 {
			return nil
		}
		dbRows := make([]models.ConceptSet, 0, len(byKey))
		for _, v := range byKey {
			dbRows = append(dbRows, v)
		}
		err = tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "set_concept"}, {Name: "member_concept"}},
			DoUpdates: clause.AssignmentColumns([]string{"sort_weight"}),
		}).Create(&dbRows).Error
		if err != nil {
			return err
		}
		result.Upserted = len(dbRows)
		return nil
	})
	if err != nil {
		return UpsertResult{}, fmt.Errorf("concepts: upsert concept sets: %w", err)
	}
	return result, nil
}

// ---- concept_numerics (resolves concept_uuid -> concepts.id, used AS the row's own PK) ----

func (r *Repo) UpsertConceptNumerics(ctx context.Context, rows []models.BundleConceptNumeric) (UpsertResult, error) {
	if len(rows) == 0 {
		return UpsertResult{}, nil
	}
	var uuids []string
	for _, row := range rows {
		uuids = append(uuids, row.ConceptUUID)
	}
	uuids = distinct(uuids)

	var result UpsertResult
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		conceptIDs, err := resolveConceptIDs(tx, uuids)
		if err != nil {
			return err
		}
		// Keyed by id (the resolved concept id, and this row's own PK) — see
		// UpsertConcepts's comment.
		byID := make(map[int]models.ConceptNumeric, len(rows))
		for _, row := range rows {
			id, ok := conceptIDs[row.ConceptUUID]
			if !ok {
				result.Skipped = append(result.Skipped, row.ConceptUUID+" (unknown concept, numeric skipped)")
				continue
			}
			byID[id] = models.ConceptNumeric{
				ID:               id, // shared PK with concepts.id — not autoincrement, must be set explicitly
				HiAbsolute:       row.HiAbsolute,
				HiCritical:       row.HiCritical,
				HiNormal:         row.HiNormal,
				LowNormal:        row.LowNormal,
				LowCritical:      row.LowCritical,
				LowAbsolute:      row.LowAbsolute,
				Units:            row.Units,
				AllowDecimal:     row.AllowDecimal,
				DisplayPrecision: row.DisplayPrecision,
			}
		}
		if len(byID) == 0 {
			return nil
		}
		dbRows := make([]models.ConceptNumeric, 0, len(byID))
		for _, v := range byID {
			dbRows = append(dbRows, v)
		}
		err = tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "id"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"hi_absolute", "hi_critical", "hi_normal", "low_normal", "low_critical",
				"low_absolute", "units", "allow_decimal", "display_precision",
			}),
		}).Create(&dbRows).Error
		if err != nil {
			return err
		}
		result.Upserted = len(dbRows)
		return nil
	})
	if err != nil {
		return UpsertResult{}, fmt.Errorf("concepts: upsert concept numerics: %w", err)
	}
	return result, nil
}

// ---- concept_reference_maps (resolves concept_uuid AND (source_name, term_code)) ----

func (r *Repo) UpsertConceptReferenceMaps(ctx context.Context, rows []models.BundleConceptReferenceMap) (UpsertResult, error) {
	if len(rows) == 0 {
		return UpsertResult{}, nil
	}
	var uuids, sourceNames, codes []string
	for _, row := range rows {
		uuids = append(uuids, row.ConceptUUID)
		sourceNames = append(sourceNames, row.SourceName)
		codes = append(codes, row.TermCode)
	}
	uuids = distinct(uuids)
	sourceNames = distinct(sourceNames)
	codes = distinct(codes)

	var result UpsertResult
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		conceptIDs, err := resolveConceptIDs(tx, uuids)
		if err != nil {
			return err
		}
		termIDs, err := resolveReferenceTermIDs(tx, sourceNames, codes)
		if err != nil {
			return err
		}

		// Keyed by (concept_id, concept_reference_term_id) — see
		// UpsertConcepts's comment.
		byKey := make(map[string]models.ConceptReferenceMap, len(rows))
		for _, row := range rows {
			conceptID, ok := conceptIDs[row.ConceptUUID]
			if !ok {
				result.Skipped = append(result.Skipped, row.ConceptUUID+" (unknown concept)")
				continue
			}
			termID, ok := termIDs[row.SourceName+"\x00"+row.TermCode]
			if !ok {
				result.Skipped = append(result.Skipped, row.SourceName+"/"+row.TermCode+" (unknown reference term)")
				continue
			}
			key := fmt.Sprintf("%d\x00%d", conceptID, termID)
			byKey[key] = models.ConceptReferenceMap{
				ConceptID: conceptID, ConceptReferenceTermID: termID, MapType: row.MapType,
			}
		}
		if len(byKey) == 0 {
			return nil
		}
		dbRows := make([]models.ConceptReferenceMap, 0, len(byKey))
		for _, v := range byKey {
			dbRows = append(dbRows, v)
		}
		err = tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "concept_id"}, {Name: "concept_reference_term_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"map_type"}),
		}).Create(&dbRows).Error
		if err != nil {
			return err
		}
		result.Upserted = len(dbRows)
		return nil
	})
	if err != nil {
		return UpsertResult{}, fmt.Errorf("concepts: upsert concept reference maps: %w", err)
	}
	return result, nil
}
