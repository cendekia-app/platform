# 0044. School library: catalogue, lending and overdue books

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.7.0
Epics: EP-49
Modules: library, people, roster, access, audit
Depends on: 0005 (permissions), 0006 (flags), 0007 (staff and pupils), 0009 (audit), 0026 (cards)
Updated: 2026-12-25

## Objective

A pupil comes to the library desk with a card and a book. The librarian scans both and the loan is recorded with the day the book is
due. Bringing it back takes one scan. At any moment the library knows which books are out, with whom, and which are late.

## Evidence and assumptions

- SLiMS, a free library system from Indonesia, exports its catalogue as CSV with optional column names: `title`, `gmd_name`, `edition`,
  `isbn_issn`, `publisher_name`, `publish_year`, `collation`, `series_title`, `call_number`, `language_name`, `place_name`,
  `classification`, `notes`, `image`, `sor`, `authors`, `topics`, `item_code`. Several authors, topics or copies are written
  `<A><B>`. Read on 25 December 2026 in its
  [source code](https://github.com/slims/slims9_bulian/blob/master/admin/modules/bibliography/export.php).
- No official description of an INLISLite export was found on 25 December 2026. A school pastes its table instead.
- A student card carries a QR code that says who the pupil is and authorises nothing (0026). Staff cards cannot be read through the
  same contract, so staff are chosen by name.
- Books already in a school carry barcodes from their old system. A barcode reader types the code and presses Enter, so any code
  a school uses works as the code of a copy.
- Assumption: the librarian signs in as a teacher with the position `librarian`, or as an operator. If wrong: a separate role, which is
  a decision for 0005.
- What a child reads says something about the child. It is personal data.

## Non-Goals

- Fines. They are money owed by families, so they need the rules of the finance module and a decision by Fariz.
- A self-service kiosk, visitor counts, reservations, acquisition, digital books and statistics.
- Lending a stack of textbooks to a whole class in one step.
- Messages to families about late books.
- Any ranking of readers.

## Requirements

### Catalogue

- FR-001: When a librarian saves a title, the library shall keep its name, authors, publisher, year, ISBN, call number, subject, and
  whether it may leave the library.
- FR-002: When a librarian adds copies, the library shall give each a code that is unique in the school, or keep the code already on
  the book.
- FR-003: When a librarian imports a SLiMS file or pastes a table, the library shall add every valid title with its copies, and
  shall name each row it left out with the reason. A copy code that exists already is left out, so the same file can be
  imported twice.
- FR-004: When a librarian marks a copy lost, damaged or withdrawn, the library shall no longer lend it. Marking a borrowed copy lost
  ends its loan as lost.
- FR-005: When staff search the catalogue, the library shall find titles by name, author, ISBN, call number or copy code, with how
  many copies are on the shelf.
- FR-006: When a librarian prints labels, the web shall print the code of each chosen copy as a QR code with its call number.

### Lending

- FR-007: When a librarian or principal saves the lending rules, the library shall keep for pupils and for staff how many books
  one may borrow, for how many days, and how often a loan may be extended.
- FR-008: When a librarian scans a student card, or chooses a pupil or staff member, the library shall show what they have
  borrowed and how many more books they may take.
- FR-009: When a librarian lends a copy, the library shall record the borrower and the due date from the rules. The librarian may
  choose a later date, as for a textbook used all semester.
- FR-010: The library shall refuse a loan when the card is blocked, the person is no longer at the school, the copy is out, not lendable
  or not in service, the borrower has reached the limit, or has a late book. The librarian may lend in spite of the limit or a late
  book by confirming it, and the audit says so.
- FR-011: When a librarian scans a returned copy, the library shall end its loan, whoever brings it, and show whose it was and whether
  it was late.
- FR-012: When a librarian extends a loan, the library shall count the days from today, unless the book is late or was extended as often
  as the rules allow.

### Late books

- FR-013: When a librarian opens the loans, the library shall list those that are out, latest first, with the days late, and shall
  filter them by class and by late only. Loans of people who left the school stay in the list and are marked.
- FR-014: When a librarian exports or prints that list, the web shall write the filtered list by class.

### All

- FR-015: When any write succeeds, the library shall audit it in the same transaction without names or titles.

## Business Rules

- BR-001: A copy has at most one open loan. The database enforces it.
- BR-002: A book is late from the day after its due date, in the school's own time.
- BR-003: Without saved rules, pupils borrow 2 books for 7 days with 1 extension, and staff 5 books for 14 days with 1 extension.
  These are starting values, not a norm.
- BR-004: A new code is `B` and six digits, one after the other. A code on a book may have up to 32 letters, digits, dots,
  dashes or slashes; capitals do not matter.
- BR-005: No screen shows what a person borrowed in the past.

## User experience

- UX-001: "Sirkulasi" opens on the desk with the cursor in one field. The field takes a card, then books. Everything works
  with a reader and a keyboard; a phone can use its camera.
- UX-002: The desk answers each scan where the librarian looks: the book in the list, or the reason why not.
- UX-003: Words: Katalog, Buku, Eksemplar, Nomor panggil, Sirkulasi, Pinjam, Kembalikan, Perpanjang, Jatuh tempo, Terlambat, Hilang,
  Rusak, Ditarik.

## Contract

Base `/api/v1/library`. Changes take `If-Match`; creations take `Idempotency-Key`. An import and a return need neither: a second try finds nothing left to do.

| Operation           | Method and path               | Permission             | Success | Errors (codes)                                                                                                                        | Covers         |
| ------------------- | ----------------------------- | ---------------------- | ------- | ------------------------------------------------------------------------------------------------------------------------------------- | -------------- |
| `listBooks`         | GET /books                    | `library.book.read`    | 200     | —                                                                                                                                     | FR-005         |
| `createBook`        | POST /books                   | `library.book.update`  | 201     | `library-code-taken`                                                                                                                  | FR-001, FR-002 |
| `importBooks`       | POST /books/imports           | `library.book.update`  | 200     | —                                                                                                                                     | FR-003         |
| `getBook`           | GET /books/{bookId}           | `library.book.read`    | 200     | `not-found`                                                                                                                           | FR-001         |
| `updateBook`        | PUT /books/{bookId}           | `library.book.update`  | 200     | `not-found`                                                                                                                           | FR-001         |
| `addBookCopies`     | POST /books/{bookId}/copies   | `library.book.update`  | 200     | `library-code-taken`, `not-found`                                                                                                     | FR-002         |
| `updateBookCopy`    | PUT /copies/{copyId}          | `library.book.update`  | 200     | `library-copy-out`, `not-found`                                                                                                       | FR-004         |
| `getLendingRules`   | GET /lending-rules            | `library.book.read`    | 200     | —                                                                                                                                     | FR-007         |
| `saveLendingRules`  | PUT /lending-rules            | `library.rules.update` | 200     | —                                                                                                                                     | FR-007         |
| `listLibraryPeople` | GET /people                   | `library.loan.read`    | 200     | —                                                                                                                                     | FR-008         |
| `findBorrower`      | POST /borrower-lookups        | `library.loan.read`    | 200     | `library-card-unknown`, `library-card-blocked`, `not-found`                                                                           | FR-008, FR-010 |
| `listLoans`         | GET /loans                    | `library.loan.read`    | 200     | —                                                                                                                                     | FR-013         |
| `lendBook`          | POST /loans                   | `library.loan.update`  | 201     | `library-copy-unknown`, `library-copy-out`, `library-not-lendable`, `library-limit`, `library-borrower-late`, `library-borrower-left` | FR-009, FR-010 |
| `returnBook`        | POST /returns                 | `library.loan.update`  | 200     | `library-copy-unknown`, `library-not-out`                                                                                             | FR-011         |
| `renewLoan`         | POST /loans/{loanId}/renewals | `library.loan.update`  | 200     | `library-no-renewal`, `not-found`                                                                                                     | FR-012         |

Card codes travel in the body, never in an address. Everything needs the flag `library.circulation`, off by default. Without it an
operation answers `library-off`; `library-unavailable` says that another module failed.

Permissions: the operator and the principal hold all of them. Teachers read the catalogue; those with the position `librarian` hold the
rest, checked on each request.

## Data

| Table                   | Holds                                                                               |
| ----------------------- | ----------------------------------------------------------------------------------- |
| `library.lending_rules` | One row per school                                                                  |
| `library.book`          | A title                                                                             |
| `library.copy`          | A copy: code, state                                                                 |
| `library.loan`          | Copy, pupil or staff member, days borrowed, due and ended, how it ended, extensions |

All carry `unit_id`, `FORCE ROW LEVEL SECURITY` and the tenancy policy, and join the school data copy.

## Threat model

| Risk                                         | Control                                                                               |
| -------------------------------------------- | ------------------------------------------------------------------------------------- |
| Teachers look up what a pupil reads          | Loans need the position `librarian`; no screen shows past loans; audit holds no title |
| A copied card borrows in someone else's name | The librarian sees name and class after the scan; a blocked card is refused           |
| Two desks lend the last copy at once         | BR-001 in the database                                                                |
| An imported file carries formulas or markup  | Values are text, limited in length, and never evaluated; exports escape formulas      |
| Another unit reads anything                  | Forced row-level security                                                             |

## Acceptance Criteria

- AC-001 (FR-001, FR-002, FR-005): a title with three copies gets three codes and is found by each way of searching.
- AC-002 (FR-003): a SLiMS file adds titles and copies once, even when imported twice, and names the rows it refused.
- AC-003 (FR-008 to FR-010): a card and a book make a loan; each reason to refuse is shown; a confirmed exception is audited.
- AC-004 (FR-010, BR-001): two loans of one copy at the same time leave one.
- AC-005 (FR-011, FR-012): a return ends the loan whoever brings it; a late book cannot be extended.
- AC-006 (FR-013, BR-002): the late list has exactly the loans past their due date, for any set of loans.
- AC-007 (FR-015): a teacher who is no librarian cannot read a loan; another unit sees nothing; audit holds no name or title.
- AC-008 (FR-006, FR-014, UX-001): the journey ends at 360 px and 1280 px on the real API.

## Open Questions

- For Fariz: should ended loans lose the name of the borrower after some time? Nothing removes it yet. Before a school uses this,
  a retention time has to be chosen.
- For Fariz: do schools want fines? Built as: no.
- For Fariz: a librarian who is not a teacher needs an account with the teacher role today. Is that right?

## Changes

- 25 December 2026: first version.
