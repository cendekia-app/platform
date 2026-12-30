# 0016. Pilot onboarding and proof

Status: Approved by Fariz, 2026-12-19
Owner: Fariz
Lane: 3
Release: v0.2.0 (EP-19), v0.2.x (EP-20, EP-21, EP-22)
Epics: EP-19, EP-20, EP-21, EP-22
Modules: billing (activation record, client report), finance (usage snapshot, Pilot metrics), importer (completeness, consumed), apps/frontend/admin, docs
Depends on: 0002 (console scope, support tickets, working days, nightly steps, availability figure), 0008 (completeness counts), 0009 (incident register), 0011 and 0012 (reconcile and daily close results), 0001 (regional check), 0003 and 0005 (invitations, roles), 0004 (document rendering, foundation tree)
Updated: 2026-12-05

## Objective

The Pilot foundation goes live on Savings one unit at a time with its data in Cendekia, staff who know their role, and
a signed activation record per unit; then Cendekia proves, every week and every month, that the contract's success
criteria hold, sends the foundation a monthly report, and fixes what real use reveals without letting new work crowd
it out. Success: each unit's activation record shows at least 95% of submitted student and class data recorded; for
two consecutive months at least 80% of treasurers and homeroom teachers are active each school week, reconciliation
shows 0 unexplained differences, availability is at least 99%, and no critical incident is open longer than 3 working
days; a monthly report reaches the foundation each month.

## Evidence and assumptions

- Evidence: EP-19 "Data collection, import, roles, training material, activation record"; ST-19.1 "at least 95% of
  submitted student and class data is recorded (Pilot agreement Appendix 2 B)"; ST-19.2 role guides; ST-19.3 "start
  with one unit and add the others after a clean week" (ROADMAP).
- Evidence: v0.2.x is done when "≥80% of treasurers and homeroom teachers are active weekly, reconciliation shows zero
  unexplained differences and no critical incident stays open past 3 working days"; EP-20 measures data completeness,
  daily use, reconciliation rate, uptime and incident age; EP-21 is the monthly usage and service report; EP-22
  reserves about 40% of capacity and triages Pilot feedback each Monday (ROADMAP).
- Evidence: the contract requires two months of daily use, counted from semester 2 in January 2027 (ROADMAP
  dependencies, decision D2); availability ≥99% and incident age are contract metrics (PRD Success).
- Evidence: console staff read no school personal data in the Pilot; the console scope sees no tenant rows (0002/BR-007,
  FR-046). Incident severity levels and working days are defined in 0002.
- Assumption: the school's operator imports the data in the web app, with Cendekia support on a screen share. If wrong:
  Cendekia would receive personal data files, which needs a data processing addendum first (OQ-3).
- Assumption: the TK uses the teller channel and the MTs the collective channel (0001/R1). If wrong: the homeroom
  teacher denominator in FR-021 changes with the units' collection policy, not with this spec.

## Non-Goals

- Self-serve onboarding without support: 0017, v0.3.0.
- A help centre and status page: 0030, v0.5.0. Pilot guides are documents, not an in-app help system.
- Automatic availability figures from the monitoring service: the console takes the monthly figure from 0002's
  availability panel as entered data.
- Product analytics or tracking of individual staff behaviour beyond the weekly active count.
- Guardian satisfaction surveys and the willingness-to-pay survey (PRD experiment plan): run outside the product.

## Requirements

### Onboarding (EP-19)

- FR-001: The repository shall hold a data collection kit in Indonesian: the import templates of 0008, a checklist of
  foundation, unit, staff-with-role, class group and student-with-guardian data, and the rule that files go to the
  school's operator, not to Cendekia.
- FR-002: The repository shall hold a role guide in plain Indonesian for each of operator, treasurer, teller, homeroom
  teacher, principal and foundation board, each at most 4 A4 pages, with screenshots from synthetic staging data.
- FR-003: The onboarding runbook shall plan one training session of at most 60 minutes per role group on staging with a
  synthetic foundation, and record attendance by role and count, not by name.
- FR-004: When console staff creates an activation record, the system shall require at least 95% completeness for students and class groups, the current eligible regional clearance under 0001 for the unit and effective date, the approved deployment evidence under 0002, and the signed activation document.

- FR-005: If completeness is below 95% for students or class groups, then the system shall refuse the activation record
  with `422 completeness-below-threshold` and return both figures in basis points.
- FR-006: If the regional clearance is missing, overdue, out of scope, unresolved or prohibited, then the system shall refuse the record with `409 savings-not-cleared`. If the deployment clearance is absent or stale, then the system shall refuse with `409 deployment-not-cleared`. A clean-week override never bypasses either approval.

- FR-007: If the unit already has an activation record, then the system shall refuse with `409 activation-exists`.
- FR-008: If no other unit of the foundation has had a clean week (BR-003), then the system shall refuse the activation
  record with `422 first-unit-not-proven`, unless the request carries an override reason of 20–500 characters.
- FR-009: The system shall freeze in the activation record the completeness counts, the regional clearance and deployment evidence version IDs, the
  uploaded document, the override reason if any, and the console staff member who recorded it.

### Success measurement (EP-20)

- FR-020: The nightly step shall compute, for every unit with Savings active, a usage snapshot of the current and the
  previous ISO week (Monday–Sunday, Asia/Jakarta), replacing an earlier snapshot of the same week.
- FR-021: The snapshot shall count treasurers (role holders in the unit) and homeroom teachers (of class groups in a
  unit whose policy includes the collective channel), and how many of each recorded at least one finance action that
  week: a deposit, a handover submitted or verified, a daily close, or a deduction or withdrawal request.
- FR-022: The snapshot shall count the week's open school days (days with a daily-close record or a recorded
  transaction), deposits and their total amount in rupiah, daily closes, and unexplained differences.
- FR-023: The system shall count as unexplained a reconcile-job difference (0011) or a daily close whose counted cash
  differs from expected without a booked shortage or surplus (0012).
- FR-024: The system shall return, when console staff ask for Pilot metrics of a foundation over at most 26 weeks, per unit
  and week the snapshot figures, the active percentage in basis points and the clean-week flag, and per month the
  critical incidents open longer than 3 working days (0009, 0002/BR-009).
- FR-025: The system shall exclude weeks with 0 open school days from the active percentage and mark them `no_school`.
- FR-026: If a unit's combined active percentage is below 8,000 basis points in a school week, then the metrics shall mark
  the week `below_target` and the console shall show it.

### Monthly client report (EP-21)

- FR-030: The console shall create a monthly report for a foundation and a closed calendar month from the frozen
  metrics plus entered figures: availability in basis points, days with a successful backup, and the restore drill
  outcome (0002).
- FR-031: If the foundation already has a report for that month, then the system shall refuse with `409 report-exists`; if
  the month has not ended in Asia/Jakarta, it shall refuse with `422 month-not-closed`.
- FR-032: The system shall render the report as a PDF in Indonesian on the foundation's report layout with sections:
  service (availability, backups, restore drill, incidents, support contacts and median first response), use (weekly
  active percentage per unit and role, deposits count and total), reconciliation, data completeness, and notes.
- FR-033: When a console staff member records that the report was sent, the system shall store the time and channel,
  and the report becomes read-only.
- FR-034: The report shall contain only aggregates: no names, national identifiers or per-student figures.

### Hardening from real use (EP-22)

- FR-040: The triage runbook shall turn every support ticket of category `bug`, `savings_flow` or `question` that needs
  a change into a GitHub issue within 1 working day, with no personal data, labelled `pilot` and a size.
- FR-041: The triage runbook shall have Fariz decide each new `pilot` issue at the Monday triage: this sprint (`pilot`),
  next release (`pilot:next`), or declined, and tell the foundation the outcome of each declined item in the next
  monthly report.
- FR-042: If a Pilot defect matches a critical or major incident (0002 severity), then the runbook shall open an
  incident at once instead of waiting for the Monday triage.

### User experience

- UX-001: The console activation screen shows the completeness figures as "Siswa 97,4% (974 dari 1.000)" and "Rombel
  100% (30 dari 30)", the regional check status, the upload field, and the refusal reasons in plain Indonesian.
- UX-002: The console metrics screen shows a week-by-unit table with the active percentage, `below_target` weeks in a
  warning style with text (not colour alone) "Di bawah target 80%", and `no_school` weeks as "Libur".
- UX-003: Client-facing text uses "uji coba", never the English word for the Pilot, and rupiah as "Rp1.250.000".

## Business Rules

- BR-001: Cendekia staff never receive, store or forward the school's personal data files; the school's operator
  imports them through 0008.
- BR-002: An activation record is never edited or deleted. A wrong record is corrected by a new record that names the
  record it supersedes and the reason, and the unit's activation date is the latest record's.
- BR-003: A clean week for a unit is 5 consecutive open school days with every day closed, 0 unexplained differences,
  no critical incident open, and a combined active percentage of at least 8,000 basis points.
- BR-004: Usage snapshots and reports hold counts and rupiah totals only; a staff member is never identified in them.
- BR-005: While v0.2.x is open, sprint planning reserves 40% of each sprint's capacity for `pilot` issues; unused
  reserve goes to `pilot:next` items before new features.
- BR-006: Money in snapshots and reports is integer rupiah; percentages are integer basis points (10,000 = 100%).

## Quality Requirements

- NFR-001: Data completeness at activation: at least 95% of submitted student and class data (set by: Pilot agreement
  Appendix 2 B).
- NFR-002: Weekly active treasurers and homeroom teachers: at least 80% each school week for 2 months (set by: PRD and
  ROADMAP v0.2.x).
- NFR-003: Unexplained differences: 0 per month (set by: PRD Success).
- NFR-004: Critical incidents open longer than 3 working days: 0 per month (set by: Pilot contract).
- NFR-005: Availability: at least 99.00% per month as defined in 0002/NFR-001 (set by: Pilot contract).
- NFR-006: Hardening capacity: 40% of sprint capacity during v0.2.x (set by: ROADMAP EP-22).
- NFR-007: The nightly snapshot step for 3 units finishes within 60 seconds (set by: this spec, so the nightly job stays
  inside its window).

## Contract

### Operations (`billing`, console)

| Operation                | Method and path                                                              | Permission                         | Idempotency | Success | Errors (codes)                                                                                                                                    | Covers                 |
| ------------------------ | ---------------------------------------------------------------------------- | ---------------------------------- | ----------- | ------- | ------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------- |
| `listActivationRecords`  | `GET /console/activation-records`                                            | `billing.activation_record.read`   | —           | 200     | —                                                                                                                                                 | FR-009                 |
| `createActivationRecord` | `POST /console/activation-records`                                           | `billing.activation_record.create` | key         | 201     | `completeness-below-threshold`, `savings-not-cleared`, `deployment-not-cleared`, `activation-exists`, `first-unit-not-proven`, `upload-not-found` | FR-004–FR-009, BR-002  |
| `listClientReports`      | `GET /console/client-reports`                                                | `billing.client_report.read`       | —           | 200     | —                                                                                                                                                 | FR-030                 |
| `createClientReport`     | `POST /console/client-reports`                                               | `billing.client_report.create`     | key         | 201     | `report-exists`, `month-not-closed`                                                                                                               | FR-030, FR-031, FR-034 |
| `getClientReport`        | `GET /console/client-reports/{reportId}` (JSON or `Accept: application/pdf`) | `billing.client_report.read`       | —           | 200     | —                                                                                                                                                 | FR-032                 |
| `recordClientReportSent` | `POST /console/client-reports/{reportId}/sent`                               | `billing.client_report.update`     | If-Match    | 200     | `report-already-sent`                                                                                                                             | FR-033                 |

### Operations (`finance`, console)

| Operation         | Method and path              | Permission                   | Idempotency | Success | Errors (codes)   | Covers                         |
| ----------------- | ---------------------------- | ---------------------------- | ----------- | ------- | ---------------- | ------------------------------ |
| `getPilotMetrics` | `GET /console/pilot-metrics` | `finance.pilot_metrics.read` | —           | 200     | `range-too-long` | FR-024, FR-025, FR-026, BR-003 |

- Every operation here: role `console_staff` only, console scope (0002/FR-046), audited writes (0002/BR-010), no
  entitlement check.
- `getPilotMetrics` query: `foundationId` (required), `from`, `to` (dates, Monday-aligned, at most 26 weeks apart). It
  returns one bounded object (at most 26 weeks × 3 units), not a paginated list.
- Lists order by `createdAt` desc then `id` desc; `limit` default 50, maximum 200; filter `foundationId`.
- `createActivationRecord` takes `signedDocumentUploadId` from `POST /api/v1/document/console/uploads`, purpose `billing.activation_evidence` (PDF only, at most 10 MiB, 0004).

### Schemas

```yaml
components:
  schemas:
    BasisPoints: { type: integer, format: int32, minimum: 0, maximum: 10000 }
    CreateActivationRecordRequest:
      type: object
      required: [unitId, activatedOn, signedDocumentUploadId]
      additionalProperties: false
      properties:
        unitId: { type: string, format: uuid }
        activatedOn:
          { type: string, format: date, description: Not more than 7 days before or after today. }
        signedDocumentUploadId: { type: string, format: uuid }
        overrideReason:
          { type: string, minLength: 20, maxLength: 500, pattern: "^[^\\x00-\\x1f]*$" }
        supersedes:
          { type: string, format: uuid, description: Activation record this one corrects (BR-002). }
        supersedeReason:
          { type: string, minLength: 20, maxLength: 500, pattern: "^[^\\x00-\\x1f]*$" }
    ActivationRecord:
      type: object
      required:
        [
          id,
          foundationId,
          unitId,
          activatedOn,
          studentsSubmitted,
          studentsRecorded,
          classGroupsSubmitted,
          classGroupsRecorded,
          studentCompleteness,
          classGroupCompleteness,
          regionalCheckId,
          deploymentEvidenceId,
          signedDocumentUploadId,
          recordedBy,
          createdAt,
        ]
      additionalProperties: false
      properties:
        id: { type: string, format: uuid }
        foundationId: { type: string, format: uuid }
        unitId: { type: string, format: uuid }
        activatedOn: { type: string, format: date }
        studentsSubmitted: { type: integer, format: int32, minimum: 1 }
        studentsRecorded: { type: integer, format: int32, minimum: 0 }
        classGroupsSubmitted: { type: integer, format: int32, minimum: 1 }
        classGroupsRecorded: { type: integer, format: int32, minimum: 0 }
        studentCompleteness: { $ref: "#/components/schemas/BasisPoints" }
        classGroupCompleteness: { $ref: "#/components/schemas/BasisPoints" }
        regionalCheckId: { type: string, format: uuid }
        deploymentEvidenceId: { type: string, format: uuid }
        signedDocumentUploadId: { type: string, format: uuid }
        overrideReason: { type: string, maxLength: 500 }
        supersedes: { type: string, format: uuid }
        supersedeReason: { type: string, maxLength: 500 }
        recordedBy: { type: string, format: uuid }
        createdAt: { type: string, format: date-time }
    UnitWeek:
      type: object
      required:
        [
          unitId,
          weekStart,
          state,
          openDays,
          treasurersTotal,
          treasurersActive,
          homeroomTotal,
          homeroomActive,
          activeShare,
          depositsCount,
          depositsTotal,
          dailyCloses,
          unexplainedDifferences,
          cleanWeek,
        ]
      additionalProperties: false
      properties:
        unitId: { type: string, format: uuid }
        weekStart: { type: string, format: date }
        state: { type: string, enum: [on_target, below_target, no_school] }
        openDays: { type: integer, format: int32, minimum: 0, maximum: 7 }
        treasurersTotal: { type: integer, format: int32, minimum: 0 }
        treasurersActive: { type: integer, format: int32, minimum: 0 }
        homeroomTotal: { type: integer, format: int32, minimum: 0 }
        homeroomActive: { type: integer, format: int32, minimum: 0 }
        activeShare: { $ref: "#/components/schemas/BasisPoints" }
        depositsCount: { type: integer, format: int32, minimum: 0 }
        depositsTotal: { type: integer, format: int64, minimum: 0, description: Rupiah. }
        dailyCloses: { type: integer, format: int32, minimum: 0 }
        unexplainedDifferences: { type: integer, format: int32, minimum: 0 }
        cleanWeek: { type: boolean }
    MonthIncidents:
      type: object
      required: [month, criticalOpened, criticalOverThreeWorkingDays, maxCriticalAgeWorkingDays]
      additionalProperties: false
      properties:
        month: { type: string, pattern: "^[0-9]{4}-(0[1-9]|1[0-2])$" }
        criticalOpened: { type: integer, format: int32, minimum: 0 }
        criticalOverThreeWorkingDays: { type: integer, format: int32, minimum: 0 }
        maxCriticalAgeWorkingDays: { type: integer, format: int32, minimum: 0 }
    PilotMetrics:
      type: object
      required: [foundationId, from, to, weeks, months]
      additionalProperties: false
      properties:
        foundationId: { type: string, format: uuid }
        from: { type: string, format: date }
        to: { type: string, format: date }
        weeks: { type: array, maxItems: 2600, items: { $ref: "#/components/schemas/UnitWeek" } }
        months: { type: array, maxItems: 7, items: { $ref: "#/components/schemas/MonthIncidents" } }
    CreateClientReportRequest:
      type: object
      required: [foundationId, month, availability, backupDaysSucceeded, restoreDrillOutcome]
      additionalProperties: false
      properties:
        foundationId: { type: string, format: uuid }
        month: { type: string, pattern: "^[0-9]{4}-(0[1-9]|1[0-2])$" }
        availability: { $ref: "#/components/schemas/BasisPoints" }
        backupDaysSucceeded: { type: integer, format: int32, minimum: 0, maximum: 31 }
        restoreDrillOutcome: { type: string, enum: [passed, failed, not_run] }
        notes: { type: string, maxLength: 2000, pattern: "^[^\\x00-\\x08\\x0B\\x0C\\x0E-\\x1F]*$" }
    ClientReport:
      type: object
      required:
        [
          id,
          foundationId,
          month,
          availability,
          backupDaysSucceeded,
          restoreDrillOutcome,
          figures,
          createdBy,
          createdAt,
          version,
        ]
      additionalProperties: false
      properties:
        id: { type: string, format: uuid }
        foundationId: { type: string, format: uuid }
        month: { type: string, pattern: "^[0-9]{4}-(0[1-9]|1[0-2])$" }
        availability: { $ref: "#/components/schemas/BasisPoints" }
        backupDaysSucceeded: { type: integer, format: int32, minimum: 0, maximum: 31 }
        restoreDrillOutcome: { type: string, enum: [passed, failed, not_run] }
        notes: { type: string, maxLength: 2000 }
        figures:
          type: object
          description: Frozen at creation from getPilotMetrics, support tickets and completeness.
          required:
            [weeks, incidents, supportContacts, medianFirstResponseWorkingMinutes, completeness]
          properties:
            weeks: { type: array, maxItems: 600, items: { $ref: "#/components/schemas/UnitWeek" } }
            incidents: { $ref: "#/components/schemas/MonthIncidents" }
            supportContacts: { type: integer, format: int32, minimum: 0 }
            medianFirstResponseWorkingMinutes: { type: integer, format: int32, minimum: 0 }
            completeness:
              type: array
              maxItems: 100
              items:
                type: object
                required: [unitId, studentCompleteness, classGroupCompleteness]
                properties:
                  unitId: { type: string, format: uuid }
                  studentCompleteness: { $ref: "#/components/schemas/BasisPoints" }
                  classGroupCompleteness: { $ref: "#/components/schemas/BasisPoints" }
        sentAt: { type: string, format: date-time }
        sentChannel: { type: string, enum: [email, whatsapp, in_person] }
        createdBy: { type: string, format: uuid }
        createdAt: { type: string, format: date-time }
        version: { type: integer, format: int32, minimum: 1 }
    RecordClientReportSentRequest:
      type: object
      required: [sentAt, sentChannel]
      additionalProperties: false
      properties:
        sentAt:
          {
            type: string,
            format: date-time,
            description: Not before createdAt and not in the future.,
          }
        sentChannel: { type: string, enum: [email, whatsapp, in_person] }
```

### Errors

| Code                           | Status | Title (shown to users)                                     | When                                                 |
| ------------------------------ | ------ | ---------------------------------------------------------- | ---------------------------------------------------- |
| `completeness-below-threshold` | 422    | Kelengkapan data belum mencapai 95%                        | FR-005; `detail` gives both figures                  |
| `savings-not-cleared`          | 409    | Pemeriksaan aturan daerah belum memenuhi syarat            | FR-006                                               |
| `deployment-not-cleared`       | 409    | Bukti persetujuan layanan belum lengkap                    | FR-006                                               |
| `activation-exists`            | 409    | Satuan pendidikan ini sudah memiliki berita acara aktivasi | FR-007 (without `supersedes`)                        |
| `first-unit-not-proven`        | 422    | Satuan pertama belum melewati satu minggu bersih           | FR-008 without an override reason                    |
| `upload-not-found`             | 422    | Dokumen belum terunggah                                    | Upload ID unknown, expired, not a PDF or over 10 MiB |
| `report-exists`                | 409    | Laporan bulan ini sudah dibuat                             | FR-031                                               |
| `month-not-closed`             | 422    | Bulan ini belum berakhir                                   | FR-031                                               |
| `report-already-sent`          | 409    | Laporan sudah dikirim                                      | FR-033 on a sent report                              |
| `range-too-long`               | 422    | Rentang maksimal 26 minggu                                 | FR-024                                               |

### Events

None published. The usage snapshot reads finance's own tables; no events are consumed.

### Module contracts

Consumed (owners may add, not rename):

- 0008: `importer.Completeness(ctx, unit org.UnitID) (importer.Completeness, error)` (counts only, available in console scope).
- 0001: `finance` regional check lookup `RegionalClearance(ctx, unit value.ID, on value.Date) (value.ID, error)` (EP-18).
- 0009: `privacy.CriticalIncidents(ctx, FoundationID, from, to value.Date) ([]IncidentSummary, error)` with opened and
  resolved times and severity.
- 0002: `billing.DeploymentClearance(ctx, foundation, unit) (value.ID, error)`, `value.WorkingDaysBetween`, `db.InConsoleBatch`, the nightly step list, support tickets.
- 0005: `access.MembersWithRole(ctx, role string) ([]value.ID, error)` in unit scope; `access.Can`.
- 0007: `roster` homeroom assignments for the week (`HomeroomOf`).
- 0004: `document.RenderPDF(ctx, "client_report_monthly", data)`, `org.UnitsOfFoundation` and `document.ClaimUpload(ctx, tx, &unit, uploadID, "billing.activation_evidence")`.

### Later-release module contracts

Each declaration applies starting with the indicated release and remains subject to that release’s activation and scope checks.

#### Release v0.3.0, for 0018

**Usage report reference.** `FindClientUsageReport(ctx context.Context, foundation org.FoundationID, month string) (value.ID, bool, error)`
under the existing console report/read scope. Same debtor and month only. Return an opaque report ID
after verifying existing `billing.client_report.read`. 0016 reports include activity/success metrics and
cannot replace settled billing evidence or meter quantity. No new reader for the assisted report contents
is implied.

## Data

`finance.pilot_usage_week` (tenant table): `unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`, `week_start date
NOT NULL CHECK (extract(isodow FROM week_start) = 1)`, `open_days int CHECK (0–7)`, `treasurers_total`,
`treasurers_active`, `homeroom_total`, `homeroom_active`, `deposits_count`, `daily_closes`, `unexplained_differences`
(`int NOT NULL CHECK (≥ 0)`, active ≤ total), `deposits_total bigint NOT NULL CHECK (≥ 0)`, `computed_at timestamptz
NOT NULL`; `PRIMARY KEY (unit_id, week_start)`. `ENABLE` and `FORCE ROW LEVEL SECURITY`; the tenancy policy for writes
in unit scope plus a SELECT-only policy for `cendekia_console` with `USING ((SELECT tenancy.console_scope()))`. Grant SELECT to the console role and SELECT, INSERT, UPDATE to `cendekia_app` (the nightly step upserts the open weeks). Isolation test included.

These billing records run only in console scope. Activation history remains immutable. A separate
current pointer selects the latest approved record per unit. Lock the unit key before initial creation or supersession.
Require a successor to name the current record for that same foundation and unit. Append the successor and move
the pointer in one transaction. The idempotency record preserves the original result.

```sql
CREATE TABLE billing.activation_record (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    unit_id uuid NOT NULL,
    activated_on date NOT NULL,
    students_submitted integer NOT NULL CHECK (students_submitted > 0),
    students_recorded integer NOT NULL CHECK (students_recorded >= 0),
    class_groups_submitted integer NOT NULL CHECK (class_groups_submitted > 0),
    class_groups_recorded integer NOT NULL CHECK (class_groups_recorded >= 0),
    student_completeness integer NOT NULL CHECK (student_completeness BETWEEN 9500 AND 10000),
    class_group_completeness integer NOT NULL CHECK (class_group_completeness BETWEEN 9500 AND 10000),
    regional_check_id uuid NOT NULL,
    deployment_evidence_id uuid NOT NULL,
    signed_document_upload_id uuid NOT NULL,
    override_reason text CHECK (length(override_reason) BETWEEN 20 AND 500),
    supersedes uuid UNIQUE,
    supersede_reason text CHECK (length(supersede_reason) BETWEEN 20 AND 500),
    recorded_by uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (foundation_id, unit_id, id),
    FOREIGN KEY (foundation_id, unit_id, supersedes)
        REFERENCES billing.activation_record (foundation_id, unit_id, id),
    FOREIGN KEY (deployment_evidence_id) REFERENCES billing.deployment_evidence (id),
    CHECK (supersedes IS DISTINCT FROM id),
    CHECK ((supersedes IS NULL) = (supersede_reason IS NULL))
);
CREATE UNIQUE INDEX activation_record_root ON billing.activation_record (unit_id) WHERE supersedes IS NULL;
CREATE INDEX activation_record_listing ON billing.activation_record (foundation_id, created_at DESC, id DESC);

CREATE TABLE billing.activation_current (
    unit_id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    record_id uuid NOT NULL,
    FOREIGN KEY (foundation_id, unit_id, record_id)
        REFERENCES billing.activation_record (foundation_id, unit_id, id)
);

CREATE TABLE billing.client_report (
    id uuid PRIMARY KEY,
    foundation_id uuid NOT NULL,
    month text NOT NULL CHECK (month ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
    availability integer NOT NULL CHECK (availability BETWEEN 0 AND 10000),
    backup_days_succeeded integer NOT NULL CHECK (backup_days_succeeded BETWEEN 0 AND 31),
    restore_drill_outcome text NOT NULL CHECK (restore_drill_outcome IN ('passed','failed','not_run')),
    notes text CHECK (length(notes) <= 2000),
    figures jsonb NOT NULL CHECK (jsonb_typeof(figures) = 'object'),
    sent_at timestamptz,
    sent_channel text CHECK (sent_channel IN ('email','whatsapp','in_person')),
    created_by uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    version integer NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (foundation_id, month),
    CHECK ((sent_at IS NULL) = (sent_channel IS NULL))
);
CREATE INDEX client_report_listing ON billing.client_report (foundation_id, created_at DESC, id DESC);
```

Enable and force RLS on all three tables. Their policies use `tenancy.console_scope()` for
USING and WITH CHECK, limited to `cendekia_console`. Grant that role `SELECT, INSERT` on all three,
UPDATE (`record_id`) on the pointer and UPDATE of report notes before sending, send time, send channel
and version. The trigger refuses updates to a sent report. The activation history uses the append-only
trigger. The deployment evidence FK is local. The same-foundation, environment and eligibility checks use
0002’s clearance contract. The regional check and signed upload are IDs across module boundaries.

## Behaviour

- Nightly step `pilot-usage` (inside 0002's `reconcile` job, 00:30 Asia/Jakarta): for each unit with Savings active,
  in that unit's scope, recompute the current and previous week (FR-020). Older weeks are frozen.
- A homeroom teacher counts in `homeroom_total` for the week if assigned to a class group on any open day of it.
- Activation flow (onboarding runbook): kit sent → operator imports (0008) → completeness ≥ 95% → staff invited and
  roles set (0003, 0005) → training → regional and deployment clearances verified (0001, 0002) → Savings activated for the first unit (0006) →
  activation record signed and recorded → clean week → next unit.
- Monthly: on the first working day the release owner checks the month in the metrics screen, creates the report,
  downloads the PDF, sends it and records it as sent (deadline: 0002/OQ-5).
- Weekly: Monday triage (FR-041) before sprint planning; the 40% reserve is planned first (BR-005).

## Threat model

| Asset                     | Actor                             | Abuse case                                                   | Control                                                                                        |
| ------------------------- | --------------------------------- | ------------------------------------------------------------ | ---------------------------------------------------------------------------------------------- |
| Student and guardian data | Cendekia staff                    | Receives spreadsheets by email or WhatsApp during onboarding | BR-001; kit tells the school not to send them (FR-001); import only by the operator            |
| Staff privacy             | Console staff, foundation         | Uses active counts to rank or blame staff                    | Snapshots hold counts only (BR-004); reports have no names (FR-034)                            |
| Contract evidence         | Console staff                     | Edits an activation record or a sent report to fit a target  | Append-only activation records (BR-002); sent reports read-only (FR-033); audit of every write |
| Activation gate           | Console staff under time pressure | Activates without enough data or before a clean week         | Both clearance gates always apply. The audited override covers only the clean-week rule.       |
| Tenant data               | Console scope                     | Metrics query reads tenant rows                              | Console reads only the console-policy snapshot table; isolation tests (0002/FR-046)            |

## Acceptance Criteria

### AC-001: C1 happy path: the data collection kit and guides exist

Covers: FR-001, FR-002, UX-003, BR-001
Given the repository, when the onboarding folder is reviewed, then it holds the kit with the 0008 templates and the
"files go to your operator" rule, and six role guides of at most 4 pages each in plain Indonesian using "uji coba".

### AC-002: C12 usability: a role guide is enough to do the job

Covers: FR-002, FR-003
Given a staff member of each role who has read only their guide, when they perform their main task on staging (record a
class deposit, verify a handover, close the day), then they finish without asking support, and attendance is recorded
by role and count.

### AC-003: C1 happy path: an activation record is created

Covers: FR-004, FR-009, UX-001
Given unit MTs with 974 of 1,000 students and 30 of 30 class groups recorded, current regional and deployment clearances and an uploaded signed
PDF, when console staff create the activation record, then it stores 9,740 and 10,000 basis points, both clearance IDs, the
document and the staff member, and the screen shows "Siswa 97,4% (974 dari 1.000)".

### AC-004: C2 validation: activation is refused below 95%

Covers: FR-005, NFR-001
Given 940 of 1,000 students recorded, when the record is created, then `422 completeness-below-threshold` with 9,400 and
the class group figure in `detail`, and nothing is stored.

### AC-005: C2 validation: activation needs the regional check and the document

Covers: FR-006
Given a missing, stale, unresolved or prohibited regional check, when the record is created, then `409 savings-not-cleared`. Given current regional approval and a stale deployment profile, then `409 deployment-not-cleared`. Given both approvals and an expired upload, then `422 upload-not-found`.

### AC-006: C5 retries: one activation record per unit

Covers: FR-007, BR-002
Given a unit with a record, when another is created without `supersedes`, then `409 activation-exists`; when it names
`supersedes` with a reason, then a new record exists, the old one is unchanged, and the latest date applies; the same
`Idempotency-Key` twice creates one record.

### AC-007: C6 limits: the second unit waits for a clean week

Covers: FR-008, BR-003
Given the MTs live for 3 open days only, when the TK's record is created, then `422 first-unit-not-proven`; with an
override reason of 25 characters, it is created and the reason is stored and audited.

### AC-008: C3 permission: only console staff reach these operations

Covers: FR-004, FR-024, FR-030
Given a foundation board member and a principal, when they call any operation of this spec, then each returns `403
forbidden`; and a console staff member calling them gets no tenant personal data in any response.

### AC-009: C11 reports: the weekly snapshot counts activity

Covers: FR-020, FR-021, FR-022, BR-004, BR-006
Given an MTs week with 2 treasurers (2 active), 30 homeroom teachers (25 active), 5 open days, 140 deposits totalling
Rp4.200.000 and 5 closes, when the nightly step runs, then the snapshot holds those counts, `activeShare` 8,437, no
staff ID, `depositsTotal` as the integer 4200000 rupiah, and rerunning it replaces the same row.

### AC-010: C11 reports: unexplained differences are counted

Covers: FR-023, NFR-003
Given a close with a Rp5.000 difference booked as a shortage and another with Rp2.000 not booked, plus 1 reconcile
difference, when the snapshot runs, then `unexplainedDifferences` is 2.

### AC-011: C11 reports: metrics show targets, holidays and incident age

Covers: FR-024, FR-025, FR-026, NFR-002, NFR-004, UX-002
Given a week at 7,500 basis points, a holiday week with 0 open days, and a critical incident open 4 working days, when
metrics are requested, then the first week is `below_target` with "Di bawah target 80%", the second `no_school`
("Libur") and excluded, and the month shows 1 critical incident over 3 working days.

### AC-012: C2 validation: the metrics range is bounded

Covers: FR-024
Given a range of 27 weeks, when metrics are requested, then `422 range-too-long`.

### AC-013: C4 tenancy: snapshots stay in their unit

Covers: FR-020, BR-004
Given snapshots for units 1 and 2, when a treasurer of unit 1 queries `pilot_usage_week` in unit scope, then only unit 1
rows return; in console scope rows are readable but not writable.

### AC-014: C1 happy path: a monthly report is created, rendered and sent

Covers: FR-030, FR-032, FR-033, FR-034, NFR-005
Given January 2027 closed with availability 9,987, 31 backup days and a passed drill, when the report is created and
the PDF requested, then the PDF in Indonesian shows all sections with "99,87%", contains no name or NISN, and after
recording it sent by email the report is read-only.

### AC-015: C2 validation: one report per closed month

Covers: FR-031
Given a January report, when another January report is created, then `409 report-exists`; and a February report on
15 February returns `422 month-not-closed`.

### AC-016: C5 concurrency: a sent report cannot change

Covers: FR-033
Given a sent report, when sent is recorded again, then `409 report-already-sent`; with a stale `If-Match`, `412
version-conflict`.

### AC-017: C7 audit: activation and report writes are audited

Covers: FR-009, FR-033
Given an activation record and a report marked sent, when the audit log is read, then each has an entry with the console
staff member, action and new values.

### AC-018: C8 notice: Pilot feedback reaches triage

Covers: FR-040, FR-041, FR-042, BR-005, NFR-006
Given a support ticket of category `bug` received Tuesday, when the triage runbook is followed, then a `pilot` issue
without personal data exists by Wednesday, Monday's triage labels it `pilot` or `pilot:next` or declines it, the
sprint plan shows at least 40% of capacity on `pilot` issues, and a defect matching a critical incident opens an
incident the same day.

### AC-019: C11 reports: the nightly step stays within budget

Covers: NFR-007
Given 3 units with a full week of synthetic data, when the `pilot-usage` step runs, then it finishes within 60 seconds.

## Stories

| Story   | Title                                                                          | Delivers                                       | Depends on             | Size |
| ------- | ------------------------------------------------------------------------------ | ---------------------------------------------- | ---------------------- | ---- |
| ST-19.0 | Contract: activation record operations as 501 stubs; `pnpm gen`                | Contract                                       | 0002 ST-10.8           | S    |
| ST-19.1 | Ops: import and activation of the first unit, following the onboarding runbook | AC-003                                         | ST-19.5, ST-19.6, 0008 | M    |
| ST-19.2 | Docs: role guides and training plan in Indonesian                              | AC-001, AC-002                                 | —                      | M    |
| ST-19.3 | Ops: add the next units after a clean week                                     | AC-007                                         | ST-19.1, ST-20.1       | S    |
| ST-19.4 | Docs: data collection kit and onboarding runbook                               | AC-001                                         | 0008 templates         | S    |
| ST-19.5 | Backend: activation records (rules, supersede, audit, idempotency)             | AC-004, AC-005, AC-006, AC-007, AC-008, AC-017 | ST-19.0                | M    |
| ST-19.6 | Web: console activation screen                                                 | AC-003, UX-001                                 | ST-19.0                | S    |
| ST-20.0 | Contract: `getPilotMetrics` stub; `pnpm gen`                                   | Contract                                       | —                      | S    |
| ST-20.1 | Backend: `pilot_usage_week` table and nightly step                             | AC-009, AC-010, AC-013, AC-019                 | ST-20.0, 0011, 0012    | M    |
| ST-20.2 | Backend: `getPilotMetrics` with clean weeks and incident age                   | AC-011, AC-012                                 | ST-20.1, 0009          | M    |
| ST-20.3 | Web: console metrics screen                                                    | AC-011, UX-002                                 | ST-20.0                | M    |
| ST-21.0 | Contract: client report operations as 501 stubs; `pnpm gen`                    | Contract                                       | —                      | S    |
| ST-21.1 | Backend: client reports (freeze figures, sent record, read-only rule)          | AC-015, AC-016, AC-017                         | ST-21.0, ST-20.2       | M    |
| ST-21.2 | Backend: monthly report PDF template                                           | AC-014                                         | ST-21.1, 0004 document | M    |
| ST-21.3 | Web: console report screens                                                    | AC-014                                         | ST-21.0                | S    |
| ST-22.1 | Docs: triage runbook, labels and the 40% reserve in sprint planning            | AC-018                                         | 0002 ST-10.6           | S    |

## Rollout

EP-19 ships with v0.2.0; ST-19.1 starts only after 0002's backup, drill and alerts pass in production with synthetic
data. The first unit goes live for semester 2 (early January 2027); the two-month count starts there (ROADMAP D2).
EP-20 and EP-21 ship in v0.2.x, before the end of the first Pilot month. No feature flag: console-only operations.
Rollback: the console screens can be hidden by reverting the admin deploy; records stay.

## Open Questions

- [NON-BLOCKING] OQ-1: Which unit goes live first? Default assumed: the MTs, because the collective channel and the
  handover carry the most risk; confirm with the foundation.
- [NON-BLOCKING] OQ-2: Is "active" a finance action, or is signing in enough? Default assumed: a finance action
  (FR-021), because a sign-in proves no use.
- [NON-BLOCKING] OQ-3: If the operator cannot import, may Cendekia handle the files? Default assumed: no, until a data
  processing addendum is signed with the foundation.
- [NON-BLOCKING] OQ-4: Does Appendix 2 B count completeness by rows or by required fields per row? Default assumed: by
  rows recorded out of rows submitted, as 0008 reports.
- [NON-BLOCKING] OQ-5: Does the foundation want the report per unit or one for the foundation? Default assumed: one
  report with a section per unit.

- [NON-BLOCKING] Confirm approved public/private classification, PSE registration where applicable, overseas transfer documentation and DPO responsibility with the 0002 release owner before unit activation. The market rollout’s alternative onboarding workflow is v0.3.0.

- [NON-BLOCKING] Release v0.3.0, for 0018. The usage report reference contracts are built with spec 0018.

## Changes

- 2026-12-05: First draft from EP-19 to EP-22.

- 5 December 2026: aligned with specs 0001, 0002, 0004, 0005, 0008 and 0009 (console permissions, regional checks, uploads, completeness and incidents).

- 5 December 2026: closed real-world gaps from external-systems (activation evidence for current regional and deployment clearances).

- 5 December 2026: declared full data layouts (immutable activation history, per-unit current pointer and typed monthly report).

- 6 December 2026: declared contracts requested by later specs (0018).

- 29 December 2026: `PilotMetrics.weeks` holds up to 100 units for 26 weeks instead of 3, so a large foundation can be read.
