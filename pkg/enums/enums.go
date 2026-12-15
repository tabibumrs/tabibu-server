// Package enums defines Go types for every PostgreSQL enum in tabibu_schema.sql.
// Each type is a named string so GORM and database/sql handle it transparently.
// UnmarshalJSON normalises caller input (e.g. "M"/"F" → "male"/"female");
// Scan/Value ensure the Postgres driver reads and writes the raw enum literal.
package enums

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

// --------------------------------------------------------------------------
// AllergyCategory — allergy_category_enum
// --------------------------------------------------------------------------

type AllergyCategory string

const (
	AllergyCategoryDrug        AllergyCategory = "drug"
	AllergyCategoryFood        AllergyCategory = "food"
	AllergyCategoryEnvironment AllergyCategory = "environment"
	AllergyCategoryOther       AllergyCategory = "other"
)

func (a *AllergyCategory) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := AllergyCategory(strings.ToLower(strings.TrimSpace(raw)))
	switch v {
	case AllergyCategoryDrug, AllergyCategoryFood, AllergyCategoryEnvironment, AllergyCategoryOther:
		*a = v
		return nil
	}
	return fmt.Errorf("invalid allergy_category %q: must be drug, food, environment, or other", raw)
}

func (a *AllergyCategory) Scan(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("AllergyCategory: expected string, got %T", value)
	}
	*a = AllergyCategory(s)
	return nil
}

func (a AllergyCategory) Value() (driver.Value, error) { return string(a), nil }

// --------------------------------------------------------------------------
// AppointmentStatus — appointment_status_enum
// --------------------------------------------------------------------------

type AppointmentStatus string

const (
	AppointmentStatusScheduled   AppointmentStatus = "scheduled"
	AppointmentStatusRescheduled AppointmentStatus = "rescheduled"
	AppointmentStatusOngoing     AppointmentStatus = "ongoing"
	AppointmentStatusCompleted   AppointmentStatus = "completed"
	AppointmentStatusCancelled   AppointmentStatus = "cancelled"
)

func (a *AppointmentStatus) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := AppointmentStatus(strings.ToLower(strings.TrimSpace(raw)))
	switch v {
	case AppointmentStatusScheduled, AppointmentStatusRescheduled,
		AppointmentStatusOngoing, AppointmentStatusCompleted, AppointmentStatusCancelled:
		*a = v
		return nil
	}
	return fmt.Errorf("invalid appointment_status %q", raw)
}

func (a *AppointmentStatus) Scan(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("AppointmentStatus: expected string, got %T", value)
	}
	*a = AppointmentStatus(s)
	return nil
}

func (a AppointmentStatus) Value() (driver.Value, error) { return string(a), nil }

// --------------------------------------------------------------------------
// AttrDatatype — attr_datatype_enum
// --------------------------------------------------------------------------

type AttrDatatype string

const (
	AttrDatatypeText     AttrDatatype = "text"
	AttrDatatypeNumeric  AttrDatatype = "numeric"
	AttrDatatypeBoolean  AttrDatatype = "boolean"
	AttrDatatypeDate     AttrDatatype = "date"
	AttrDatatypeDatetime AttrDatatype = "datetime"
	AttrDatatypeCoded    AttrDatatype = "coded"
)

func (a *AttrDatatype) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := AttrDatatype(strings.ToLower(strings.TrimSpace(raw)))
	switch v {
	case AttrDatatypeText, AttrDatatypeNumeric, AttrDatatypeBoolean,
		AttrDatatypeDate, AttrDatatypeDatetime, AttrDatatypeCoded:
		*a = v
		return nil
	}
	return fmt.Errorf("invalid attr_datatype %q: must be text, numeric, boolean, date, datetime, or coded", raw)
}

func (a *AttrDatatype) Scan(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("AttrDatatype: expected string, got %T", value)
	}
	*a = AttrDatatype(s)
	return nil
}

func (a AttrDatatype) Value() (driver.Value, error) { return string(a), nil }

// --------------------------------------------------------------------------
// BillStatus — bill_status_enum
// --------------------------------------------------------------------------

type BillStatus string

const (
	BillStatusOpen      BillStatus = "open"
	BillStatusPartial   BillStatus = "partial"
	BillStatusPaid      BillStatus = "paid"
	BillStatusWaived    BillStatus = "waived"
	BillStatusCancelled BillStatus = "cancelled"
)

func (b *BillStatus) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := BillStatus(strings.ToLower(strings.TrimSpace(raw)))
	switch v {
	case BillStatusOpen, BillStatusPartial, BillStatusPaid, BillStatusWaived, BillStatusCancelled:
		*b = v
		return nil
	}
	return fmt.Errorf("invalid bill_status %q", raw)
}

func (b *BillStatus) Scan(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("BillStatus: expected string, got %T", value)
	}
	*b = BillStatus(s)
	return nil
}

func (b BillStatus) Value() (driver.Value, error) { return string(b), nil }

// --------------------------------------------------------------------------
// BloodGroup — blood_group_enum
// Values are canonical uppercase: A+, A-, B+, B-, AB+, AB-, O+, O-
// --------------------------------------------------------------------------

type BloodGroup string

const (
	BloodGroupAPos  BloodGroup = "A+"
	BloodGroupANeg  BloodGroup = "A-"
	BloodGroupBPos  BloodGroup = "B+"
	BloodGroupBNeg  BloodGroup = "B-"
	BloodGroupABPos BloodGroup = "AB+"
	BloodGroupABNeg BloodGroup = "AB-"
	BloodGroupOPos  BloodGroup = "O+"
	BloodGroupONeg  BloodGroup = "O-"
)

func (b *BloodGroup) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := BloodGroup(strings.ToUpper(strings.TrimSpace(raw)))
	switch v {
	case BloodGroupAPos, BloodGroupANeg, BloodGroupBPos, BloodGroupBNeg,
		BloodGroupABPos, BloodGroupABNeg, BloodGroupOPos, BloodGroupONeg:
		*b = v
		return nil
	}
	return fmt.Errorf("invalid blood_group %q: must be A+, A-, B+, B-, AB+, AB-, O+, or O-", raw)
}

func (b *BloodGroup) Scan(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("BloodGroup: expected string, got %T", value)
	}
	*b = BloodGroup(s)
	return nil
}

func (b BloodGroup) Value() (driver.Value, error) { return string(b), nil }

// --------------------------------------------------------------------------
// CareSetting — care_setting_enum
// --------------------------------------------------------------------------

type CareSetting string

const (
	CareSettingOutpatient CareSetting = "outpatient"
	CareSettingInpatient  CareSetting = "inpatient"
)

func (c *CareSetting) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := CareSetting(strings.ToLower(strings.TrimSpace(raw)))
	switch v {
	case CareSettingOutpatient, CareSettingInpatient:
		*c = v
		return nil
	}
	return fmt.Errorf("invalid care_setting %q: must be outpatient or inpatient", raw)
}

func (c *CareSetting) Scan(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("CareSetting: expected string, got %T", value)
	}
	*c = CareSetting(s)
	return nil
}

func (c CareSetting) Value() (driver.Value, error) { return string(c), nil }

// --------------------------------------------------------------------------
// Certainty — certainty_enum
// --------------------------------------------------------------------------

type Certainty string

const (
	CertaintyConfirmed    Certainty = "confirmed"
	CertaintyProvisional  Certainty = "provisional"
	CertaintyDifferential Certainty = "differential"
)

func (c *Certainty) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := Certainty(strings.ToLower(strings.TrimSpace(raw)))
	switch v {
	case CertaintyConfirmed, CertaintyProvisional, CertaintyDifferential:
		*c = v
		return nil
	}
	return fmt.Errorf("invalid certainty %q", raw)
}

func (c *Certainty) Scan(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("Certainty: expected string, got %T", value)
	}
	*c = Certainty(s)
	return nil
}

func (c Certainty) Value() (driver.Value, error) { return string(c), nil }

// --------------------------------------------------------------------------
// ConceptMapType — concept_map_type_enum
// --------------------------------------------------------------------------

type ConceptMapType string

const (
	ConceptMapTypeSameAs       ConceptMapType = "SAME-AS"
	ConceptMapTypeNarrowerThan ConceptMapType = "NARROWER-THAN"
	ConceptMapTypeBroaderThan  ConceptMapType = "BROADER-THAN"
)

func (c *ConceptMapType) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := ConceptMapType(strings.ToUpper(strings.TrimSpace(raw)))
	switch v {
	case ConceptMapTypeSameAs, ConceptMapTypeNarrowerThan, ConceptMapTypeBroaderThan:
		*c = v
		return nil
	}
	return fmt.Errorf("invalid concept_map_type %q", raw)
}

func (c *ConceptMapType) Scan(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("ConceptMapType: expected string, got %T", value)
	}
	*c = ConceptMapType(s)
	return nil
}

func (c ConceptMapType) Value() (driver.Value, error) { return string(c), nil }

// --------------------------------------------------------------------------
// ConditionStatus — condition_status_enum
// --------------------------------------------------------------------------

type ConditionStatus string

const (
	ConditionStatusActive   ConditionStatus = "active"
	ConditionStatusInactive ConditionStatus = "inactive"
	ConditionStatusResolved ConditionStatus = "resolved"
)

func (c *ConditionStatus) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := ConditionStatus(strings.ToLower(strings.TrimSpace(raw)))
	switch v {
	case ConditionStatusActive, ConditionStatusInactive, ConditionStatusResolved:
		*c = v
		return nil
	}
	return fmt.Errorf("invalid condition_status %q", raw)
}

func (c *ConditionStatus) Scan(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("ConditionStatus: expected string, got %T", value)
	}
	*c = ConditionStatus(s)
	return nil
}

func (c ConditionStatus) Value() (driver.Value, error) { return string(c), nil }

// --------------------------------------------------------------------------
// EncounterStatus — encounter_status_enum
// --------------------------------------------------------------------------

type EncounterStatus string

const (
	EncounterStatusOpen      EncounterStatus = "open"
	EncounterStatusOngoing   EncounterStatus = "ongoing"
	EncounterStatusClosed    EncounterStatus = "closed"
	EncounterStatusCancelled EncounterStatus = "cancelled"
)

func (e *EncounterStatus) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := EncounterStatus(strings.ToLower(strings.TrimSpace(raw)))
	switch v {
	case EncounterStatusOpen, EncounterStatusOngoing, EncounterStatusClosed, EncounterStatusCancelled:
		*e = v
		return nil
	}
	return fmt.Errorf("invalid encounter_status %q", raw)
}

func (e *EncounterStatus) Scan(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("EncounterStatus: expected string, got %T", value)
	}
	*e = EncounterStatus(s)
	return nil
}

func (e EncounterStatus) Value() (driver.Value, error) { return string(e), nil }

// --------------------------------------------------------------------------
// FormStatus — form_status_enum
// --------------------------------------------------------------------------

type FormStatus string

const (
	FormStatusDraft     FormStatus = "draft"
	FormStatusSubmitted FormStatus = "submitted"
)

func (f *FormStatus) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := FormStatus(strings.ToLower(strings.TrimSpace(raw)))
	switch v {
	case FormStatusDraft, FormStatusSubmitted:
		*f = v
		return nil
	}
	return fmt.Errorf("invalid form_status %q", raw)
}

func (f *FormStatus) Scan(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("FormStatus: expected string, got %T", value)
	}
	*f = FormStatus(s)
	return nil
}

func (f FormStatus) Value() (driver.Value, error) { return string(f), nil }

// --------------------------------------------------------------------------
// JobStatus — a background (cron) job's live state. Not a Postgres enum:
// job state lives in memory (pkg/cron), but it's listed in Catalog() so the
// app can map each status to a colour and filter jobs by it.
// --------------------------------------------------------------------------

type JobStatus string

const (
	JobStatusIdle    JobStatus = "idle"
	JobStatusRunning JobStatus = "running"
	JobStatusFailed  JobStatus = "failed"
	// JobStatusStopped — Pine removed the job after too many consecutive
	// failures; it won't run again until the server restarts.
	JobStatusStopped JobStatus = "stopped"
)

func (j *JobStatus) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := JobStatus(strings.ToLower(strings.TrimSpace(raw)))
	switch v {
	case JobStatusIdle, JobStatusRunning, JobStatusFailed, JobStatusStopped:
		*j = v
		return nil
	}
	return fmt.Errorf("invalid job_status %q: must be idle, running, failed, or stopped", raw)
}

// --------------------------------------------------------------------------
// Laterality — laterality_enum
// --------------------------------------------------------------------------

type Laterality string

const (
	LateralityLeft          Laterality = "left"
	LateralityRight         Laterality = "right"
	LateralityBilateral     Laterality = "bilateral"
	LateralityMidline       Laterality = "midline"
	LateralityNotApplicable Laterality = "not_applicable"
)

func (l *Laterality) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := Laterality(strings.ToLower(strings.TrimSpace(raw)))
	switch v {
	case LateralityLeft, LateralityRight, LateralityBilateral, LateralityMidline, LateralityNotApplicable:
		*l = v
		return nil
	}
	return fmt.Errorf("invalid laterality %q", raw)
}

func (l *Laterality) Scan(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("Laterality: expected string, got %T", value)
	}
	*l = Laterality(s)
	return nil
}

func (l Laterality) Value() (driver.Value, error) { return string(l), nil }

// --------------------------------------------------------------------------
// ObsInterpretation — obs_interpretation_enum
// --------------------------------------------------------------------------

type ObsInterpretation string

const (
	ObsInterpretationNormal   ObsInterpretation = "normal"
	ObsInterpretationLow      ObsInterpretation = "low"
	ObsInterpretationHigh     ObsInterpretation = "high"
	ObsInterpretationCritical ObsInterpretation = "critical"
	ObsInterpretationAbnormal ObsInterpretation = "abnormal"
)

func (o *ObsInterpretation) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := ObsInterpretation(strings.ToLower(strings.TrimSpace(raw)))
	switch v {
	case ObsInterpretationNormal, ObsInterpretationLow, ObsInterpretationHigh,
		ObsInterpretationCritical, ObsInterpretationAbnormal:
		*o = v
		return nil
	}
	return fmt.Errorf("invalid obs_interpretation %q", raw)
}

func (o *ObsInterpretation) Scan(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("ObsInterpretation: expected string, got %T", value)
	}
	*o = ObsInterpretation(s)
	return nil
}

func (o ObsInterpretation) Value() (driver.Value, error) { return string(o), nil }

// --------------------------------------------------------------------------
// ObsStatus — obs_status_enum
// --------------------------------------------------------------------------

type ObsStatus string

const (
	ObsStatusPreliminary ObsStatus = "preliminary"
	ObsStatusFinal       ObsStatus = "final"
	ObsStatusAmended     ObsStatus = "amended"
	ObsStatusCancelled   ObsStatus = "cancelled"
)

func (o *ObsStatus) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := ObsStatus(strings.ToLower(strings.TrimSpace(raw)))
	switch v {
	case ObsStatusPreliminary, ObsStatusFinal, ObsStatusAmended, ObsStatusCancelled:
		*o = v
		return nil
	}
	return fmt.Errorf("invalid obs_status %q", raw)
}

func (o *ObsStatus) Scan(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("ObsStatus: expected string, got %T", value)
	}
	*o = ObsStatus(s)
	return nil
}

func (o ObsStatus) Value() (driver.Value, error) { return string(o), nil }

// --------------------------------------------------------------------------
// OrderStatus — order_status_enum
// --------------------------------------------------------------------------

type OrderStatus string

const (
	OrderStatusOrdered        OrderStatus = "ordered"
	OrderStatusPendingPayment OrderStatus = "pending_payment"
	OrderStatusInProgress     OrderStatus = "in_progress"
	OrderStatusCompleted      OrderStatus = "completed"
	OrderStatusCancelled      OrderStatus = "cancelled"
)

func (o *OrderStatus) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := OrderStatus(strings.ToLower(strings.TrimSpace(raw)))
	switch v {
	case OrderStatusOrdered, OrderStatusPendingPayment, OrderStatusInProgress,
		OrderStatusCompleted, OrderStatusCancelled:
		*o = v
		return nil
	}
	return fmt.Errorf("invalid order_status %q", raw)
}

func (o *OrderStatus) Scan(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("OrderStatus: expected string, got %T", value)
	}
	*o = OrderStatus(s)
	return nil
}

func (o OrderStatus) Value() (driver.Value, error) { return string(o), nil }

// --------------------------------------------------------------------------
// PaymentStatus — payment_status_enum
// --------------------------------------------------------------------------

type PaymentStatus string

const (
	PaymentStatusUnpaid  PaymentStatus = "unpaid"
	PaymentStatusPartial PaymentStatus = "partial"
	PaymentStatusPaid    PaymentStatus = "paid"
	PaymentStatusWaived  PaymentStatus = "waived"
)

func (p *PaymentStatus) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := PaymentStatus(strings.ToLower(strings.TrimSpace(raw)))
	switch v {
	case PaymentStatusUnpaid, PaymentStatusPartial, PaymentStatusPaid, PaymentStatusWaived:
		*p = v
		return nil
	}
	return fmt.Errorf("invalid payment_status %q", raw)
}

func (p *PaymentStatus) Scan(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("PaymentStatus: expected string, got %T", value)
	}
	*p = PaymentStatus(s)
	return nil
}

func (p PaymentStatus) Value() (driver.Value, error) { return string(p), nil }

// --------------------------------------------------------------------------
// PaymentType — payment_type_enum
// --------------------------------------------------------------------------

type PaymentType string

const (
	PaymentTypeCash             PaymentType = "cash"
	PaymentTypeMpesa            PaymentType = "mpesa"
	PaymentTypePrivateInsurance PaymentType = "private_insurance"
	PaymentTypeSHA              PaymentType = "sha"
)

func (p *PaymentType) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := PaymentType(strings.ToLower(strings.TrimSpace(raw)))
	switch v {
	case PaymentTypeCash, PaymentTypeMpesa, PaymentTypePrivateInsurance, PaymentTypeSHA:
		*p = v
		return nil
	}
	return fmt.Errorf("invalid payment_type %q", raw)
}

func (p *PaymentType) Scan(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("PaymentType: expected string, got %T", value)
	}
	*p = PaymentType(s)
	return nil
}

func (p PaymentType) Value() (driver.Value, error) { return string(p), nil }

// --------------------------------------------------------------------------
// Severity — severity_enum
// --------------------------------------------------------------------------

type Severity string

const (
	SeverityMild     Severity = "mild"
	SeverityModerate Severity = "moderate"
	SeveritySevere   Severity = "severe"
	SeverityCritical Severity = "critical"
)

func (s *Severity) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := Severity(strings.ToLower(strings.TrimSpace(raw)))
	switch v {
	case SeverityMild, SeverityModerate, SeveritySevere, SeverityCritical:
		*s = v
		return nil
	}
	return fmt.Errorf("invalid severity %q", raw)
}

func (s *Severity) Scan(value interface{}) error {
	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("Severity: expected string, got %T", value)
	}
	*s = Severity(str)
	return nil
}

func (s Severity) Value() (driver.Value, error) { return string(s), nil }

// --------------------------------------------------------------------------
// Sex — sex_enum
// Accepts shorthand M/F in addition to full lowercase values.
// --------------------------------------------------------------------------

type Sex string

const (
	SexMale    Sex = "male"
	SexFemale  Sex = "female"
	SexOther   Sex = "other"
	SexUnknown Sex = "unknown"
)

func (s *Sex) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "m", "male":
		*s = SexMale
	case "f", "female":
		*s = SexFemale
	case "other":
		*s = SexOther
	case "unknown":
		*s = SexUnknown
	default:
		return fmt.Errorf("invalid sex %q: must be male, female, other, or unknown", raw)
	}
	return nil
}

func (s *Sex) Scan(value interface{}) error {
	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("Sex: expected string, got %T", value)
	}
	*s = Sex(str)
	return nil
}

func (s Sex) Value() (driver.Value, error) { return string(s), nil }

// --------------------------------------------------------------------------
// TriagePriority — triage_priority_enum
// --------------------------------------------------------------------------

type TriagePriority string

const (
	TriagePriorityEmergency TriagePriority = "emergency"
	TriagePriorityUrgent    TriagePriority = "urgent"
	TriagePriorityNotUrgent TriagePriority = "not_urgent"
)

func (t *TriagePriority) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v := TriagePriority(strings.ToLower(strings.TrimSpace(raw)))
	switch v {
	case TriagePriorityEmergency, TriagePriorityUrgent, TriagePriorityNotUrgent:
		*t = v
		return nil
	}
	return fmt.Errorf("invalid triage_priority %q", raw)
}

func (t *TriagePriority) Scan(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("TriagePriority: expected string, got %T", value)
	}
	*t = TriagePriority(s)
	return nil
}

func (t TriagePriority) Value() (driver.Value, error) { return string(t), nil }

// --------------------------------------------------------------------------
// VisitStatus — visit_status_enum
// --------------------------------------------------------------------------

type VisitStatus string

const (
	VisitStatusActive    VisitStatus = "active"
	VisitStatusClosed    VisitStatus = "closed"
	VisitStatusCancelled VisitStatus = "cancelled"
)

func (v *VisitStatus) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	vs := VisitStatus(strings.ToLower(strings.TrimSpace(raw)))
	switch vs {
	case VisitStatusActive, VisitStatusClosed, VisitStatusCancelled:
		*v = vs
		return nil
	}
	return fmt.Errorf("invalid visit_status %q", raw)
}

func (v *VisitStatus) Scan(value interface{}) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("VisitStatus: expected string, got %T", value)
	}
	*v = VisitStatus(s)
	return nil
}

func (v VisitStatus) Value() (driver.Value, error) { return string(v), nil }
