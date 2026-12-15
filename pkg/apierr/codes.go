package apierr

import (
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
)

// Code identifies a specific, documentable error condition. Each Code maps
// to exactly one (status, message) pair — never reuse an existing Code for
// an unrelated meaning; mint a new one instead. This is what makes a public
// error-code lookup table possible: given a code, the meaning is fixed.
type Code string

type entry struct {
	Status  int
	Message string
}

var registry = map[Code]entry{}

// newCode registers a Code's (status, message) pair at package-init time.
// Panics on a duplicate registered string — an accidental collision between
// two codes is a programmer error that should fail loudly at startup, not
// silently misroute a client at runtime.
func newCode(name string, status int, message string) Code {
	c := Code(name)
	if _, exists := registry[c]; exists {
		panic("apierr: duplicate code " + name)
	}
	registry[c] = entry{Status: status, Message: message}
	return c
}

// Error looks up code's registered status+message and writes the response.
// This is the preferred path for every error, fixed-message or internal.
// err is optional (variadic so ordinary call sites don't pass nil): when
// provided, the real error is logged server-side before responding with
// code's generic client-safe message — this is how CodeInternal call sites
// avoid leaking DB errors, file paths, etc. to the caller while still
// preserving the detail in logs. If code isn't registered (a programmer
// error — e.g. a stray zero-value Code), logs it and falls back to
// CodeInternal rather than propagating an unregistered status/message.
func Error(c *pine.Ctx, code Code, err ...error) error {
	if len(err) > 0 && err[0] != nil {
		logger.Error(err[0].Error())
	}
	e, ok := registry[code]
	if !ok {
		logger.Error("apierr: unregistered code: " + string(code))
		code, e = CodeInternal, registry[CodeInternal]
	}
	return Respond(c, e.Status, string(code), e.Message)
}

// Fallback codes — escape hatches for the rare call sites where the message
// is genuinely dynamic at runtime (forwarded upstream errors, echoed invalid
// input) and tagged directly via Respond rather than Error. Reaching for
// these should be rare; a recurring case should get its own named Code.
var (
	CodeInvalidRequest = newCode("invalid_request", http.StatusBadRequest, "invalid request")
	CodeUnauthorized   = newCode("unauthorized", http.StatusUnauthorized, "unauthorized")
	CodeNotFound       = newCode("not_found", http.StatusNotFound, "not found")
	CodeConflict       = newCode("conflict", http.StatusConflict, "conflict") // unused today — reserved for the first real 409
)

// 400 Bad Request
var (
	CodeIDRequired                     = newCode("id_required", http.StatusBadRequest, "id is required")
	CodeInvalidRequestBody             = newCode("invalid_request_body", http.StatusBadRequest, "invalid request body")
	CodeNameRequired                   = newCode("name_required", http.StatusBadRequest, "name is required")
	CodeInvalidRoleID                  = newCode("invalid_role_id", http.StatusBadRequest, "invalid role id")
	CodeUsernameAndPasswordRequired    = newCode("username_and_password_required", http.StatusBadRequest, "username and password are required")
	CodeCurrentPasswordRequired        = newCode("current_password_required", http.StatusBadRequest, "current_password is required")
	CodeNewPasswordRequired            = newCode("new_password_required", http.StatusBadRequest, "new_password is required")
	CodeEmailRequired                  = newCode("email_required", http.StatusBadRequest, "email is required")
	CodeUsernameRequired               = newCode("username_required", http.StatusBadRequest, "username is required")
	CodeFileTooLarge                   = newCode("file_too_large", http.StatusBadRequest, "file size exceeds the limit")
	CodePersonFieldsRequired           = newCode("person_fields_required", http.StatusBadRequest, "given_name, family_name and sex are required")
	CodeInvalidJSONBody                = newCode("invalid_json_body", http.StatusBadRequest, "invalid JSON body")
	CodeInvalidBirthdateFormat         = newCode("invalid_birthdate_format", http.StatusBadRequest, "invalid birthdate format, expected YYYY-MM-DD")
	CodeNameAndGroupRequired           = newCode("name_and_group_required", http.StatusBadRequest, "name and group are required")
	CodeDepartmentFieldsRequired       = newCode("department_fields_required", http.StatusBadRequest, "name, code, and department_group are required")
	CodeRelationshipTypeFieldsRequired = newCode("relationship_type_fields_required", http.StatusBadRequest, "a_is_to_b and b_is_to_a are required")
	CodePrivilegeOrPolicyRequired      = newCode("privilege_or_policy_required", http.StatusBadRequest, "one of 'privilege', 'privileges', or 'policy' is required")
	CodePersonIDAndPushTokenRequired   = newCode("person_id_and_push_token_required", http.StatusBadRequest, "person_id and push_token are required")
	CodeUserFieldsRequired             = newCode("user_fields_required", http.StatusBadRequest, "person_id, username, password and role_id are required")
	CodePrivilegeRequired              = newCode("privilege_required", http.StatusBadRequest, "privilege is required")
	CodeSourceRequired                 = newCode("source_required", http.StatusBadRequest, "source is required")
	CodeUserIDRequired                 = newCode("user_id_required", http.StatusBadRequest, "user_id is required")
	CodeValidRoleIDRequired            = newCode("valid_role_id_required", http.StatusBadRequest, "valid role id is required")
	CodePrivilegesOrPolicyRequired     = newCode("privileges_or_policy_required", http.StatusBadRequest, "'privileges' array or 'policy' name is required")
	CodeConceptGatewayFieldsRequired   = newCode("concept_gateway_fields_required", http.StatusBadRequest, "base_url and hospital_id are required")
	CodeInvalidConceptGatewayURL       = newCode("invalid_concept_gateway_url", http.StatusBadRequest, "base_url must start with http:// or https://")
	CodePatientIDRequired              = newCode("patient_id_required", http.StatusBadRequest, "patient_id is required")
	CodeVisitIDRequired                = newCode("visit_id_required", http.StatusBadRequest, "visit_id is required")
	CodeIdentifierFieldsRequired       = newCode("identifier_fields_required", http.StatusBadRequest, "identifier_type and identifier are required")
	CodeNextOfKinFieldsRequired        = newCode("next_of_kin_fields_required", http.StatusBadRequest, "given_name, family_name and phone are required")
	CodeAttributeTypeAndValueRequired  = newCode("attribute_type_and_value_required", http.StatusBadRequest, "attribute_type and value are required")
	CodeNoInbox                        = newCode("no_inbox", http.StatusBadRequest, "this account has no notification inbox")
	CodeAppointmentFieldsRequired      = newCode("appointment_fields_required", http.StatusBadRequest, "patient_id, department_id and scheduled_at are required")
	CodeInvalidAppointmentStatus       = newCode("invalid_appointment_status", http.StatusBadRequest, "status may only be set to cancelled or completed; use check-in to start one")
	CodeFileRequired                   = newCode("file_required", http.StatusBadRequest, "a multipart 'file' field is required")
	CodeFileResourceRequired           = newCode("file_resource_required", http.StatusBadRequest, "resource_table and resource_id are required")
	CodeFileResourceUnsupported        = newCode("file_resource_unsupported", http.StatusBadRequest, "files cannot be attached to this resource_table")
	CodeFileKindNotAllowed             = newCode("file_kind_not_allowed", http.StatusBadRequest, "this kind of file is not accepted for this resource")
	CodeFileTypeUnsupported            = newCode("file_type_unsupported", http.StatusBadRequest, "this file type is not accepted for this kind")
	CodeNoVitalsProvided               = newCode("no_vitals_provided", http.StatusBadRequest, "at least one observation must be provided")
	CodeAllergenRequired               = newCode("allergen_required", http.StatusBadRequest, "one of allergen_concept_uuid or allergen_non_coded is required")
	CodeDiagnosisConceptRequired       = newCode("diagnosis_concept_required", http.StatusBadRequest, "one of diagnosis_concept_uuid or diagnosis_non_coded is required")
	CodeConditionConceptRequired       = newCode("condition_concept_required", http.StatusBadRequest, "one of condition_concept_uuid or condition_non_coded is required")
	CodeDocumentConceptTypeRequired    = newCode("document_concept_type_required", http.StatusBadRequest, "concept_type_uuid is required")
	CodeDocumentBodyRequired           = newCode("document_body_required", http.StatusBadRequest, "body is required")
	CodeStaffIDAndRoleRequired         = newCode("staff_id_and_role_required", http.StatusBadRequest, "staff_id and encounter_role_id are required")
	CodeConceptNotInSet                = newCode("concept_not_in_set", http.StatusBadRequest, "concept is not a member of the required set")
	CodeInvalidPageParam               = newCode("invalid_page_param", http.StatusBadRequest, "page must be a positive integer")
	CodeInvalidPerPageParam            = newCode("invalid_per_page_param", http.StatusBadRequest, "per_page must be a positive integer")
	CodeInvalidSortField               = newCode("invalid_sort_field", http.StatusBadRequest, "invalid sort field")
	CodeInvalidSortOrder               = newCode("invalid_sort_order", http.StatusBadRequest, "order must be 'asc' or 'desc'")
	CodeEncounterIDRequired            = newCode("encounter_id_required", http.StatusBadRequest, "encounter_id is required")
	CodeDepartmentIDRequired           = newCode("department_id_required", http.StatusBadRequest, "department_id is required")
	CodeProviderRequired               = newCode("provider_required", http.StatusBadRequest, "provider is required")
	CodeAmountRequired                 = newCode("amount_required", http.StatusBadRequest, "amount must be greater than zero")
	CodeInventoryItemIDRequired        = newCode("inventory_item_id_required", http.StatusBadRequest, "inventory_item_id is required")
	CodeItemNameAndCodeRequired        = newCode("item_name_and_code_required", http.StatusBadRequest, "item_name and item_code are required")
	CodeReorderLevelRequired           = newCode("reorder_level_required", http.StatusBadRequest, "reorder_level is required")
	CodeReasonRequired                 = newCode("reason_required", http.StatusBadRequest, "reason is required")
	CodeBatchNumberAndQuantityRequired = newCode("batch_number_and_quantity_required", http.StatusBadRequest, "batch_number and a positive quantity are required")
	CodeExpiryDateRequiredForDrug      = newCode("expiry_date_required_for_drug", http.StatusBadRequest, "expiry_date is required for drug-category items")
	CodeGenericNameRequired            = newCode("generic_name_required", http.StatusBadRequest, "concept_id and generic_name are required")
	CodeOrderableCodeRequired          = newCode("orderable_code_required", http.StatusBadRequest, "concept_id, department_id, code, and price are required")
	CodeDrugOrDrugIDRequired           = newCode("drug_or_drug_id_required", http.StatusBadRequest, "a drug-category item needs either drug_id or drug")
)

// 401 Unauthorized
var (
	CodeUnauthenticated          = newCode("unauthenticated", http.StatusUnauthorized, "unauthenticated")
	CodeMissingToken             = newCode("missing_token", http.StatusUnauthorized, "missing token")
	CodeInvalidToken             = newCode("invalid_token", http.StatusUnauthorized, "invalid token")
	CodeTokenRequired            = newCode("token_required", http.StatusUnauthorized, "token required")
	CodeMissingAPIKey            = newCode("missing_api_key", http.StatusUnauthorized, "missing API key")
	CodeMalformedAuthHeader      = newCode("malformed_auth_header", http.StatusUnauthorized, "malformed Authorization header")
	CodeInvalidAPIKey            = newCode("invalid_api_key", http.StatusUnauthorized, "invalid API key")
	CodeMissingOrMalformedAPIKey = newCode("missing_or_malformed_api_key", http.StatusUnauthorized, "missing or malformed API key")
	CodeInvalidCredentials       = newCode("invalid_credentials", http.StatusUnauthorized, "invalid credentials")
	CodeCurrentPasswordIncorrect = newCode("current_password_incorrect", http.StatusUnauthorized, "current password is incorrect")
)

// 403 Forbidden
var (
	CodeForbidden                 = newCode("forbidden", http.StatusForbidden, "forbidden")
	CodeCannotResetOthersPassword = newCode("cannot_reset_others_password", http.StatusForbidden, "cannot reset another user's password")
	CodeCannotUpdateOthersAccount = newCode("cannot_update_others_account", http.StatusForbidden, "cannot update another user's account")
)

// 404 Not Found
var (
	CodeUserNotFound              = newCode("user_not_found", http.StatusNotFound, "user not found")
	CodePersonNotFound            = newCode("person_not_found", http.StatusNotFound, "person not found")
	CodePatientNotFound           = newCode("patient_not_found", http.StatusNotFound, "patient not found")
	CodeRoleNotFound              = newCode("role_not_found", http.StatusNotFound, "role not found")
	CodeExtensionNotFound         = newCode("extension_not_found", http.StatusNotFound, "extension not found")
	CodeExtensionNotRunning       = newCode("extension_not_running", http.StatusNotFound, "extension not running")
	CodeActionNotFound            = newCode("action_not_found", http.StatusNotFound, "action not found")
	CodeVisitNotFound             = newCode("visit_not_found", http.StatusNotFound, "visit not found")
	CodeVisitTypeNotFound         = newCode("visit_type_not_found", http.StatusNotFound, "visit type not found")
	CodeEncounterNotFound         = newCode("encounter_not_found", http.StatusNotFound, "encounter not found")
	CodeConceptNotFound           = newCode("concept_not_found", http.StatusNotFound, "concept not found")
	CodeAddressNotFound           = newCode("address_not_found", http.StatusNotFound, "address not found")
	CodeAttributeNotFound         = newCode("attribute_not_found", http.StatusNotFound, "attribute not found")
	CodeIdentifierNotFound        = newCode("identifier_not_found", http.StatusNotFound, "identifier not found")
	CodeDepartmentNotFound        = newCode("department_not_found", http.StatusNotFound, "department not found")
	CodeRelationshipTypeNotFound  = newCode("relationship_type_not_found", http.StatusNotFound, "relationship type not found")
	CodeAttributeTypeNotFound     = newCode("attribute_type_not_found", http.StatusNotFound, "attribute type not found")
	CodeEncounterTypeNotFound     = newCode("encounter_type_not_found", http.StatusNotFound, "encounter type not found")
	CodeRelationshipNotFound      = newCode("relationship_not_found", http.StatusNotFound, "relationship not found")
	CodeQueueEntryNotFound        = newCode("queue_entry_not_found", http.StatusNotFound, "queue entry not found")
	CodeNotificationNotFound      = newCode("notification_not_found", http.StatusNotFound, "notification not found")
	CodeAppointmentNotFound       = newCode("appointment_not_found", http.StatusNotFound, "appointment not found")
	CodeFileNotFound              = newCode("file_not_found", http.StatusNotFound, "file not found")
	CodeFileResourceNotFound      = newCode("file_resource_not_found", http.StatusNotFound, "the record to attach this file to was not found")
	CodeAllergyNotFound           = newCode("allergy_not_found", http.StatusNotFound, "allergy not found")
	CodeDiagnosisNotFound         = newCode("diagnosis_not_found", http.StatusNotFound, "diagnosis not found")
	CodeConditionNotFound         = newCode("condition_not_found", http.StatusNotFound, "condition not found")
	CodeDocumentNotFound          = newCode("document_not_found", http.StatusNotFound, "document not found")
	CodeEncounterRoleNotFound     = newCode("encounter_role_not_found", http.StatusNotFound, "encounter role not found")
	CodeEncounterProviderNotFound = newCode("encounter_provider_not_found", http.StatusNotFound, "encounter provider not found")
	CodeOrderableNotFound         = newCode("orderable_not_found", http.StatusNotFound, "orderable not found")
	CodeOrderNotFound             = newCode("order_not_found", http.StatusNotFound, "order not found")
	CodeDrugNotFound              = newCode("drug_not_found", http.StatusNotFound, "drug not found")
	CodeBillNotFound              = newCode("bill_not_found", http.StatusNotFound, "bill not found")
	CodeInventoryItemNotFound     = newCode("inventory_item_not_found", http.StatusNotFound, "inventory item not found")
	CodeInstallationNotFound      = newCode("installation_not_found", http.StatusNotFound, "installation record not found — run `tabibu db bootstrap`")
)

// 409 Conflict
var (
	CodeUsernameTaken             = newCode("username_taken", http.StatusConflict, "username is already taken")
	CodeEmailTaken                = newCode("email_taken", http.StatusConflict, "email is already in use")
	CodeRoleNameTaken             = newCode("role_name_taken", http.StatusConflict, "role name is already taken")
	CodeAttributeTypeNameTaken    = newCode("attribute_type_name_taken", http.StatusConflict, "attribute type name is already taken")
	CodeEncounterTypeNameTaken    = newCode("encounter_type_name_taken", http.StatusConflict, "encounter type name is already taken")
	CodeDepartmentCodeTaken       = newCode("department_code_taken", http.StatusConflict, "department code is already taken")
	CodeRelationshipTypeNameTaken = newCode("relationship_type_name_taken", http.StatusConflict, "relationship type name is already taken")
	CodeAppointmentClosed         = newCode("appointment_closed", http.StatusConflict, "appointment is already completed or cancelled")
	CodePatientHasActiveVisit     = newCode("patient_has_active_visit", http.StatusConflict, "patient already has an active visit")
	CodeVisitNotActive            = newCode("visit_not_active", http.StatusConflict, "visit is not active")
	CodeBillAlreadyExists         = newCode("bill_already_exists", http.StatusConflict, "a bill already exists for this visit")
	CodeOverpayment               = newCode("overpayment", http.StatusConflict, "amount exceeds the bill's outstanding balance")
	CodeInsufficientStock         = newCode("insufficient_stock", http.StatusConflict, "insufficient stock for this quantity")
	CodeDuplicateItemCode         = newCode("duplicate_item_code", http.StatusConflict, "item_code is already in use")
	CodeDuplicateOrderableCode    = newCode("duplicate_orderable_code", http.StatusConflict, "code is already in use")
)

// 423 Locked
var CodeAccountLocked = newCode("account_locked", http.StatusLocked, "account temporarily locked due to repeated failed login attempts")

// 501 Not Implemented
var CodeProviderNotSupported = newCode("provider_not_supported", http.StatusNotImplemented, "payment provider is unknown or not active")

// 500 Internal Server Error
var (
	CodePrivilegeCheckFailed = newCode("privilege_check_failed", http.StatusInternalServerError, "could not check privileges")
	CodeTokenIssueFailed     = newCode("token_issue_failed", http.StatusInternalServerError, "could not issue token")
	CodeInternal             = newCode("internal_error", http.StatusInternalServerError, "internal server error")
)
