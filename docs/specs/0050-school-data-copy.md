# 0050. School data copy

Status: Adopted for build under Fariz's delegation, 24 December 2026; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.3.0
Epics: EP-34
Modules: importer, auth, org, people, roster, attendance, academic, grading, admission, communication, setting, privacy, finance
Depends on: 0003 (sessions), 0005 (permissions), 0006 (flags), 0008 (export jobs), 0009 (audit), 0011 (ledger)
Updated: 24 December 2026

## Objective

A school can take everything it recorded in Cendekia with it, on any day, without asking Cendekia. It gets one archive
that opens in a spreadsheet and that another system can load, and it can trust that the money in it adds up.

## Evidence and assumptions

- EP-34 promises a self-serve export in open formats. [Roadmap](../ROADMAP.md#epics-and-their-specs)
- [0021](0021-exit-export.md) covers that export together with the end of a contract, retention, destruction and
  certificates. Those parts wait for a retention schedule and a legal basis. A copy of the school's own data needs neither.
- UU 27/2022 makes the school the controller of these records and Cendekia its processor.
  [Regulatory context](../architecture/external-systems.md#5-regulations-and-required-spec-coverage)
- Assumption: a principal may decide to take the copy. 0021 gives it to the foundation's owner, a role with no account yet.

## Non-Goals

- Ending a contract, holding, deleting or certifying data, and one person's request for their own data. They stay in 0021.
- Uploaded originals, such as a scanned family card. The archive says they are missing.
- One archive for a whole foundation. Each school is copied by itself.
- Loading a copy back into Cendekia.

## Requirements

- FR-001: When a principal asks for a copy, importer shall queue one archive of the unit's records and keep it for 24
  hours. The same key returns the same job.
- FR-002: Importer shall read every file of one archive from one moment, and only the rows of the unit in the request.
- FR-003: Before it writes a file, importer shall let finance compare journals, postings and balances, and
  the unpaid bills of each pupil with the pupil's receivable. If they disagree, the
  job fails with `books-mismatch` and no archive exists.
- FR-004: Importer shall refuse a request for a copy, and a request for its download link, unless the caller proved who
  they are within the last ten minutes, by the second factor when the account has one.
- FR-005: Each module shall contribute its own tables. A tenant table that no module contributes needs a written reason, or
  the tests fail.
- FR-006: When a copy is made or its link is issued, importer shall record it in the read log with the files and the number
  of rows, without any value.

## Business Rules

- BR-001: A NIK leaves with its last four digits only. PINs, password data, card codes, digests, keys and file addresses
  never leave. Phone numbers and emails of guardians and staff leave readable, because the school needs them to go on.
- BR-002: Text that a spreadsheet would run as a formula gets an apostrophe in front.
- BR-003: Amounts are whole rupiah, dates are `yyyy-mm-dd` and moments carry their offset.
- BR-004: A question that its teacher has not shared stays out, and so do an exam paper that is neither shared nor final
  and a lesson plan that is neither shared nor taught.

## Quality Requirements

- NFR-001: One archive holds at most 2,000,000 rows. A larger school gets `export-too-large` and is helped by hand.
- NFR-002: No name, number or amount appears in a log, an event or a failure code.

### User Experience

- UX-001: The page `Ekspor Data` shows earlier copies with their state, and what an archive holds and leaves out.
- UX-002: While a copy is being made the page says it may be closed. When the books disagree it says so, and whom to call.
- UX-003: The archive explains itself: `BACA-DULU.txt` in plain Indonesian, `daftar-isi.csv` with every column, and
  `manifest.json` with the time, the row counts and the SHA-256 of each file in `data/`.

## Contract

The copy is one more product of the export operations in [0008](0008-import-and-export.md): `source`
`importer.school_copy`, `format` `zip`, no filters.

| Operation      | Method and path         | Permission                                                 | Added errors                          | Covers         |
| -------------- | ----------------------- | ---------------------------------------------------------- | ------------------------------------- | -------------- |
| `createExport` | POST /exports           | `importer.export.create` and `importer.school_copy.create` | `step-up-required`, `school-copy-off` | FR-001, FR-004 |
| `listExports`  | GET /exports            | `importer.export.read`                                     | —                                     | UX-001         |
| `getExport`    | GET /exports/{exportId} | `importer.export.read` and `importer.school_copy.create`   | `step-up-required`                    | FR-004, FR-006 |

A failed job carries `books-mismatch`, `export-too-large`, `audit-unavailable`, `forbidden` or `export-failed`. The flag
`importer.school_copy` is off for every real unit until this spec is approved.

## Data

`importer.export` accepts the format `zip` and up to 2,000,000 rows. Nothing else is stored; the archive lies in private
storage and the hourly sweep of 0008 deletes it after 24 hours.

## Threat model

| Abuse or failure                                    | Control                                                                                  |
| --------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| Somebody uses a principal's open session            | FR-004, at the request and again at the download                                         |
| A copy carries another school's rows                | Every query names the current unit, under forced row-level security; an integration test |
| A new column with a secret joins the copy unnoticed | Queries name their columns, and a value that is still sealed stops the job               |
| A link is passed on                                 | It lasts 15 minutes, and issuing it is in the read log                                   |
| The archive lies on a shared computer               | `BACA-DULU.txt` says what it holds. The archive has no password; see Open Questions      |
| The books are wrong and the school leaves with them | FR-003                                                                                   |

## Acceptance Criteria

- AC-001 (FR-001, BR-002, BR-003, UX-003): an archive holds readable files, a row count and a sum that match each file, and
  no formula.
- AC-002 (FR-005): the test lists every tenant table that is neither copied nor left out for a reason, and finds none.
- AC-003 (FR-002): with two schools in one foundation, each dataset returns only the rows of the school that asked.
- AC-004 (FR-004): without a fresh proof the request and the link are both refused, and the job itself still finishes.
- AC-005 (FR-003, BR-001): books that disagree produce no archive, and a value still sealed stops the job.
- AC-006 (UX-001 to UX-003): a principal makes and opens a copy on the real API at 360 px and 1280 px, and an operator is
  refused.

## Open Questions

- For Fariz: is the principal the right person, or must the foundation agree first?
- For Fariz: should the archive be encrypted with a password? Built without one. 0021 planned `age` files, which a school
  cannot open without a separate program.

## Changes

- 25 December 2026: the check also compares bills with receivables, savings balances come from the ledger, money records
  name staff by ID, and `BACA-DULU.txt` says to import NISN and phone numbers as text.
- 24 December 2026: taken out of 0021. It differs from 0021 in four points: the principal asks instead of the foundation's
  owner, the files are CSV only, the archive is not encrypted by itself, and uploaded originals are left out.
