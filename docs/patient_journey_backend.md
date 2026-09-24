# Patient Journey — Backend API Reference

> **Living document.** This covers reception through triage vitals collection today; later
> patient-journey work (doctor's office, lab, pharmacy, billing, discharge) gets appended
> here as it's built, not split into a new file per feature. Every section traces back to a
> step in `Tabibu-AI-Docs/docs/patient_journey.md` — read that first for the *why*.

**Scope of this version:** journey §1a, §1b, §1d, §2a, §2b, and §2c. §1c (Payment/Billing) is
mostly out of scope — actual billing computation (amounts, insurance verification, receipts) is
its own future feature — but `POST /visits` now optionally accepts `payment_type`, so the
intended payment method can be captured at registration time; see the note in §1c.

## Conventions

- Two parallel route trees, same handlers: `/v1/...` (cookie/JWT auth, via `tabibu.auth.Middleware`
  + a privilege check) for the web/app clients, and `/v1/api/...` (API-key auth, bypasses
  privilege checks — the key itself is the gate) for the CLI/SDKs/integrations.
- Errors are always `{"error": "<message>", "code": "<snake_case_code>"}` with the type of
  HTTP status implied by the code (see `pkg/apierr/codes.go` for the full catalog).
- All `POST` bodies are JSON. Fields marked **required** 400 with a `*_required` code when
  missing; everything else is optional.
- **Enum catalog:** `GET /enums` (`/v1/enums` or `/v1/api/enums`) — auth-gated only, no
  privilege check. Returns every backend enum's valid values as a flat `{"<enum_name>":
  ["value1", "value2", ...]}` map, e.g. `payment_type`, `blood_group`, `sex`, `care_setting`,
  `visit_status` — all of which appear in the routes below. Fetch this once at app startup and
  use it to render `<select>` options for any enum-backed field instead of hardcoding valid
  values client-side; new/changed enum values then show up automatically on next fetch, no
  frontend redeploy needed.
- **List responses:** every `GET` that returns a collection (marked "Read counterparts" below)
  responds `{"data": [...], "options": {"meta": {"page", "per_page", "total", "total_pages"},
  "sort_fields": [...], "filters": [...]}}`, not a bare array. `meta` is the current page;
  `sort_fields`/`filters` declare what `?sort=`/`?order=asc|desc` and this endpoint's own filter
  params support, so the frontend can render pagination/filter controls without hardcoding
  them. `?page=`/`?per_page=` default to `1`/`20`; `per_page` above `100` is clamped, not
  rejected.
- **Deleting a record:** any resource with a documented `DELETE` route below is a **soft**
  delete (the row's `voided` flag, not a hard `DELETE`). Takes an optional `?reason=` query
  param, returns `204 No Content`. A second delete on the same row 404s.

---

## 1. Reception

### 1a. Patient Identification

| Route | Privilege | Notes |
|---|---|---|
| `GET /patients?query=&identifier=` | `patients:read` | `query` matches name or phone (case-insensitive substring); `identifier` matches a registered National ID/Passport/Birth Certificate number — kept as a **separate** param from `query` so a phone substring can never accidentally match an ID number. Use both together or either alone. |
| `GET /patients/:id` | `patients:read` | Confirm identity / display summary. Direct-by-id lookup covers the doc's third search criterion ("patient ID"). |
| `GET /visits?patient_id=<uuid>` | `visits:read` | Flags active/recent visits for the patient. |

### 1b. New Patient Registration

Registration is split into **distinct routes per field-grouping** — never one consolidated
payload — so the UI can save each section of the registration form independently.

**Prefetch before rendering the form:** `GET /persons/attribute-types` (`persons:read`) returns
the current catalog of capturable person attributes — `{id, name, description, datatype,
sort_weight, retired}` each, ordered by `sort_weight` by default (that field exists
specifically so a hospital can control the on-screen order of these fields). Build the
attribute-capture section of the registration form dynamically from this response instead of
hardcoding field names — a hospital can add its own attribute (e.g. `religion`, `blood_type`)
via `POST /persons/attribute-types` (`persons:write`, body `{name*, description, datatype,
sort_weight}` — `datatype` is one of `text`, `numeric`, `boolean`, `date`, `datetime`, `coded`,
defaulting to `text`) or the `tabibu persons attribute-types create` CLI command, and it's
immediately usable via `POST /persons/:id/attributes` below with zero backend changes. Retired
types are excluded unless `?include_retired=true` is passed.

| Route | Privilege | Body | Notes |
|---|---|---|---|
| `POST /persons` | `persons:write` | `{sex*, given_name*, middle_name, family_name*, salutation, birthdate ("YYYY-MM-DD"), primary_phone, alt_phone, email}` | Core demographics. Already existed before this feature. |
| `POST /patients` | `patients:write` | `{given_name*, family_name*, sex*, salutation, birthdate, birthdate_estimated, blood_group, primary_phone, alt_phone, email}` | Creates the linked `Person` + `Patient` row together (one call, existing behaviour) — use this instead of `POST /persons` when the person being registered *is* a patient. Allergies are captured separately via `POST /patients/:id/allergies` (`clinical:write`), not at registration. |
| `POST /persons/:id/address` | `persons:write` | `{preferred, address_line_1, address_line_2, village, sub_location, location, ward, sub_county, county, city, postal_code, country, latitude, longitude}` | Home address — all fields optional per the journey doc. |
| `POST /persons/:id/next-of-kin` | `persons:write` | `{given_name*, family_name*, phone*, is_emergency_contact}` | One call creates **both** the kin's own `Person` row and a `Relationship` linking them — the frontend never orchestrates two calls for this. |
| `POST /persons/:id/attributes` | `persons:write` | `{attribute_type*, value*}` | Generic EAV route, not language-specific — for preferred language, send `{"attribute_type": "preferred_language", "value": "sw"}`. `attribute_type` must be a name from `GET /persons/attribute-types` (seeded today: `preferred_language`, `occupation`, `marital_status`) — reusable for any future attribute type with zero new code. |
| `POST /patients/:id/identifiers` | `patients:write` | `{identifier_type*, identifier*, preferred}` | `identifier_type` must be one of `"National ID"`, `"Passport"`, `"Birth Certificate"` (seeded types). |

Read counterparts: `GET /persons/attribute-types`, `GET /persons/:id/address`,
`GET /persons/:id/attributes`, `GET /patients/:id/identifiers` — all `*:read`.

Delete routes (soft delete — see the Conventions note above), all `*:write`:
`DELETE /persons/:id`, `DELETE /persons/:id/address/:addressId`,
`DELETE /persons/:id/attributes/:attributeId`, `DELETE /patients/:id`,
`DELETE /patients/:id/identifiers/:identifierId`.

### 1c. Payment Method Registration

**Mostly out of scope — full billing is still a separate future feature.** No route here
computes amounts, verifies insurance, or issues receipts. `POST /visits` does, however,
optionally accept `payment_type` — one of `cash`, `mpesa`, `private_insurance`, `sha` — so
reception can record which payment method the visit intends to use. Omit it and
`visits.PaymentType` stays `null`, same as before.

### 1d. Service Pre-Registration ("Queue Check")

| Route | Privilege | Body | Notes |
|---|---|---|---|
| `POST /visits` | `visits:write` | `{patient_id*, visit_type_id, department_id, payment_type}` | Starts the visit. `visit_type_id` defaults to the seeded "Outpatient" type if omitted. `payment_type` is optional — one of `cash`, `mpesa`, `private_insurance`, `sha` — and only records the intended method; it does not trigger any billing computation. |
| `POST /patients/:id/queue` | `patients:write` | `{visit_id*, service, department_id, priority}` | Seeds the initial queue entry. `service` defaults to `"triage"`, `priority` to `not_urgent`, if omitted. Re-assigning priority later (journey §2c) is `PUT /patients/:id/queue/:queueId` on this same row — see §2c below. |

Read counterparts: `GET /visits/:id`, `GET /visits?patient_id=<uuid>`, `GET /patients/:id/queue`.

Delete routes (soft delete — see the Conventions note above), `visits:write`:
`DELETE /visits/:id`, `DELETE /encounters/:id`.

---

## 2. Triage

### 2a. Vitals Collection

Vitals are **not** a fixed list of fields in this API — they're driven entirely by the
concept dictionary, so a hospital that needs a vital this list doesn't cover can add it as
data (a new concept + numeric range + set membership), with zero backend code changes.

**Step 1 — discover what's recordable:**

```
GET /concepts/sets/1114AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA/members
```
Privilege: `concepts:view`. `1114AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA` is the "Vital Signs"
concept set's UUID — the one fixed constant the frontend needs to know. Returns the current
members as a `{data, options}` list response (see the Conventions note above — the 11 seeded
vitals fit in one default page, but don't assume that stays true forever), e.g.:
```json
{
  "data": [
    {"uuid": "5089AAAA...", "name": "Weight (kg)", "datatype": "Numeric", "units": "kg",
     "low_absolute": 0, "hi_absolute": 250, "allow_decimal": true, "sort_weight": 1},
    {"uuid": "5090AAAA...", "name": "Height (cm)", "datatype": "Numeric", "units": "cm", ...},
    {"uuid": "41f228e8-...", "name": "Body Mass Index (BMI)", "units": "kg/m2", ...},
    {"uuid": "2510ef18-...", "name": "Temperature (C)", "units": "C", ...},
    ...
  ],
  "options": { "meta": { "page": 1, "per_page": 20, "total": 11, "total_pages": 1 } }
}
```
Seeded members today: Weight, Height, BMI, Temperature, Systolic BP, Diastolic BP, Pulse,
Respiratory Rate, SpO2, Blood Glucose, MUAC (migration `000010`). BMI has no `value` entry
point of its own on the wire — if you want it recorded, compute it client-side from
weight/height and submit it like any other vital.

Also available for a management/admin UI (same `concepts:view` privilege, same `{data,
options}` shape): `GET /concepts` browses/searches the whole concept dictionary (`?query=`,
`?class_id=`, `?datatype_id=`, `?include_retired=true`), `GET /concepts/classes` and
`GET /concepts/datatypes` list the reference catalogs used to populate those filter
dropdowns. Not vitals-specific — general concept-dictionary browsing.

**Step 2 — start the triage encounter (once per visit):**

```
POST /visits/:id/encounters
```
Privilege: `visits:write`. Body: `{encounter_type_id, department_id, station_id}` — all
optional, `encounter_type_id` defaults to the seeded "Triage" type.

**Step 3 — record vitals:**

```
POST /encounters/:id/vitals
```
Privilege: `clinical:write`. Body:
```json
{
  "observations": [
    {"concept_uuid": "5089AAAA...", "value": 68.5},
    {"concept_uuid": "2510ef18-...", "value": 37.1, "comment": "axillary"}
  ],
  "comment": "Patient anxious, recommend recheck in 10 min"
}
```
Every `concept_uuid` must be a current member of the Vital Signs set (from Step 1) —
otherwise the request 400s with `concept_not_in_set`. `comment` on an individual observation
is a note about that one reading; the top-level `comment` is an overall handoff note for
whoever sees the patient next, not tied to any single value. Response:
```json
{
  "obs_group_id": 4821,
  "comment": "Patient anxious, recommend recheck in 10 min",
  "vitals": [
    {"concept_uuid": "5089AAAA...", "name": "Weight (kg)", "value_numeric": 68.5,
     "units": "kg", "reference_range": "", "is_critical": false},
    {"concept_uuid": "2510ef18-...", "name": "Temperature (C)", "value_numeric": 37.1,
     "units": "C", "reference_range": "35–37.7", "interpretation": "normal",
     "is_critical": false, "comment": "axillary"}
  ]
}
```
`interpretation`/`is_critical` are computed server-side against the concept's numeric range
at the moment of recording; `reference_range` is a snapshot of that range so the historical
record stays meaningful even if the concept's ranges are edited later.

Read counterpart: `GET /encounters/:id/vitals` (`clinical:read`) — same response shape.

### 2b. Chief Complaint

Captured as part of the encounter, not a separate route: `chief_complaint` is an optional
field on both `POST /visits/:id/encounters` (Step 2 above) and `PUT /encounters/:id`, so it
can be set at triage-encounter creation or added/edited afterward.

### 2c. Queue Priority / Department Re-assignment

```
PUT /patients/:id/queue/:queueId
```
Privilege: `patients:write`. Body: `{service, department_id, priority}` — every field is
optional and only the ones sent are changed. This is the same row `POST /patients/:id/queue`
(§1d) created; re-assigning triage priority after further assessment, or moving the entry to
a different department, both go through this one route. There is no separate "queue category"
concept beyond the three-value `priority` enum (`emergency`/`urgent`/`not_urgent`).

The queue is ephemeral by design: `patient_queues` has no status/void column, and closing a
visit (`PUT /visits/:id {"status": "closed"}`) deletes that visit's queue entries — there is
no "mark as seen" step to call separately.
