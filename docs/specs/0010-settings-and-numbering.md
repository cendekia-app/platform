# 0010. Settings and numbering

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.1.0
Epics: EP-09
Modules: setting, apps/frontend/web
Depends on: 0005 (roles), 0006 (entitlement)
Integrates with: 0007 (custom values on people records, NIS series), 0008 (custom-field columns, v0.2.x), 0009 (audit), 0015 (notice of money proposals), 0001 and 0011–0016 (owners of keys and series)
Updated: 2026-12-07

## Summary for approval

- **Decides:** each unit's rules are named, typed policy settings with effective dates, read by owner modules through
  one `Policy` contract; a setting holds a value, never code. A change to a money setting takes effect only after a
  principal other than its proposer approves it (`422 same-person-refused` otherwise); other settings apply at once.
  Receipts and closing reports get numbers per unit and calendar year that never repeat and never skip, even under
  concurrent writes and rollbacks; the formats live only here (`finance.receipt` `KW/{YYYY}/{SEQ:6}`,
  `finance.closing_report` `BA/{ROM}/{YYYY}/{SEQ:4}`) and owner specs reference them.
- **Leaves to later releases:** custom fields on student, guardian and staff records (FR-012–FR-015, the custom field
  operations, AC-012–AC-014, ST-09.6, ST-09.7: v0.2.x, not part of v0.1.0 approval); email receipts to guardians (the
  `email` option of `finance.receipt_channels`, v0.3.0); payout dates (v0.5.0); the attendance and communication
  policies and the numbering contracts under Later-release module contracts. The policy rows that 0013 reads are used
  from v0.2.x.
- **Assumed defaults a reviewer may strike:** OQ-1 numbering resets per calendar year; OQ-2 the registry defaults
  until 0012 and 0013 confirm them with the Pilot; OQ-3 settings per unit, not per foundation; OQ-4 a series may start
  after the paper book's last number, once.
- **Risks:** a unit whose only principal is also the proposer cannot change money settings (0005 OQ-3); a format
  change mid-year that breaks uniqueness (refused by FR-019 and FR-020); gap-free numbering serialises receipts per
  series (one teller desk in the Pilot).
- **Release split:** every story is v0.1.0 except ST-09.6 and ST-09.7 (custom fields, v0.2.x).

## Objective

Each unit's own rules become named, typed policy settings with effective dates, changed under maker-checker when they
touch money, so the system follows the school's workflow without forks (0001 product principle). Units add their own
fields to student, guardian and staff records, and receipts and closing reports get numbers per unit that never repeat
and never skip, even under concurrent writes and rollbacks. Success: every Pilot setting listed in the registry below
is readable by its owner module through one contract; a money setting never takes effect without a second person;
a concurrency test of 50 simultaneous receipts with 10 rollbacks yields numbers 1 to 40 with no gap.

## Evidence and assumptions

- Evidence: 0001 says each school's rule becomes a typed policy setting per unit, never a rules engine or a fork, and
  lists collection channels, approval rules, limits, payout dates, purpose list and receipt channel as policy;
  0001/R1 (channels), R7 (approval and limits as policy), R11 (payout dates as policy).
- Evidence: 0002/R11 asks for per-unit numbering formats, unique within the unit, and custom fields that appear in
  forms and exports. ROADMAP ST-09.1: type, default, effective date, maker-checker for money, audit; ST-09.2:
  receipt and report numbers without gaps per unit and year, concurrent receipts never share or skip a number.
- Evidence: the conventions keep flags for rollout and policy in `setting`; the purpose list is owned by `finance`
  with its own maker-checker (0001/R8, spec 0013).
- Evidence: `modules/setting` is a manifest only. The current deposit contract caps a line at Rp100.000.000
  (`DepositLine.amount` maximum).
- Assumption: numbering resets per calendar year, not per school year. If wrong: add a school-year period, which needs
  `roster.CurrentSemester`.
- Assumption: the default times and limits in the registry are placeholders that each owner spec confirms with the
  Pilot before approval. If wrong: only the registry's defaults change.

## Non-Goals

- A generic rules or workflow engine; settings hold values, owner modules hold the logic.
- The deduction purpose list: `finance` (spec 0013). Settings reference it, never store it.
- Rollout switches: feature flags (spec 0006).
- Unit identity data (name, time zone, letterhead, officials): `org` (spec 0004).
- Payout dates as a working setting: registered here, used from v0.5.0 (spec 0029).
- Foundation-wide settings that override units: later, when a foundation module needs one.
- Custom fields for health, biometric or other specific personal data: not supported (their reads are not logged).

## Requirements

### Policy settings

- FR-001: The system shall hold one registry of policy keys, each with type, default, constraints, owner module and
  whether it touches money; owner modules declare their keys and the registry refuses a duplicate key at start-up.
- FR-002: When a module reads a key for a unit and a school day D, the system shall return the value of the approved
  change with the latest effective date on or before D, else the key's default. (ST-09.1 C1)
- FR-003: When a staff member proposes a change, the system shall validate the value against the key's type and
  constraints and the effective date against today (Asia/Jakarta), and store it as `proposed`.
- FR-004: When the key does not touch money, the system shall approve the change as it is created, with the proposer
  as decider.
- FR-005: When an approver approves a proposed money change, the system shall mark it `approved` and mark any approved
  change of the same key and effective date `superseded`. (ST-09.1 C3)
- FR-006: If the approver is the proposer, then the system shall refuse with 422 `same-person-refused`, the shared
  error of 0005. (ST-09.1 C3)
- FR-007: If the effective date of a change is before today when it is proposed or approved, then the system shall
  refuse with 422 `effective-date-passed`.
- FR-008: If a key already has a proposed change in the unit, then the system shall refuse a second proposal with 409
  `change-pending`.
- FR-009: When an approver rejects or the proposer withdraws a proposed change, the system shall record the decision
  and leave the value in force unchanged.
- FR-010: When a change is created, approved, rejected or withdrawn, the system shall record an audit entry with old
  → new value and effective date in the same transaction. (ST-09.1 C7)
- FR-011: When a money change is proposed, the system shall publish `setting.policy_change_proposed`; when any change
  is approved, `setting.policy_changed`.

### Custom fields (Release v0.2.x, not part of v0.1.0 approval)

- FR-012: When an operator defines a custom field for students, guardians or staff, the system shall store its key,
  label, type, required flag and constraints, at most 30 active fields per entity per unit. (was 0002/R11)
- FR-013: When an owner module validates a record's custom values, the system shall check each value against the
  unit's active fields and return every error with its location. (was 0002/R11)
- FR-014: When an operator edits a field, the system shall allow label, description, required flag, position and new
  choice options, and shall refuse a change of key or type or a removed option with 422 `field-change-not-allowed`.
- FR-015: When an operator archives a field, the system shall hide it from forms and keep its stored values readable
  and exportable.

### Document numbering

- FR-016: When an owner module asks for the next number of a series inside its transaction, the system shall return
  the series' format filled with the next sequence of the period that contains the given school day. (ST-09.2; was
  0002/R11)
- FR-017: If the caller's transaction rolls back, then the system shall release the number so the next caller gets it.
- FR-018: When numbers are requested concurrently in one series and period, the system shall give each committed
  caller a distinct number and leave no gap among committed numbers. (ST-09.2 C5)
- FR-019: When an operator changes a series' format, the system shall accept only formats of the grammar in Behaviour
  that keep numbers unique within the reset period.
- FR-020: If a used series is changed, then the system shall refuse with 409 `series-in-use`: a new reset period after any number was issued, or a new start value for a period that has issued a number.
- FR-021: When a treasurer or principal lists the numbers issued in a period, the system shall return them in sequence
  order with the document date.

### User experience

- UX-001: The settings screen groups keys by module, shows each current value, its effective date, "Bawaan" for a
  default, any upcoming change, and any pending proposal with "Menunggu persetujuan kepala sekolah".
- UX-002: The change form uses a control per type (checkboxes for a set, a rupiah field with "Tanpa batas", a time
  field in WIB, a date list), requires a reason, and for money keys says "Perubahan ini berlaku setelah disetujui
  kepala sekolah."
- UX-003: The principal's approval view shows old → new, effective date, proposer and reason, with "Setujui" and
  "Tolak" (reason required); a principal viewing their own proposal sees "Perlu disetujui kepala sekolah lain".
- UX-004: (Release v0.2.x) The custom field screen previews the field as it will look in the form and warns "Jangan simpan data
  kesehatan atau data sensitif lain di kolom tambahan."
- UX-005: The numbering screen shows each series' format, a live example ("Contoh: KW/2027/000001") and the next
  number, and refuses an invalid format with the reason under the field.

## Business Rules

- BR-001: A policy change is never edited or deleted; a later change supersedes it. Approved history stays readable
  for any past date.
- BR-002: A setting holds a value; it never names code to run.
- BR-003: A money key takes effect only after a person other than its proposer approves it.
- BR-004: A number, once committed, is never reissued, renumbered or deleted; issued numbers are append-only (SELECT,
  INSERT).
- BR-005: The period of a number is decided by the document's school day (after a day lock, the next day), never by
  the wall clock.
- BR-006: (Release v0.2.x) Custom field keys are unique per unit and entity and never reused, even after archiving.

## Quality Requirements

- NFR-001: `Policy` answers within 5 ms p95 (set by: this spec, so a request reading three keys stays within the
  conventions' 2-second budget with wide margin).
- NFR-002: 50 concurrent requests for one series complete with distinct, gap-free numbers, each waiting no longer than
  the transactions ahead of it (set by: ROADMAP ST-09.2 C5; the Pilot's busiest desk is one teller).

## Contract

Base path `/api/v1/setting`, tenant operations with `X-Unit-ID`. `setting` is a platform module: no entitlement check.

### Operations (`setting`)

| Operation              | Method and path                            | Permission                              | Idempotency | Success | Errors (codes)                                                                      | Covers                                         |
| ---------------------- | ------------------------------------------ | --------------------------------------- | ----------- | ------- | ----------------------------------------------------------------------------------- | ---------------------------------------------- |
| `listPolicies`         | `GET /policies`                            | `setting.policy.read`                   | —           | 200     | —                                                                                   | FR-001, FR-002, UX-001                         |
| `listPolicyChanges`    | `GET /policy-changes`                      | `setting.policy.read`                   | —           | 200     | —                                                                                   | FR-009, BR-001                                 |
| `getPolicyChange`      | `GET /policy-changes/{changeId}`           | `setting.policy.read`                   | —           | 200     | —                                                                                   | UX-003                                         |
| `createPolicyChange`   | `POST /policy-changes`                     | `setting.policy.propose`                | key         | 201     | `unknown-policy`, `invalid-policy-value`, `effective-date-passed`, `change-pending` | FR-003, FR-004, FR-007, FR-008, FR-010, FR-011 |
| `approvePolicyChange`  | `POST /policy-changes/{changeId}/approve`  | `setting.policy.approve`                | —           | 200     | `same-person-refused`, `effective-date-passed`, `already-decided`                   | FR-005–FR-007, FR-010, FR-011                  |
| `rejectPolicyChange`   | `POST /policy-changes/{changeId}/reject`   | `setting.policy.approve`                | —           | 200     | `already-decided`                                                                   | FR-009, FR-010                                 |
| `withdrawPolicyChange` | `POST /policy-changes/{changeId}/withdraw` | `setting.policy.propose` (own proposal) | —           | 200     | `already-decided`                                                                   | FR-009, FR-010                                 |
| `listCustomFields`     | `GET /custom-fields`                       | `setting.custom_field.read`             | —           | 200     | —                                                                                   | FR-012                                         |
| `createCustomField`    | `POST /custom-fields`                      | `setting.custom_field.create`           | key         | 201     | `field-key-taken`, `field-limit-reached`                                            | FR-012, BR-006                                 |
| `updateCustomField`    | `PATCH /custom-fields/{fieldId}`           | `setting.custom_field.update`           | If-Match    | 200     | `field-change-not-allowed`                                                          | FR-014                                         |
| `archiveCustomField`   | `POST /custom-fields/{fieldId}/archive`    | `setting.custom_field.update`           | —           | 200     | `already-archived`                                                                  | FR-015                                         |
| `listNumberSeries`     | `GET /number-series`                       | `setting.numbering.read`                | —           | 200     | —                                                                                   | FR-016, UX-005                                 |
| `updateNumberSeries`   | `PATCH /number-series/{seriesId}`          | `setting.numbering.update`              | If-Match    | 200     | `invalid-number-format`, `series-in-use`                                            | FR-019, FR-020                                 |
| `listIssuedNumbers`    | `GET /number-series/{seriesId}/issued`     | `setting.numbering.read`                | —           | 200     | —                                                                                   | FR-021, BR-004                                 |

The four custom field operations are Release v0.2.x. Roles: `setting.policy.read` and `setting.custom_field.read` every school role (forms and menus depend on them);
`setting.policy.propose` operator and principal; `setting.policy.approve` principal; `setting.custom_field.create` and `setting.custom_field.update`
operator; `setting.numbering.read` operator, treasurer, principal; `setting.numbering.update` operator.
`withdrawPolicyChange` by anyone but the proposer is 403 `forbidden`.

| List                | Filters                                 | Order                | Default / max |
| ------------------- | --------------------------------------- | -------------------- | ------------- |
| `listPolicies`      | `module`, `key`                         | `key`                | 100 / 200     |
| `listPolicyChanges` | `key`, `status`                         | `createdAt desc, id` | 50 / 200      |
| `listCustomFields`  | `entity` (required), `active` (boolean) | `position, id`       | 100 / 200     |
| `listNumberSeries`  | —                                       | `code`               | 50 / 200      |
| `listIssuedNumbers` | `period` (required, e.g. `2027`)        | `seq`                | 200 / 200     |

### Policy registry (Pilot)

| Key                                      | Type            | Default                                                                         | Constraints                                        | Money | Owner spec     | Used from |
| ---------------------------------------- | --------------- | ------------------------------------------------------------------------------- | -------------------------------------------------- | ----- | -------------- | --------- |
| `finance.collection_channels`            | `choices`       | `[collective]`                                                                  | options `collective`, `teller`; 1–2                | yes   | 0001 (ST-13.1) | v0.2.0    |
| `finance.deposit_line_max_amount`        | `amount_limit`  | Rp100.000.000                                                                   | 1–100.000.000; no "no limit"                       | yes   | 0001 (ST-13.2) | v0.2.0    |
| `finance.receipt_channels`               | `choices`       | `[print]`                                                                       | options `print`, `email` (from v0.3.0); 1–2        | no    | 0001 (ST-13.4) | v0.2.0    |
| `finance.handover_due_time`              | `time_of_day`   | `13:00`                                                                         | 06:00–20:00, 5-minute steps                        | no    | 0012           | v0.2.0    |
| `finance.day_close_time`                 | `time_of_day`   | `15:00`                                                                         | 06:00–23:00, 5-minute steps                        | no    | 0012           | v0.2.0    |
| `finance.deduction_max_amount`           | `amount_limit`  | no limit                                                                        | 1–100.000.000 or no limit                          | yes   | 0013           | v0.2.x    |
| `finance.withdrawal_max_amount`          | `amount_limit`  | no limit                                                                        | 1–100.000.000 or no limit                          | yes   | 0013           | v0.2.x    |
| `finance.cash_denominations`             | `denominations` | Notes 100000, 50000, 20000, 10000, 5000, 2000, 1000. Coins 1000, 500, 200, 100. | 1–50 unique value/form pairs, 1–100.000.000        | yes   | 0012           | v0.2.0    |
| `finance.school_week`                    | `weekdays`      | [1, 2, 3, 4, 5, 6]                                                              | 1–7 unique ISO weekdays                            | yes   | 0012           | v0.2.0    |
| `finance.deduction_expiry_days`          | `integer`       | 14                                                                              | 1–60                                               | yes   | 0013           | v0.2.x    |
| `finance.withdrawals_enabled`            | `boolean`       | true                                                                            | true or false                                      | yes   | 0013           | v0.2.x    |
| `finance.withdrawal_authorization_above` | `amount_limit`  | Rp500.000                                                                       | 1–100.000.000 or no limit (no limit: never needed) | yes   | 0013           | v0.2.x    |
| `finance.dormant_after_days`             | `integer`       | 180                                                                             | 30–730                                             | no    | 0014           | v0.2.0    |
| `finance.payout_dates`                   | `dates`         | `[]`                                                                            | 0–12 dates, ascending, unique                      | yes   | 0029           | v0.5.0    |

This registry lists the supported keys. The owner spec defines their behaviour. Every Pilot deduction requires guardian approval (0013/BR-003).
Email receipts (Release v0.3.0, not part of Pilot approval) also need the guardian's consent (`privacy.HasConsent`, spec 0009). The purpose list for deductions is
`finance`'s (spec 0013).

### Attendance policies (Release v0.4.0, for 0022)

| Key                                 | Type     | Default or validation                          |
| ----------------------------------- | -------- | ---------------------------------------------- |
| `attendance.calendar_confirmed`     | boolean  | false, confirmed by the principal              |
| `attendance.school_week`            | weekdays | 1–7 distinct ISO days, confirmed for this unit |
| `attendance.holidays`               | dates    | sorted, unique, at most 366                    |
| `attendance.correction_school_days` | integer  | 3, range 1–10                                  |
| `attendance.lesson_enabled`         | boolean  | false                                          |

Register the keys through `KeyDef` and use audited effective dates. Holidays override weekdays.
Use the unit's effective `finance.school_week` to start only after the unit confirms it is the same week.

### Communication policies (Release v0.4.0, for 0023)

| Key                                  | Type        | Default | Constraint                                                                        |
| ------------------------------------ | ----------- | ------- | --------------------------------------------------------------------------------- |
| `communication.service_days`         | weekdays    | Mon–Fri | 1–7 unique ISO weekday numbers, operator can include Saturday                     |
| `communication.service_open`         | time_of_day | 07:00   | Inclusive                                                                         |
| `communication.service_close`        | time_of_day | 16:00   | Exclusive, later than opening                                                     |
| `communication.service_closed_dates` | dates       | empty   | At most 120 distinct dates for local holidays, school breaks and Lebaran closures |
| `communication.quiet_start`          | time_of_day | 18:00   | Inclusive                                                                         |
| `communication.quiet_end`            | time_of_day | 07:00   | Exclusive, different from start                                                   |

### Number series registry (Pilot)

| Code                     | Document                                                                                                                       | Default format            | Reset  | Owner spec |
| ------------------------ | ------------------------------------------------------------------------------------------------------------------------------ | ------------------------- | ------ | ---------- |
| `finance.receipt`        | Every guardian receipt (deposit, deduction, withdrawal, correction, payout; fee and contribution receipts of 0019 from v0.3.0) | `KW/{YYYY}/{SEQ:6}`       | yearly | 0001       |
| `finance.closing_report` | Daily closing report (berita acara)                                                                                            | `BA/{ROM}/{YYYY}/{SEQ:4}` | yearly | 0012       |

A unit's series row is created with these defaults the first time it is read or used.

### Schemas

```yaml
components:
  schemas:
    Cursor: { type: string, maxLength: 200, pattern: "^[A-Za-z0-9_-]+$" }
    PolicyKey:
      {
        type: string,
        maxLength: 80,
        pattern: '^[a-z][a-z0-9]*\.[a-z][a-z0-9_]*$',
        examples: [finance.collection_channels],
      }
    PolicyType:
      {
        type: string,
        enum:
          [
            choice,
            choices,
            amount_limit,
            time_of_day,
            dates,
            denominations,
            weekdays,
            integer,
            boolean,
          ],
      }
    PolicyValue:
      type: object
      additionalProperties: false
      description: >
        Exactly one member, matching the key's type: choice; choices; amount or noLimit (amount_limit); timeOfDay; dates; denominations; weekdays; integer; boolean.
      minProperties: 1
      maxProperties: 1
      properties:
        choice: { type: string, maxLength: 40, pattern: "^[a-z][a-z0-9_]*$" }
        choices:
          {
            type: array,
            minItems: 1,
            maxItems: 20,
            uniqueItems: true,
            items: { type: string, maxLength: 40, pattern: "^[a-z][a-z0-9_]*$" },
          }
        amount: { type: integer, format: int64, minimum: 1, maximum: 100000000 }
        noLimit: { type: boolean, enum: [true] }
        timeOfDay:
          {
            type: string,
            pattern: "^([01][0-9]|2[0-3]):[0-5][05]$",
            maxLength: 5,
            description: Asia/Jakarta.,
          }
        dates:
          { type: array, maxItems: 12, uniqueItems: true, items: { type: string, format: date } }
        denominations:
          type: array
          minItems: 1
          maxItems: 50
          uniqueItems: true
          items:
            type: object
            additionalProperties: false
            required: [value, form]
            properties:
              value: { type: integer, format: int64, minimum: 1, maximum: 100000000 }
              form: { type: string, enum: [note, coin] }
        weekdays:
          {
            type: array,
            minItems: 1,
            maxItems: 7,
            uniqueItems: true,
            items: { type: integer, minimum: 1, maximum: 7 },
          }
        integer: { type: integer, format: int32, minimum: 1, maximum: 730 }
        boolean: { type: boolean }
    PolicyConstraints:
      type: object
      additionalProperties: false
      properties:
        options:
          {
            type: array,
            maxItems: 20,
            items: { type: string, maxLength: 40, pattern: "^[a-z][a-z0-9_]*$" },
          }
        minItems: { type: integer, format: int32, minimum: 0, maximum: 20 }
        maxItems: { type: integer, format: int32, minimum: 0, maximum: 20 }
        minInteger: { type: integer, format: int32 }
        maxInteger: { type: integer, format: int32 }
        minAmount: { type: integer, format: int64, minimum: 1 }
        maxAmount: { type: integer, format: int64, minimum: 1 }
        noLimitAllowed: { type: boolean }
        earliest: { type: string, pattern: "^([01][0-9]|2[0-3]):[0-5][05]$" }
        latest: { type: string, pattern: "^([01][0-9]|2[0-3]):[0-5][05]$" }
    Policy:
      type: object
      additionalProperties: false
      required: [key, module, type, money, constraints, value, isDefault]
      properties:
        key: { $ref: "#/components/schemas/PolicyKey" }
        module: { type: string, maxLength: 31, pattern: "^[a-z][a-z0-9]{1,30}$" }
        type: { $ref: "#/components/schemas/PolicyType" }
        money: { type: boolean }
        constraints: { $ref: "#/components/schemas/PolicyConstraints" }
        value: { $ref: "#/components/schemas/PolicyValue", description: In force today. }
        isDefault: { type: boolean }
        effectiveFrom: { type: string, format: date, description: Absent when isDefault. }
        upcoming:
          {
            $ref: "#/components/schemas/PolicyChange",
            description: Approved change with a later effective date.,
          }
        pendingChangeId: { type: string, format: uuid, maxLength: 36 }
    PolicyList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/Policy" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    PolicyChange:
      type: object
      additionalProperties: false
      required: [id, key, value, effectiveFrom, status, reason, proposedBy, createdAt, version]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        key: { $ref: "#/components/schemas/PolicyKey" }
        value: { $ref: "#/components/schemas/PolicyValue" }
        previousValue:
          {
            $ref: "#/components/schemas/PolicyValue",
            description: In force on effectiveFrom when proposed.,
          }
        effectiveFrom: { type: string, format: date }
        status: { type: string, enum: [proposed, approved, rejected, withdrawn, superseded] }
        reason: { type: string, minLength: 3, maxLength: 500, pattern: '^[^\x00-\x1f]*$' }
        proposedBy: { type: string, maxLength: 100, pattern: '^[^\x00-\x1f]*$' }
        decidedBy: { type: string, maxLength: 100, pattern: '^[^\x00-\x1f]*$' }
        decidedAt: { type: string, format: date-time }
        decisionNote: { type: string, maxLength: 500, pattern: '^[^\x00-\x1f]*$' }
        createdAt: { type: string, format: date-time }
        version: { type: integer, format: int32, minimum: 1 }
    PolicyChangeList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/PolicyChange" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    PolicyChangeCreate:
      type: object
      additionalProperties: false
      required: [key, value, effectiveFrom, reason]
      properties:
        key: { $ref: "#/components/schemas/PolicyKey" }
        value: { $ref: "#/components/schemas/PolicyValue" }
        effectiveFrom: { type: string, format: date, description: Today or later, Asia/Jakarta. }
        reason: { type: string, minLength: 3, maxLength: 500, pattern: '^[^\x00-\x1f]*$' }
    PolicyDecision:
      type: object
      additionalProperties: false
      properties:
        note:
          {
            type: string,
            minLength: 3,
            maxLength: 500,
            pattern: '^[^\x00-\x1f]*$',
            description: Required to reject.,
          }

    CustomFieldEntity: { type: string, enum: [student, guardian, staff] }
    CustomFieldType: { type: string, enum: [text, integer, date, choice, boolean] }
    CustomFieldOption:
      type: object
      additionalProperties: false
      required: [value, label]
      properties:
        value: { type: string, maxLength: 40, pattern: "^[a-z0-9][a-z0-9_]*$" }
        label: { type: string, minLength: 1, maxLength: 100, pattern: '^[^\x00-\x1f]*$' }
    CustomField:
      type: object
      additionalProperties: false
      required: [id, entity, key, label, type, required, position, active, version]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        entity: { $ref: "#/components/schemas/CustomFieldEntity" }
        key: { type: string, maxLength: 40, pattern: "^[a-z][a-z0-9_]{1,39}$" }
        label: { type: string, minLength: 1, maxLength: 100, pattern: '^[^\x00-\x1f]*$' }
        description: { type: string, maxLength: 300, pattern: '^[^\x00-\x1f]*$' }
        type: { $ref: "#/components/schemas/CustomFieldType" }
        required: { type: boolean }
        maxLength:
          { type: integer, format: int32, minimum: 1, maximum: 500, description: text only. }
        options:
          {
            type: array,
            maxItems: 50,
            items: { $ref: "#/components/schemas/CustomFieldOption" },
            description: choice only.,
          }
        position: { type: integer, format: int32, minimum: 0, maximum: 1000 }
        active: { type: boolean }
        version: { type: integer, format: int32, minimum: 1 }
    CustomFieldList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/CustomField" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    CustomFieldCreate:
      type: object
      additionalProperties: false
      required: [entity, key, label, type]
      properties:
        entity: { $ref: "#/components/schemas/CustomFieldEntity" }
        key: { type: string, maxLength: 40, pattern: "^[a-z][a-z0-9_]{1,39}$" }
        label: { type: string, minLength: 1, maxLength: 100, pattern: '^[^\x00-\x1f]*$' }
        description: { type: string, maxLength: 300, pattern: '^[^\x00-\x1f]*$' }
        type: { $ref: "#/components/schemas/CustomFieldType" }
        required: { type: boolean, default: false }
        maxLength: { type: integer, format: int32, minimum: 1, maximum: 500, default: 100 }
        options:
          {
            type: array,
            minItems: 1,
            maxItems: 50,
            items: { $ref: "#/components/schemas/CustomFieldOption" },
          }
        position: { type: integer, format: int32, minimum: 0, maximum: 1000 }
    CustomFieldUpdate:
      type: object
      additionalProperties: false
      minProperties: 1
      properties:
        label: { type: string, minLength: 1, maxLength: 100, pattern: '^[^\x00-\x1f]*$' }
        description: { type: string, maxLength: 300, pattern: '^[^\x00-\x1f]*$' }
        required: { type: boolean }
        options:
          {
            type: array,
            maxItems: 50,
            items: { $ref: "#/components/schemas/CustomFieldOption" },
            description: Every existing value must remain.,
          }
        position: { type: integer, format: int32, minimum: 0, maximum: 1000 }

    NumberSeries:
      type: object
      additionalProperties: false
      required: [id, code, title, format, resetPeriod, startAt, nextNumber, version]
      properties:
        id: { type: string, format: uuid, maxLength: 36 }
        code:
          {
            type: string,
            maxLength: 60,
            pattern: '^[a-z][a-z0-9]*\.[a-z][a-z0-9_]*$',
            examples: [finance.receipt],
          }
        title: { type: string, maxLength: 100, pattern: '^[^\x00-\x1f]*$', examples: [Kuitansi] }
        format:
          {
            type: string,
            minLength: 6,
            maxLength: 60,
            pattern: "^([A-Z0-9/.\\-]|\\{(YYYY|YY|MM|ROM|SEQ:[1-9])\\})+$",
          }
        resetPeriod: { type: string, enum: [yearly, monthly, never] }
        startAt:
          {
            type: integer,
            format: int64,
            minimum: 1,
            maximum: 999999999,
            description: First sequence of a new period.,
          }
        nextNumber:
          {
            type: string,
            maxLength: 40,
            description: What the next caller would get today,
            for display.,
          }
        version: { type: integer, format: int32, minimum: 1 }
    NumberSeriesList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/NumberSeries" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
    NumberSeriesUpdate:
      type: object
      additionalProperties: false
      minProperties: 1
      properties:
        format:
          {
            type: string,
            minLength: 6,
            maxLength: 60,
            pattern: "^([A-Z0-9/.\\-]|\\{(YYYY|YY|MM|ROM|SEQ:[1-9])\\})+$",
          }
        resetPeriod: { type: string, enum: [yearly, monthly, never] }
        startAt:
          {
            type: integer,
            format: int64,
            minimum: 1,
            maximum: 999999999,
            description: Applies to the current period if it has issued nothing.,
          }
    IssuedNumber:
      type: object
      additionalProperties: false
      required: [seq, number, period, issuedOn, issuedAt]
      properties:
        seq: { type: integer, format: int64, minimum: 1 }
        number: { type: string, maxLength: 40 }
        period: { type: string, maxLength: 7, pattern: "^([0-9]{4}(-[0-9]{2})?|all)$" }
        issuedOn: { type: string, format: date, description: The document's school day. }
        issuedAt: { type: string, format: date-time }
    IssuedNumberList:
      type: object
      additionalProperties: false
      required: [items]
      properties:
        items: { type: array, maxItems: 200, items: { $ref: "#/components/schemas/IssuedNumber" } }
        nextCursor: { $ref: "#/components/schemas/Cursor" }
```

### Errors

| Code                       | Status | Title (shown to users)                                         | When                                                  |
| -------------------------- | ------ | -------------------------------------------------------------- | ----------------------------------------------------- |
| `unknown-policy`           | 422    | Pengaturan tidak dikenal                                       | Key not in the registry                               |
| `invalid-policy-value`     | 422    | Nilai pengaturan tidak sesuai                                  | Wrong member for the type, or outside the constraints |
| `effective-date-passed`    | 422    | Tanggal berlaku tidak boleh sebelum hari ini                   | FR-007                                                |
| `change-pending`           | 409    | Masih ada perubahan yang menunggu persetujuan                  | FR-008                                                |
| `already-decided`          | 409    | Perubahan ini sudah diputuskan                                 | Decision on a change that is not `proposed`           |
| `field-key-taken`          | 409    | Kode kolom ini sudah dipakai                                   | BR-006, including archived fields                     |
| `field-limit-reached`      | 422    | Paling banyak 30 kolom tambahan aktif                          | FR-012                                                |
| `field-change-not-allowed` | 422    | Kode, jenis, atau pilihan yang sudah dipakai tidak bisa diubah | FR-014                                                |
| `already-archived`         | 409    | Kolom ini sudah diarsipkan                                     | Second archive                                        |
| `invalid-number-format`    | 422    | Format nomor tidak sesuai aturan                               | FR-019; `errors[0].message` names the rule broken     |
| `series-in-use`            | 409    | Seri nomor ini sudah dipakai; perubahan tersebut tidak bisa    | FR-020                                                |

Custom value errors returned through owner modules use `validation-failed` with location
`body.customFields.` followed by the field key.

### Events

| Event                            | Published when                      | Payload                  | Consumers                                                           |
| -------------------------------- | ----------------------------------- | ------------------------ | ------------------------------------------------------------------- |
| `setting.policy_change_proposed` | A money change is proposed (FR-011) | `PolicyChangeProposedV1` | `notify` (0015): the unit's principal                               |
| `setting.policy_changed`         | A change is approved (FR-011)       | `PolicyChangedV1`        | `notify` (0015): the proposer; owner modules may drop cached values |

```yaml
components:
  schemas:
    PolicyChangeProposedV1:
      type: object
      required: [proposed_by, unit_id, change_id, key, effective_from]
      properties:
        proposed_by: { type: string, format: uuid }
        unit_id: { type: string, format: uuid }
        change_id: { type: string, format: uuid }
        key: { type: string, maxLength: 80 }
        effective_from: { type: string, format: date }
    PolicyChangedV1:
      type: object
      required: [proposed_by, unit_id, change_id, key, effective_from]
      properties:
        proposed_by: { type: string, format: uuid }
        unit_id: { type: string, format: uuid }
        change_id: { type: string, format: uuid }
        key: { type: string, maxLength: 80 }
        effective_from: { type: string, format: date }
```

### Module contracts

`modules/setting/contract.go`:

```go
package setting

var (
	ErrUnknownKey    = errors.New("setting: unknown key")
	ErrUnknownSeries = errors.New("setting: unknown series")
)

type Type string // "choice", "choices", "amount_limit", "time_of_day", "dates", "denominations", "weekdays", "integer", "boolean"

type AmountLimit struct {
	Amount  value.Rupiah // valid when !NoLimit
	NoLimit bool
}

type TimeOfDay struct{ Hour, Minute int } // Asia/Jakarta

type Denomination struct {
	Value value.Rupiah
	Form  string // note or coin
}

// KeyDef is declared by the owner module and registered at start-up (FR-001).
type KeyDef struct {
	Key         string // module.name
	Module      string
	Type        Type
	Default     any // string, []string, AmountLimit, TimeOfDay, []value.Date, []Denomination, []int32, int32 or bool, matching Type
	Options     []string
	MinItems    int
	MaxItems    int
	MinAmount   value.Rupiah
	MaxAmount   value.Rupiah
	MinInteger  int32
	MaxInteger  int32
	NoLimitOK   bool
	Money       bool // maker-checker (BR-003)
}

// SeriesDef is declared by the owner module and registered at start-up.
type SeriesDef struct {
	Code, Title, DefaultFormat string
	DefaultReset               string // "yearly", "monthly", "never"
}

type CustomError struct{ Key, Message string } // Message in Indonesian, no personal data
type CustomErrors []CustomError               // implements error

type Service interface {
	// Policy fills out (*string, *[]string, *AmountLimit, *TimeOfDay, *[]value.Date, *[]Denomination, *[]int32, *int32 or *bool) with the value in force on
	// day on for the ctx unit (FR-002). A type mismatch or unknown key is an error, never a default.
	Policy(ctx context.Context, key string, on value.Date, out any) error
	// NextNumber runs in tx, the caller's transaction that stores the document (FR-016–FR-018). on is the
	// document's school day (BR-005).
	NextNumber(ctx context.Context, tx pgx.Tx, series string, on value.Date) (string, error)
	// CustomFields returns the unit's fields for entity ("student", "guardian", "staff"), active first.
	CustomFields(ctx context.Context, entity string, includeArchived bool) ([]CustomField, error)
	// ValidateCustomValues checks values (key → JSON value) and returns them normalized, or CustomErrors (FR-013).
	ValidateCustomValues(ctx context.Context, entity string, values map[string]json.RawMessage) (map[string]json.RawMessage, error)
}

type CustomField struct {
	ID       value.ID
	Key      string
	Label    string
	Type     string
	Required bool
	Active   bool
	Options  []CustomFieldOption
	MaxLen   int
}

type CustomFieldOption struct{ Value, Label string }
```

Owner modules store custom values in their own records (`custom_fields`, a JSON object keyed by field key) after
`ValidateCustomValues`; `importer` (0008) reads `CustomFields` for templates and exports. Consumed:
`audit.Record` (0009). Manifest: `Requires: [audit]`.

### Later-release module contracts

These contracts are later releases and are not part of Pilot approval.

Each declaration applies starting with the indicated release and remains subject to that release’s activation and scope checks.

#### Release v0.3.0, for 0018

**Seller-scoped numbering.** `NextBillingNumber(ctx context.Context, tx pgx.Tx, sellerID value.ID, series string, on value.Date) (string, error)`.
A platform seller-scoped commercial sequence is atomic and append-only, separate from `finance.receipt`.
Series cover commercial invoice, credit note and receipt, never fiscal identifiers. Default formats, per seller and
not editable by schools:

| Code                  | Document                          | Default format         | Reset  | Owner spec |
| --------------------- | --------------------------------- | ---------------------- | ------ | ---------- |
| `billing.invoice`     | Cendekia subscription invoice     | `INV/{YYYY}/{SEQ:6}`   | yearly | 0018       |
| `billing.credit_note` | Credit note against an invoice    | `CN/{YYYY}/{SEQ:5}`    | yearly | 0018       |
| `billing.receipt`     | Receipt for a verified settlement | `KWT-C/{YYYY}/{SEQ:6}` | yearly | 0018       |

#### Release v0.3.0, for 0021

**Settings history and disposition.** Register approved unit settings, number-series and calendar
history as exit sources, with eligible cohort disposition. Exclude service credentials and record counter state
separately from financial evidence.

#### Release v0.4.0, for 0022

**Attendance calendar revision.**

```go
LockAttendanceCalendar(ctx context.Context, tx pgx.Tx, on value.Date) (revision int64, err error)
```

Register the Attendance keys in the policy registry. Changes to relevant calendar settings take the same scoped lock and advance the revision. Calendar confirmation and the school day use Asia/Jakarta.

#### Release v0.4.0, for 0023

**Communication hours and closures.** Register the six Communication keys in the policy registry. On each affected Asia/Jakarta effective day, validate service close after open and distinct quiet-hour endpoints. A closed date overrides the weekday. A quiet-hours window can cross midnight. Missing or inconsistent settings fail closed for external alerts.

## Data

All five tables live in `setting`. Enable and force RLS with the current-or-readable unit SELECT
policy and current-unit write policy. Use the 0001 Data layouts for the module-local outbox and replay tables.

```sql
CREATE TABLE setting.policy_change (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    key text NOT NULL CHECK (length(key) BETWEEN 1 AND 80),
    value jsonb NOT NULL CHECK (jsonb_typeof(value) = 'object'),
    previous_value jsonb CHECK (previous_value IS NULL OR jsonb_typeof(previous_value) = 'object'),
    effective_from date NOT NULL,
    status text NOT NULL CHECK (status IN ('proposed','approved','rejected','withdrawn','superseded')),
    reason text NOT NULL CHECK (length(reason) BETWEEN 3 AND 500),
    proposed_by text NOT NULL CHECK (length(proposed_by) BETWEEN 1 AND 100),
    created_at timestamptz NOT NULL DEFAULT now(),
    decided_by text CHECK (length(decided_by) BETWEEN 1 AND 100),
    decided_at timestamptz,
    decision_note text CHECK (length(decision_note) BETWEEN 3 AND 500),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    CHECK ((decided_by IS NULL) = (decided_at IS NULL))
);
CREATE UNIQUE INDEX policy_one_proposed ON setting.policy_change (unit_id, key) WHERE status = 'proposed';
CREATE UNIQUE INDEX policy_one_effective
    ON setting.policy_change (unit_id, key, effective_from DESC) WHERE status = 'approved';
CREATE TABLE setting.custom_field (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    entity text NOT NULL CHECK (entity IN ('student','guardian','staff')),
    key text NOT NULL CHECK (key ~ '^[a-z][a-z0-9_]{1,39}$'),
    label text NOT NULL CHECK (length(label) BETWEEN 1 AND 100),
    description text CHECK (length(description) <= 300),
    type text NOT NULL CHECK (type IN ('text','integer','date','choice','boolean')),
    required boolean NOT NULL DEFAULT false,
    max_length integer CHECK (max_length BETWEEN 1 AND 500),
    options jsonb CHECK (options IS NULL OR (jsonb_typeof(options) = 'array' AND jsonb_array_length(options) <= 50)),
    position integer NOT NULL CHECK (position BETWEEN 0 AND 1000),
    active boolean NOT NULL DEFAULT true,
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, entity, key),
    CHECK (type = 'text' OR max_length IS NULL),
    CHECK (type = 'choice' OR options IS NULL)
);
CREATE INDEX custom_field_listing ON setting.custom_field (unit_id, entity, active, position);
CREATE TABLE setting.number_series (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    code text NOT NULL CHECK (length(code) BETWEEN 1 AND 60),
    format text NOT NULL CHECK (length(format) BETWEEN 6 AND 60),
    reset_period text NOT NULL CHECK (reset_period IN ('yearly','monthly','never')),
    start_at bigint NOT NULL CHECK (start_at BETWEEN 1 AND 999999999),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (unit_id, id),
    UNIQUE (unit_id, code)
);
CREATE TABLE setting.number_counter (
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    series_id uuid NOT NULL,
    period text NOT NULL CHECK (period ~ '^(all|[0-9]{4}(-[0-9]{2})?)$'),
    last_seq bigint NOT NULL CHECK (last_seq >= 1),
    PRIMARY KEY (series_id, period),
    FOREIGN KEY (unit_id, series_id) REFERENCES setting.number_series (unit_id, id)
);
CREATE TABLE setting.issued_number (
    id uuid PRIMARY KEY,
    unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
    series_id uuid NOT NULL,
    period text NOT NULL CHECK (period ~ '^(all|[0-9]{4}(-[0-9]{2})?)$'),
    seq bigint NOT NULL CHECK (seq >= 1),
    number text NOT NULL CHECK (length(number) BETWEEN 1 AND 40),
    issued_on date NOT NULL,
    issued_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (series_id, period, seq),
    UNIQUE (series_id, number),
    FOREIGN KEY (unit_id, series_id) REFERENCES setting.number_series (unit_id, id)
);
```

Grant `SELECT, INSERT` to `cendekia_app`. Limit UPDATE to decision state, actor, date, note
and version on `policy_change`, editable fields on `custom_field`, format/reset/start/version on
`number_series`, and `last_seq` on `number_counter`. No ordinary role gets DELETE. Issued numbers
use the append-only trigger. The registry enforces the allowed JSON member and constraint for each key and
validates number formats. It supplies the default values when no policy change is effective.

## Behaviour

Policy lookup (FR-002): the approved change for `(unit, key)` with the greatest `effective_from ≤ on`; none → the
key's default. Values are read fresh per call; owner modules cache only within one request.

Change states:

```mermaid
stateDiagram-v2
    [*] --> proposed: money key
    [*] --> approved: other key (decided by proposer)
    proposed --> approved: approve (another person)
    proposed --> rejected: reject (note)
    proposed --> withdrawn: withdraw (proposer)
    approved --> superseded: same key and date approved later
```

Format grammar (FR-019): literal characters `A–Z`, `0–9`, `/`, `.`, `-`, and tokens `{YYYY}` (year), `{YY}`, `{MM}`
(01–12), `{ROM}` (I–XII), `{SEQ:n}` (sequence zero-padded to n digits, 1 ≤ n ≤ 9; a larger sequence prints in full).
Exactly one `{SEQ:n}`. A `yearly` series needs `{YYYY}` or `{YY}`; a `monthly` series needs a year token and `{MM}`
or `{ROM}`. The expanded number is at most 40 characters. Period key: `yearly` → `2027`, `monthly` → `2027-01`,
`never` → `all`; tokens take their values from the document's school day.

Numbering (FR-016–FR-018) inside the caller's transaction:

1. `INSERT INTO number_counter (series_id, period, last_seq) VALUES ($1, $2, start_at) ON CONFLICT (series_id, period)
   DO UPDATE SET last_seq = number_counter.last_seq + 1 RETURNING last_seq`. The row lock holds until the caller
   commits or rolls back, so concurrent callers of one series and period queue; a rollback undoes the increment.
2. Expand the format and insert `issued_number`; the unique keys turn any defect into a failed transaction, never a
   duplicate.

## Threat model

Assets: the school's money rules; the receipt sequence auditors rely on; record fields.

| Abuse case                                                   | Actor               | Control                                                                                      |
| ------------------------------------------------------------ | ------------------- | -------------------------------------------------------------------------------------------- |
| Raise a withdrawal limit alone, withdraw, then lower it      | Operator            | Money keys need another approver (BR-003); every change audited with old → new (FR-010)      |
| Backdate a policy change to legitimise a past transaction    | Operator, principal | Effective dates never before today (FR-007); history never edited (BR-001)                   |
| Hide a deleted receipt by renumbering                        | Treasurer           | Numbers committed with the document, never reissued; issued list per period (BR-004, FR-021) |
| Change a unit's settings with a forged unit header           | Any staff           | Scope resolver and tenant policy on every table                                              |
| Format change that makes new numbers collide with old ones   | Operator            | Grammar requires the period token; unique `(series_id, number)`                              |
| Store sensitive data in a custom field to avoid read logging | Operator            | UX-004 warning; Non-Goals; reviewable in the audit trail                                     |

## Acceptance Criteria

### AC-001: C1 happy path: the registry holds every Pilot key

Covers: FR-001, BR-002
Given the application starts with the finance key declarations, when `listPolicies` is called, then it returns the ten
registry keys with type, constraints, money flag and default, and each value is plain data (no member names code or
an expression); a second declaration of `finance.day_close_time` stops
start-up with an error naming the key.

### AC-002: C1 happy path: values follow their effective dates

Covers: FR-002, BR-001, BR-005
Given `finance.collection_channels` approved `[collective]` from 2027-01-04 and `[collective, teller]` from
2027-02-01, when `Policy` is read for 2027-01-31, 2027-02-01 and 2026-12-20, then it returns `[collective]`,
`[collective, teller]` and the default; a transaction dated to the next day after a day lock reads that day's value.

### AC-003: C2 validation: values must match type and constraints

Covers: FR-003
Given an operator, when they propose `finance.collection_channels` as `{ "choices": ["cash"] }`, `{ "amount": 5 }`, or
an empty set, then 422 `invalid-policy-value` at `body.value`; `finance.deposit_line_max_amount` with
`{ "noLimit": true }` or 100.000.001 is refused the same way; an unknown key is 422 `unknown-policy`.

### AC-004: C1 happy path: non-money keys apply at once

Covers: FR-004
Given an operator, when they set `finance.handover_due_time` to `13:30` from today, then the change is
`approved` with the operator as decider and `Policy` returns the new value immediately.

### AC-005: C3 permission: money keys need the principal, and someone else

Covers: FR-005, FR-006, BR-003, UX-003
Given an operator's proposal to raise `finance.withdrawal_max_amount` to Rp300.000 from tomorrow, when the operator
approves it, then 403 `forbidden`; when the principal approves it, then `approved` and an earlier approved change for
the same date becomes `superseded`; given a principal's own proposal, when they approve it, then 422
`same-person-refused` with the title "Persetujuan harus oleh orang lain" and UX-003's "Perlu disetujui kepala sekolah lain" is shown; a treasurer proposing gets 403 `forbidden`.

### AC-006: C2 validation: no backdated changes

Covers: FR-007
Given today 2027-01-11, when an operator proposes an effective date of 2027-01-10, then 422 `effective-date-passed`;
given a proposal for 2027-01-11 not approved until 2027-01-12, when the principal approves, then 422
`effective-date-passed` and the proposal stays `proposed`.

### AC-007: C5 concurrency: one proposal at a time

Covers: FR-008
Given a pending proposal for `finance.deduction_max_amount`, when a second operator proposes another value, then 409
`change-pending`; two simultaneous proposals produce one 201 and one 409; the same Idempotency-Key replays the first.

### AC-008: C1 happy path: reject and withdraw keep the current value

Covers: FR-009
Given a pending money change, when the principal rejects it with a note, then `rejected` and `Policy` is unchanged; a
proposer's withdrawal gives `withdrawn`; deciding either again is 409 `already-decided`; a rejection without a note is 422.

### AC-009: C7 audit: every change is in the trail

Covers: FR-010
Given a proposal, approval, rejection and withdrawal, when each commits, then the unit's chain holds one entry each
with action, key, old → new value and effective date; a forced failure after the change leaves neither.

### AC-010: C8 notice: the principal hears of money proposals

Covers: FR-011
Given an operator proposes a money change, then one `setting.policy_change_proposed` is published; when the principal
approves, one `setting.policy_changed`; a non-money change publishes only `setting.policy_changed`.

### AC-011: C4 tenancy: settings stay in their unit

Covers: FR-002, FR-003
Given the TK uses `[teller]` and the MTs `[collective]`, when an MTs operator reads policies with a forged TK
`X-Unit-ID`, then 403 `no-membership`; `Policy` in an MTs scope returns `[collective]`; an SQL test in the MTs scope
reads no TK `policy_change` rows.

### AC-012: C1 happy path: custom fields appear and validate (Release v0.2.x)

Covers: FR-012, FR-013
Given an operator creates student field `ukuran_seragam` (choice S, M, L, required), when `people` validates
`{ "ukuran_seragam": "XL" }` or no value, then `CustomErrors` with location `body.customFields.ukuran_seragam`; "M"
passes; a 31st active field is 422 `field-limit-reached`; a reused key, also archived, is 409 `field-key-taken`.

### AC-013: C2 validation: field edits never break stored values (Release v0.2.x)

Covers: FR-014, BR-006
Given field `ukuran_seragam` with stored values, when an operator adds option XL and renames a label, then 200 with
version + 1; removing option M, changing the type or the key is 422 `field-change-not-allowed`; a stale `If-Match` is 412.

### AC-014: C11 reports and export: archived fields stay exportable (Release v0.2.x)

Covers: FR-015
Given an archived field with stored values, when the operator opens the student form, then the field is absent; an
export of students includes its values under its label.

### AC-015: C5 concurrency: receipts never share or skip a number

Covers: FR-016, FR-017, FR-018, NFR-002
Given `finance.receipt` with format `KW/{YYYY}/{SEQ:6}` and no number in 2027, when 50 transactions request numbers for
2027-01-11 concurrently and 10 roll back, then the 40 committed documents hold `KW/2027/000001` to `KW/2027/000040`,
each once; `listIssuedNumbers` for 2027 shows seq 1 to 40 with no gap.

### AC-016: C1 happy path: periods follow the document's day

Covers: FR-016, BR-005
Given a yearly series that issued seq 812 for 2027-12-31, when a document dated 2028-01-02 asks, then it gets seq 1 of
2028; given a day locked on 2027-12-31, a deposit at 17:00 dated 2028-01-03 gets a 2028 number.

### AC-017: C2 validation: format rules

Covers: FR-019, UX-005
Given a yearly series, when an operator sets format `KW/{SEQ:6}`, `KW/{YYYY}/{SEQ:6}/{SEQ:2}`, `kw/{YYYY}/{SEQ:6}` or
`{YYYY}-{SEQ:12}`, then 422 `invalid-number-format` naming the rule; `KWT/{ROM}/{YYYY}/{SEQ:5}` is 200 and the screen
shows "Contoh: KWT/I/2027/00001".

### AC-018: C5 concurrency: a used series keeps its rules

Covers: FR-020
Given `finance.closing_report` issued numbers in 2027, when an operator changes `resetPeriod` to monthly or sets
`startAt` for 2027, then 409 `series-in-use`; `startAt` 1532 on a new series before its first number is 200 and the
first receipt is seq 1532.

### AC-019: C3 permission: only the operator changes series and fields

Covers: FR-021, BR-004
Given a treasurer, when they list issued numbers for 2027, then 200 in seq order; when they call `updateNumberSeries`,
then 403 `forbidden`; the application role's UPDATE or DELETE on `issued_number` fails.

### AC-020: C6 money and limits: limits arrive as integer rupiah

Covers: FR-002, FR-003
Given `finance.withdrawal_max_amount` approved at Rp300.000, when `finance` reads it into an `AmountLimit`, then
`Amount` is 300000 as `value.Rupiah`; a value `300000.5` in the request is 422 `validation-failed`.

### AC-021: C11 reports and export: policy reads stay within budget

Covers: NFR-001
Given a unit with 1,000 historical changes per key, when `Policy` is read 1,000 times, then p95 is at most 5 ms.

### AC-022: C12 usability: settings screens on a phone

Covers: UX-001, UX-002, UX-004
Given a 360 px wide screen and a screen reader, when the principal opens settings and an operator edits a money key,
then every value shows its effective date or "Bawaan", the money note is shown and the rupiah field offers "Tanpa
batas" only where allowed; and from v0.2.x, when an operator adds a custom field, the form shows the UX-004 warning.

## Stories

| Story   | Title                                                            | Delivers                              | Depends on            | Release | Size |
| ------- | ---------------------------------------------------------------- | ------------------------------------- | --------------------- | ------- | ---- |
| ST-09.0 | Contract: setting operations (501 stubs), regenerated clients    | Contract                              | —                     | v0.1.0  | S    |
| ST-09.1 | Backend: policy registry, value lookup and the `Policy` contract | AC-001–AC-004, AC-011, AC-020, AC-021 | ST-09.0               | v0.1.0  | M    |
| ST-09.3 | Backend: maker-checker change flow, audit and events             | AC-005–AC-010                         | ST-09.1, 0009 ST-08.1 | v0.1.0  | M    |
| ST-09.4 | Web: settings screen and principal approval                      | AC-005, AC-022 (web parts)            | ST-09.0               | v0.1.0  | M    |
| ST-09.2 | Backend: gap-free numbering, series registry and issued list     | AC-015–AC-019                         | ST-09.0               | v0.1.0  | M    |
| ST-09.5 | Web: numbering screen with live example                          | AC-017 (web part)                     | ST-09.0               | v0.1.0  | S    |
| ST-09.6 | Backend: custom fields and `ValidateCustomValues`                | AC-012–AC-014                         | ST-09.0               | v0.2.x  | M    |
| ST-09.7 | Web: custom field management                                     | AC-022 (custom fields)                | ST-09.0               | v0.2.x  | S    |

## Rollout

- Platform module: no entitlement or flag. ST-09.1 and ST-09.2 precede the savings stories that read keys or numbers
  (0001 ST-13.1, ST-13.4; 0012).
- Keys and series are declared by their owner modules as those ship; a unit has defaults until someone changes them.
- Before go-live the Pilot's principal approves each unit's money keys; the onboarding checklist (0016) lists them.
- Rollback: application code only; changes and issued numbers are never removed.

## Open Questions

- [NON-BLOCKING] OQ-1: Should numbering reset per school year instead of calendar year? Default assumed: calendar year.
- [NON-BLOCKING] OQ-2: Pilot values for handover due time, day-close time and limits. Default assumed: the registry
  defaults until owner specs 0012 and 0013 confirm them with the Pilot.
- [NON-BLOCKING] OQ-3: Does a foundation want one set of money rules for all its units? Default assumed: per unit; a
  foundation-level layer comes with a later spec.
- [NON-BLOCKING] OQ-4: Do Pilot receipts continue numbering from the paper books? Default assumed: possible once per series
  with `startAt` before the first number.

- [NON-BLOCKING] Release v0.3.0, for 0018. The seller-scoped numbering contracts are built with spec 0018.
- [NON-BLOCKING] Release v0.3.0, for 0021. The settings history and disposition contracts are built with spec 0021.
- [NON-BLOCKING] Release v0.4.0, for 0022. The attendance calendar revision contracts are built with spec 0022.
- [NON-BLOCKING] Release v0.4.0, for 0023. The communication hours and closures contracts are built with spec 0023.
- [NON-BLOCKING] Release v0.5.0, for 0029. Payout receipts use the existing `finance.receipt` series on the existing reset schedule. Payout receipt numbering is built with spec 0029.

## Changes

- 2026-12-05: first draft.

- 5 December 2026: aligned with specs 0001, 0005, 0012, 0013 and 0014 (policy keys and types, permissions and closing report series).

- 5 December 2026: declared full data layouts (typed policy history, custom fields, number series and composite record keys).

- 6 December 2026: declared contracts requested by later specs (0018, 0021, 0022, 0023).

- 6 December 2026: declared contracts requested by later specs (0029).

- 2026-12-07: [ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Same-person refusal: the local `403 same-person` became the shared `422 same-person-refused` of 0005 (FR-006, `approvePolicyChange`, AC-005); the local error row removed.
- 2026-12-07: Pilot cut: custom fields (FR-012–FR-015, BR-006, UX-004, operations, AC-012–AC-014, ST-09.6, ST-09.7) move to Release v0.2.x; the `email` receipt channel moves to v0.3.0 (AC-004 now uses `finance.handover_due_time`).
- 2026-12-07: the policy rows read by 0013 say "Used from v0.2.x"; the closing report format stays here only and 0012 references it (ADR 0020 Numbering formats).
- 2026-12-07: ADR 0020 Depends on: Depends on lists 0005 and 0006; 0009 and 0015 moved to Integrates with.
- 2026-12-07: Summary for approval and the stories' Release column added.
- 2026-12-07: `finance.receipt` also numbers 0019's fee and contribution receipts (v0.3.0); default formats of 0018's billing series declared (ADR 0020 Review fixes).
