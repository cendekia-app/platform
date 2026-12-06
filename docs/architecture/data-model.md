# Pilot data model

## Purpose

This document details the [conceptual data model](system-design.md#9-conceptual-data-model) for the Pilot using the Data sections of specs 0001–0016. The owning specs prevail on any disagreement. Unless an owner documents an exception, tenant tables carry `unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`, enable and force row-level security, allow reads from the current or readable units, allow writes in the current unit, and grant only the listed operations to `cendekia_app`. Append-only tables permit reads and inserts. Where specified, the refuse-change trigger rejects `UPDATE`, `DELETE` and `TRUNCATE`, and the audit append function further restricts insertion. Module boundaries use IDs and owner contracts or events. Foreign keys and joins stay within one schema.

Diagrams show the typed owner layouts, including any table shape incorporated by reference. A key marker appears only where the corresponding constraint is declared. On composite keys, each participating attribute carries the marker, and the invariant table gives the relevant groupings. The `FK` marker identifies a declared local foreign key. A relationship without this marker describes a local ID reference. Solid lines identify child keys that include the parent key. A short column comment identifies each cross-module target. The final section records the reconciliation status.

## Organisation (`org`)

Foundation, institution and unit include their existing ancestry and Pilot fields. The unit’s own ID anchors scope. Console organisation grants apply to foundation, institution and unit. The unit profile write policy matches `unit.id` to the current unit. Official appointment end dates are computed. [0004 Data](../specs/0004-organisation-and-tenancy.md#data).

```mermaid
erDiagram
    FOUNDATION {
        uuid id PK
        text name "CHECK (length(name) BETWEEN 1 AND 200)"
        timestamptz created_at "DEFAULT now()"
        integer version "DEFAULT 1 CHECK (version > 0)"
        timestamptz updated_at "DEFAULT now()"
    }
    INSTITUTION {
        uuid id PK
        uuid foundation_id FK
        text name "CHECK (length(name) BETWEEN 1 AND 200)"
        timestamptz created_at "DEFAULT now()"
        integer version "DEFAULT 1 CHECK (version > 0)"
        timestamptz updated_at "DEFAULT now()"
    }
    UNIT {
        uuid id PK
        uuid institution_id FK
        text name "CHECK (length(name) BETWEEN 1 AND 200)"
        text level "CHECK (level IN ('tk','ra','sd','mi','smp','mts','sma','ma','smk','pesantren'))"
        text npsn UK "CHECK (npsn ~ '^[0-9A-Z]{8}$')"
        text nsm UK "CHECK (nsm ~ '^[0-9]{12}$')"
        text time_zone "DEFAULT 'Asia/Jakarta' CHECK (time_zone IN ('Asia/Jakarta','Asia/Makassar','Asia/Jayapura'))"
        jsonb address "CHECK (jsonb_typeof(address) = 'object')"
        text phone "CHECK (phone ~ '^\+62[1-9][0-9]{7,11}$')"
        text email "CHECK (length(email) <= 254)"
        text website "CHECK (website ~ '^https://' AND length(website) <= 200)"
        text letterhead_tagline "CHECK (length(letterhead_tagline) <= 200)"
        text logo_key "CHECK (length(logo_key) <= 300)"
        text logo_type "CHECK (logo_type IN ('image/png','image/jpeg'))"
        timestamptz created_at "DEFAULT now()"
        integer version "DEFAULT 1 CHECK (version > 0)"
        timestamptz updated_at "DEFAULT now()"
    }
    OFFICIAL_APPOINTMENT {
        uuid id PK
        uuid unit_id FK "Scope default"
        text position "principal or treasurer"
        text name "1–200 characters"
        uuid staff_id "ID in people.staff"
        text identifier_kind "nip, nuptk or niy"
        text identifier "Present exactly with kind"
        uuid identifier_evidence_ref "Restricted issuer evidence reference"
        date effective_from
        text status "active or cancelled"
        integer version "Default 1"
        timestamptz created_at
    }
    UNIT_IDENTIFIER_HISTORY {
        uuid id PK
        uuid unit_id FK "Scope default"
        text namespace "CHECK (namespace IN ('npsn','nsm'))"
        text previous_value
        text current_value
        text reviewed_unit_type "CHECK (length(reviewed_unit_type) BETWEEN 1 AND 40)"
        date checked_on
        uuid actor "ID in auth.account"
        uuid evidence_ref
        timestamptz recorded_at "DEFAULT now()"
    }
    FOUNDATION ||..o{ INSTITUTION : "foundation_id"
    INSTITUTION ||..o{ UNIT : "institution_id"
    UNIT ||..o{ UNIT_IDENTIFIER_HISTORY : "unit_id"
    UNIT ||..o{ OFFICIAL_APPOINTMENT : "unit_id"
```

## Documents (`document`)

Uploads carry the tenant scope. The console role can access only the two console upload purposes under its role-bound policies. `object_key` moves from the pending upload path to the unit and purpose path on claim. [0004 Data](../specs/0004-organisation-and-tenancy.md#data).

```mermaid
erDiagram
    UPLOAD {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        text purpose "unit_logo, importer.import, privacy.consent_form, finance.regional_check or billing.activation_evidence"
        text declared_type
        integer declared_size "1–10485760"
        text object_key UK
        text status "pending, claimed or expired"
        uuid created_by "ID in auth.account"
        timestamptz expires_at
        timestamptz claimed_at
        timestamptz created_at
    }

```

## Identity (`auth`)

Accounts and board invitations span units. Accounts use subject, Clerk or scoped-account policies. Invitations support a token-scoped exception before the caller enters a unit scope. [0003 Data](../specs/0003-identity-and-sign-in.md#data).

```mermaid
erDiagram
    ACCOUNT {
        uuid id PK "UUIDv7"
        text clerk_user_id UK "1–100 characters"
        text kind "staff, board or console"
        uuid staff_id UK "Required for staff only. ID in people.staff"
        uuid foundation_id "Absent only for console. ID in org.foundation"
        text status "active or deactivated"
        timestamptz deactivated_at "Present exactly when deactivated"
        integer version "At least 1"
        timestamptz created_at
        timestamptz updated_at
    }
    INVITATION {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        text purpose "new_account or relink"
        uuid staff_id "ID in people.staff"
        uuid account_id "Required when relinking or accepted"
        text email "Lowercased, 3–254 characters"
        text[] roles "1–6 values"
        bytea token_hash UK "32 bytes"
        text clerk_invitation_id "Absent for an existing Clerk user"
        text status "pending, accepted, revoked or expired"
        timestamptz expires_at
        uuid invited_by
        uuid replaces_id FK
        timestamptz accepted_at
        integer version "Default 1"
        timestamptz created_at
    }
    BOARD_INVITATION {
        uuid id PK
        uuid foundation_id "ID in org.foundation"
        uuid account_id FK
        text email "CHECK (length(email) BETWEEN 3 AND 254 AND email = lower(email))"
        bytea token_hash UK "CHECK (octet_length(token_hash) = 32)"
        text clerk_invitation_id
        text status "DEFAULT 'pending' CHECK (status IN ('pending','accepted','revoked','expired'))"
        timestamptz expires_at
        uuid invited_by FK
        timestamptz accepted_at
        integer version "DEFAULT 1 CHECK (version > 0)"
        timestamptz created_at "DEFAULT now()"
    }
    ACCOUNT |o..o{ BOARD_INVITATION : "account_id"
    ACCOUNT ||..o{ BOARD_INVITATION : "invited_by"
    ACCOUNT |o..o{ INVITATION : "account_id"
    INVITATION |o..o{ INVITATION : "replaces_id"
    ACCOUNT ||..o{ INVITATION : "invited_by"
```

## Permissions (`access`)

Roles and permissions live in the access catalogue. The schema persists grants and memberships. Console members and board grants use non-tenant policies. [0005 Data](../specs/0005-roles-and-permissions.md#data).

```mermaid
erDiagram
    MEMBERSHIP {
        uuid unit_id PK "Scope default. ID in org.unit"
        uuid account_id PK "ID in auth.account"
        uuid foundation_id "Copied at grant. ID in org.foundation"
        boolean read_only "True exactly when every role is read-only"
        text status "active or revoked"
        timestamptz revoked_at "Present exactly when revoked"
        integer version "Default 1"
        uuid created_by "Account or system actor. Actor reference, namespace unstated in Data"
        timestamptz created_at
    }
    MEMBERSHIP_ROLE {
        uuid unit_id PK,FK "Scope default. ID in org.unit"
        uuid account_id PK,FK "ID in auth.account"
        text role PK "Built-in role key"
        timestamptz created_at
    }
    SUPPORT_GRANT {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        text kind "support or onboarding"
        text access "read or write"
        text reason "5–500 characters"
        timestamptz starts_at
        timestamptz expires_at "After starts_at"
        uuid granted_by "Actor reference, namespace unstated in Data"
        timestamptz revoked_at
        uuid revoked_by "Actor reference, namespace unstated in Data"
        timestamptz created_at
    }
    CONSOLE_MEMBER {
        uuid account_id PK "ID in auth.account"
        uuid created_by "Actor reference, namespace unstated in Data"
        timestamptz created_at
    }
    BOARD_GRANT {
        uuid foundation_id PK "ID in org.foundation"
        uuid account_id PK "ID in auth.account"
        timestamptz created_at
        timestamptz revoked_at
    }
    MEMBERSHIP ||--o{ MEMBERSHIP_ROLE : "account_id"
```

## Entitlement (`entitlement`)

Agreement and activation writes are console-only. Activation uses an explicit unit ID. Tenant quota checks use the tenant default and remain append-only. [0006 Data](../specs/0006-entitlement-and-feature-flags.md#data).

```mermaid
erDiagram
    AGREEMENT {
        uuid id PK
        uuid foundation_id "ID in org.foundation"
        text reference "CHECK (length(reference) BETWEEN 1 AND 100)"
        integer student_quota "CHECK (student_quota BETWEEN 1 AND 1000000)"
        date starts_on
        date ends_on "CHECK (ends_on >= starts_on)"
        text note "CHECK (length(note) <= 500)"
        integer version "DEFAULT 1 CHECK (version >= 1)"
        text created_by "Actor reference, namespace unstated in Data"
        timestamptz created_at "DEFAULT now()"
        timestamptz updated_at "DEFAULT now()"
    }
    ACTIVATION {
        uuid id PK
        uuid agreement_id FK
        uuid unit_id "Scope default. ID in org.unit"
        text module "CHECK (module ~ '^[a-z][a-z0-9]{1,30}$')"
        date starts_on
        date ends_on "CHECK (ends_on >= starts_on)"
        integer version "DEFAULT 1 CHECK (version >= 1)"
        timestamptz activated_event_at
        timestamptz lapsed_event_at
        text created_by "Actor reference, namespace unstated in Data"
        timestamptz created_at "DEFAULT now()"
        timestamptz updated_at "DEFAULT now()"
    }
    QUOTA_CHECK {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        uuid agreement_id FK
        integer active_count "CHECK (active_count >= 0)"
        integer adding "CHECK (adding BETWEEN 1 AND 10000)"
        boolean allowed
        timestamptz checked_at "DEFAULT now()"
    }
    OUTBOX {
        uuid id PK
        text name "CHECK (length(name) BETWEEN 1 AND 120)"
        uuid unit_id "Scope default. ID in org.unit"
        timestamptz occurred_at
        jsonb payload
        timestamptz published_at
    }
    IDEMPOTENCY {
        uuid subject PK
        text key PK "CHECK (key ~ '^[A-Za-z0-9_-]{1,64}$')"
        bytea request_hash "CHECK (octet_length(request_hash) = 32)"
        jsonb response
        timestamptz created_at "DEFAULT now()"
    }
    AGREEMENT ||..o{ ACTIVATION : "agreement_id"
    AGREEMENT ||..o{ QUOTA_CHECK : "agreement_id"
```

## Roster (`roster`)

School structure and placement history are unit-scoped. Homeroom assignments and placements are append-only. [0007 Data](../specs/0007-school-structure-and-people.md#data).

```mermaid
erDiagram
    SCHOOL_YEAR {
        uuid id PK
        uuid unit_id UK "Scope default. ID in org.unit"
        text name UK "CHECK (name ~ '^\d{4}/\d{4}$')"
        date starts_on
        date ends_on "CHECK (ends_on > starts_on)"
        text status "DEFAULT 'planned' CHECK (status IN ('planned','active','closed'))"
        integer version "DEFAULT 1"
        timestamptz created_at "DEFAULT now()"
        timestamptz updated_at "DEFAULT now()"
    }
    SEMESTER {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        uuid school_year_id FK,UK
        smallint number UK "CHECK (number IN (1, 2))"
        date starts_on
        date ends_on "CHECK (ends_on >= starts_on)"
        integer version "DEFAULT 1"
        timestamptz created_at "Mutable row timestamps per 0007"
        timestamptz updated_at "Mutable row timestamps per 0007"
    }
    GRADE_LEVEL {
        uuid id PK
        uuid unit_id UK "Scope default. ID in org.unit"
        text code UK "CHECK (code ~ '^[a-z0-9_]{1,20}$')"
        text name "CHECK (length(name) BETWEEN 1 AND 50)"
        smallint position "CHECK (position BETWEEN 1 AND 99)"
        timestamptz archived_at
        integer version
        timestamptz created_at "Mutable row timestamps per 0007"
        timestamptz updated_at "Mutable row timestamps per 0007"
    }
    CLASS_GROUP {
        uuid id PK
        uuid unit_id UK "Scope default. ID in org.unit"
        uuid school_year_id FK,UK
        uuid grade_level_id FK
        text name "CHECK (length(name) BETWEEN 1 AND 50)"
        text name_key UK
        smallint capacity "CHECK (capacity BETWEEN 1 AND 100)"
        timestamptz archived_at
        integer version
        timestamptz created_at "Mutable row timestamps per 0007"
        timestamptz updated_at "Mutable row timestamps per 0007"
    }
    HOMEROOM_ASSIGNMENT {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        uuid class_group_id FK
        uuid staff_id "ID in people.staff"
        date effective_from
        text reason "CHECK (reason IN ('assigned','staff_left'))"
        text recorded_by "Actor reference, namespace unstated in Data"
        timestamptz created_at "DEFAULT now()"
    }
    ENROLMENT {
        uuid id PK
        uuid unit_id UK "Scope default. ID in org.unit"
        uuid student_id UK "ID in people.student"
        uuid semester_id FK,UK
        text status "DEFAULT 'active' CHECK (status IN ('active','ended'))"
        date ended_on
        text end_reason "CHECK (end_reason IN ('transferred_out','graduated','withdrawn','entered_in_error'))"
        uuid ended_by_entry_id "ID in people.student_status_entry"
        integer version
        timestamptz created_at "Mutable row timestamps per 0007"
        timestamptz updated_at "Mutable row timestamps per 0007"
    }
    PLACEMENT {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        uuid enrolment_id FK,UK
        uuid class_group_id FK
        date effective_from UK
        text recorded_by "Actor reference, namespace unstated in Data"
        timestamptz created_at "DEFAULT now()"
    }
    OUTBOX {
        uuid id PK
        text name "CHECK (length(name) BETWEEN 1 AND 120)"
        uuid unit_id "Scope default. ID in org.unit"
        timestamptz occurred_at
        jsonb payload
        timestamptz published_at
    }
    IDEMPOTENCY {
        uuid unit_id PK "Scope default. ID in org.unit"
        text key PK "CHECK (key ~ '^[A-Za-z0-9_-]{1,64}$')"
        bytea request_hash "CHECK (octet_length(request_hash) = 32)"
        jsonb response
        timestamptz created_at "DEFAULT now()"
    }
    INBOX {
        uuid event_id PK
        text handler PK "CHECK (length(handler) BETWEEN 1 AND 120)"
        uuid unit_id "Scope default. ID in org.unit"
        timestamptz processed_at "DEFAULT now()"
    }
    SCHOOL_YEAR ||..o{ SEMESTER : "school_year_id"
    SCHOOL_YEAR ||..o{ CLASS_GROUP : "school_year_id"
    GRADE_LEVEL ||..o{ CLASS_GROUP : "grade_level_id"
    CLASS_GROUP ||..o{ HOMEROOM_ASSIGNMENT : "class_group_id"
    SEMESTER ||..o{ ENROLMENT : "semester_id"
    ENROLMENT ||..o{ PLACEMENT : "enrolment_id"
    CLASS_GROUP ||..o{ PLACEMENT : "class_group_id"
```

## People (`people`)

Shared guardian and staff records carry the registering unit. Scoped reads follow active links and assignments. Lookup tables have no application role table grant or RLS, and expose only capped results through restricted definer functions. Transfer offers permit an explicit destination-scope exception. [0007 Data](../specs/0007-school-structure-and-people.md#data).

```mermaid
erDiagram
    STUDENT {
        uuid id PK,UK
        uuid unit_id UK "Scope default. ID in org.unit"
        uuid foundation_id UK "ID in org.foundation"
        text full_name "CHECK (length(full_name) BETWEEN 1 AND 150)"
        text name_key
        text gender "CHECK (gender IN ('male','female'))"
        date birth_date
        text birth_place "CHECK (length(birth_place) <= 100)"
        text nis UK "CHECK (nis ~ '^[0-9A-Za-z./-]{1,20}$')"
        text nisn UK "CHECK (nisn ~ '^[0-9]{10}$')"
        bytea nik_ciphertext
        smallint nik_key_version
        bytea nik_digest
        text nik_last_four "CHECK (nik_last_four ~ '^[0-9]{4}$')"
        text address "CHECK (length(address) <= 500)"
        text status "DEFAULT 'active' CHECK (status IN ('active','transferred_out','graduated','withdrawn'))"
        date status_since
        text origin_school_name "CHECK (length(origin_school_name) <= 200)"
        text origin_npsn "CHECK (origin_npsn ~ '^[0-9A-Z]{8}$')"
        uuid source_student_id
        uuid source_unit_id "ID in org.unit"
        integer version
        timestamptz created_at "Mutable row timestamps per 0007"
        timestamptz updated_at "Mutable row timestamps per 0007"
    }
    STUDENT_STATUS_ENTRY {
        uuid id PK
        uuid unit_id FK "Scope default. ID in org.unit"
        uuid student_id FK
        text event "CHECK (event IN ('registered','transferred_in','transferred_out','graduated','withdrawn','reinstated'))"
        text from_status
        text to_status
        date effective_on
        text withdrawal_reason "CHECK (withdrawal_reason IN ('moved_away','dropped_out','deceased','other'))"
        uuid destination_unit_id "ID in org.unit"
        text destination_school_name
        text destination_npsn
        text note "CHECK (length(note) <= 200)"
        uuid reverses_entry_id FK
        text recorded_by "Actor reference, namespace unstated in Data"
        timestamptz created_at "DEFAULT now()"
    }
    TRANSFER_OFFER {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        uuid destination_unit_id "CHECK (destination_unit_id <> unit_id). ID in org.unit"
        uuid foundation_id FK "ID in org.foundation"
        uuid source_student_id FK
        text status "DEFAULT 'pending' CHECK (status IN ('pending','accepted','declined','expired','cancelled'))"
        date effective_on
        jsonb snapshot
        uuid accepted_student_id
        text decline_reason
        timestamptz expires_at
        timestamptz decided_at
        integer version
        timestamptz created_at "Mutable row timestamps per 0007"
        timestamptz updated_at "Mutable row timestamps per 0007"
    }
    GUARDIAN {
        uuid id PK,UK
        uuid unit_id "Scope default. ID in org.unit"
        uuid foundation_id UK "ID in org.foundation"
        text full_name "CHECK (length(full_name) BETWEEN 1 AND 150)"
        text name_key
        bytea nik_ciphertext
        smallint nik_key_version
        bytea nik_digest
        text phone "CHECK (phone ~ '^\+62[1-9]\d{7,11}$')"
        bytea phone_digest
        text email "CHECK (length(email) <= 254)"
        integer version
        timestamptz created_at "Mutable row timestamps per 0007"
        timestamptz updated_at "Mutable row timestamps per 0007"
    }
    GUARDIAN_LINK {
        uuid id PK,UK
        uuid unit_id FK,UK "Scope default. ID in org.unit"
        uuid foundation_id FK "ID in org.foundation"
        uuid student_id FK
        uuid guardian_id FK
        text relationship "CHECK (relationship IN ('father','mother','guardian','other'))"
        boolean is_primary "DEFAULT false"
        timestamptz started_at "DEFAULT now()"
        timestamptz ended_at
        text end_reason
        integer version
        timestamptz created_at "Mutable row timestamps per 0007"
        timestamptz updated_at "Mutable row timestamps per 0007"
    }
    GUARDIAN_PIN {
        uuid guardian_id PK,FK
        uuid unit_id "Scope default. ID in org.unit"
        text pin_hash "CHECK (pin_hash LIKE '$argon2id$%')"
        smallint pepper_version "CHECK (pepper_version >= 1)"
        smallint failed_attempts "DEFAULT 0 CHECK (failed_attempts BETWEEN 0 AND 5)"
        timestamptz locked_until
        timestamptz set_at
        text set_by "Actor reference, namespace unstated in Data"
        integer version "DEFAULT 1"
        timestamptz updated_at "DEFAULT now()"
    }
    GUARDIAN_PIN_ATTEMPT {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        uuid guardian_id FK
        text outcome "CHECK (outcome IN ('success','wrong','locked','not_set'))"
        text purpose "CHECK (length(purpose) BETWEEN 1 AND 64)"
        text actor "Actor reference, namespace unstated in Data"
        timestamptz created_at "DEFAULT now()"
    }
    STAFF {
        uuid id PK,UK
        uuid unit_id "Scope default. ID in org.unit"
        uuid foundation_id UK "ID in org.foundation"
        text full_name "CHECK (length(full_name) BETWEEN 1 AND 150)"
        text name_key
        text gender "CHECK (gender IN ('male','female'))"
        bytea nik_ciphertext
        smallint nik_key_version
        bytea nik_digest UK
        text nip UK "CHECK (nip ~ '^\d{18}$')"
        text nuptk UK "CHECK (nuptk ~ '^\d{16}$')"
        text email "CHECK (length(email) <= 254)"
        text phone "CHECK (phone ~ '^\+62[1-9]\d{7,11}$')"
        integer version
        timestamptz created_at "Mutable row timestamps per 0007"
        timestamptz updated_at "Mutable row timestamps per 0007"
    }
    STAFF_ASSIGNMENT {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        uuid foundation_id FK "ID in org.foundation"
        uuid staff_id FK
        text position "CHECK (position IN ('principal','vice_principal','teacher','treasurer','administration', 'operator','counselor','librarian','support','other'))"
        date starts_on
        date ends_on "CHECK (ends_on >= starts_on)"
        integer version
        timestamptz created_at "Mutable row timestamps per 0007"
        timestamptz updated_at "Mutable row timestamps per 0007"
    }
    GUARDIAN_LOOKUP {
        uuid guardian_id PK
        uuid foundation_id "ID in org.foundation"
        bytea nik_digest
        bytea phone_digest
        text masked_name
    }
    STAFF_LOOKUP {
        uuid staff_id PK
        uuid foundation_id "ID in org.foundation"
        bytea nik_digest
        bytea nip_digest
        bytea nuptk_digest
        bytea email_digest
        text masked_name
    }
    IDENTIFIER_CHECK {
        uuid id PK
        uuid unit_id FK "Scope default. ID in org.unit"
        uuid candidate_id FK
        text issuer_source "CHECK (issuer_source IN ('nisn_reference','verval_pd','dukcapil_civil_record','education_registry','bkn','education_authority'))"
        text outcome "CHECK (outcome IN ('confirmed','conflict'))"
        date checked_on
        uuid verified_by "Actor reference"
        timestamptz recorded_at "DEFAULT now()"
    }
    GUARDIAN_AUTHORITY {
        uuid id PK,UK
        uuid unit_id UK,FK "Scope default. ID in org.unit"
        uuid link_id UK,FK
        integer revision UK "CHECK (revision > 0)"
        text basis "CHECK (basis IN ('parental_authority','legal_guardianship'))"
        uuid evidence_ref
        date valid_from
        date valid_until "CHECK (valid_until > valid_from)"
        uuid checked_by "Actor reference"
        timestamptz checked_at "DEFAULT now()"
        uuid revokes_id FK
    }
    OUTBOX {
        uuid id PK
        text name "CHECK (length(name) BETWEEN 1 AND 120)"
        uuid unit_id "Scope default. ID in org.unit"
        timestamptz occurred_at
        jsonb payload
        timestamptz published_at
    }
    IDEMPOTENCY {
        uuid unit_id PK "Scope default. ID in org.unit"
        text key PK "CHECK (key ~ '^[A-Za-z0-9_-]{1,64}$')"
        bytea request_hash "CHECK (octet_length(request_hash) = 32)"
        jsonb response
        timestamptz created_at "DEFAULT now()"
    }
    IDENTIFIER_CANDIDATE {
        uuid id PK,UK
        uuid unit_id UK "Scope default. ID in org.unit"
        text entity_kind UK "CHECK (entity_kind IN ('student','guardian','staff'))"
        uuid entity_id UK
        text namespace UK "CHECK (namespace IN ('nisn','nik','origin_npsn','nip','nuptk'))"
        integer version UK "CHECK (version > 0)"
        bytea ciphertext
        smallint key_version "CHECK (key_version > 0)"
        uuid recorded_by "Actor reference"
        timestamptz created_at "DEFAULT now()"
        timestamptz purged_at
    }
    GUARDIAN_LINK ||..o{ GUARDIAN_AUTHORITY : "link_id"
    GUARDIAN_AUTHORITY |o..o{ GUARDIAN_AUTHORITY : "revokes_id"
    IDENTIFIER_CANDIDATE ||..o{ IDENTIFIER_CHECK : "candidate_id"
    STUDENT |o..o{ STUDENT : "source_student_id"
    STUDENT_STATUS_ENTRY |o..o{ STUDENT_STATUS_ENTRY : "reverses_entry_id"
    STUDENT ||..o{ STUDENT_STATUS_ENTRY : "student_id"
    STUDENT ||..o{ TRANSFER_OFFER : "source_student_id"
    STUDENT |o..o{ TRANSFER_OFFER : "accepted_student_id"
    STUDENT ||..o{ GUARDIAN_LINK : "student_id"
    GUARDIAN ||..o{ GUARDIAN_LINK : "guardian_id"
    GUARDIAN ||--o| GUARDIAN_PIN : "guardian_id"
    GUARDIAN ||..o{ GUARDIAN_PIN_ATTEMPT : "guardian_id"
    STAFF ||..o{ STAFF_ASSIGNMENT : "staff_id"
    GUARDIAN ||..o| GUARDIAN_LOOKUP : "guardian_id"
    STAFF ||..o| STAFF_LOOKUP : "staff_id"
```

## Import and export (`importer`)

Import and export jobs are tenant-scoped. Staging rows can be purged. Minimal source provenance and append-only completeness digests survive the file purge. [0008 Data](../specs/0008-import-and-export.md#data).

```mermaid
erDiagram
    IMPORT {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        text file_name "CHECK (length(file_name) BETWEEN 1 AND 200)"
        text object_key
        text kind "CHECK (kind IN ('workbook','staff','class_groups','students','guardians'))"
        text source "CHECK (source IN ('client_submission','correction'))"
        uuid semester_id "ID in roster.semester"
        text origin "CHECK (origin IN ('school_workbook','dapodik','emis'))"
        text source_unit_namespace "CHECK (source_unit_namespace IN ('npsn','nsm','local_unit'))"
        text source_unit_identifier "ID in org.unit"
        date extracted_on
        text template_revision
        text status "CHECK (status IN ('validating','ready','has_errors','committing','committed','cancelled','expired','failed'))"
        jsonb counts "DEFAULT '[]'"
        jsonb issues "DEFAULT '[]'"
        integer warnings_count "DEFAULT 0"
        text preview_digest "CHECK (preview_digest ~ '^[0-9a-f]{64}$')"
        text created_by "Actor reference, namespace unstated in Data"
        timestamptz committed_at
        timestamptz purged_at
        timestamptz expires_at
        integer version "DEFAULT 1"
        timestamptz created_at "DEFAULT now()"
        timestamptz updated_at "DEFAULT now()"
    }
    IMPORT_ROW {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        uuid import_id FK,UK
        text sheet UK
        integer row_number UK "CHECK (row_number BETWEEN 2 AND 5001)"
        jsonb cells
        jsonb display
        text action "CHECK (action IN ('create','update','unchanged','reject'))"
        text[] changed_fields
        jsonb issues "DEFAULT '[]'"
        boolean excluded "DEFAULT false"
        uuid record_id "ID in people.student, people.staff, people.guardian or roster.class_group"
    }
    IMPORT_KEY {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        uuid import_id FK
        text kind
        bytea key_digest
        text source
        boolean recorded
        text excluded_code
        timestamptz created_at "DEFAULT now()"
    }
    EXPORT {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        text subject
        text source
        text format "CHECK (format IN ('csv','xlsx'))"
        text csv_delimiter "CHECK (csv_delimiter IN ('comma','semicolon'))"
        jsonb filters "DEFAULT '{}'"
        text status "CHECK (status IN ('queued','running','succeeded','failed','expired'))"
        integer row_count "CHECK (row_count BETWEEN 0 AND 50000)"
        text object_key
        text error_code
        timestamptz expires_at
        integer version "DEFAULT 1"
        timestamptz created_at "DEFAULT now()"
        timestamptz updated_at "DEFAULT now()"
    }
    JOB {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        text kind "CHECK (kind IN ('import_validate','import_commit','export'))"
        text status "CHECK (status IN ('queued','running','succeeded','failed'))"
        smallint progress "DEFAULT 0 CHECK (progress BETWEEN 0 AND 100)"
        uuid import_id FK
        uuid export_id FK
        text subject
        text error_code
        timestamptz created_at "DEFAULT now()"
        timestamptz finished_at
    }
    OUTBOX {
        uuid id PK
        text name "CHECK (length(name) BETWEEN 1 AND 120)"
        uuid unit_id "Scope default. ID in org.unit"
        timestamptz occurred_at
        jsonb payload
        timestamptz published_at
    }
    IDEMPOTENCY {
        uuid unit_id PK "Scope default. ID in org.unit"
        text key PK "CHECK (key ~ '^[A-Za-z0-9_-]{1,64}$')"
        bytea request_hash "CHECK (octet_length(request_hash) = 32)"
        jsonb response
        timestamptz created_at "DEFAULT now()"
    }
    IMPORT ||..o{ IMPORT_ROW : "import_id"
    IMPORT ||..o{ IMPORT_KEY : "import_id"
    IMPORT |o..o{ JOB : "import_id"
    EXPORT |o..o{ JOB : "export_id"
```

## Audit (`audit`)

The nil unit ID identifies the platform audit chain. Only the definer append function advances the head and inserts entries. Digest object keys identify write-once copies. No application role grant exposes `chain_head`. [0009 Data](../specs/0009-audit-and-privacy.md#data).

```mermaid
erDiagram
    ENTRY {
        uuid id PK
        uuid unit_id UK "Scope default. Nil UUID for platform chain, otherwise ID in org.unit"
        bigint seq UK "CHECK (seq > 0)"
        bytea prev_hash "CHECK (octet_length(prev_hash) = 32)"
        bytea hash "CHECK (octet_length(hash) = 32)"
        timestamptz occurred_at "DEFAULT now()"
        text actor_kind "CHECK (actor_kind IN ('staff','console','system','guardian_pin'))"
        text actor_subject "CHECK (length(actor_subject) <= 100)"
        text role "CHECK (length(role) <= 80)"
        inet source_ip
        text user_agent "CHECK (length(user_agent) <= 300)"
        text action "CHECK (length(action) BETWEEN 1 AND 120)"
        text target_type "CHECK (length(target_type) BETWEEN 1 AND 80)"
        uuid target_id
        jsonb changes "DEFAULT '[]' CHECK (jsonb_typeof(changes) = 'array')"
        text note "CHECK (length(note) <= 500)"
    }
    CHAIN_HEAD {
        uuid unit_id PK "Nil UUID for platform chain, otherwise ID in org.unit"
        bigint last_seq "CHECK (last_seq >= 0)"
        bytea last_hash "CHECK (octet_length(last_hash) = 32)"
    }
    DAILY_DIGEST {
        uuid unit_id PK "Scope default. Nil UUID for platform chain, otherwise ID in org.unit"
        date day PK
        bigint entry_count "CHECK (entry_count > 0)"
        bigint first_seq "CHECK (first_seq > 0)"
        bigint last_seq "CHECK (last_seq >= first_seq)"
        bytea last_hash "CHECK (octet_length(last_hash) = 32)"
        bytea previous_digest_sha256 "CHECK (octet_length(previous_digest_sha256) = 32)"
        text object_key UK "CHECK (length(object_key) BETWEEN 1 AND 512)"
        timestamptz written_at "DEFAULT now()"
    }
    CHAIN_BREAK {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        text kind "CHECK (kind IN ('hash_mismatch','sequence_gap','digest_missing','digest_mismatch'))"
        bigint seq "CHECK (seq > 0)"
        date day
        timestamptz detected_at "DEFAULT now()"
        timestamptz resolved_at "CHECK (resolved_at >= detected_at)"
        text resolution_note "CHECK (length(resolution_note) <= 500)"
    }
    READ_ENTRY {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        timestamptz occurred_at "DEFAULT now()"
        text actor_kind "CHECK (actor_kind IN ('staff','console','system','guardian_pin'))"
        text actor_subject "CHECK (length(actor_subject) <= 100)"
        text role "CHECK (length(role) <= 80)"
        inet source_ip
        text user_agent "CHECK (length(user_agent) <= 300)"
        text operation "CHECK (length(operation) BETWEEN 1 AND 120)"
        text purpose "CHECK (purpose IN ('view','export','print','support'))"
        text target_type "CHECK (length(target_type) BETWEEN 1 AND 80)"
        uuid[] target_ids "DEFAULT '{}' CHECK (cardinality(target_ids) <= 200)"
        integer target_count "CHECK (target_count >= cardinality(target_ids))"
        uuid support_grant_id "ID in access.support_grant"
    }
    EXPORT {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        text status "CHECK (status IN ('queued','running','succeeded','failed'))"
        integer progress "DEFAULT 0 CHECK (progress BETWEEN 0 AND 100)"
        text object_key "CHECK (length(object_key) <= 512)"
        text error "CHECK (length(error) <= 100)"
        jsonb filters "CHECK (jsonb_typeof(filters) = 'object')"
        text requested_by "CHECK (length(requested_by) BETWEEN 1 AND 100). Actor reference"
        timestamptz created_at "DEFAULT now()"
        timestamptz expires_at
    }
    OUTBOX {
        uuid id PK
        text name "CHECK (length(name) BETWEEN 1 AND 120)"
        uuid unit_id "Scope default. ID in org.unit"
        timestamptz occurred_at
        jsonb payload
        timestamptz published_at
    }
    IDEMPOTENCY {
        uuid unit_id PK "Scope default. ID in org.unit"
        text key PK "CHECK (key ~ '^[A-Za-z0-9_-]{1,64}$')"
        bytea request_hash "CHECK (octet_length(request_hash) = 32)"
        jsonb response
        timestamptz created_at "DEFAULT now()"
    }
    INBOX {
        uuid event_id PK
        text handler PK "CHECK (length(handler) BETWEEN 1 AND 120)"
        uuid unit_id "Scope default. ID in org.unit"
        timestamptz processed_at "DEFAULT now()"
    }

```

## Privacy (`privacy`)

Tenant policies protect consent and subject requests. Privacy notices and purposes have foundation-level reads and console writes. Incident records are console-only. Retention schedules, holds and dispositions are physical privacy records. Dispatch attempts keep restricted proof behind evidence references. [0009 Data](../specs/0009-audit-and-privacy.md#data).

```mermaid
erDiagram
    NOTICE {
        uuid id PK
        uuid foundation_id UK "ID in org.foundation"
        integer version UK "CHECK (version > 0)"
        date effective_from
        text title "CHECK (length(title) BETWEEN 3 AND 200)"
        text body "CHECK (length(body) BETWEEN 100 AND 50000)"
        text published_by "CHECK (length(published_by) BETWEEN 1 AND 100). Actor reference"
        timestamptz published_at "DEFAULT now()"
    }
    CONSENT_PURPOSE {
        uuid id PK
        uuid foundation_id UK "ID in org.foundation"
        text code UK "CHECK (code ~ '^[a-z][a-z0-9_]{2,40}$')"
        text title "CHECK (length(title) BETWEEN 3 AND 120)"
        text description "CHECK (length(description) BETWEEN 10 AND 1000)"
        boolean active "DEFAULT true"
        integer version "DEFAULT 1 CHECK (version > 0)"
    }
    CONSENT_DECISION {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        uuid student_id "ID in people.student"
        uuid guardian_id "ID in people.guardian"
        uuid authority_id "ID in people.guardian_authority"
        uuid purpose_id FK
        uuid controller_ref
        uuid processor_ref
        text decision "CHECK (decision IN ('given','refused','withdrawn'))"
        uuid notice_id FK
        text evidence "CHECK (evidence IN ('signed_form','witnessed_in_person'))"
        uuid upload_id "ID in document.upload"
        date decided_on
        text recorded_by "CHECK (length(recorded_by) BETWEEN 1 AND 100). Actor reference"
        timestamptz recorded_at "DEFAULT now()"
    }
    DATA_SUBJECT_REQUEST {
        uuid id PK,UK
        uuid unit_id UK "Scope default. ID in org.unit"
        text subject_type "CHECK (subject_type IN ('student','guardian','staff'))"
        uuid subject_id
        text requester_relation "CHECK (requester_relation IN ('self','guardian_of_student','legal_representative'))"
        text type FK
        text identity_check "CHECK (identity_check IN ('identity_card_seen','known_guardian_in_person','other'))"
        text description "CHECK (length(description) <= 2000)"
        timestamptz received_at
        timestamptz due_at "CHECK (due_at >= received_at)"
        text status "DEFAULT 'received' CHECK (status IN ('received','in_progress','completed','refused'))"
        text outcome "CHECK (length(outcome) <= 2000)"
        timestamptz closed_at "CHECK (closed_at >= received_at)"
        integer version "DEFAULT 1 CHECK (version > 0)"
    }
    REQUEST_TRANSITION {
        uuid id PK
        uuid unit_id FK "Scope default. ID in org.unit"
        uuid request_id FK
        text from_status "CHECK (from_status IN ('received','in_progress'))"
        text to_status "CHECK (to_status IN ('in_progress','completed','refused'))"
        text note "CHECK (length(note) BETWEEN 3 AND 2000)"
        text actor "CHECK (length(actor) BETWEEN 1 AND 100). Actor reference"
        timestamptz at "DEFAULT now()"
    }
    SUPPORT_GRANT_REFERENCE {
        uuid unit_id PK "Scope default. ID in org.unit"
        uuid grant_id PK "ID in access.support_grant"
        text level "CHECK (level IN ('read','write'))"
        timestamptz starts_at
        timestamptz expires_at "CHECK (expires_at > starts_at)"
        timestamptz revoked_at "CHECK (revoked_at >= starts_at)"
    }
    INCIDENT {
        uuid id PK
        uuid foundation_id "ID in org.foundation"
        uuid[] unit_ids "CHECK (cardinality(unit_ids) BETWEEN 1 AND 50). ID in org.unit"
        timestamptz detected_at
        text severity "CHECK (severity IN ('critical','major','minor'))"
        text summary "CHECK (length(summary) BETWEEN 10 AND 2000)"
        timestamptz processor_aware_at
        timestamptz controller_aware_at
        boolean public_notice_required "DEFAULT false"
        integer affected_subject_count "CHECK (affected_subject_count BETWEEN 0 AND 10000000)"
        text status "DEFAULT 'open' CHECK (status IN ('open','contained','closed'))"
        integer version "DEFAULT 1 CHECK (version > 0)"
    }
    INCIDENT_NOTICE {
        uuid id PK
        uuid incident_id FK,UK
        text recipient UK "CHECK (recipient IN ('foundation','data_subjects','authority','public'))"
        timestamptz due_at
        text status "DEFAULT 'pending' CHECK (status IN ('pending','partial','sent'))"
        timestamptz sent_at
        text channel "CHECK (channel IN ('email','letter','statutory_portal','public_notice'))"
        uuid evidence_ref
    }
    REQUEST_TYPE_PERIOD {
        text type PK "CHECK (type IN ('access','correction','deletion','restriction','portability','objection','other'))"
        integer response_hours "CHECK (response_hours > 0)"
    }
    OUTBOX {
        uuid id PK
        text name "CHECK (length(name) BETWEEN 1 AND 120)"
        uuid unit_id "Scope default. ID in org.unit"
        timestamptz occurred_at
        jsonb payload
        timestamptz published_at
    }
    IDEMPOTENCY {
        uuid unit_id PK "Scope default. ID in org.unit"
        text key PK "CHECK (key ~ '^[A-Za-z0-9_-]{1,64}$')"
        bytea request_hash "CHECK (octet_length(request_hash) = 32)"
        jsonb response
        timestamptz created_at "DEFAULT now()"
    }
    INBOX {
        uuid event_id PK
        text handler PK "CHECK (length(handler) BETWEEN 1 AND 120)"
        uuid unit_id "Scope default. ID in org.unit"
        timestamptz processed_at "DEFAULT now()"
    }
    INCIDENT_NOTICE_ATTEMPT {
        uuid id PK
        uuid notice_id FK,UK
        timestamptz attempted_at
        text channel "CHECK (channel IN ('email','letter','statutory_portal','public_notice'))"
        text exposure_categories "CHECK (length(exposure_categories) BETWEEN 1 AND 2000)"
        text exposure_timing_and_method "CHECK (length(exposure_timing_and_method) BETWEEN 1 AND 2000)"
        text mitigation_and_recovery "CHECK (length(mitigation_and_recovery) BETWEEN 1 AND 2000)"
        uuid evidence_ref UK
        text delivery_status "CHECK (delivery_status IN ('partial','failed','complete'))"
        uuid recorded_by "Actor reference"
        timestamptz recorded_at "DEFAULT now()"
    }
    RETENTION_DISPOSITION {
        uuid id PK
        uuid foundation_id FK "ID in org.foundation"
        uuid schedule_id FK
        uuid unit_id "ID in org.unit"
        text action "CHECK (action IN ('exported','transferred','disposed'))"
        uuid manifest_ref
        bigint record_count "CHECK (record_count >= 0)"
        uuid authorized_by "Actor reference"
        timestamptz acknowledged_at
        timestamptz occurred_at "DEFAULT now()"
    }
    RETENTION_HOLD {
        uuid id PK
        uuid foundation_id FK "ID in org.foundation"
        uuid schedule_id FK
        uuid unit_id "ID in org.unit"
        uuid record_ref
        text reason "CHECK (length(reason) BETWEEN 1 AND 500)"
        uuid placed_by "Actor reference"
        timestamptz placed_at "DEFAULT now()"
        date review_by
        uuid released_by "Actor reference"
        timestamptz released_at "CHECK (released_at >= placed_at)"
    }
    RETENTION_SCHEDULE {
        uuid id PK,UK
        uuid foundation_id UK "ID in org.foundation"
        text record_class UK "CHECK (record_class IN ('finance_ledger','signed_source','privacy_proof','temporary_copy'))"
        integer version UK "CHECK (version > 0)"
        uuid owning_entity_ref
        uuid custodian_ref
        text trigger_code "CHECK (length(trigger_code) BETWEEN 1 AND 80)"
        integer duration_value "Nonnegative"
        text duration_unit "minute, day, month or year"
        text authority_ref "CHECK (length(authority_ref) BETWEEN 1 AND 300)"
        text storage_country "CHECK (storage_country ~ '^[A-Z]{2}$')"
        text export_format "CHECK (length(export_format) BETWEEN 1 AND 60)"
        text export_scope "CHECK (length(export_scope) BETWEEN 1 AND 120)"
        uuid approved_by "Actor reference"
        timestamptz approved_at "DEFAULT now()"
        date review_by
    }
    CONSENT_PURPOSE ||..o{ CONSENT_DECISION : "purpose_id"
    NOTICE ||..o{ CONSENT_DECISION : "notice_id"
    REQUEST_TYPE_PERIOD ||..o{ DATA_SUBJECT_REQUEST : "type"
    INCIDENT ||..o{ INCIDENT_NOTICE : "incident_id"
    INCIDENT_NOTICE ||..o{ INCIDENT_NOTICE_ATTEMPT : "notice_id"
    DATA_SUBJECT_REQUEST ||..o{ REQUEST_TRANSITION : "request_id"
    RETENTION_SCHEDULE ||..o{ RETENTION_DISPOSITION : "schedule_id"
    RETENTION_SCHEDULE ||..o{ RETENTION_HOLD : "schedule_id"
```

## Settings and numbering (`setting`)

The registry defines permitted settings. Persisted policy changes, custom fields, counters and issued numbers stay unit-scoped. [0010 Data](../specs/0010-settings-and-numbering.md#data).

```mermaid
erDiagram
    POLICY_CHANGE {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        text key "CHECK (length(key) BETWEEN 1 AND 80)"
        jsonb value "CHECK (jsonb_typeof(value) = 'object')"
        jsonb previous_value "CHECK (previous_value IS NULL OR jsonb_typeof(previous_value) = 'object')"
        date effective_from
        text status "CHECK (status IN ('proposed','approved','rejected','withdrawn','superseded'))"
        text reason "CHECK (length(reason) BETWEEN 3 AND 500)"
        text proposed_by "CHECK (length(proposed_by) BETWEEN 1 AND 100). Actor reference"
        timestamptz created_at "DEFAULT now()"
        text decided_by "CHECK (length(decided_by) BETWEEN 1 AND 100). Actor reference"
        timestamptz decided_at
        text decision_note "CHECK (length(decision_note) BETWEEN 3 AND 500)"
        integer version "DEFAULT 1 CHECK (version > 0)"
    }
    CUSTOM_FIELD {
        uuid id PK
        uuid unit_id UK "Scope default. ID in org.unit"
        text entity UK "CHECK (entity IN ('student','guardian','staff'))"
        text key UK "CHECK (key ~ '^[a-z][a-z0-9_]{1,39}$')"
        text label "CHECK (length(label) BETWEEN 1 AND 100)"
        text description "CHECK (length(description) <= 300)"
        text type "CHECK (type IN ('text','integer','date','choice','boolean'))"
        boolean required "DEFAULT false"
        integer max_length "CHECK (max_length BETWEEN 1 AND 500)"
        jsonb options "CHECK (options IS NULL OR (jsonb_typeof(options) = 'array' AND jsonb_array_length(options) <= 50))"
        integer position "CHECK (position BETWEEN 0 AND 1000)"
        boolean active "DEFAULT true"
        integer version "DEFAULT 1 CHECK (version > 0)"
    }
    NUMBER_SERIES {
        uuid id PK,UK
        uuid unit_id UK "Scope default. ID in org.unit"
        text code UK "CHECK (length(code) BETWEEN 1 AND 60)"
        text format "CHECK (length(format) BETWEEN 6 AND 60)"
        text reset_period "CHECK (reset_period IN ('yearly','monthly','never'))"
        bigint start_at "CHECK (start_at BETWEEN 1 AND 999999999)"
        integer version "DEFAULT 1 CHECK (version > 0)"
    }
    NUMBER_COUNTER {
        uuid unit_id FK "Scope default. ID in org.unit"
        uuid series_id PK,FK
        text period PK "CHECK (period ~ '^(all|[0-9]{4}(-[0-9]{2})?)$')"
        bigint last_seq "CHECK (last_seq >= 1)"
    }
    ISSUED_NUMBER {
        uuid id PK
        uuid unit_id FK "Scope default. ID in org.unit"
        uuid series_id UK,FK
        text period UK "CHECK (period ~ '^(all|[0-9]{4}(-[0-9]{2})?)$')"
        bigint seq UK "CHECK (seq >= 1)"
        text number UK "CHECK (length(number) BETWEEN 1 AND 40)"
        date issued_on
        timestamptz issued_at "DEFAULT now()"
    }
    OUTBOX {
        uuid id PK
        text name "CHECK (length(name) BETWEEN 1 AND 120)"
        uuid unit_id "Scope default. ID in org.unit"
        timestamptz occurred_at
        jsonb payload
        timestamptz published_at
    }
    IDEMPOTENCY {
        uuid unit_id PK "Scope default. ID in org.unit"
        text key PK "CHECK (key ~ '^[A-Za-z0-9_-]{1,64}$')"
        bytea request_hash "CHECK (octet_length(request_hash) = 32)"
        jsonb response
        timestamptz created_at "DEFAULT now()"
    }
    NUMBER_SERIES ||..o{ ISSUED_NUMBER : "series_id"
    NUMBER_SERIES ||--o| NUMBER_COUNTER : "series_id"
```

## Notifications (`notify`)

Notifications, email delivery and suppression are unit-scoped. Delete grants on delivery tables serve retention and expiry. [0015 Data](../specs/0015-notifications.md#data).

```mermaid
erDiagram
    NOTIFICATION {
        uuid id PK
        uuid unit_id UK "ID in org.unit"
        uuid recipient_staff_id UK "ID in people.staff"
        text template
        integer template_version
        text title "At most 120 characters"
        text body "At most 500 characters"
        text link_path "At most 200 characters"
        text source_key UK "At most 120 characters, unique with unit and recipient"
        timestamptz read_at
        timestamptz created_at
        integer version "Default 1"
    }
    EMAIL_DELIVERY {
        uuid id PK
        uuid unit_id UK "ID in org.unit"
        uuid recipient_staff_id "ID in people.staff"
        text address
        bytea address_hash UK "HMAC of normalized address"
        text template
        integer template_version
        jsonb params
        jsonb secret_params
        text source_key UK
        text status "Uses delivery status enum referenced by Data"
        integer attempts "0–6, default 0"
        timestamptz next_attempt_at
        text provider_message_id UK "At most 200 characters"
        text error_code "At most 64 characters"
        uuid coalesced_into FK
        uuid retry_of FK,UK "Composite dedupe treats nulls as equal"
        timestamptz queued_at
        timestamptz sent_at
        timestamptz final_at
        integer version "Default 1"
    }
    EMAIL_SUPPRESSION {
        uuid unit_id PK "ID in org.unit"
        bytea address_hash PK "HMAC of normalized address"
        text reason "hard_bounce, complaint or soft_bounce"
        timestamptz until "Null until address changes"
        timestamptz created_at
    }
    OUTBOX {
        uuid id PK
        text name "CHECK (length(name) BETWEEN 1 AND 120)"
        uuid unit_id "Scope default. ID in org.unit"
        timestamptz occurred_at
        jsonb payload
        timestamptz published_at
    }
    INBOX {
        uuid event_id PK
        text handler PK "CHECK (length(handler) BETWEEN 1 AND 120)"
        uuid unit_id "Scope default. ID in org.unit"
        timestamptz processed_at "DEFAULT now()"
    }
    EMAIL_DELIVERY |o..o{ EMAIL_DELIVERY : "coalesced_into"
    EMAIL_DELIVERY |o..o{ EMAIL_DELIVERY : "retry_of"
```

## Billing and support (`billing`)

Support tickets, console create deduplication, activation records and client reports are console records. Deployment evidence is append-only by foundation and environment. The deployment evidence version is a physical record. A separate unit pointer selects the immutable current activation record. [0002 Data](../specs/0002-core-platform-for-the-pilot.md#data), [0016 Data](../specs/0016-pilot-onboarding-and-proof.md#data).

```mermaid
erDiagram
    SUPPORT_TICKET {
        uuid id PK
        uuid foundation_id "ID in org.foundation"
        uuid unit_id "Scope default. ID in org.unit"
        text channel "CHECK (channel IN ('whatsapp', 'email', 'phone', 'in_person'))"
        text category "CHECK (category IN ('sign_in', 'data_import', 'savings_flow', 'report', 'bug', 'question', 'privacy', 'other'))"
        text reporter_role "CHECK (reporter_role IN ('operator', 'treasurer', 'teller', 'homeroom_teacher', 'principal', 'foundation_board', 'guardian', 'other'))"
        text summary "CHECK (length(summary) BETWEEN 5 AND 500)"
        text status "DEFAULT 'open' CHECK (status IN ('open', 'responded', 'resolved'))"
        uuid incident_id "ID in privacy.incident"
        timestamptz received_at
        timestamptz responded_at "CHECK (responded_at IS NULL OR responded_at >= received_at)"
        timestamptz resolved_at "CHECK (resolved_at IS NULL OR resolved_at >= received_at)"
        text resolution "CHECK (resolution IS NULL OR length(resolution) BETWEEN 5 AND 500)"
        uuid created_by "Actor reference, namespace unstated in Data"
        timestamptz created_at "DEFAULT now()"
        integer version "DEFAULT 1 CHECK (version >= 1)"
    }
    CONSOLE_IDEMPOTENCY {
        text key PK
        uuid actor PK "Actor reference, namespace unstated in Data"
        bytea request_sha
        uuid resource_id
        timestamptz created_at "DEFAULT now()"
    }
    ACTIVATION_RECORD {
        uuid id PK,UK
        uuid foundation_id UK,FK "ID in org.foundation"
        uuid unit_id UK,FK "ID in org.unit"
        date activated_on
        integer students_submitted "CHECK (students_submitted > 0)"
        integer students_recorded "CHECK (students_recorded >= 0)"
        integer class_groups_submitted "CHECK (class_groups_submitted > 0)"
        integer class_groups_recorded "CHECK (class_groups_recorded >= 0)"
        integer student_completeness "CHECK (student_completeness BETWEEN 9500 AND 10000)"
        integer class_group_completeness "CHECK (class_group_completeness BETWEEN 9500 AND 10000)"
        uuid regional_check_id "ID in finance.regional_check"
        uuid deployment_evidence_id FK
        uuid signed_document_upload_id "ID in document.upload"
        text override_reason "CHECK (length(override_reason) BETWEEN 20 AND 500)"
        uuid supersedes UK,FK
        text supersede_reason "CHECK (length(supersede_reason) BETWEEN 20 AND 500)"
        uuid recorded_by "Actor reference"
        timestamptz created_at "DEFAULT now()"
    }
    CLIENT_REPORT {
        uuid id PK
        uuid foundation_id UK "ID in org.foundation"
        text month UK "CHECK (month ~ '^[0-9]{4}-(0[1-9]|1[0-2])$')"
        integer availability "CHECK (availability BETWEEN 0 AND 10000)"
        integer backup_days_succeeded "CHECK (backup_days_succeeded BETWEEN 0 AND 31)"
        text restore_drill_outcome "CHECK (restore_drill_outcome IN ('passed','failed','not_run'))"
        text notes "CHECK (length(notes) <= 2000)"
        jsonb figures "CHECK (jsonb_typeof(figures) = 'object')"
        timestamptz sent_at
        text sent_channel "CHECK (sent_channel IN ('email','whatsapp','in_person'))"
        uuid created_by "Actor reference"
        timestamptz created_at "DEFAULT now()"
        integer version "DEFAULT 1 CHECK (version > 0)"
    }
    ACTIVATION_CURRENT {
        uuid unit_id PK,FK "ID in org.unit"
        uuid foundation_id FK "ID in org.foundation"
        uuid record_id FK
    }
    DEPLOYMENT_EVIDENCE {
        uuid id PK
        uuid foundation_id UK "ID in org.foundation"
        text environment UK "CHECK (environment IN ('development','staging','production'))"
        integer version UK "CHECK (version > 0)"
        text scope "CHECK (scope IN ('public','private','undetermined'))"
        text controller_ref "CHECK (length(controller_ref) BETWEEN 1 AND 200)"
        text processor_ref "CHECK (length(processor_ref) BETWEEN 1 AND 200)"
        uuid commissioning_ref
        text registration_status "CHECK (registration_status IN ('pending','registered','not_applicable'))"
        text registration_ref "CHECK (length(registration_ref) BETWEEN 1 AND 200)"
        text registration_responsible "CHECK (length(registration_responsible) BETWEEN 1 AND 200)"
        jsonb processing_profile "CHECK (jsonb_typeof(processing_profile) = 'object')"
        jsonb routes "CHECK (jsonb_typeof(routes) = 'array')"
        jsonb dpo_decisions "CHECK (jsonb_typeof(dpo_decisions) = 'object')"
        bytea profile_digest "CHECK (octet_length(profile_digest) = 32)"
        date review_by
        text decision "CHECK (decision IN ('pending','approved','refused'))"
        uuid evidence_ref
        uuid recorded_by "Actor reference"
        timestamptz recorded_at "DEFAULT now()"
    }
    ACTIVATION_RECORD ||..o{ ACTIVATION_CURRENT : "record_id"
    ACTIVATION_RECORD |o..o| ACTIVATION_RECORD : "supersedes"
    DEPLOYMENT_EVIDENCE ||..o{ ACTIVATION_RECORD : "deployment_evidence_id"
```

## Savings, custody and ledger (`finance`)

The ledger engine installs its five tables in `finance`. Finance foreign keys include the unit where the Data sections prescribe unit-qualified keys. The reconcile role uses the same tenant policy. `savings_entry` and `savings_account.balance` belong to the migration window through v0.2.x. `pilot_usage_week` has an additional role-bound console read policy. `regional_check` gives the console role explicit read and insert access to validated targets. [0001 Data](../specs/0001-student-savings.md#data), [0011 Data](../specs/0011-ledger-engine.md#data), [0012 Data](../specs/0012-cash-custody-and-daily-close.md#data), [0013 Data](../specs/0013-deductions-approval-and-withdrawals.md#data), [0014 Data](../specs/0014-savings-reports-and-reconciliation.md#data), [0016 Data](../specs/0016-pilot-onboarding-and-proof.md#data).

```mermaid
erDiagram
    LEDGER_ACCOUNT {
        uuid id PK,UK
        uuid unit_id UK "Scope default. ID in org.unit"
        text kind UK "student_savings, custody_cash, bank, suspense, staff_receivable or payable_recipient"
        text holder_kind UK "student, staff, safe, bank_account, unit or recipient"
        uuid holder_id UK "ID in people.student, people.staff or a finance holder"
        text normal_side "CHECK (normal_side IN ('debit', 'credit'))"
        boolean allow_negative "DEFAULT false"
        bigint balance "Default 0. Nonnegative unless allowed. Zero when closed."
        uuid last_posting_id
        text status "DEFAULT 'open' CHECK (status IN ('open', 'closed'))"
        timestamptz opened_at "DEFAULT now()"
        timestamptz closed_at
    }
    LEDGER_PERIOD {
        uuid unit_id PK "Scope default. ID in org.unit"
        date locked_through
        timestamptz updated_at "DEFAULT now()"
    }
    LEDGER_JOURNAL {
        uuid id PK,UK
        uuid unit_id UK,FK "Scope default. ID in org.unit"
        text source UK "CHECK (source ~ '^[a-z]+\.[a-z_]+$' AND length(source) <= 64)"
        uuid source_ref UK
        date posted_on
        text memo "CHECK (length(memo) <= 200 AND memo !~ '[\x00-\x1f]')"
        uuid recorded_by "Actor reference, namespace unstated in Data"
        timestamptz recorded_at "DEFAULT now()"
        uuid reversal_of UK,FK
        text reason "CHECK (length(reason) BETWEEN 10 AND 500 AND reason !~ '[\x00-\x1f]')"
        uuid correction_id
        uuid requested_by "Actor reference, namespace unstated in Data"
        uuid approved_by "Actor reference, namespace unstated in Data"
    }
    LEDGER_POSTING {
        uuid id PK
        uuid unit_id FK "Scope default. ID in org.unit"
        uuid journal_id UK,FK
        smallint line UK "CHECK (line BETWEEN 1 AND 9000)"
        uuid account_id UK,FK
        bigint amount "CHECK (amount <> 0 AND amount BETWEEN -1000000000000000000 AND 1000000000000000000)"
        date posted_on
        bigint balance_after
        timestamptz created_at "DEFAULT now()"
    }
    LEDGER_RECONCILIATION {
        uuid id PK
        uuid unit_id UK "Scope default. ID in org.unit"
        uuid run_id UK
        timestamptz started_at
        timestamptz finished_at
        text status "CHECK (status IN ('ok', 'difference', 'failed'))"
        integer journals_checked "CHECK (journals_checked >= 0)"
        integer accounts_checked "CHECK (accounts_checked >= 0)"
        integer postings_checked "CHECK (postings_checked >= 0)"
        integer difference_count "CHECK (difference_count >= 0)"
        text failure_reason "CHECK (length(failure_reason) <= 200)"
        jsonb differences "DEFAULT '[]' CHECK (jsonb_array_length(differences) <= 100)"
    }
    SAVINGS_ACCOUNT {
        uuid id PK,UK
        uuid unit_id UK,FK "Scope default. ID in org.unit"
        uuid student_id UK "ID in people.student"
        bigint balance "DEFAULT 0 CHECK (balance >= 0)"
        timestamptz created_at "DEFAULT now()"
        uuid ledger_account_id FK
        text status "DEFAULT 'active' CHECK (status IN ('active','frozen','closed'))"
        text frozen_reason
        date opened_on
        date closed_on
        integer version "DEFAULT 1 CHECK (version > 0)"
    }
    SAVINGS_CARD {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        uuid account_id "One active card per account"
        text code UK "26 base32 characters"
        text status "Default active"
        timestamptz issued_at
        timestamptz blocked_at
        text blocked_reason "lost, damaged, misuse or replaced"
        integer version "Default 1"
    }
    DEPOSIT {
        uuid id PK
        uuid unit_id "Scope default. ID in org.unit"
        text channel "collective or teller"
        uuid class_group_id "Present exactly for collective. ID in roster.class_group"
        uuid recorded_by "Actor reference, namespace unstated in Data"
        date posted_on
        bigint total "Positive rupiah"
        smallint line_count "1–60"
        text note
        timestamptz created_at
    }
    DEPOSIT_LINE {
        uuid id PK
        uuid unit_id UK "ID in org.unit"
        uuid deposit_id UK
        uuid account_id UK "Unique with deposit_id"
        bigint amount "1–100000000 rupiah"
        uuid journal_id UK "Unique with unit_id"
        bigint suggested_amount
        text suggestion_basis
        uuid correction_id
    }
    RECEIPT {
        uuid id PK
        uuid unit_id UK "ID in org.unit"
        text number UK "Unique with unit_id"
        text kind "deposit or correction"
        uuid deposit_line_id
        uuid correction_id "Exactly one correction reference when kind is correction"
        uuid handover_correction_id "Unique with unit_id when present"
        uuid account_id
        bigint amount
        bigint balance_after
        date issued_on
        timestamptz created_at
    }
    DEPOSIT_CORRECTION {
        uuid id PK
        uuid unit_id "ID in org.unit"
        uuid deposit_line_id "At most one pending per line"
        text reason
        bigint corrected_amount
        text status "pending, approved, rejected or cancelled"
        uuid requested_by "Actor reference, namespace unstated in Data"
        timestamptz requested_at
        uuid decided_by "Distinct from requester unless cancelled. Actor reference, namespace unstated in Data"
        timestamptz decided_at
        text decision_reason
        uuid reversal_journal_id
        uuid replacement_line_id
        uuid receipt_id
        integer version "Default 1"
    }
    REGIONAL_CHECK {
        uuid id PK
        uuid unit_id "Console supplies the validated target. ID in org.unit"
        date checked_on
        date review_by "After checked_on"
        text region
        text authority
        text scope
        text outcome "no_ban_found, ban_found or unresolved"
        text sources
        uuid evidence_upload_id "ID in document.upload"
        uuid recorded_by "Actor reference, namespace unstated in Data"
        timestamptz recorded_at
    }
    SAVINGS_ENTRY {
        uuid id PK
        uuid unit_id FK "Scope default. ID in org.unit"
        uuid account_id FK
        uuid batch_id
        text kind "CHECK (kind IN ('deposit','debit','correction'))"
        bigint amount "CHECK (amount <> 0)"
        text note "CHECK (length(note) <= 200)"
        timestamptz created_at "DEFAULT now()"
    }
    CUSTODY_ACCOUNT {
        uuid id PK,UK
        uuid unit_id UK "Unique with id. ID in org.unit"
        text kind "staff, safe or bank"
        uuid holder_staff_id "Present exactly for staff kind, one staff account per holder per unit. ID in people.staff"
        text holder_role "homeroom_teacher or teller"
        text label "1–60 characters"
        text bank_name "At most 60 characters"
        text account_number_last4 "Four digits"
        uuid ledger_account_id
        text status "active or closed"
        integer version "Default 1"
        uuid created_by "Actor reference, namespace unstated in Data"
        timestamptz created_at
    }
    SUSPENSE_ACCOUNT {
        uuid unit_id PK "ID in org.unit"
        uuid ledger_account_id
        timestamptz created_at
    }
    POSTING_CALENDAR {
        uuid id PK
        uuid unit_id UK "ID in org.unit"
        date locked_through "Absent before first lock"
        integer version "Default 1"
    }
    HANDOVER {
        uuid id PK,UK
        uuid unit_id FK,UK "Scope default and unit-qualified key. ID in org.unit"
        uuid custody_account_id FK "At most one open or disputed per unit account"
        uuid holder_staff_id "ID in people.staff"
        date business_date
        text status "open, closed, disputed, closed_short, closed_over or cancelled"
        bigint expected_amount "Nonnegative"
        text note "At most 200 characters"
        text resolution_note "At most 200 characters"
        uuid journal_id
        uuid created_by "Actor reference, namespace unstated in Data"
        timestamptz created_at
        timestamptz closed_at
        integer version "Default 1"
    }
    HANDOVER_COUNT {
        uuid id PK
        uuid unit_id FK "ID in org.unit"
        uuid handover_id FK
        bigint counted_amount "Nonnegative"
        bigint expected_amount "At time of count"
        uuid counted_by "ID in people.staff"
        timestamptz counted_at
    }
    HANDOVER_CORRECTION {
        uuid id PK
        uuid unit_id FK "ID in org.unit"
        uuid handover_id FK
        uuid deposit_line_id
        bigint old_amount "Nonnegative"
        bigint new_amount "Nonnegative and differs from prior amount"
        text reason "10–200 characters"
        uuid journal_id
        uuid created_by "Actor reference, namespace unstated in Data"
        timestamptz created_at
    }
    CASH_DIFFERENCE {
        uuid id PK,UK
        uuid unit_id FK,UK "ID in org.unit"
        text kind "shortage or surplus"
        text source UK "handover or day_close"
        uuid source_id UK "Unique with unit and source"
        uuid custody_account_id FK
        uuid holder_staff_id "ID in people.staff"
        bigint amount "Positive"
        date business_date
        uuid journal_id
        timestamptz created_at
    }
    SHORTAGE_SETTLEMENT {
        uuid id PK
        uuid unit_id FK "ID in org.unit"
        uuid difference_id FK
        bigint amount "Positive"
        text note "At most 200 characters"
        date business_date
        uuid journal_id
        uuid created_by "Actor reference, namespace unstated in Data"
        timestamptz created_at
    }
    CASH_TRANSFER {
        uuid id PK
        uuid unit_id FK "ID in org.unit"
        text kind "safe_to_bank or bank_to_safe"
        uuid from_account_id FK
        uuid to_account_id FK
        bigint amount "Positive"
        text reference "1–40 characters"
        date business_date
        uuid journal_id
        uuid created_by "Actor reference, namespace unstated in Data"
        timestamptz created_at
    }
    DAY_CLOSE {
        uuid id PK,UK
        uuid unit_id UK "ID in org.unit"
        date business_date UK "Unique with unit_id"
        text status "counted or locked"
        bigint opening_amount "Nonnegative"
        bigint expected_amount "Nonnegative"
        text note "At most 500 characters"
        text report_number UK "At most 40 characters, unique within unit and present exactly when locked"
        uuid journal_id
        uuid created_by "Actor reference, namespace unstated in Data"
        timestamptz created_at
        uuid locked_by "ID in people.staff"
        timestamptz locked_at
        integer version "Default 1"
    }
    DAY_CLOSE_COUNT {
        uuid id PK,UK
        uuid unit_id FK,UK "ID in org.unit"
        uuid day_close_id FK,UK
        integer attempt UK "At least 1 and unique within the unit close"
        bigint counted_amount "Nonnegative"
        uuid counted_by "ID in people.staff"
        timestamptz counted_at
    }
    DAY_CLOSE_DENOMINATION {
        uuid unit_id PK,FK "ID in org.unit"
        uuid count_id PK,FK
        bigint value PK "Positive denomination"
        text form PK "note or coin"
        integer quantity "0–100000"
    }
    DAY_CLOSE_CUSTODY {
        uuid unit_id PK,FK "ID in org.unit"
        uuid day_close_id PK,FK
        uuid custody_account_id PK,FK
        uuid holder_staff_id "ID in people.staff"
        bigint amount "Positive"
    }
    DEDUCTION_PURPOSE {
        uuid id PK,UK
        uuid unit_id UK "ID in org.unit"
        text name "3–60 characters, immutable"
        text name_key "Lowercased and trimmed, unique per unit except rejected"
        bigint max_amount "1–100000000 when present"
        text status "proposed, active, rejected or deactivated"
        text pending_action "activate, deactivate or reactivate"
        uuid payable_account_id "Assigned at first activation"
        uuid proposed_by "Actor reference, namespace unstated in Data"
        timestamptz proposed_at
        uuid decided_by "Actor reference, namespace unstated in Data"
        timestamptz decided_at
        text decision_reason "At most 200 characters"
        integer version "Default 1"
    }
    PURPOSE_EVENT {
        uuid id PK
        uuid unit_id FK "ID in org.unit"
        uuid purpose_id FK
        text kind "proposed, approved or rejected"
        text action
        uuid actor "Actor reference, namespace unstated in Data"
        text reason
        timestamptz at
    }
    DEBIT_BATCH {
        uuid id PK,UK
        uuid unit_id FK,UK "ID in org.unit"
        uuid purpose_id FK
        bigint amount "1–100000000"
        uuid class_group_id "ID in roster.class_group"
        text note "At most 200 characters"
        uuid created_by "Actor reference, namespace unstated in Data"
        timestamptz created_at
    }
    DEBIT_REQUEST {
        uuid id PK,UK
        uuid unit_id FK,UK "ID in org.unit"
        text kind "deduction or withdrawal"
        uuid batch_id FK "Present for deductions"
        uuid account_id FK
        uuid student_id "ID in people.student"
        uuid purpose_id FK "Present for deductions"
        uuid paid_from_account_id FK "Present exactly for withdrawal"
        bigint amount "1–100000000"
        text status "pending_approval, approved, declined, expired or cancelled"
        uuid requested_by "Actor reference, namespace unstated in Data"
        timestamptz requested_at
        timestamptz expires_at
        timestamptz decided_at
        date posting_date
        uuid journal_id "Present exactly when approved"
        text cancel_reason "At most 200 characters"
        integer version "Default 1"
    }
    DEBIT_APPROVAL {
        uuid id PK
        uuid unit_id FK,UK "ID in org.unit"
        uuid request_id FK,UK "Unique with unit_id"
        text channel "teller_pin or guardian_app"
        text decision "approved or declined"
        uuid guardian_id "ID in people.guardian"
        uuid desk_staff_id "Present exactly for teller_pin. ID in people.staff"
        timestamptz decided_at
    }
    PIN_FAILURE {
        uuid id PK
        uuid unit_id FK "ID in org.unit"
        uuid request_id FK
        uuid guardian_id "ID in people.guardian"
        uuid desk_staff_id "ID in people.staff"
        text outcome "incorrect, locked or not_set"
        timestamptz at
    }
    PURPOSE_PAYMENT {
        uuid id PK
        uuid unit_id FK "ID in org.unit"
        uuid purpose_id FK
        bigint amount "Positive"
        uuid paid_from_account_id FK
        text recipient "3–100 characters"
        text reference "1–40 characters"
        text status "pending_approval, paid or rejected"
        uuid requested_by "Actor reference, namespace unstated in Data"
        timestamptz requested_at
        uuid decided_by "Actor reference, namespace unstated in Data"
        timestamptz decided_at
        text decision_reason
        date posting_date
        uuid journal_id
        integer version "Default 1"
    }
    WEEKLY_REPORT {
        uuid id PK
        uuid unit_id UK "ID in org.unit"
        date week_start UK "Monday and unique within unit"
        timestamptz generated_at
        jsonb data "Staff report array without names"
    }
    REPORT_EXPORT {
        uuid id PK
        uuid unit_id "Current-unit-only visibility. ID in org.unit"
        uuid requested_by "Actor reference, namespace unstated in Data"
        text report
        text format "xlsx or pdf"
        jsonb parameters
        text status "queued, running, succeeded or failed"
        integer progress "0–100"
        text object_key
        text error_code
        timestamptz created_at
        timestamptz finished_at
        timestamptz deleted_at
        integer version "Default 1"
    }
    PILOT_USAGE_WEEK {
        uuid unit_id PK "ID in org.unit"
        date week_start PK "Monday"
        integer open_days "0–7"
        integer treasurers_total "Nonnegative"
        integer treasurers_active "0 to total"
        integer homeroom_total "Nonnegative"
        integer homeroom_active "0 to total"
        integer deposits_count "Nonnegative"
        integer daily_closes "Nonnegative"
        integer unexplained_differences "Nonnegative"
        bigint deposits_total "Nonnegative"
        timestamptz computed_at
    }
    OUTBOX {
        uuid id PK
        text name "CHECK (length(name) BETWEEN 1 AND 120)"
        uuid unit_id "Scope default. ID in org.unit"
        timestamptz occurred_at
        jsonb payload
        timestamptz published_at
    }
    IDEMPOTENCY {
        uuid unit_id PK "Scope default. ID in org.unit"
        text key PK "CHECK (key ~ '^[A-Za-z0-9_-]{1,64}$')"
        uuid batch_id
        bytea request_hash "CHECK (octet_length(request_hash) = 32)"
        jsonb response
        timestamptz created_at "DEFAULT now()"
    }
    LEDGER_ACCOUNT ||..o{ SAVINGS_ACCOUNT : "ledger_account_id"
    SAVINGS_ACCOUNT ||..o{ SAVINGS_ENTRY : "account_id"
    LEDGER_POSTING |o..o{ LEDGER_ACCOUNT : "last_posting_id"
    LEDGER_JOURNAL |o..o| LEDGER_JOURNAL : "reversal_of"
    DEPOSIT_CORRECTION |o..o{ LEDGER_JOURNAL : "correction_id"
    LEDGER_JOURNAL ||..o{ LEDGER_POSTING : "journal_id"
    LEDGER_ACCOUNT ||..o{ LEDGER_POSTING : "account_id"
    SAVINGS_ACCOUNT ||..o{ SAVINGS_CARD : "account_id"
    DEPOSIT ||..o{ DEPOSIT_LINE : "deposit_id"
    SAVINGS_ACCOUNT ||..o{ DEPOSIT_LINE : "account_id"
    LEDGER_JOURNAL ||..o| DEPOSIT_LINE : "journal_id"
    DEPOSIT_CORRECTION |o..o{ DEPOSIT_LINE : "correction_id"
    DEPOSIT_LINE ||..o{ RECEIPT : "deposit_line_id"
    SAVINGS_ACCOUNT ||..o{ RECEIPT : "account_id"
    DEPOSIT_CORRECTION |o..o{ RECEIPT : "correction_id"
    HANDOVER_CORRECTION |o..o| RECEIPT : "handover_correction_id"
    DEPOSIT_LINE ||..o{ DEPOSIT_CORRECTION : "deposit_line_id"
    DEPOSIT_LINE |o..o{ DEPOSIT_CORRECTION : "replacement_line_id"
    LEDGER_JOURNAL |o..o{ DEPOSIT_CORRECTION : "reversal_journal_id"
    RECEIPT |o..o{ DEPOSIT_CORRECTION : "receipt_id"
    LEDGER_ACCOUNT ||..o{ CUSTODY_ACCOUNT : "ledger_account_id"
    LEDGER_ACCOUNT ||..o{ SUSPENSE_ACCOUNT : "ledger_account_id"
    CUSTODY_ACCOUNT ||..o{ HANDOVER : "custody_account_id"
    LEDGER_JOURNAL |o..o{ HANDOVER : "journal_id"
    HANDOVER ||..o{ HANDOVER_COUNT : "handover_id"
    HANDOVER ||..o{ HANDOVER_CORRECTION : "handover_id"
    DEPOSIT_LINE ||..o{ HANDOVER_CORRECTION : "deposit_line_id"
    LEDGER_JOURNAL ||..o{ HANDOVER_CORRECTION : "journal_id"
    CUSTODY_ACCOUNT ||..o{ CASH_DIFFERENCE : "custody_account_id"
    HANDOVER |o..o{ CASH_DIFFERENCE : "source_id"
    DAY_CLOSE |o..o{ CASH_DIFFERENCE : "source_id"
    LEDGER_JOURNAL ||..o{ CASH_DIFFERENCE : "journal_id"
    CASH_DIFFERENCE ||..o{ SHORTAGE_SETTLEMENT : "difference_id"
    LEDGER_JOURNAL ||..o{ SHORTAGE_SETTLEMENT : "journal_id"
    CUSTODY_ACCOUNT ||..o{ CASH_TRANSFER : "from_account_id"
    CUSTODY_ACCOUNT ||..o{ CASH_TRANSFER : "to_account_id"
    LEDGER_JOURNAL ||..o{ CASH_TRANSFER : "journal_id"
    LEDGER_JOURNAL |o..o{ DAY_CLOSE : "journal_id"
    DAY_CLOSE ||..o{ DAY_CLOSE_COUNT : "day_close_id"
    DAY_CLOSE_COUNT ||--o{ DAY_CLOSE_DENOMINATION : "count_id"
    DAY_CLOSE ||--o{ DAY_CLOSE_CUSTODY : "day_close_id"
    CUSTODY_ACCOUNT ||--o{ DAY_CLOSE_CUSTODY : "custody_account_id"
    LEDGER_ACCOUNT |o..o{ DEDUCTION_PURPOSE : "payable_account_id"
    DEDUCTION_PURPOSE ||..o{ PURPOSE_EVENT : "purpose_id"
    DEDUCTION_PURPOSE ||..o{ DEBIT_BATCH : "purpose_id"
    DEBIT_BATCH |o..o{ DEBIT_REQUEST : "batch_id"
    SAVINGS_ACCOUNT ||..o{ DEBIT_REQUEST : "account_id"
    DEDUCTION_PURPOSE |o..o{ DEBIT_REQUEST : "purpose_id"
    CUSTODY_ACCOUNT |o..o{ DEBIT_REQUEST : "paid_from_account_id"
    LEDGER_JOURNAL |o..o{ DEBIT_REQUEST : "journal_id"
    DEBIT_REQUEST ||..o| DEBIT_APPROVAL : "request_id"
    DEBIT_REQUEST ||..o{ PIN_FAILURE : "request_id"
    DEDUCTION_PURPOSE ||..o{ PURPOSE_PAYMENT : "purpose_id"
    CUSTODY_ACCOUNT ||..o{ PURPOSE_PAYMENT : "paid_from_account_id"
    LEDGER_JOURNAL |o..o{ PURPOSE_PAYMENT : "journal_id"
```

## Kernel flags (`flag`)

Flags are configuration. The existing flag table has no RLS and tenant reads filter by the request unit. The history trigger covers inserts, updates and deletes, including direct database changes. [0006 Data](../specs/0006-entitlement-and-feature-flags.md#data).

```mermaid
erDiagram
    FEATURE_FLAG_CHANGE {
        uuid id PK "DEFAULT uuidv7()"
        text key
        uuid unit_id "Scope default. ID in org.unit"
        boolean old_enabled
        boolean new_enabled
        text actor "CHECK (length(actor) BETWEEN 1 AND 100). Actor reference, namespace unstated in Data"
        text reason "CHECK (length(reason) BETWEEN 1 AND 500)"
        timestamptz changed_at "DEFAULT now()"
    }
    FEATURE_FLAGS {
        uuid id UK "Default UUIDv7"
        text key UK "Existing flag key"
        uuid unit_id UK "Unit or global scope. ID in org.unit"
        boolean enabled "Existing flag value"
        integer version "Default 1, at least 1"
        text updated_by "Default sql migration actor. Actor reference, namespace unstated in Data"
        timestamptz updated_at "Existing update time"
    }

```

## Shared kernel storage

The flag schema is shown above. The Data sections describe outbox, inbox and idempotency as tables within the owning module schemas. Each module applies the complete shared layouts from 0001. Console replay has the explicit owner-specific layouts in 0002 and 0006. The inbox uses the `(event_id, handler)` processing key. Finance replay stores `request_hash` and the original `response`. Billing’s `console_idempotency` is a separate, console-scoped table. The relay updates delivery state on the owner’s outbox under a dedicated grant.

## Cross-module references

`unit_id` is a scoped ID even where the tenant policy enforces its visibility. A line that names no independent check records the limit of what the Data section specifies.

| Column                      | Table                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Refers to                                                           | Enforced how                                                                                                  |
| --------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| `unit_id`                   | `access.{membership, membership_role, support_grant}`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | org.unit                                                            | Scope and owner policy. Console exceptions are listed above.                                                  |
| `account_id`                | `access.board_grant`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | auth.account                                                        | Contract. Written through GrantBoard                                                                          |
| `foundation_id`             | `access.board_grant`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | org.foundation                                                      | Event. org.unit_created reads relevant grants                                                                 |
| `account_id`                | `access.console_member`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | auth.account                                                        | Scope. Self-policy compares the actor ID                                                                      |
| `account_id`                | `access.membership`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | auth.account                                                        | Contract. Subject scope and acceptance grant in 0003, 0005                                                    |
| `foundation_id`             | `access.membership`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | org.foundation                                                      | Contract. Copied from org at grant time                                                                       |
| `account_id`                | `access.membership_role`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | auth.account                                                        | Local membership FK follows the account ID already stored in 0005                                             |
| `unit_id`                   | `audit.{entry, chain_head, daily_digest, chain_break, read_entry, export, outbox, idempotency, inbox}`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | org.unit                                                            | Scope and owner policy. Console exceptions are listed above.                                                  |
| `actor_subject`             | `audit.entry`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | auth.account when actor is a signed-in subject                      | Scope. Definer writer uses request scope and unit                                                             |
| `target_id`                 | `audit.entry`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | Target identified by target_type                                    | None specified. Polymorphic audit pointer                                                                     |
| `actor_subject`             | `audit.read_entry`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | auth.account when actor is a signed-in subject                      | None independently specified in Data                                                                          |
| `target_ids`                | `audit.read_entry`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Targets identified by target_type                                   | None specified. Polymorphic audit pointers                                                                    |
| `unit_id`                   | `auth.{invitation}`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | org.unit                                                            | Scope and owner policy. Console exceptions are listed above.                                                  |
| `foundation_id`             | `auth.account`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | org.foundation                                                      | None specified in Data                                                                                        |
| `staff_id`                  | `auth.account`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | people.staff                                                        | None specified in Data                                                                                        |
| `foundation_id`             | `auth.board_invitation`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | org.foundation                                                      | None specified in Data                                                                                        |
| `staff_id`                  | `auth.invitation`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | people.staff                                                        | None specified in Data                                                                                        |
| `foundation_id`             | `billing.activation_record`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | org.foundation                                                      | None specified in Data                                                                                        |
| `regional_check_id`         | `billing.activation_record`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | finance.regional_check                                              | Contract. Shared eligibility check in 0001 and 0006                                                           |
| `signed_document_upload_id` | `billing.activation_record`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | document.upload                                                     | None specified in Data                                                                                        |
| `unit_id`                   | `billing.activation_record`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | org.unit                                                            | Console-supplied target. One current record per unit                                                          |
| `foundation_id`             | `billing.client_report`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | org.foundation                                                      | None specified in Data                                                                                        |
| `foundation_id`             | `billing.support_ticket`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | org.foundation                                                      | None specified in Data                                                                                        |
| `incident_id`               | `billing.support_ticket`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | privacy.incident                                                    | None specified in Data                                                                                        |
| `unit_id`                   | `billing.support_ticket`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | org.unit                                                            | Console-supplied optional target                                                                              |
| `unit_id`                   | `document.{upload}`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | org.unit                                                            | Scope and owner policy. Console exceptions are listed above.                                                  |
| `created_by`                | `document.upload`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | auth.account                                                        | None specified in Data                                                                                        |
| `unit_id`                   | `entitlement.{quota_check, outbox}`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | org.unit                                                            | Scope and owner policy. Console exceptions are listed above.                                                  |
| `unit_id`                   | `entitlement.activation`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | org.unit                                                            | Scope. Console supplies explicit unit and tenant policies gate reads                                          |
| `foundation_id`             | `entitlement.agreement`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | org.foundation                                                      | None independently specified in Data. Advisory lock uses foundation ID                                        |
| `unit_id`                   | `finance.{ledger_account, ledger_period, ledger_journal, ledger_posting, ledger_reconciliation, savings_account, savings_card, deposit, deposit_line, receipt, deposit_correction, regional_check, custody_account, suspense_account, posting_calendar, handover, handover_count, handover_correction, cash_difference, shortage_settlement, cash_transfer, day_close, day_close_count, day_close_denomination, day_close_custody, deduction_purpose, purpose_event, debit_batch, debit_request, debit_approval, pin_failure, purpose_payment, weekly_report, report_export, outbox, idempotency}` | org.unit                                                            | Scope and owner policy. Console exceptions are listed above.                                                  |
| `holder_staff_id`           | `finance.cash_difference`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | people.staff                                                        | None independently specified in Data                                                                          |
| `holder_staff_id`           | `finance.custody_account`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | people.staff                                                        | Conditional presence and unit-scoped uniqueness are local                                                     |
| `locked_by`                 | `finance.day_close`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | people.staff                                                        | None independently specified in Data                                                                          |
| `counted_by`                | `finance.day_close_count`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | people.staff                                                        | None independently specified in Data                                                                          |
| `holder_staff_id`           | `finance.day_close_custody`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | people.staff                                                        | None independently specified in Data                                                                          |
| `desk_staff_id`             | `finance.debit_approval`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | people.staff                                                        | None independently specified in Data                                                                          |
| `guardian_id`               | `finance.debit_approval`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | people.guardian                                                     | None specified in Data                                                                                        |
| `class_group_id`            | `finance.debit_batch`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | roster.class_group                                                  | None specified in Data                                                                                        |
| `student_id`                | `finance.debit_request`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | people.student                                                      | None specified in Data                                                                                        |
| `class_group_id`            | `finance.deposit`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | roster.class_group                                                  | Conditional presence in Data. No cross-schema constraint                                                      |
| `holder_staff_id`           | `finance.handover`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | people.staff                                                        | None independently specified in Data                                                                          |
| `counted_by`                | `finance.handover_count`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | people.staff                                                        | None independently specified in Data                                                                          |
| `holder_id`                 | `finance.ledger_account`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | people.student, people.staff or a finance holder                    | Local kind and holder compatibility only                                                                      |
| `unit_id`                   | `finance.pilot_usage_week`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | org.unit                                                            | Scope. Tenant writes and role-bound console read per 0016                                                     |
| `desk_staff_id`             | `finance.pin_failure`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | people.staff                                                        | None independently specified in Data                                                                          |
| `guardian_id`               | `finance.pin_failure`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | people.guardian                                                     | None specified in Data                                                                                        |
| `evidence_upload_id`        | `finance.regional_check`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | document.upload                                                     | None specified in Data                                                                                        |
| `student_id`                | `finance.savings_account`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | people.student                                                      | No cross-schema constraint. Unit and student pair is locally unique                                           |
| `unit_id`                   | `flag.feature_flag_change`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | org.unit                                                            | The history trigger copies the affected unit or global scope                                                  |
| `unit_id`                   | `flag.feature_flags`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | org.unit                                                            | Tenant read filters by request unit. Global rows may omit the unit                                            |
| `unit_id`                   | `importer.{import, import_row, import_key, export, job, outbox, idempotency}`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | org.unit                                                            | Scope and owner policy. Console exceptions are listed above.                                                  |
| `semester_id`               | `importer.import`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | roster.semester                                                     | None specified in Data                                                                                        |
| `source_unit_identifier`    | `importer.import`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | org.unit                                                            | Contract. Namespace validation for local unit, NPSN or NSM in 0004                                            |
| `record_id`                 | `importer.import_row`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | people.student, people.staff, people.guardian or roster.class_group | None specified in Data. Target depends on the source row                                                      |
| `unit_id`                   | `notify.{notification, email_delivery, email_suppression, outbox, inbox}`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | org.unit                                                            | Scope and owner policy. Console exceptions are listed above.                                                  |
| `recipient_staff_id`        | `notify.email_delivery`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | people.staff                                                        | None specified in Data                                                                                        |
| `recipient_staff_id`        | `notify.notification`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | people.staff                                                        | None specified in Data                                                                                        |
| `staff_id`                  | `org.official_appointment`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | people.staff                                                        | None specified in Data                                                                                        |
| `unit_id`                   | `people.{student, student_status_entry, transfer_offer, guardian, guardian_link, guardian_pin, guardian_pin_attempt, staff, staff_assignment, identifier_check, guardian_authority, outbox, idempotency}`                                                                                                                                                                                                                                                                                                                                                                                          | org.unit                                                            | Scope and owner policy. Console exceptions are listed above.                                                  |
| `foundation_id`             | `people.guardian`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | org.foundation                                                      | Contract. Foundation-scoped matching gets foundation from org.Unit                                            |
| `foundation_id`             | `people.guardian_link`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | org.foundation                                                      | None independently specified in Data                                                                          |
| `foundation_id`             | `people.guardian_lookup`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | org.foundation                                                      | Contract. Lookup function uses foundation derived from org.Unit                                               |
| `foundation_id`             | `people.staff`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | org.foundation                                                      | Contract. Foundation-scoped matching gets foundation from org.Unit                                            |
| `foundation_id`             | `people.staff_assignment`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | org.foundation                                                      | None independently specified in Data                                                                          |
| `foundation_id`             | `people.staff_lookup`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | org.foundation                                                      | Contract. Lookup function uses foundation derived from org.Unit                                               |
| `foundation_id`             | `people.student`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | org.foundation                                                      | Contract. From org.Unit in 0007                                                                               |
| `source_unit_id`            | `people.student`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | org.unit                                                            | None independently specified in Data                                                                          |
| `destination_unit_id`       | `people.student_status_entry`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | org.unit                                                            | None independently specified in Data                                                                          |
| `destination_unit_id`       | `people.transfer_offer`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | org.unit                                                            | Scope. Destination policy checks current or readable units                                                    |
| `foundation_id`             | `people.transfer_offer`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | org.foundation                                                      | None independently specified. Local source-student FK checks foundation equality                              |
| `unit_id`                   | `privacy.{consent_decision, data_subject_request, request_transition, support_grant_reference, outbox, idempotency, inbox}`                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | org.unit                                                            | Scope and owner policy. Console exceptions are listed above.                                                  |
| `authority_id`              | `privacy.consent_decision`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | people.guardian_authority                                           | None specified in Data                                                                                        |
| `guardian_id`               | `privacy.consent_decision`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | people.guardian                                                     | None specified in Data                                                                                        |
| `student_id`                | `privacy.consent_decision`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | people.student                                                      | None specified in Data                                                                                        |
| `upload_id`                 | `privacy.consent_decision`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | document.upload                                                     | Required for signed_form. No cross-schema constraint                                                          |
| `foundation_id`             | `privacy.consent_purpose`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | org.foundation                                                      | None specified in Data                                                                                        |
| `subject_id`                | `privacy.data_subject_request`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | people.student, people.guardian or people.staff                     | None specified in Data. Target follows subject type                                                           |
| `foundation_id`             | `privacy.incident`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | org.foundation                                                      | None specified in Data                                                                                        |
| `unit_ids`                  | `privacy.incident`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | org.unit                                                            | Console scope. Per-ID enforcement not specified in Data                                                       |
| `foundation_id`             | `privacy.notice`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | org.foundation                                                      | None specified in Data                                                                                        |
| `grant_id`                  | `privacy.support_grant_reference`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | access.support_grant                                                | None specified in Data. Access owns grant decisions                                                           |
| `unit_id`                   | `roster.{school_year, semester, grade_level, class_group, homeroom_assignment, enrolment, placement, outbox, idempotency, inbox}`                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | org.unit                                                            | Scope and owner policy. Console exceptions are listed above.                                                  |
| `ended_by_entry_id`         | `roster.enrolment`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | people.student_status_entry                                         | None specified in Data                                                                                        |
| `student_id`                | `roster.enrolment`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | people.student                                                      | None specified in Data                                                                                        |
| `staff_id`                  | `roster.homeroom_assignment`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | people.staff                                                        | None specified in Data                                                                                        |
| `unit_id`                   | `setting.{policy_change, custom_field, number_series, number_counter, issued_number, outbox, idempotency}`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | org.unit                                                            | Scope and owner policy. Console exceptions are listed above.                                                  |
| `foundation_id`             | `billing.deployment_evidence`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | org.foundation                                                      | Clearance selects the current evidence version for the authorised foundation and environment.                 |
| `foundation_id, unit_id`    | `billing.activation_current`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | org.foundation, org.unit                                            | Console scope and the local record FK. The write validates the unit against the foundation.                   |
| `foundation_id, unit_id`    | `privacy.retention_schedule, privacy.retention_hold, privacy.retention_disposition`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | org.foundation, org.unit                                            | Controller scope and approved retention workflow. Optional unit selectors constrain the hold and disposition. |
| `support_grant_id`          | `audit.read_entry`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | access.support_grant                                                | Support reads require an active unit grant. The audit row stores its opaque ID.                               |

## Personal data inventory

The inventory names direct identifiers and the principal indirect links, free text and payloads that can identify people. Timestamp and state fields inherit the linked record’s access and retention. NKK has no Pilot roster column. The approved class schedule controls source evidence and legal holds. Expired export links do not shorten that schedule. [0009 Data](../specs/0009-audit-and-privacy.md#data).

| Table                                                                                                                                                                                                                                                                      | Personal columns or values                                                                                                                                                                                    | Protection                                                                                                                                                                                                                               | Retention                                                                                                                                                                    | Spec                                   |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------- |
| org.unit                                                                                                                                                                                                                                                                   | address, phone, email                                                                                                                                                                                         | Unit contact values can identify a person. Apply the scoped profile policy.                                                                                                                                                              | No period in Data.                                                                                                                                                           | 0004                                   |
| org.official_appointment, org.unit_identifier_history                                                                                                                                                                                                                      | name, staff_id, position, identifier_kind, identifier, identifier_evidence_ref, actor, evidence_ref where present                                                                                             | Restricted signatory and verifier references. Designated signatory numbers may be NIP, NUPTK or NIY. School numbers themselves identify institutions.                                                                                    | Preserve appointment and issuer history. Apply the approved evidence schedule.                                                                                               | 0004, 0009                             |
| document.upload                                                                                                                                                                                                                                                            | created_by, object_key and the referenced object                                                                                                                                                              | Tenant and purpose checks. Objects can contain signed consent or activation evidence and raw workbooks.                                                                                                                                  | Purpose determines the record class. Import staging follows its own purge.                                                                                                   | 0004, 0008, 0009                       |
| auth.account                                                                                                                                                                                                                                                               | clerk_user_id, staff_id                                                                                                                                                                                       | Subject and scoped-account policies restrict access.                                                                                                                                                                                     | Deactivation retains the account row. No purge period in Data.                                                                                                               | 0003                                   |
| auth.invitation, auth.board_invitation                                                                                                                                                                                                                                     | email, account_id, invited_by, clerk_invitation_id, token_hash and tenant invitation staff_id and roles                                                                                                       | Scope or token policy. Lowercase email and never log it. Token is stored as a 32-byte hash.                                                                                                                                              | expires_at ends validity. No row purge period in Data.                                                                                                                       | 0003                                   |
| access.membership, access.membership_role, access.console_member, access.board_grant, access.support_grant                                                                                                                                                                 | account_id, role, read_only, created_by, granted_by, revoked_by and reason where present                                                                                                                      | Scoped account-to-role mapping and restricted grant evidence.                                                                                                                                                                            | Record revocation. Role rows are replaced and the old set is recorded in audit. No final purge period in Data.                                                               | 0005, 0009                             |
| entitlement.agreement, entitlement.activation                                                                                                                                                                                                                              | created_by and agreement note                                                                                                                                                                                 | Scoped operator ID and potentially identifying agreement note.                                                                                                                                                                           | No class-specific period in Data.                                                                                                                                            | 0006                                   |
| roster.homeroom_assignment, roster.enrolment, roster.placement                                                                                                                                                                                                             | staff_id, student_id, ended_by_entry_id, recorded_by where present                                                                                                                                            | Scoped pupil and staff links. Homeroom and placement history are append-only.                                                                                                                                                            | Approved schedule. No fixed duration in Data.                                                                                                                                | 0007, 0009                             |
| people.student                                                                                                                                                                                                                                                             | full_name, name_key, gender, birth_date, birth_place, nis, nisn, nik_ciphertext, nik_digest, nik_last_four, nik_key_version, address, source_student_id, origin_school_name, origin_npsn                      | Specific child data. NIK uses authenticated encryption with versioned external keys, an HMAC for authorised exact lookup and a last-four fragment for masked detail. Pending identifiers stay out of matching and verified completeness. | Approved records schedule. Unresolved candidates stay separate until resolved or removed.                                                                                    | 0007, 0009                             |
| people.student_status_entry, people.transfer_offer                                                                                                                                                                                                                         | student_id, source_student_id, accepted_student_id, destination_school_name, destination_npsn, withdrawal_reason, note, decline_reason, snapshot, recorded_by where present                                   | Scoped pupil and transfer evidence. Snapshot contains name, gender, birth date and place, NISN, NIK, address and guardian link IDs, relationship and primary flag. Snapshot identifiers are encrypted.                                   | Snapshot persists only while pending. Keep authoritative status history per schedule.                                                                                        | 0007, 0009                             |
| people.guardian                                                                                                                                                                                                                                                            | full_name, name_key, nik_ciphertext, nik_key_version, nik_digest, phone, phone_digest, email                                                                                                                  | Restricted to linked scopes. NIK is encrypted. NIK and phone exact matching use keyed digests.                                                                                                                                           | Approved identity schedule. No fixed duration in Data.                                                                                                                       | 0007, 0009                             |
| people.guardian_link, people.guardian_authority                                                                                                                                                                                                                            | student_id, guardian_id, relationship, is_primary, end_reason, link_id, basis, evidence_ref, checked_by, revokes_id where present                                                                             | Unit-qualified authority for a specific child. Evidence stays behind a restricted reference.                                                                                                                                             | Approved evidence schedule. Retain prior versions. Expiry or revocation ends reliance.                                                                                       | 0007, 0009                             |
| people.identifier_candidate, people.identifier_check                                                                                                                                                                                                                       | entity_id, namespace, ciphertext, key_version, candidate_id, issuer_source, outcome, checked_on, recorded_by and verified_by where present                                                                    | Authenticated encryption separates candidate values from append-only check metadata. Current-unit-only access.                                                                                                                           | Clear ciphertext and key version when a candidate is disposed. Preserve the recorded checks.                                                                                 | 0007, 0009                             |
| people.guardian_pin, people.guardian_pin_attempt                                                                                                                                                                                                                           | guardian_id, pin_hash, pepper_version, failed_attempts, locked_until, set_by, outcome, purpose, actor where present                                                                                           | Argon2id hash with separate versioned pepper. Attempts record outcomes without the PIN.                                                                                                                                                  | The current verifier is mutable. Attempt history is append-only with no fixed period in Data.                                                                                | 0007, 0009                             |
| people.staff, people.staff_assignment                                                                                                                                                                                                                                      | full_name, name_key, gender, nik_ciphertext, nik_key_version, nik_digest, nip, nuptk, email, phone, staff_id and assignment position                                                                          | Assignment-scoped access. Encrypt NIK and use keyed exact lookup. Restrict verified NIP and NUPTK and omit from default lists.                                                                                                           | Approved staff record schedule. No fixed duration in Data.                                                                                                                   | 0007, 0009                             |
| people.guardian_lookup, people.staff_lookup                                                                                                                                                                                                                                | guardian_id or staff_id, masked_name, nik_digest, phone_digest, nip_digest, nuptk_digest, email_digest where present                                                                                          | Masked name and HMAC only. No direct application-role access.                                                                                                                                                                            | Maintained alongside source rows by triggers.                                                                                                                                | 0007                                   |
| importer.import, importer.import_row                                                                                                                                                                                                                                       | file_name, object_key, created_by, issues, cells, display, record_id                                                                                                                                          | Staging can contain personal source cells. Display is masked. Files use unit prefixes and encryption at rest. Provenance records the source unit.                                                                                        | Purge staged rows and file within 24 hours of commit, cancellation or expiry. Clear original labels. Keep minimal provenance.                                                | 0008 Data and referenced FR-036        |
| importer.import_key, importer.export, importer.job                                                                                                                                                                                                                         | key_digest, subject, filters, object_key, import_id and export_id where present                                                                                                                               | Completeness keys are HMAC digests. Authorised scope controls job and export access.                                                                                                                                                     | Digests stay with unit data. Delivery objects follow export expiry.                                                                                                          | 0008                                   |
| audit.entry, audit.read_entry, audit.export                                                                                                                                                                                                                                | actor_subject, role, source_ip, user_agent, target_id or target_ids, changes, note, requested_by, filters where present                                                                                       | Scoped audit and export. Allowlist before hashing. For excluded fields, preserve only which fields changed.                                                                                                                              | Approved audit retention and holds. Delivery copies expire independently.                                                                                                    | 0009                                   |
| privacy.notice, privacy.consent_decision                                                                                                                                                                                                                                   | published_by, student_id, guardian_id, authority_id, upload_id, evidence, recorded_by where present                                                                                                           | Consent and evidence tied to a scoped child and authority version. Restricted uploads hold signed proof.                                                                                                                                 | Approved privacy schedule preserves notice history and consent evidence. Withdrawal stops new consent-based processing.                                                      | 0009                                   |
| privacy.data_subject_request, privacy.request_transition                                                                                                                                                                                                                   | subject_id, subject_type, requester_relation, identity_check, description, outcome, request_id, note, actor                                                                                                   | Scoped rights-handling and identity-check history. Treat free text as restricted.                                                                                                                                                        | Approved rights and privacy proof schedule, subject to holds.                                                                                                                | 0009                                   |
| privacy.incident, privacy.incident_notice, privacy.incident_notice_attempt, privacy.support_grant_reference                                                                                                                                                                | evidence_ref, summary, recorded_by, exposure and recovery summaries, grant_id where present                                                                                                                   | Incident summary excludes personal data. Opaque evidence can lead to restricted dispatch proof. Grant IDs support audit accountability.                                                                                                  | Approved incident and audit proof schedule and holds.                                                                                                                        | 0009                                   |
| setting.policy_change, setting.custom_field                                                                                                                                                                                                                                | proposed_by, decided_by, reason, decision_note, label, description, options where present                                                                                                                     | Scoped actors and administrative text. Field definitions represent metadata. No Data table is named for arbitrary field values.                                                                                                          | No class-specific period in Data.                                                                                                                                            | 0010, 0009                             |
| notify.notification                                                                                                                                                                                                                                                        | recipient_staff_id, title, body, link_path, source_key, read_at                                                                                                                                               | Unit-scoped inbox and recipient ID. Content and path can carry indirect references.                                                                                                                                                      | Delete after 180 days.                                                                                                                                                       | 0015 Data and referenced FR-042        |
| notify.email_delivery, notify.email_suppression                                                                                                                                                                                                                            | recipient_staff_id, address, address_hash, params, secret_params, provider_message_id, source_key where present                                                                                               | HMAC of normalized email under an environment key. Secret parameters contain one-time links.                                                                                                                                             | Erase secrets at final status or after seven days. Replace the address with hash after 30 days. Delete delivery after 90 days. Suppression ends at expiry or address change. | 0015 Data and referenced FR-041–FR-042 |
| billing.support_ticket, billing.console_idempotency                                                                                                                                                                                                                        | created_by, actor, reporter_role, summary, resolution, incident_id, resource_id where present                                                                                                                 | Console scope restricts actor and case references. Personal values in support prose would be incidental.                                                                                                                                 | Support tickets kept for Pilot evaluation. Console keys kept seven days.                                                                                                     | 0002                                   |
| billing.deployment_evidence, billing.activation_record, billing.client_report                                                                                                                                                                                              | recorded_by, created_by, signed_document_upload_id, override_reason, supersede_reason, notes, figures, responsible party, route and DPO references where present                                              | Console-only signed evidence, deployment responsibilities and aggregate reporting. Figures contain unit-level metrics.                                                                                                                   | Activation records are append-only. Sent reports freeze. Signed proof uses the approved schedule.                                                                            | 0016, 0009                             |
| finance.savings_account, finance.savings_card, finance.savings_entry, finance.deposit, finance.deposit_line, finance.receipt, finance.deposit_correction                                                                                                                   | student_id, account_id, code, deposit and correction IDs, recorded_by, requested_by, decided_by, note, reason, decision_reason, amount and balance fields where present                                       | Scoped savings identity and child financial data. Related local account IDs can identify the pupil.                                                                                                                                      | Approved financial evidence schedule. The legacy table becomes read-only and is dropped in v0.2.x.                                                                           | 0001, 0011, 0009                       |
| finance.regional_check, finance.custody_account, finance.handover, finance.handover_count, finance.handover_correction, finance.cash_difference, finance.shortage_settlement, finance.cash_transfer, finance.day_close, finance.day_close_count, finance.day_close_custody | holder_staff_id, holder_role, recorded_by, created_by, counted_by, locked_by, account_number_last4, label, reference, note, reason, resolution_note, evidence_upload_id where present                         | Scoped custody evidence and staff IDs. Bank number limited to four digits. Original evidence has its own restricted access.                                                                                                              | Approved financial proof schedule and holds.                                                                                                                                 | 0001, 0012, 0009                       |
| finance.debit_batch, finance.debit_request, finance.debit_approval, finance.pin_failure, finance.deduction_purpose, finance.purpose_event, finance.purpose_payment                                                                                                         | student_id, guardian_id, desk_staff_id, requested_by, created_by, proposed_by, decided_by, actor, recipient, class_group_id, reason, note, cancel_reason, decision_reason, reference and amount where present | Scoped pupil debits, guardian decisions and restricted recipient text. PIN failure rows record no PIN value.                                                                                                                             | Approved financial and authority evidence schedule and holds.                                                                                                                | 0013, 0009                             |
| finance.ledger_account, finance.ledger_journal, finance.ledger_posting, finance.ledger_reconciliation                                                                                                                                                                      | holder_id, source_ref, recorded_by, requested_by, approved_by, memo, reason, correction_id, account_id, balance_after, amount, differences where present                                                      | Unit-qualified finance links can identify pupils or staff. Reversal approval records distinct actors.                                                                                                                                    | Durable finance evidence survives offboarding and delivery expiry. Covered KUP records stay in Indonesia for at least ten years.                                             | 0011, 0009                             |
| finance.weekly_report, finance.report_export                                                                                                                                                                                                                               | data, requested_by, parameters, object_key where present                                                                                                                                                      | Staff signals persist without names. Resolve names through the scoped owning module. Export material can identify account holders.                                                                                                       | Report delivery copies expire separately from held proof.                                                                                                                    | 0014, 0009                             |
| flag.feature_flags, flag.feature_flag_change                                                                                                                                                                                                                               | updated_by, actor, reason where present                                                                                                                                                                       | Restricted configuration history.                                                                                                                                                                                                        | No deletion period in Data.                                                                                                                                                  | 0006                                   |
| Module-local idempotency tables                                                                                                                                                                                                                                            | subject and response where declared                                                                                                                                                                           | Replay metadata is scoped. Response contents can contain personal data. The shared replay layout identifies the unit and key.                                                                                                            | Finance money keys kept indefinitely. Billing console replay keys kept seven days.                                                                                           | 0001, 0002, 0006–0010, 0012            |
| privacy.retention_schedule, privacy.retention_hold, privacy.retention_disposition                                                                                                                                                                                          | custodian_ref, record_ref, placed_by, released_by, approved_by, authorized_by, reason, manifest_ref where present                                                                                             | Console-controlled roles and evidence IDs. Keep restricted manifests separate.                                                                                                                                                           | Applies the approved class schedule, active holds and evidence of eventual disposition.                                                                                      | 0009                                   |

## Index and constraint highlights

| Area                    | Invariant and enforcement                                                                                                                                                                                                                           | Requirement                                         |
| ----------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------- |
| Organisation            | At least one official number. NSM is unique. Issuer history keeps unit ID stable. One active appointment per unit, position and effective day.                                                                                                      | 0004/BR-003, BR-005, FR-027                         |
| Identity                | Unique Clerk subject and non-null staff mapping. Pending invitations are unique per unit and staff, or per foundation and board email.                                                                                                              | 0003/FR-003, FR-007, FR-012                         |
| Access                  | Membership key is (unit_id, account_id). Role key adds role. Active indexes serve subject and foundation scope. Support overlap is refused by the use case.                                                                                         | 0005/FR-006, FR-017, FR-021                         |
| Entitlement             | Advisory locks guard non-overlap by foundation for agreements and by unit and module for activations. Quota checks are append-only.                                                                                                                 | 0006/BR-002, FR-003, FR-007, FR-013                 |
| Flags                   | History trigger covers every insert, update and delete, including direct database changes.                                                                                                                                                          | 0006/FR-018                                         |
| School years            | Unique unit and year name. One active year per unit. Unit lock serialises overlap checks. Terms 1 and 2 occur at most once per year.                                                                                                                | 0007/FR-002, BR-008                                 |
| Placements              | One enrolment per unit, pupil and semester. One placement per enrolment and effective day.                                                                                                                                                          | 0007/BR-001                                         |
| People                  | NIS and NISN are unique per unit. One active guardian link per pair and one active primary guardian per pupil. Staff keys and active assignments use their declared foundation and unit scope.                                                      | 0007/FR-024, FR-042, FR-053, FR-071, BR-004         |
| Imports                 | Only one committing import per unit. One staging row per import, sheet and row number. A job refers to exactly one import or export.                                                                                                                | 0008/FR-020, FR-021                                 |
| Audit                   | Locked chain head advances in the caller transaction. Sequence is unique per unit chain.                                                                                                                                                            | 0009/FR-002, FR-003                                 |
| Consent                 | Signed proof requires upload reference. Lookup partitions by unit, pupil, guardian and purpose.                                                                                                                                                     | 0009/FR-019, FR-020, BR-005                         |
| Policies                | One proposed change per unit and setting. One approved effective change per unit, setting and date. Descending date index selects the value.                                                                                                        | 0010/FR-002, FR-008                                 |
| Numbering               | Counter key is (series_id, period). Issued sequence and rendered number are unique on their declared series keys.                                                                                                                                   | 0010/FR-016–FR-018                                  |
| Savings collection      | One account per pupil and unit. One active card per account. Lines unique per deposit and account. One pending correction per line.                                                                                                                 | 0001/FR-001, FR-006, FR-011, FR-018                 |
| Receipts                | Number unique per unit. Exactly one correction reference on a correction receipt. One receipt per handover correction within a unit.                                                                                                                | 0001/FR-016, FR-019 and 0012/FR-011                 |
| Ledger                  | Deferred trigger requires two or more postings with zero net amount. Posting amounts are nonzero integer rupiah. Protected balances cannot go negative and closed accounts keep zero.                                                               | 0011/FR-001–FR-003, FR-020, BR-002                  |
| Reversals and periods   | Source key deduplicates posting. Reversal target is unique per unit. Requester and approver differ. The period lock cannot move backwards.                                                                                                          | 0011/FR-004, FR-006–FR-009, BR-006                  |
| Custody                 | One safe per unit, one staff custody account per holder and unit, at most one open or disputed handover per custody account and unit.                                                                                                               | 0012/FR-001, FR-002, FR-006                         |
| Differences and closing | Difference unique per unit and source. Day close unique per unit and date. Count attempt unique per close. Denomination key includes count, value and form. Only locked closes carry a report number.                                               | 0012/FR-009, FR-013, FR-021, FR-023                 |
| Debits                  | Purpose labels immutable and live names unique per unit. Debit kind determines associated purpose, batch and paying account. Approved requests have a journal. Approval is unique per unit and request.                                             | 0013/FR-004, FR-010, FR-019, BR-005–BR-007          |
| Weekly snapshots        | Immutable weekly report per unit and Monday. Usage per unit and Monday keeps active counts within totals.                                                                                                                                           | 0014/FR-009, FR-010 and 0016/FR-020                 |
| Notifications           | Notification dedupe by unit, recipient and source. Email dedupe treats null retry ID as equal. Unique provider message ID.                                                                                                                          | 0015/FR-006, FR-012, FR-016                         |
| Billing proof           | One root per unit, one successor per activation record and one current pointer per unit. The same-unit record FK and atomic pointer update preserve the immutable history. Client reports are unique per foundation and month and freeze when sent. | 0002/FR-044 and 0016/FR-007, FR-009, FR-031, FR-033 |

## Inconsistencies found

No unresolved items remain from the original layout review. The owners now declare the console exceptions, the
ledger posting date and index, and the PIN timestamp exception. The typed tables above replace the inherited layout
shorthand. Current activation selection uses a separate unit-keyed pointer so supersession preserves existing records.
