# 0008. Import and export

Status: Draft
Owner: Fariz
Lane: 3
Release: v0.1.0
Epics: EP-07
Modules: importer, people, roster, apps/frontend/web
Depends on: 0004 (document uploads), 0005 (permissions), 0006 (`core` entitlement), 0007 (per-row rules and import functions), 0009 (audit, sensitive reads)
Integrates with: 0002 (nightly steps, console completeness), 0015 (job notices), 0016 (completeness counts, opening-balance template rules)
Updated: 2026-12-07

## Summary for approval

- **Decides:** an operator loads staff, class groups, students and guardians from one Indonesian spreadsheet template
  (`.xlsx` or CSV), sees per row and column what will happen before anything is saved, and commits all rows at once or
  none. Re-importing the same file updates instead of duplicating, and blank cells never erase. A completeness
  report shows how much of the submitted student and class data is recorded (the activation measure, at least 95%).
  Any list can be exported to CSV or Excel with only the rows the role may read, no formulas and NIK masked; each
  export is a recorded sensitive read. Files and parsed rows are deleted within a day; export downloads stop after 24
  hours. One maintained Go spreadsheet library is allowed, chosen and justified in ST-07.0 ([ADR 0020](../adrs/0020-cut-the-pilot-scope-and-settle-spec-conflicts.md) Spreadsheet library).
- **Leaves to later releases:** the student cap as an import issue (AC-014, ST-07.14, v0.3.0 with 0006's quota);
  Dapodik and EMIS imports; scheduled exports and the full exit export (0021, v0.3.0); custom-field columns (with
  0010's custom fields, v0.2.x); the import and export contracts listed under Later-release module contracts.
- **Assumed defaults a reviewer may strike:** OQ-2 limits of 5 MiB, 5,000 rows, 50,000 export rows, 3 concurrent
  exports and 24-hour retention; OQ-3 the board exports nothing in the Pilot (its membership is read-only); OQ-4 comma
  as the CSV delimiter, semicolon selectable; OQ-5 completeness counted by rows; OQ-6 source templates confirmed with
  samples.
- **Risks:** spreadsheet programs turning identifiers into numbers (the `identifier-as-number` rule); a crafted file
  exhausting memory (size, row and cell limits with a streaming parser); a wrong import overwriting good data (preview
  of changed fields, every change audited).
- **Release split:** every story is v0.1.0 except ST-07.14 (student cap issue, v0.3.0).

## Objective

The operator of each Pilot unit loads the school's students, guardians, staff and class groups from one spreadsheet
template, sees exactly what will happen before anything is saved, and commits it all at once or not at all. Every
problem is reported per row and column in Indonesian. A completeness report shows how much of the data the school
submitted is recorded, which is the contract's activation measure. Any list can be exported to CSV or Excel, so the
school owns its data. Success: the Pilot's data (about 1,000 students with guardians, staff and class groups) is
imported with at least 95% of submitted student and class data recorded at activation, and no export can carry a
spreadsheet formula.

## Evidence and assumptions

- Evidence: import of students, guardians, staff and classes from a template with validation, preview and duplicate
  detection before anything is saved, a completeness report after, and export to CSV and Excel (0002/R10).
- Evidence: at least 95% of submitted student and class data recorded at activation (0002 goals; PRD success
  metrics; ROADMAP ST-19.1, Pilot agreement Appendix 2 B).
- Evidence: row errors list row and column; nothing is written until confirm; the import is all or nothing; importing
  the same file again updates instead of duplicating; 1,000 rows import in under 30 seconds; a dropped connection
  leaves no half import; the import is audited with file name and row counts (ROADMAP ST-07.1 C1, C2, C5, C7, C10).
- Evidence: an export contains only what the role may see and exports of personal data are logged (ST-07.2 C3, C7).
- Evidence: a lapsed module turns read-only and stays exportable (PRD pricing).
- Evidence: per-row rules (identifiers, duplicates, primary guardian, read-only students) are owned by 0007 and
  reached through `people` and `roster` contract functions.
- Assumption: schools fill the template in a spreadsheet program that turns long digit strings into numbers (dropping
  leading zeros, rounding past 15 digits). If wrong: the `identifier-as-number` rule only rejects nothing.
- Assumption: Pilot files stay under 5,000 data rows (1,000 students, about 1,500 guardian rows, 100 staff, 40 class
  groups). If wrong: the limit is a constant raised after a measured run.

## Non-Goals

- Dapodik, EMIS or other system imports: later adapters.
- Importing money (opening savings balances): a finance flow in 0016 with its own controls.
- Scheduled or emailed exports, and the full exit export of a foundation: 0021 (v0.3.0).
- Report PDFs: each module's reports (0014). Exports here are lists.
- Board-wide exports across units: 0014 foundation reports (Open Questions).
- Custom-field columns in templates: added when 0010 custom fields exist.

## Requirements

### Templates and upload

- FR-001: When an operator downloads a template, the system shall return an Excel workbook with sheets "Pegawai",
  "Rombel", "Siswa" and "Wali", a "Petunjuk" sheet, identifier columns formatted as text, dropdowns for fixed values
  and the unit's grade levels, or a CSV file with the header row of one kind.
- FR-002: When an operator creates an import from an upload, the system shall accept one `.xlsx` workbook (any of the
  four sheets) or one UTF-8 `.csv` file of one declared kind with comma or semicolon delimiter, record the file name,
  kind, source (`client_submission` or `correction`) and target semester, and start validation as a job.
- FR-003: If a file is too big, then the system shall refuse it: `file-too-large` over 5 MiB or expanding beyond 50 MiB, `too-many-rows` over 5,000 data rows or 40 columns per sheet, and the row issue `cell-too-long` over 500 characters per cell.
- FR-004: If a file type is not accepted, then the system shall refuse it: `file-type-not-supported` for anything but `.xlsx` and `.csv` (macro workbooks and the old `.xls` included), `file-unreadable` for a corrupt file, `no-known-sheet` when no known sheet or header exists.
- FR-005: If an upload is not usable, then the system shall refuse with `upload-invalid`: it belongs to another subject or unit, is not of purpose `importer.import`, or has expired.

- FR-038: When an operator creates an import from a prepared workbook, the system shall record the source system or school workbook, source unit, extraction date and submitted template revision independently of import intent and target semester. When the file and staged rows expire, the system shall retain the minimal versioned provenance, without source contents or personal identifiers, under the approved schedule (0009).

### Validation and preview

- FR-006: When validation runs, the system shall parse every row, apply the 0007 rules by running the import inside
  one database transaction that is always rolled back, and store per row its action (`create`, `update`,
  `unchanged`, `reject`) and issues, so that the preview equals what a commit would do.
- FR-007: When a cell holds a date, the system shall accept a spreadsheet date, `DD/MM/YYYY`, `DD-MM-YYYY`,
  `YYYY-MM-DD` or `D MMMM YYYY` with Indonesian month names or three-letter abbreviations, always day first.
- FR-008: When a cell holds a fixed value, the system shall accept the Indonesian labels of the template (`L`, `P`,
  `Laki-laki`, `Perempuan`; `Ayah`, `Ibu`, `Wali`, `Lainnya`; `Ya`, `Tidak`; the position labels) case-insensitively.
- FR-009: If a cell breaks spreadsheet rules, then the system shall reject the row: `identifier-as-number` when an identifier column (NIS, NISN, NIK, NIP, NUPTK, NPSN and NSM) holds a number cell instead of text, `formula-not-allowed` when any cell holds a formula.
- FR-010: When a row references another record, the system shall resolve it first within the same file and then among the unit's existing records, and reject the row with `reference-not-found` when neither has it (a class group's homeroom teacher, a student's class group, a guardian's student).
- FR-011: When a row matches an existing record by the match keys of the Duplicate rules, the system shall mark it
  `update` with the changed fields, or `unchanged`; a blank cell shall never erase an existing value.
- FR-012: If two rows of the file share a key, then the system shall reject both with `duplicate-in-file`: a student's NISN or NIS, a staff member's NIK, NIP, NUPTK or email, or a class group's year and name.
- FR-013: If a student row may duplicate someone, then the system shall flag it with the warning `possible-duplicate`: it matches no key but an existing or another file student has the same normalized name and birth date.
- FR-014: If a student has more than one guardian row marked primary, then the system shall reject those rows with
  `multiple-primary`.
- FR-015: If an import-wide rule fails, then the system shall record an import-level issue that blocks the commit, such as `student-quota-exceeded` when the import would exceed the foundation's student cap (that rule from Release v0.3.0, with 0006's quota).
- FR-016: When validation finishes, the system shall show counts per sheet and action, list rows filtered by sheet and
  outcome with masked identifiers, and set the import `ready` (no errors) or `has_errors`.
- FR-017: When an operator excludes or re-includes rows, the system shall re-validate the whole import as a job, so
  rows that depended on an excluded row show their new issues.

### Commit

- FR-018: When an operator commits a `ready` import, the system shall apply every included row in one transaction as a job, in the order staff, class groups, students, placements, guardians, and set it `committed`; the request carries the preview digest and, if warnings exist, `acknowledgeWarnings: true`.
- FR-019: If a commit cannot match its preview, then the system shall roll back everything, fail the job with `preview-stale` and set the import back to `has_errors` or `ready` with a fresh preview: any included row would be rejected, or the result differs from the preview digest.
- FR-020: If a commit is not allowed, then the system shall refuse it: `import-not-ready` when the import is not `ready`, `warnings-not-acknowledged` when warnings are not acknowledged, `import-in-progress` when another import of the unit is committing, `import-expired` when it expired.
- FR-021: When the client loses its connection during validation or commit, the system shall finish or roll back the
  job on the server, and a later `getImport` shall show the final state.
- FR-022: When a commit succeeds, the system shall record one audit entry with the file name, kind, source and the row
  counts per action in the same transaction as the data, besides the per-record audit entries of 0007, and publish
  `importer.import_committed`.
- FR-023: When a student row names a class group, the system shall enrol a student not yet enrolled in the target semester from the "Tanggal Masuk Rombel" cell or the semester's start; for a student enrolled in another class group it shall warn `class-change` and move them from that cell's date or the commit date.

### Error report

- FR-024: When an authorised user downloads an error report, the system shall list the sheet, row, invalid column, stable issue code and plain Indonesian explanation, with only the affected values necessary for correction. Mask national personal identifiers and omit names, contact details, dates of birth, addresses and free-text source values. Never echo a source value in an error message. Scope the file to the request unit, log the read before issuing a 15-minute download link, and refuse issuance if audit cannot record it. The Pilot offers no unmasked report or raw-row exception. An operator can use the source workbook in the school’s custody or the separately authorised reveal in 0007 to resolve an identified record.

### Completeness

- FR-025: When an import with source `client_submission` is committed, the system shall keep, per included and
  excluded row, the digest of its match key and whether a record was recorded, and no other personal data.
- FR-026: When a user opens the completeness report of a unit or foundation, the system shall show per kind the
  submitted rows (distinct match keys of committed client submissions), the recorded rows (submitted keys recorded by
  this or any later commit), the percentage in tenths rounded down, the excluded rows by reason, and whether students
  and class groups together reach 95.0% (was 0002 goal).
- FR-027: When the completeness report is shown, the system shall also show for active students the counts with NISN,
  with a placement in the current semester, with at least one guardian and with a primary guardian, for guardians the
  count with a phone or email, and for class groups the count with a homeroom teacher.

### Export

- FR-028: When a user exports a list with its filters as CSV or Excel, the system shall create an export job that
  reads the list through its source in the user's scope, with the same permission and relation as the list operation,
  and offer the file as a link valid 15 minutes once it succeeds (was 0002/R10).
- FR-029: When an export writes a dangerous text cell, the system shall prefix it with an apostrophe (cells starting with `=`, `+`, `-`, `@`, a tab, a carriage return, a line feed or their full-width forms), write numbers, money and dates as typed cells in Excel, and never write a formula.
- FR-030: When an export writes CSV, the system shall use UTF-8 with a byte order mark, CRLF line ends, double-quote
  quoting of every text field and the chosen delimiter (comma or semicolon), dates as `DD/MM/YYYY` and phone numbers
  in local form (`0812…`).
- FR-031: If an export is too big or too many are running, then the system shall fail it with `export-too-large` above 50,000 rows, or refuse it with `export-limit-reached` when the user already has 3 exports queued or running.
- FR-032: When an export succeeds, the system shall record a sensitive read with source, format, filter names, row
  count and columns, recording a `q` filter by its length only, and publish `importer.export_completed`.
- FR-033: When an export result is 24 hours old, the system shall report the export `expired` and refuse its download
  (checked on read), and the next `importer.purge` step of 0002's nightly `reconcile` job shall delete the file and
  store the `expired` status.
- FR-034: If a user's permission for the source is gone when the job runs, then the system shall fail it with
  `forbidden` and write no file.
- FR-035: When an export includes a NIK column, the system shall write it masked to the last four digits.

### Retention and entitlement

- FR-036: When an import is committed, cancelled or expired, the system shall delete its parsed rows and stored file
  in the next `importer.purge` step of 0002's nightly `reconcile` job, so within 24 hours of that state, keeping only
  counts and FR-025 digests; an import not committed within 7 days of creation shall expire (checked on read, and
  stored by the same step).
- FR-037: If the foundation's Core entitlement is lapsed, then the system shall refuse new imports and commits with
  `module-read-only` and keep templates, reports and exports working.

### User experience

- UX-001: The import screen is a three-step wizard ("Unggah", "Periksa", "Simpan") that shows the job's progress and
  survives a page reload by reading the import's state.
- UX-002: The preview shows counts as "120 baru, 15 diperbarui, 3 tidak berubah, 2 bermasalah" per sheet, lists
  problem rows first, and disables "Simpan" while errors remain, with "Unduh laporan kesalahan" next to it.
- UX-003: Warnings appear in a list with one checkbox "Saya sudah memeriksa peringatan ini" that the commit needs.
- UX-004: Every list screen has "Ekspor" with format choice; the export history shows status, row count and
  "Unduh" until expiry, and a link expired after 15 minutes is renewed by pressing "Unduh" again.
- UX-005: The completeness screen shows each kind's percentage with the 95% line and lists excluded rows by reason.
- UX-006: The wizard, preview and export screens work at 360 px width, by keyboard and with a screen reader, in
  Indonesian.

## Business Rules

- BR-001: Nothing reaches `people` or `roster` tables before an operator commits; validation always rolls back.
- BR-002: A commit applies every included row or none.
- BR-003: Import rows follow exactly the 0007 rules, through the owning modules' contract functions; the importer
  never writes another module's tables.
- BR-004: An import or export sees only the unit of its scope; references never resolve to another unit's records,
  except staff and guardians matched by NIK within the foundation as 0007 allows.
- BR-005: No exported cell is ever interpreted as a formula by a spreadsheet program.
- BR-006: Import files, parsed rows and export files never appear in logs; issue messages never contain cell values.

## Quality Requirements

- NFR-001: Validation of a 1,000-row file finishes in under 30 seconds and its commit in under 30 seconds at p95
  (set by: ROADMAP ST-07.1 C10).
- NFR-002: File limits 5 MiB, 50 MiB expanded, 5,000 data rows (set by: this spec's proposal from Pilot sizes, see
  Open Questions).
- NFR-003: A 10,000-row export finishes within 60 seconds at p95 (set by: this spec's proposal, see Open Questions).
- NFR-004: Retention: parsed rows and files gone within 24 hours of commit, cancel or expiry; export downloads stop
  at 24 hours and their files are gone within 24 hours after that (set by: this spec's proposal under data
  minimization, see Open Questions).
- NFR-005: 100% of importer tables have an isolation test (set by: 0002/R20).

## Templates

Workbook sheets and columns (`*` required). CSV files use the same headers, one kind per file. Identifier columns are
text. Each sheet's first row is the header; matching ignores case, spaces and `*`.

| Sheet     | Columns                                                                                                                                               |
| --------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Pegawai` | Nama Lengkap\*, Jenis Kelamin\*, NIK, NIP, NUPTK, Email, No. HP, Jabatan\*, Mulai Bertugas (default: today)                                           |
| `Rombel`  | Tahun Ajaran\* (2026/2027), Tingkat\* (grade level name or code), Nama Rombel\*, Wali Kelas (NIK, NIP, NUPTK or email), Kapasitas                     |
| `Siswa`   | Nama Lengkap\*, Jenis Kelamin\*, Tanggal Lahir\*, Tempat Lahir, NIS, NISN, NIK, Alamat, Rombel, Tanggal Masuk Rombel, Asal Sekolah, NPSN Asal Sekolah |
| `Wali`    | NIS Siswa or NISN Siswa (one required), Nama Wali\*, Hubungan\*, Wali Utama (Ya/Tidak), NIK Wali, No. HP Wali, Email Wali                             |

One `Wali` row is one guardian–student link; a guardian with three children has three rows. A student row with "Asal
Sekolah" is admitted as `transfer_in` (0007/FR-033).

### Duplicate rules (match keys)

| Kind        | Match key, in order (first present wins)                                                                        | Scope      |
| ----------- | --------------------------------------------------------------------------------------------------------------- | ---------- |
| Staff       | NIK, NIP, NUPTK, email                                                                                          | Foundation |
| Class group | school year name + normalized class group name                                                                  | Unit       |
| Student     | NISN, NIS; otherwise normalized name + birth date (warning, FR-013)                                             | Unit       |
| Guardian    | NIK; otherwise phone + normalized name; otherwise the student's existing guardian with the same normalized name | Foundation |
| Link        | student + guardian                                                                                              | Unit       |

A staff member found in the foundation but not assigned in the unit gets an assignment (`update`). A guardian row with
neither NIK nor phone gets the warning `guardian-unmatched` when it creates a new guardian. A matched student who is
not active is rejected with `student-read-only`.

### Row issue codes

Issues are `error` (blocks commit unless the row is excluded) or `warning` (needs acknowledgement). Messages are
Indonesian and never echo cell values.

| Code                   | Severity | Message (Indonesian)                                                       |
| ---------------------- | -------- | -------------------------------------------------------------------------- |
| `required`             | error    | Kolom ini wajib diisi.                                                     |
| `invalid-format`       | error    | Format tidak sesuai, contoh: … (per column, from the 0007 rules)           |
| `invalid-date`         | error    | Tanggal tidak dikenali, gunakan DD/MM/YYYY.                                |
| `invalid-choice`       | error    | Pilih salah satu: … (the allowed labels)                                   |
| `identifier-as-number` | error    | Ketik nomor ini sebagai teks agar angka 0 di depan tidak hilang.           |
| `formula-not-allowed`  | error    | Sel berisi rumus. Salin lalu tempel sebagai nilai.                         |
| `cell-too-long`        | error    | Isi sel terlalu panjang (maksimal 500 karakter).                           |
| `reference-not-found`  | error    | Data rujukan tidak ditemukan di file ini atau di Cendekia.                 |
| `duplicate-in-file`    | error    | Data yang sama muncul lebih dari sekali di file ini.                       |
| `multiple-primary`     | error    | Siswa ini punya lebih dari satu wali utama.                                |
| `student-read-only`    | error    | Siswa ini tidak aktif dan tidak bisa diubah.                               |
| `rule-violation`       | error    | The 0007 problem title for the failed rule (for example `duplicate-nisn`)  |
| `possible-duplicate`   | warning  | Mungkin siswa ini sudah terdaftar dengan nama dan tanggal lahir yang sama. |
| `guardian-unmatched`   | warning  | Wali tanpa NIK atau No. HP akan dicatat sebagai wali baru.                 |
| `class-change`         | warning  | Siswa akan dipindahkan dari rombel lamanya.                                |
| `unknown-column`       | warning  | Kolom ini tidak dikenal dan diabaikan.                                     |

## Contract

Base path `/api/v1/importer`; tenant operations (`X-Unit-ID`) except `getFoundationCompletenessReport`
(`X-Foundation-ID`, read-only). Imports check Core entitlement for writes; exports and reports do not.

### Operations (`importer`)

| Operation                         | Method and path                        | Permission                          | Idem.          | Success | Errors (codes)                                                                                                      | Covers                |
| --------------------------------- | -------------------------------------- | ----------------------------------- | -------------- | ------- | ------------------------------------------------------------------------------------------------------------------- | --------------------- |
| `listImportTemplates`             | `GET /templates`                       | `importer.template.read`            | —              | 200     | —                                                                                                                   | FR-001                |
| `downloadImportTemplate`          | `GET /templates/{templateKind}`        | `importer.template.read`            | —              | 200     | —                                                                                                                   | FR-001                |
| `createImport`                    | `POST /imports`                        | `importer.import.create`            | key            | 202     | `upload-invalid`, `file-too-large`, `too-many-rows`, `file-type-not-supported`, `file-unreadable`, `no-known-sheet` | FR-002–FR-005, FR-038 |
| `listImports`                     | `GET /imports`                         | `importer.import.read`              | —              | 200     | —                                                                                                                   | FR-016                |
| `getImport`                       | `GET /imports/{importId}`              | `importer.import.read`              | —              | 200     | —                                                                                                                   | FR-016, FR-021        |
| `listImportRows`                  | `GET /imports/{importId}/rows`         | `importer.import.read`              | —              | 200     | `import-purged`                                                                                                     | FR-006, FR-016        |
| `setImportRowExclusions`          | `POST /imports/{importId}/exclusions`  | `importer.import.create`            | If-Match       | 202     | `import-not-editable`                                                                                               | FR-017                |
| `commitImport`                    | `POST /imports/{importId}/commit`      | `importer.import.commit`            | key + If-Match | 202     | `import-not-ready`, `warnings-not-acknowledged`, `import-in-progress`, `import-expired`                             | FR-018–FR-020         |
| `cancelImport`                    | `POST /imports/{importId}/cancel`      | `importer.import.create`            | If-Match       | 200     | `import-not-editable`                                                                                               | FR-036                |
| `getImportErrorReport`            | `GET /imports/{importId}/error-report` | `importer.import.read`              | —              | 200     | `import-purged`, `audit-unavailable`                                                                                | FR-024                |
| `getCompletenessReport`           | `GET /completeness`                    | `importer.completeness.read`        | —              | 200     | —                                                                                                                   | FR-026, FR-027        |
| `getFoundationCompletenessReport` | `GET /foundation/completeness`         | `importer.completeness.read`        | —              | 200     | —                                                                                                                   | FR-026, FR-027        |
| `listExportSources`               | `GET /export-sources`                  | `importer.export.read`              | —              | 200     | —                                                                                                                   | FR-028                |
| `createExport`                    | `POST /exports`                        | `importer.export.create` + source's | key            | 202     | `export-source-unknown`, `export-filter-invalid`, `export-limit-reached`                                            | FR-028, FR-031        |
| `listExports`                     | `GET /exports`                         | `importer.export.read`              | —              | 200     | —                                                                                                                   | FR-033, UX-004        |
| `getExport`                       | `GET /exports/{exportId}`              | `importer.export.read`              | —              | 200     | `audit-unavailable`                                                                                                 | FR-028, FR-032        |
| `getImporterJob`                  | `GET /jobs/{jobId}`                    | `importer.import.read`              | —              | 200     | —                                                                                                                   | FR-021                |

Notes: `downloadImportTemplate` returns the file directly (`Accept` the Excel or CSV media type; `templateKind` is
`workbook`, `staff`, `class_groups`, `students` or `guardians`; CSV is refused for `workbook` with 406). 202 responses
carry the `Import` or `Export` with its `jobId` and `Location: /api/v1/importer/jobs/{jobId}`. `getImporterJob` also
accepts `importer.export.read` for export jobs, and a user sees only their own jobs and exports. Orders (ending with
`id`): imports and exports `createdAt` desc; rows `sheet` (Pegawai, Rombel, Siswa, Wali), issues first, `rowNumber`;
templates and sources fixed (default limit 50). Filters: `listImports?status`; `listImportRows?sheet&outcome` where
outcome is `error`, `warning`, `create`, `update`, `unchanged` or `excluded`; `listExports?status`.

Permission seed for 0005:

This table mirrors the 0005 matrix, which wins a conflict (ADR 0020 Precedence).

| Role               | Permissions                                                                                                                                                                                          |
| ------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `operator`         | every Pilot `importer.*` permission above                                                                                                                                                            |
| `principal`        | `importer.import.read`, `importer.completeness.read`, `importer.export.create`, `importer.export.read`                                                                                               |
| `treasurer`        | `importer.export.create`, `importer.export.read` (each source still checks its own list permission and relation)                                                                                     |
| `homeroom_teacher` | `importer.export.create`, `importer.export.read` with the class relation                                                                                                                             |
| `teller`           | none                                                                                                                                                                                                 |
| `foundation_board` | `importer.completeness.read`; no export, because a read-only membership cannot create the export record (OQ-3)                                                                                       |
| `console_staff`    | `importer.template.read` and `importer.import.read` under a support grant, `importer.import.create` and `importer.import.commit` under a write grant; completeness through the 0016 console contract |

### Schemas

Every list returns `{ items: [T] (maxItems 200), nextCursor?: string (maxLength 200) }` named `TPage`; request
objects have `additionalProperties: false`. `Id`, `Version`, `Date`, `Instant` and `MatchToken` are as in 0007.

```yaml
components:
  schemas:
    ImportKind: { type: string, enum: [workbook, staff, class_groups, students, guardians] }
    ImportStatus:
      type: string
      enum: [validating, ready, has_errors, committing, committed, cancelled, expired, failed]
    Sheet: { type: string, enum: [staff, class_groups, students, guardians] }
    ImportTemplate:
      type: object
      required: [kind, fileName, formats, version]
      properties:
        kind: { $ref: "#/components/schemas/ImportKind" }
        fileName: { type: string, maxLength: 100, example: "templat-data-sekolah.xlsx" }
        formats: { type: array, maxItems: 2, items: { type: string, enum: [xlsx, csv] } }
        version: { type: integer, format: int32, minimum: 1 }
    ImportProvenance:
      type: object
      additionalProperties: false
      required: [origin, sourceUnit, extractedOn, templateRevision]
      properties:
        origin: { type: string, enum: [school_workbook, dapodik, emis] }
        sourceUnit:
          type: object
          required: [namespace, identifier]
          properties:
            namespace: { type: string, enum: [npsn, nsm, local_unit] }
            identifier: { type: string, minLength: 1, maxLength: 40 }
        extractedOn: { type: string, format: date }
        templateRevision: { type: string, maxLength: 20, pattern: "^[A-Za-z0-9._-]+$" }
    CreateImportRequest:
      type: object
      required: [uploadId, kind, source, provenance]
      properties:
        uploadId: { $ref: "#/components/schemas/Id" }
        kind: { $ref: "#/components/schemas/ImportKind" } # workbook for .xlsx with several sheets
        provenance: { $ref: "#/components/schemas/ImportProvenance" }
        source: { type: string, enum: [client_submission, correction] }
        semesterId: { $ref: "#/components/schemas/Id" } # default: current semester
    SheetCounts:
      type: object
      required: [sheet, create, update, unchanged, error, warning, excluded]
      properties:
        sheet: { $ref: "#/components/schemas/Sheet" }
        create: { type: integer, format: int32, minimum: 0 }
        update: { type: integer, format: int32, minimum: 0 }
        unchanged: { type: integer, format: int32, minimum: 0 }
        error: { type: integer, format: int32, minimum: 0 } # rows with at least one error
        warning: { type: integer, format: int32, minimum: 0 }
        excluded: { type: integer, format: int32, minimum: 0 }
    ImportIssue:
      type: object
      required: [code, severity, message]
      properties:
        code: { type: string, pattern: "^[a-z-]{2,40}$" }
        severity: { type: string, enum: [error, warning] }
        column: { type: string, maxLength: 60 } # header as written; absent for import-level issues
        message: { type: string, maxLength: 300 }
    Import:
      type: object
      required:
        [
          id,
          fileName,
          kind,
          source,
          provenance,
          status,
          counts,
          issues,
          warningsCount,
          createdAt,
          expiresAt,
          version,
        ]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        fileName: { type: string, maxLength: 200, pattern: '^[^\x00-\x1f\x7f/\\]+$' }
        kind: { $ref: "#/components/schemas/ImportKind" }
        provenance: { $ref: "#/components/schemas/ImportProvenance" }
        source: { type: string, enum: [client_submission, correction] }
        semesterId: { $ref: "#/components/schemas/Id" }
        status: { $ref: "#/components/schemas/ImportStatus" }
        jobId: { $ref: "#/components/schemas/Id" } # current or last job
        counts: { type: array, maxItems: 4, items: { $ref: "#/components/schemas/SheetCounts" } }
        issues: { type: array, maxItems: 20, items: { $ref: "#/components/schemas/ImportIssue" } } # import-level
        warningsCount: { type: integer, format: int32, minimum: 0 }
        previewDigest: { type: string, pattern: "^[0-9a-f]{64}$" } # present when ready or has_errors
        committedAt: { $ref: "#/components/schemas/Instant" }
        createdAt: { $ref: "#/components/schemas/Instant" }
        expiresAt: { $ref: "#/components/schemas/Instant" }
        version: { $ref: "#/components/schemas/Version" }
    ImportRow:
      type: object
      required: [sheet, rowNumber, action, excluded, issues, display]
      properties:
        sheet: { $ref: "#/components/schemas/Sheet" }
        rowNumber: { type: integer, format: int32, minimum: 2, maximum: 5001 } # spreadsheet row
        action: { type: string, enum: [create, update, unchanged, reject] }
        excluded: { type: boolean }
        recordId: { $ref: "#/components/schemas/Id" } # matched or created record
        changedFields: { type: array, maxItems: 20, items: { type: string, maxLength: 40 } }
        issues: { type: array, maxItems: 30, items: { $ref: "#/components/schemas/ImportIssue" } }
        display: # what the operator needs to recognise the row; identifiers masked except NIS
          type: object
          additionalProperties: { type: string, maxLength: 150 }
          maxProperties: 6
    RowRef:
      type: object
      required: [sheet, rowNumber]
      properties:
        sheet: { $ref: "#/components/schemas/Sheet" }
        rowNumber: { type: integer, format: int32, minimum: 2, maximum: 5001 }
    SetExclusionsRequest:
      type: object
      required: [rows, excluded]
      properties:
        rows:
          {
            type: array,
            minItems: 1,
            maxItems: 5000,
            items: { $ref: "#/components/schemas/RowRef" },
          }
        excluded: { type: boolean }
    CommitImportRequest:
      type: object
      required: [previewDigest, acknowledgeWarnings]
      properties:
        previewDigest: { type: string, pattern: "^[0-9a-f]{64}$" }
        acknowledgeWarnings: { type: boolean }
    FileLink:
      type: object
      required: [url, expiresAt]
      properties:
        url: { type: string, format: uri, maxLength: 2048 }
        expiresAt: { $ref: "#/components/schemas/Instant" }
    Job:
      type: object
      required: [id, kind, status, progress, createdAt]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        kind: { type: string, enum: [import_validate, import_commit, export] }
        status: { type: string, enum: [queued, running, succeeded, failed] }
        progress: { type: integer, format: int32, minimum: 0, maximum: 100 }
        importId: { $ref: "#/components/schemas/Id" }
        exportId: { $ref: "#/components/schemas/Id" }
        errorCode: { type: string, pattern: "^[a-z-]{2,40}$" } # when failed
        resultUrl: { type: string, format: uri, maxLength: 2048 } # export only, valid 15 minutes
        createdAt: { $ref: "#/components/schemas/Instant" }
        finishedAt: { $ref: "#/components/schemas/Instant" }
    KindCompleteness:
      type: object
      required: [kind, submitted, recorded, percentTenths, excludedByReason]
      properties:
        kind: { $ref: "#/components/schemas/Sheet" }
        submitted: { type: integer, format: int32, minimum: 0 }
        recorded: { type: integer, format: int32, minimum: 0 }
        percentTenths: { type: integer, format: int32, minimum: 0, maximum: 1000 } # 957 = 95.7%, rounded down
        excludedByReason:
          type: array
          maxItems: 20
          items:
            type: object
            required: [code, count]
            properties:
              code: { type: string, pattern: "^[a-z-]{2,40}$" }
              count: { type: integer, format: int32, minimum: 1 }
    CompletenessReport:
      type: object
      required:
        [unitId, generatedAt, kinds, studentAndClassPercentTenths, activationThresholdMet, fields]
      properties:
        unitId: { $ref: "#/components/schemas/Id" }
        generatedAt: { $ref: "#/components/schemas/Instant" }
        kinds:
          { type: array, maxItems: 4, items: { $ref: "#/components/schemas/KindCompleteness" } }
        studentAndClassPercentTenths: { type: integer, format: int32, minimum: 0, maximum: 1000 }
        activationThresholdMet: { type: boolean } # studentAndClassPercentTenths >= 950
        fields:
          type: object
          required:
            [
              activeStudents,
              withNisn,
              placedThisSemester,
              withGuardian,
              withPrimaryGuardian,
              guardians,
              guardiansWithContact,
              classGroups,
              classGroupsWithHomeroom,
            ]
          properties: # each an int32 count, minimum 0
            activeStudents: { type: integer, format: int32, minimum: 0 }
            withNisn: { type: integer, format: int32, minimum: 0 }
            placedThisSemester: { type: integer, format: int32, minimum: 0 }
            withGuardian: { type: integer, format: int32, minimum: 0 }
            withPrimaryGuardian: { type: integer, format: int32, minimum: 0 }
            guardians: { type: integer, format: int32, minimum: 0 }
            guardiansWithContact: { type: integer, format: int32, minimum: 0 }
            classGroups: { type: integer, format: int32, minimum: 0 }
            classGroupsWithHomeroom: { type: integer, format: int32, minimum: 0 }
    FoundationCompletenessReport:
      type: object
      required: [foundationId, units, studentAndClassPercentTenths, activationThresholdMet]
      properties:
        foundationId: { $ref: "#/components/schemas/Id" }
        units:
          { type: array, maxItems: 50, items: { $ref: "#/components/schemas/CompletenessReport" } }
        studentAndClassPercentTenths: { type: integer, format: int32, minimum: 0, maximum: 1000 }
        activationThresholdMet: { type: boolean }
    ExportSource:
      type: object
      required: [name, title, filters, formats]
      properties:
        name: { type: string, pattern: '^[a-z]+\.[a-z_]+$', example: "people.students" }
        title: { type: string, maxLength: 100, example: "Daftar siswa" }
        filters: { type: array, maxItems: 20, items: { type: string, pattern: "^[a-zA-Z]{1,40}$" } }
        formats: { type: array, maxItems: 2, items: { type: string, enum: [csv, xlsx] } }
    CreateExportRequest:
      type: object
      required: [source, format]
      properties:
        source: { type: string, pattern: '^[a-z]+\.[a-z_]+$' }
        format: { type: string, enum: [csv, xlsx] }
        csvDelimiter: { type: string, enum: [comma, semicolon], default: comma }
        filters: # the list operation's query parameters, validated by the source
          type: object
          maxProperties: 20
          additionalProperties: { type: string, maxLength: 100, pattern: '^[^\x00-\x1f\x7f]*$' }
    Export:
      type: object
      required: [id, source, format, status, createdAt]
      properties:
        id: { $ref: "#/components/schemas/Id" }
        source: { type: string, maxLength: 60 }
        format: { type: string, enum: [csv, xlsx] }
        status: { type: string, enum: [queued, running, succeeded, failed, expired] }
        jobId: { $ref: "#/components/schemas/Id" }
        rowCount: { type: integer, format: int32, minimum: 0, maximum: 50000 }
        errorCode: { type: string, pattern: "^[a-z-]{2,40}$" }
        resultUrl: { type: string, format: uri, maxLength: 2048 } # in getExport when succeeded, fresh 15-minute link
        createdAt: { $ref: "#/components/schemas/Instant" }
        expiresAt: { $ref: "#/components/schemas/Instant" }
```

Responses: `listImportTemplates` `ImportTemplatePage`; `createImport`, `getImport`, `setImportRowExclusions`,
`commitImport`, `cancelImport` `Import`; `listImportRows` `ImportRowPage`; `getImportErrorReport?format=xlsx|csv`
`FileLink`; completeness operations their reports; `listExportSources` `ExportSourcePage`; export operations `Export`;
`getImporterJob` `Job`.

### Errors

| Code                        | Status | Title (shown to users)                                | When                              |
| --------------------------- | ------ | ----------------------------------------------------- | --------------------------------- |
| `upload-invalid`            | 422    | File unggahan tidak ditemukan atau sudah kedaluwarsa  | FR-005                            |
| `file-too-large`            | 422    | File terlalu besar (maksimal 5 MB)                    | FR-003                            |
| `too-many-rows`             | 422    | File berisi lebih dari 5.000 baris data               | FR-003                            |
| `file-type-not-supported`   | 422    | Gunakan file .xlsx atau .csv                          | FR-004                            |
| `file-unreadable`           | 422    | File tidak bisa dibaca                                | FR-004                            |
| `no-known-sheet`            | 422    | Lembar atau judul kolom templat tidak ditemukan       | FR-004                            |
| `import-not-ready`          | 409    | Perbaiki semua kesalahan sebelum menyimpan            | FR-020                            |
| `warnings-not-acknowledged` | 422    | Centang konfirmasi peringatan terlebih dahulu         | FR-020                            |
| `import-in-progress`        | 409    | Impor lain sedang disimpan, tunggu sampai selesai     | FR-020                            |
| `import-expired`            | 409    | Impor ini sudah kedaluwarsa, unggah ulang file        | FR-020, FR-036                    |
| `import-not-editable`       | 409    | Impor ini tidak bisa diubah lagi                      | exclusions or cancel after commit |
| `import-purged`             | 410    | Rincian impor ini sudah dihapus                       | FR-036                            |
| `preview-stale`             | 409    | Data berubah sejak diperiksa, periksa ulang hasilnya  | FR-019 (job `errorCode`)          |
| `student-quota-exceeded`    | 422    | Kuota siswa yayasan akan terlampaui                   | FR-015 (import issue)             |
| `export-source-unknown`     | 422    | Daftar ini tidak bisa diekspor                        | `createExport`                    |
| `export-filter-invalid`     | 422    | Filter ekspor tidak valid                             | `createExport`                    |
| `export-limit-reached`      | 409    | Tunggu ekspor sebelumnya selesai                      | FR-031                            |
| `export-too-large`          | 422    | Data terlalu banyak untuk satu file, persempit filter | FR-031 (job `errorCode`)          |
| `audit-unavailable`         | 503    | Data belum bisa ditampilkan, coba lagi                | FR-024, FR-032                    |

### Events

| Event                       | Published when  | Payload             | Consumers                                                        |
| --------------------------- | --------------- | ------------------- | ---------------------------------------------------------------- |
| `importer.import_committed` | FR-022          | `ImportCommittedV1` | none in the Pilot. 0016 reads completeness through the contract. |
| `importer.export_completed` | Export succeeds | `ExportCompletedV1` | notify (0015: in-app "Ekspor siap diunduh")                      |

Records created by an import publish 0007's events (`people.student_created` with admission `import`, and so on).

```yaml
components:
  schemas:
    ImportCommittedV1:
      required: [import_id, unit_id, kind, source, created, updated, unchanged, excluded]
      properties:
        import_id: { type: string, format: uuid }
        unit_id: { type: string, format: uuid }
        kind: { type: string, enum: [workbook, staff, class_groups, students, guardians] }
        source: { type: string, enum: [client_submission, correction] }
        created: { type: integer, format: int32, minimum: 0 }
        updated: { type: integer, format: int32, minimum: 0 }
        unchanged: { type: integer, format: int32, minimum: 0 }
        excluded: { type: integer, format: int32, minimum: 0 }
    ExportCompletedV1:
      required: [export_id, unit_id, subject, source, row_count]
      properties:
        export_id: { type: string, format: uuid }
        unit_id: { type: string, format: uuid }
        subject: { type: string, maxLength: 100 }
        source: { type: string, maxLength: 60 }
        row_count: { type: integer, format: int32, minimum: 0 }
```

### Module contracts

`importer` adds:

```go
type Completeness struct {
	StudentsSubmitted, StudentsRecorded       int32
	ClassGroupsSubmitted, ClassGroupsRecorded int32
}

type Service interface {
	// Completeness returns counts only, for one accessible unit including from console scope.
	Completeness(ctx context.Context, unit org.UnitID) (Completeness, error)
}
```

Export sources are registered by their owning modules through a small kernel interface, so the importer depends on
no module for exports and no module depends on the importer:

```go
// kernel/export
type Column struct {
	Key, Header string // Header in Indonesian
	Kind        string // text | number | money | date | phone | nik
}
type Source interface {
	Name() string        // "people.students"
	Title() string       // "Daftar siswa"
	Permission() string  // the list operation's permission; relation applied inside Rows
	Filters() []string   // the list operation's query parameter names
	Columns() []Column
	Rows(ctx context.Context, filters map[string]string, yield func(row []any) error) error // in the caller's scope, list order
}
```

Pilot sources: `people.students`, `people.guardians`, `people.staff`, `roster.class_groups`, `roster.enrolments`;
finance lists register theirs in 0014. Consumed: the `people` and `roster` import and completeness functions of 0007
(`ImportStaff`, `ImportClassGroups`, `ImportStudents`, `ImportPlacements`, `ImportGuardians`, `CompletenessCounts`,
`PlacementCompleteness`); `document` uploads (purpose `importer.import`, 5 MiB, `.xlsx` and `.csv` media types, bound
to subject and unit) and object storage for results (0004); `access.Can`; `audit.Record`, `audit.RecordRead`;
`entitlement.Check`; `org.UnitsOfFoundation`; the job queue.

### Later-release module contracts

These contracts are later releases and are not part of Pilot approval.

Each declaration applies starting with the indicated release and remains subject to that release’s activation and scope checks.

#### Release v0.3.0, for 0020

**Bank statement parsing and evidence.** `StartBankStatementImport(ctx context.Context, tx pgx.Tx, in BankStatementInput) (value.ID, error)`,
`BankStatementImport(ctx context.Context, id value.ID) (BankStatementProgress, error)`, and
`BankStatementCredits(ctx context.Context, id value.ID, cursor string, limit int32) (BankStatementCreditPage, error)`.
Input carries the scoped bank account and approved format IDs plus `document.StoredFile`. The result contains
progress and row counts, and the immutable completed page gives evidence ID, school bank ID, canonical bank
transaction identity, booked day, credit/debit direction and integer amount. The parser validates a complete
file before publishing rows. Raw descriptions stay in the importer's restricted archive.

#### Release v0.3.0, for 0021

**Exit snapshot and disposition registry.** `WithExitSnapshot(ctx context.Context, scope ExitReadScope, fn func(context.Context, pgx.Tx) error) error`.
`ExitReadScope` carries the grant ID, unit, cutoff and snapshot token resolved by the job. This scopes the
unchanged `Source.Rows` method and gives owner sources the same read-only snapshot. Define
`ExitDisposition.Apply(ctx context.Context, instruction DispositionInstruction) (DispositionEvidence, error)`
as the registered owner port for either lawful retention transfer or destruction. The instruction binds unit,
verified plan revision, immutable class and cohort, operation ID, legal basis and target custody. Evidence gives
covered copy locations, hashes, result, verification date and residual copies. Repeating the same operation
returns the same verified evidence or its pending status.

#### Release v0.4.0, for 0027

**Import commit task source.**

```go
PendingTasks(ctx context.Context, after *TaskKey, limit int32) ([]PendingTask, error)
ObserveTask(ctx context.Context, tx pgx.Tx, key TaskKey, lock bool) (*PendingTask, error)
CanActOnTask(ctx context.Context, tx pgx.Tx, key TaskKey, staffID value.ID) (bool, error)
TaskActors(ctx context.Context, tx pgx.Tx, key TaskKey, after value.ID, limit int32) ([]value.ID, error)
```

Register `import_commit` for ready, unexpired previews. Use the preview revision as the generation and expiry as the deadline. Lock readiness and recheck the current import commit permission for assignment. Implement the exact 0027 provider interface and register at composition using the `kernel/discovery` types defined in 0027.

## Data

Tables in schema `importer`, each with `unit_id uuid NOT NULL DEFAULT tenancy.current_unit()`, `ENABLE` and `FORCE ROW
LEVEL SECURITY`, the ADR 0006 tenant policy and a grant to `cendekia_app`; plus `idempotency` and `outbox`.

```sql
CREATE TABLE import (id uuid PRIMARY KEY, unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
  file_name text NOT NULL CHECK (length(file_name) BETWEEN 1 AND 200), object_key text,   -- NULL once deleted
  kind text NOT NULL CHECK (kind IN ('workbook','staff','class_groups','students','guardians')),
  source text NOT NULL CHECK (source IN ('client_submission','correction')), semester_id uuid,
  origin text NOT NULL CHECK (origin IN ('school_workbook','dapodik','emis')),
  source_unit_namespace text NOT NULL CHECK (source_unit_namespace IN ('npsn','nsm','local_unit')),
  source_unit_identifier text NOT NULL,
  extracted_on date NOT NULL, template_revision text NOT NULL,
  status text NOT NULL CHECK (status IN ('validating','ready','has_errors','committing','committed','cancelled','expired','failed')),
  counts jsonb NOT NULL DEFAULT '[]', issues jsonb NOT NULL DEFAULT '[]', warnings_count int NOT NULL DEFAULT 0,
  preview_digest text CHECK (preview_digest ~ '^[0-9a-f]{64}$'), created_by text NOT NULL,
  committed_at timestamptz, purged_at timestamptz, expires_at timestamptz NOT NULL,
  version int NOT NULL DEFAULT 1, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now());
CREATE UNIQUE INDEX import_one_committing ON import (unit_id) WHERE status = 'committing';     -- FR-020

-- Staging rows: personal data, deleted by the purge job (FR-036). SELECT, INSERT, UPDATE, DELETE.
CREATE TABLE import_row (id uuid PRIMARY KEY, unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
  import_id uuid NOT NULL REFERENCES import (id), sheet text NOT NULL, row_number int NOT NULL CHECK (row_number BETWEEN 2 AND 5001),
  cells jsonb NOT NULL,            -- normalized values by column
  display jsonb NOT NULL,          -- masked summary for the preview
  action text CHECK (action IN ('create','update','unchanged','reject')), changed_fields text[],
  issues jsonb NOT NULL DEFAULT '[]', excluded boolean NOT NULL DEFAULT false, record_id uuid,
  UNIQUE (import_id, sheet, row_number));

-- Completeness keys (FR-025): digests only, kept with the unit's data. Append-only: SELECT, INSERT.
CREATE TABLE import_key (id uuid PRIMARY KEY, unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
  import_id uuid NOT NULL REFERENCES import (id), kind text NOT NULL, key_digest bytea NOT NULL,
  source text NOT NULL, recorded boolean NOT NULL, excluded_code text, created_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX import_key_lookup ON import_key (unit_id, kind, key_digest);

CREATE TABLE export (id uuid PRIMARY KEY, unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
  subject text NOT NULL, source text NOT NULL, format text NOT NULL CHECK (format IN ('csv','xlsx')),
  csv_delimiter text CHECK (csv_delimiter IN ('comma','semicolon')), filters jsonb NOT NULL DEFAULT '{}',
  status text NOT NULL CHECK (status IN ('queued','running','succeeded','failed','expired')),
  row_count int CHECK (row_count BETWEEN 0 AND 50000), object_key text, error_code text,
  expires_at timestamptz, version int NOT NULL DEFAULT 1, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX export_subject_idx ON export (unit_id, subject, created_at DESC);

CREATE TABLE job (id uuid PRIMARY KEY, unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
  kind text NOT NULL CHECK (kind IN ('import_validate','import_commit','export')),
  status text NOT NULL CHECK (status IN ('queued','running','succeeded','failed')),
  progress smallint NOT NULL DEFAULT 0 CHECK (progress BETWEEN 0 AND 100), import_id uuid REFERENCES import (id),
  export_id uuid REFERENCES export (id), subject text NOT NULL, error_code text,
  created_at timestamptz NOT NULL DEFAULT now(), finished_at timestamptz,
  CHECK ((import_id IS NULL) <> (export_id IS NULL)));
```

Grants: `SELECT, INSERT, UPDATE` on `import`, `export`, `job`; `SELECT, INSERT, UPDATE, DELETE` on `import_row`;
`SELECT, INSERT` on `import_key`, `idempotency`, `outbox`. Key digests are HMAC-SHA-256 of the normalized match key
under the server key `IMPORTER_DIGEST_KEY` from the secret store. Files live in object storage under the unit's
prefix, encrypted at rest. Each table has its isolation test; new tables only.

Validate source unit by namespace under 0004. NPSN is eight uppercase letters or digits, NSM twelve digits, and
`local_unit` is the current source unit’s Cendekia ID when no registry number applies. Provenance cannot change
target tenant scope or grant any cross-unit lookup. Require a known template revision and an extraction date no
later than today. Dapodik and EMIS are provenance labels for an operator-prepared workbook, not external connectors.
Preserve leading zeroes and apply 0007’s pending review rules before using a personal identifier for any match. Upon file purge, clear original workbook labels, object references and staged contents. Use a generic display filename for the historical job. The
Pilot workbook excludes NKK. Never accept an unverified incoming NISN or NIK as an identity match.

Use the complete module-local storage layouts in [0001 Data](0001-student-savings.md#data) for the outbox and replay table.

## Behaviour

### Import

```mermaid
stateDiagram-v2
  [*] --> validating: createImport
  validating --> ready: no errors
  validating --> has_errors: errors
  validating --> failed: file-level problem
  ready --> validating: exclusions changed
  has_errors --> validating: exclusions changed
  ready --> committing: commitImport
  committing --> committed: applied
  committing --> ready: preview-stale (no errors)
  committing --> has_errors: preview-stale (errors)
  ready --> cancelled: cancelImport
  has_errors --> cancelled: cancelImport
  ready --> expired: 7 days
  has_errors --> expired: 7 days
```

Validation job: read the file through a streaming reader that refuses external entities and stops at the expanded
size limit, parse each sheet into `import_row`, delete the stored file, open one tenant transaction, call the
`people` and `roster` import functions in commit order with the included rows, store outcomes, compute the preview
digest (SHA-256 over sheet, row, action, record ID and issue codes in order), then roll back. Commit job: take the
unit's commit slot (`import_one_committing`), run the same calls in one transaction with a 120-second limit,
compare the digest, write the audit entry, the `import_key` rows and the event, commit, then release the slot. A
worker crash leaves the transaction uncommitted and the job is retried once from the start; the slot is freed when
the job ends.

### Jobs

| Job                 | Schedule (Asia/Jakarta)                | Does                                                                                                                                                                               |
| ------------------- | -------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `importer.validate` | On demand                              | Validation job                                                                                                                                                                     |
| `importer.commit`   | On demand                              | Commit job                                                                                                                                                                         |
| `importer.export`   | On demand                              | Streams the source into a file, records the read, publishes the event                                                                                                              |
| `importer.purge`    | Step of 0002's `reconcile` job (00:30) | Deletes parsed rows and files of imports committed, cancelled or expired; stores `expired` on imports past `expires_at`; deletes export files older than 24 h and stores `expired` |

Expiry of imports and exports is also checked on read, so a download or commit after expiry is refused whether or
not the step has run.

## Threat model

Assets: children's and guardians' personal data inside uploaded files, staging rows and export files; the integrity of
`people` and `roster` records; the completeness figure that triggers activation.

Actors: operator, other school roles exporting lists, an attacker with a stolen session, a crafted file from anyone
who can upload, Cendekia console staff.

| Abuse case                                                        | Control                                                                                                                                                                      |
| ----------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Exported cell runs a formula on a staff laptop                    | Apostrophe prefix on dangerous leading characters, typed cells, no formulas written (FR-029, BR-005)                                                                         |
| Crafted workbook exhausts memory (compression bomb, huge strings) | 5 MiB file, 50 MiB expanded, 5,000 rows, 500 characters per cell, streaming parse (FR-003)                                                                                   |
| Workbook with external entities or macros                         | External entities refused; `.xlsm` and `.xls` refused; formulas never evaluated (FR-004, FR-009)                                                                             |
| Re-import silently overwrites good data                           | Preview shows changed fields; blanks never erase (FR-011); each change audited old → new (0007/FR-058)                                                                       |
| Half-applied import after a dropped connection or crash           | One transaction; server-side job; digest check (BR-002, FR-019, FR-021)                                                                                                      |
| Import references another unit's students                         | References resolve within the unit only (BR-004); RLS                                                                                                                        |
| Using another person's upload                                     | Upload bound to subject, unit and purpose (FR-005)                                                                                                                           |
| Bulk exfiltration through exports by a stolen session             | Source permission and relation, 3 concurrent exports, 50,000 rows, every export logged with row count, links valid 15 minutes, files gone after 24 h (FR-028, FR-031–FR-033) |
| Export after a role is removed                                    | Permission re-checked when the job runs (FR-034)                                                                                                                             |
| NIK spread through exports                                        | NIK always masked in exports (FR-035)                                                                                                                                        |
| Staging data lingers                                              | Purge within 24 hours of the final state; 7-day expiry (FR-036)                                                                                                              |
| Inflated completeness to pass activation                          | Counted only from committed client submissions by match key; corrections cannot add submitted rows (FR-026)                                                                  |

## Acceptance Criteria

### AC-001: C1 happy path: download the workbook template

Covers: FR-001
Given the MTs has grade levels 7–9, when the operator downloads `workbook`, then the file has sheets Petunjuk,
Pegawai, Rombel, Siswa and Wali, identifier columns formatted as text, and the Tingkat dropdown lists 7, 8 and 9.

### AC-002: C1 happy path: import, preview and commit

Covers: FR-002, FR-006, FR-016, FR-018, UX-001, UX-002
Given a filled workbook with 10 staff, 4 class groups, 120 students and 180 guardian rows, when the operator uploads it
as `client_submission`, then the job reaches `ready` with counts per sheet and no row in `people` or `roster` exists;
when they commit with the digest, then the import is `committed` and every record exists with its placement and links.

### AC-003: C2 validation: file limits

Covers: FR-003, NFR-002
Given an operator, when they upload a 6 MiB file, a workbook expanding beyond 50 MiB, a file with 5,001 data rows, or a
cell of 501 characters, then they get `file-too-large`, `file-too-large`, `too-many-rows`, or a row error
`cell-too-long`.

### AC-004: C2 validation: unsupported and unreadable files

Covers: FR-004
Given an operator, when they upload `.xls`, `.xlsm`, a renamed image, or a workbook without known sheets, then they
get `file-type-not-supported`, `file-type-not-supported`, `file-unreadable` or `no-known-sheet`.

### AC-005: C4 tenancy: uploads are bound to their owner

Covers: FR-005, BR-004
Given an upload made by an MI operator, when an MTs operator or another MI operator creates an import with its ID,
then the response is 422 `upload-invalid`.

### AC-006: C5 concurrency: preview equals commit and writes nothing

Covers: FR-006, BR-001, BR-003
Given a validated import, when the people and roster tables are queried before commit, then they hold none of its
rows; and the commit's outcomes match the preview row for row.

### AC-007: C2 validation: Indonesian dates and labels

Covers: FR-007, FR-008
Given rows with dates "12/01/2015", "12-01-2015", "2015-01-12", "12 Januari 2015", "12 Jan 2015" and a spreadsheet date, and genders "l" and "Perempuan", when validated, then all parse to 2015-01-12 and the right gender; when a row has "01/13/2015" or "Pria", then it gets `invalid-date` or `invalid-choice`.

### AC-008: C2 validation: identifiers as numbers and formulas

Covers: FR-009
Given a NISN typed as a number cell and a name cell holding `=A1&B1`, when validated, then those rows get
`identifier-as-number` and `formula-not-allowed` and no formula is evaluated.

### AC-009: C2 validation: references within the file and the unit

Covers: FR-010
Given a Siswa row with Rombel "7C" that is neither in the file nor in the unit, and a Wali row whose NIS belongs to a
student of another unit, when validated, then both get `reference-not-found`.

### AC-010: C5 retries: importing the same file again updates

Covers: FR-011, NFR-001
Given a committed workbook, when the same file is imported again with two students' addresses changed and one
student's NISN cell left blank, then the preview shows 2 `update` with `changedFields` [address], the rest
`unchanged`, the blank NISN keeps its stored value, and the commit creates no new record.

### AC-011: C2 validation: duplicates inside the file

Covers: FR-012
Given two Siswa rows with NISN 0161234567, when validated, then both get `duplicate-in-file`.

### AC-012: C2 validation: possible duplicate warning needs acknowledgement

Covers: FR-013, FR-020, UX-003
Given a row without NISN or NIS whose name and birth date match an existing student, when committing without
`acknowledgeWarnings`, then 422 `warnings-not-acknowledged`; with it ticked, then the commit creates the student.

### AC-013: C2 validation: one primary guardian

Covers: FR-014
Given two Wali rows for one student both "Ya" in Wali Utama, when validated, then both get `multiple-primary`.

### AC-014: C6 limits: student cap blocks the import (Release v0.3.0)

Covers: FR-015
Given 990 active students and a cap of 1,000, when a file creating 20 students is validated, then the import has the
issue `student-quota-exceeded`, status `has_errors`, and commit is refused with `import-not-ready`.

### AC-015: C1 happy path: excluding rows re-validates dependents

Covers: FR-017
Given a student row with an error and two Wali rows for that student, when the operator excludes the student row,
then a validation job runs and the two Wali rows show `reference-not-found` until they are excluded too.

### AC-016: C5 concurrency: stale preview rolls back

Covers: FR-019, BR-002
Given a `ready` import, when another operator creates a student with the same NISN as an import row before commit,
then the commit job fails with `preview-stale`, nothing from the import is saved, and the import is `has_errors` with
that row rejected.

### AC-017: C5 concurrency: one commit per unit

Covers: FR-020
Given import A is committing, when the operator commits import B of the same unit, then 409 `import-in-progress`;
given an expired import, when committed, then 409 `import-expired`; given `has_errors`, then 409 `import-not-ready`.

### AC-018: C10 weak network: dropped connection

Covers: FR-021
Given a commit job running, when the browser loses its connection and reloads, then the wizard shows the job's
progress and the final state (`committed` or rolled back) with no partial data.

### AC-019: C7 audit: the import is audited and announced

Covers: FR-022
Given a committed import, when the audit log is read, then one entry holds file name, kind, source and counts per
action next to the per-record entries, and one `importer.import_committed` is published.

### AC-020: C1 happy path: placement from the student sheet

Covers: FR-023
Given semester 2 starts 2027-01-04, when a new student row has Rombel "7A" and no date, then the student is placed in
"7A" from 2027-01-04; when an enrolled student's row names "7B", then the row warns `class-change` and the commit
moves them from the commit date.

### AC-021: C11 reports: error report in Indonesian

Covers: FR-024
Given an import with 3 issues, when the operator downloads the report as Excel, then it lists Lembar, Baris, Kolom,
Kode and Pesan in Indonesian with only necessary affected cells and masked identifiers, the link expires after 15 minutes, and a sensitive read
is recorded; when the audit write fails, then 503 `audit-unavailable`.

### AC-022: C11 reports: completeness reaches the activation line

Covers: FR-025, FR-026, UX-005
Given a committed client submission of 400 students and 12 class groups with 15 student rows excluded, when the
report opens, then students show 385 of 400 (962), class groups 12 of 12 (1000), the combined figure 963, the
threshold met, and the excluded rows by reason; given a later correction import recording 10 of the excluded keys,
when the report opens again, then students show 395 of 400.

### AC-023: C11 reports: field completeness

Covers: FR-027
Given 400 active students of whom 380 have NISN, 398 are placed, 390 have a guardian and 385 a primary guardian, when
the report opens, then those counts appear with the guardian contact and homeroom counts.

### AC-024: C4 tenancy: foundation completeness lists only its units

Covers: FR-026
Given a board member of foundation F, when they call `getFoundationCompletenessReport` with F, then the report lists
F's three units; with another foundation's ID, then 403 `no-membership`.

### AC-025: C1 happy path: export a filtered list

Covers: FR-028, UX-004
Given 120 active MTs students, when the treasurer exports `people.students` with `status=active` as Excel, then the
job succeeds, `getExport` returns a link valid 15 minutes, the file has 120 rows in list order with Indonesian
headers, and the export history shows it.

### AC-026: C3 permission: export obeys the list's permission and relation

Covers: FR-028, FR-034
Given Bu Rina leads only "7A", when she exports `roster.enrolments`, then the file holds only "7A"; when she exports
`people.students`, then 403 `forbidden`; given her role is removed after queueing, when the job runs, then it fails
with `forbidden` and no file exists.

### AC-027: C11 reports: no formula survives an export

Covers: FR-029, BR-005
Given students named `=HYPERLINK("x")`, `+1`, `-2`, `@SUM(A1)`, a name starting with a tab, and `＝1`, when exported
as CSV and Excel, then every such cell starts with an apostrophe, Excel cells are text type, and opening the files
evaluates nothing.

### AC-028: C11 reports: CSV format

Covers: FR-030
Given an export as CSV with delimiter `semicolon`, when it succeeds, then the file starts with the UTF-8 byte order mark, uses CRLF, quotes every text field, writes 12/01/2015 for a date and 081234567890 for a phone.

### AC-029: C6 limits: export limits

Covers: FR-031, NFR-003
Given a user with 3 exports running, when they request a fourth, then 409 `export-limit-reached`; given a source with
50,001 matching rows, when exported, then the job fails with `export-too-large`; a 10,000-row export finishes within
60 seconds.

### AC-030: C7 audit: exports of personal data are logged

Covers: FR-032
Given an export of `people.guardians` with `q=siti`, when it succeeds, then a sensitive read records source, format,
filter names, `q` length 4, 37 rows and the columns, and `importer.export_completed` is published.

### AC-031: C1 happy path: export files expire

Covers: FR-033, NFR-004
Given an export finished 25 hours ago, when it is read before the nightly step, then it is `expired` and its download
link is refused; and when the `importer.purge` step has run, the file is gone and the history hides "Unduh".

### AC-032: C11 reports: NIK masked in exports

Covers: FR-035
Given guardians with NIK, when exported, then the NIK column shows "************3456".

### AC-033: C1 happy path: staging data is purged

Covers: FR-036, NFR-004
Given an import committed 25 hours ago and another created 8 days ago without commit, when the `importer.purge` step runs, then
both have no `import_row` and no stored file, the second is `expired`, `listImportRows` returns 410 `import-purged`,
and the `import_key` digests remain.

### AC-034: C9 entitlement: lapsed Core keeps exports

Covers: FR-037
Given the Core entitlement lapsed, when the operator creates an import, then 403 `module-read-only`; when they export
a list or download a template, then it works.

### AC-035: C3 permission: only operators import

Covers: FR-002, FR-018
Given a teller and a principal, when either calls `createImport` or `commitImport`, then 403 `forbidden`, and the
import menu is hidden.

### AC-036: C4 tenancy: importer tables are isolated

Covers: NFR-005, BR-004
Given units A and B, when the isolation tests run, then A reads and writes no import, row, key, export or job of B,
and `import_key` refuses `UPDATE` and `DELETE`.

### AC-037: C7 audit: files and values never reach logs

Covers: BR-006
Given a validation with errors, when server logs and problem bodies are searched for the file's names and numbers,
then none appear; issue messages hold no cell values.

### AC-038: C12 usability: wizard on a phone

Covers: UX-006
Given a 360 px screen, when an operator uploads, reviews and commits an import and exports a list by keyboard and
screen reader, then every step is labelled, progress is announced, and nothing scrolls sideways.

### AC-039: C4 tenancy: an error export does not copy identity fields

Covers: FR-024
Given an invalid staff or student row containing NIK, a name, a phone and several unrelated source cells, when the operator requests either file format, then only the affected columns and correction cues appear. NIK is masked and unrelated personal values are absent. Another unit receives 404 and no file is issued if the sensitive-read entry cannot be recorded.

### AC-040: C11 reports: source provenance survives workbook purge

Covers: FR-038
Given an operator-prepared EMIS workbook with an NSM containing leading zeros, a known template revision and an extraction date, when the workbook expires, then source provenance remains associated with the target import without the source rows or original filename. A request with the wrong number format for its namespace or a future extraction date is refused.

## Stories

| Story    | Title                                                                                                                            | Delivers                                       | Depends on            | Release | Size |
| -------- | -------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------- | --------------------- | ------- | ---- |
| ST-07.0  | Contract: importer stubs and kernel `export.Source`; the spreadsheet library chosen and justified (ADR 0020 Spreadsheet library) | Contract                                       | —                     | v0.1.0  | M    |
| ST-07.1  | Backend: templates and spreadsheet parser with limits                                                                            | AC-001, AC-003, AC-004, AC-005, AC-007, AC-008 | ST-07.0               | v0.1.0  | L    |
| ST-07.2  | Backend: export jobs with CSV and Excel writers                                                                                  | AC-025, AC-027–AC-032                          | ST-07.0               | v0.1.0  | L    |
| ST-07.3  | Backend: people and roster import functions (0007 rules per row)                                                                 | AC-009–AC-013, AC-020                          | ST-06.3–ST-06.6       | v0.1.0  | L    |
| ST-07.4  | Backend: validation job and preview                                                                                              | AC-002, AC-006, AC-015, AC-040                 | ST-07.1, ST-07.3      | v0.1.0  | M    |
| ST-07.5  | Backend: commit job, stale preview, one commit per unit, audit                                                                   | AC-016–AC-019, AC-035                          | ST-07.4               | v0.1.0  | M    |
| ST-07.6  | Backend: error report                                                                                                            | AC-021, AC-039                                 | ST-07.4               | v0.1.0  | S    |
| ST-07.7  | Backend: completeness report (unit and foundation)                                                                               | AC-022–AC-024                                  | ST-07.5               | v0.1.0  | M    |
| ST-07.8  | Backend: export sources for people and roster lists                                                                              | AC-026                                         | ST-07.2, ST-06.3      | v0.1.0  | M    |
| ST-07.9  | Backend: purge step, entitlement guard, isolation suite                                                                          | AC-033, AC-034, AC-036, AC-037                 | ST-07.5, ST-07.2      | v0.1.0  | S    |
| ST-07.10 | Web: import wizard (upload, progress, preview, exclusions, commit)                                                               | AC-002, AC-012, AC-015, AC-018, UX-001–UX-003  | ST-07.0               | v0.1.0  | L    |
| ST-07.11 | Web: error report download and completeness screen                                                                               | AC-021, AC-022, UX-005                         | ST-07.0               | v0.1.0  | M    |
| ST-07.12 | Web: export on every list and export history                                                                                     | AC-025, AC-031, AC-038, UX-004, UX-006         | ST-07.0               | v0.1.0  | M    |
| ST-07.13 | Docs: template guide for schools (Indonesian)                                                                                    | AC-001                                         | ST-07.1               | v0.1.0  | S    |
| ST-07.14 | Backend: student cap as an import-level issue (with 0006 ST-05.5)                                                                | AC-014                                         | ST-07.4, 0006 ST-05.5 | v0.3.0  | S    |

## Rollout

- Flags `importer.import` and `importer.export`; on in staging first with synthetic files, then production for the
  first Pilot unit (0016).
- Secret `IMPORTER_DIGEST_KEY`, distinct per environment, before ST-07.5 deploys.
- The template goes to the Pilot school before v0.1.0 (ROADMAP dependency "Client data").
- Rollback: new tables only; a committed import is corrected by a correction import or record edits, never by
  deleting records.

## Open Questions

- [RESOLVED] OQ-1: Reading and writing `.xlsx` needs a spreadsheet library, which is a new dependency. Resolved
  2026-12-07 (ADR 0020 Spreadsheet library): one maintained Go `.xlsx` library is allowed on the backend, chosen and justified in ST-07.0.
- [NON-BLOCKING] OQ-2: Confirm the proposed limits and retention: 5 MiB, 5,000 rows, 50,000 export rows, 3 concurrent
  exports, 10,000 rows in 60 s, 24-hour retention (NFR-002–NFR-004). Default assumed: as written.
- [NON-BLOCKING] OQ-3: Should the board export lists across units in the Pilot? A read-only scope cannot create the export
  record. Default assumed: no; foundation reports in 0014. The 0005 matrix grants the board no `importer.export.*`.
- [NON-BLOCKING] OQ-4: Default CSV delimiter for Indonesian spreadsheet settings: comma or semicolon? Default assumed:
  comma, with semicolon selectable.
- [NON-BLOCKING] OQ-5: Does the Pilot agreement count completeness by rows or by fields? Default assumed: rows of students
  and class groups, with field counts shown alongside.

- [NON-BLOCKING] OQ-6: Confirm actual source export templates and issuer identifiers. Stable Dapodik source IDs and system-specific adapters belong to v0.6.0; programme cycle rules and official acceptance references belong to their later admissions and reporting specs.

- [NON-BLOCKING] Release v0.3.0, for 0020. The bank statement parsing and evidence contracts are built with spec 0020.
- [NON-BLOCKING] Release v0.3.0, for 0021. The exit snapshot and disposition registry contracts are built with spec 0021.
- [NON-BLOCKING] Release v0.4.0, for 0027. The import commit task source contracts are built with spec 0027.

## Changes

- 2026-12-05: first draft from 0002/R10, the 0002 completeness goal and ROADMAP EP-07.

- 5 December 2026: aligned with specs 0002, 0004, 0005, 0014 and 0016 (upload purpose, export source ownership and unit completeness).

- 5 December 2026: closed real-world gaps from external-systems (masked error downloads and minimal import source provenance).

- 5 December 2026: declared full data layouts (module-local outbox and replay layouts).

- 6 December 2026: declared contracts requested by later specs (0020, 0021, 0027).

- 2026-12-07: ADR 0020 Review fixes: the permission seed mirrors 0005; teller has no export (0005 wins), the board has no export because its read-only membership cannot write the export record (this spec's reason wins, so 0005 changed too).
- 2026-12-07: ADR 0020 Spreadsheet library: OQ-1 resolved; the spreadsheet library is chosen in ST-07.0.
- 2026-12-07: ADR 0020 Scheduler jobs: the two hourly jobs became the `importer.purge` step of 0002's `reconcile` job plus expiry checked on read (FR-033, FR-036, NFR-004, AC-031, AC-033).
- 2026-12-07: Pilot cut: the student cap import issue (AC-014) moves to Release v0.3.0 in ST-07.14.
- 2026-12-07: ADR 0020 Depends on: Depends on lists only build-first specs; 0015 moved to Integrates with. ADR 0020 Event payloads: event payloads in snake_case.
- 2026-12-07: Summary for approval and the stories' Release column added.
