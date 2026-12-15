package enums

// Catalog returns every enum type in this package as a flat map keyed by its
// PostgreSQL enum name (the type name in tabibu_schema.sql, minus the _enum
// suffix), valued with its valid string values in declaration order.
//
// Deliberately flat rather than grouped per module: several enums here
// (Sex, ObsStatus, PaymentType, ...) are consumed by more than one module,
// so a per-module grouping would need a second, hand-maintained enum→module
// map that drifts from this file over time. The frontend fetches this whole
// catalog once at startup (GET /enums) and looks values up by name wherever
// it needs to render a <select> — no per-form enum wiring on either side.
//
// Values are referenced from the const blocks above, not re-typed as string
// literals, so renaming or removing a const is a compile error here too.
func Catalog() map[string][]string {
	return map[string][]string{
		"allergy_category": {
			string(AllergyCategoryDrug), string(AllergyCategoryFood),
			string(AllergyCategoryEnvironment), string(AllergyCategoryOther),
		},
		"appointment_status": {
			string(AppointmentStatusScheduled), string(AppointmentStatusRescheduled),
			string(AppointmentStatusOngoing), string(AppointmentStatusCompleted),
			string(AppointmentStatusCancelled),
		},
		"attr_datatype": {
			string(AttrDatatypeText), string(AttrDatatypeNumeric), string(AttrDatatypeBoolean),
			string(AttrDatatypeDate), string(AttrDatatypeDatetime), string(AttrDatatypeCoded),
		},
		"bill_status": {
			string(BillStatusOpen), string(BillStatusPartial), string(BillStatusPaid),
			string(BillStatusWaived), string(BillStatusCancelled),
		},
		"blood_group": {
			string(BloodGroupAPos), string(BloodGroupANeg), string(BloodGroupBPos), string(BloodGroupBNeg),
			string(BloodGroupABPos), string(BloodGroupABNeg), string(BloodGroupOPos), string(BloodGroupONeg),
		},
		"care_setting": {
			string(CareSettingOutpatient), string(CareSettingInpatient),
		},
		"certainty": {
			string(CertaintyConfirmed), string(CertaintyProvisional), string(CertaintyDifferential),
		},
		"concept_map_type": {
			string(ConceptMapTypeSameAs), string(ConceptMapTypeNarrowerThan), string(ConceptMapTypeBroaderThan),
		},
		"condition_status": {
			string(ConditionStatusActive), string(ConditionStatusInactive), string(ConditionStatusResolved),
		},
		"encounter_status": {
			string(EncounterStatusOpen), string(EncounterStatusOngoing),
			string(EncounterStatusClosed), string(EncounterStatusCancelled),
		},
		"form_status": {
			string(FormStatusDraft), string(FormStatusSubmitted),
		},
		"job_status": {
			string(JobStatusIdle), string(JobStatusRunning),
			string(JobStatusFailed), string(JobStatusStopped),
		},
		"laterality": {
			string(LateralityLeft), string(LateralityRight), string(LateralityBilateral),
			string(LateralityMidline), string(LateralityNotApplicable),
		},
		"obs_interpretation": {
			string(ObsInterpretationNormal), string(ObsInterpretationLow), string(ObsInterpretationHigh),
			string(ObsInterpretationCritical), string(ObsInterpretationAbnormal),
		},
		"obs_status": {
			string(ObsStatusPreliminary), string(ObsStatusFinal), string(ObsStatusAmended), string(ObsStatusCancelled),
		},
		"order_status": {
			string(OrderStatusOrdered), string(OrderStatusPendingPayment), string(OrderStatusInProgress),
			string(OrderStatusCompleted), string(OrderStatusCancelled),
		},
		"payment_status": {
			string(PaymentStatusUnpaid), string(PaymentStatusPartial), string(PaymentStatusPaid), string(PaymentStatusWaived),
		},
		"payment_type": {
			string(PaymentTypeCash), string(PaymentTypeMpesa), string(PaymentTypePrivateInsurance), string(PaymentTypeSHA),
		},
		"severity": {
			string(SeverityMild), string(SeverityModerate), string(SeveritySevere), string(SeverityCritical),
		},
		"sex": {
			string(SexMale), string(SexFemale), string(SexOther), string(SexUnknown),
		},
		"triage_priority": {
			string(TriagePriorityEmergency), string(TriagePriorityUrgent), string(TriagePriorityNotUrgent),
		},
		"visit_status": {
			string(VisitStatusActive), string(VisitStatusClosed), string(VisitStatusCancelled),
		},
	}
}
