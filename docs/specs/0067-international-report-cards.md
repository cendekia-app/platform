# 0067. Cambridge and IB grades, and report cards in two languages

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 2
Release: v1.0.0
Epic: EP-69
Modules: academic, grading, apps/frontend/web, packages/i18n
Depends on: 0033 (report cards), 0036 (family portal), 0062 (names in a second script)
Updated: 2026-12-25

## Objective

A school that teaches a foreign curriculum beside the national one (Satuan Pendidikan Kerja Sama, SPK) reports each subject
on the scale its families know: A* to G, 9 to 1, A to E, or 7 to 1. Its report card reads in Indonesian and English, so a
parent who reads only one of them understands it, and another school abroad accepts it.

## Evidence and assumptions

- [Permendikbud 31/2014](https://peraturan.go.id/files/bn580-2014.pdf), articles 11 and 13: an SPK enriches the national
  curriculum and its assessment with those of another country, or uses the other country's after the minister's permit.
  Indonesian pupils must take religious education, civics and Bahasa Indonesia; foreign pupils take Indonesian language and
  culture. Articles 11 to 18 name no layout for a report card.
- [Cambridge's guide to percentage uniform marks](https://www.cambridgeinternational.org/Images/209304-a-guide-to-percentage-uniform-marks.pdf):
  A* from 90, A 80, B 70, C 60, D 50, E 40, F 30, G 20. F and G exist at IGCSE only. AS Level has no A*.
  These are marks after standardisation of an examination, not a teacher's marks.
- [Cambridge on 9 to 1](https://www.cambridgeinternational.org/Images/412121-igcse-9-1-grading-factsheet.pdf): the scale
  touches A* to G at three points only. No percentage follows from it.
- IB Middle Years: four criteria of 0 to 8 give a total of 32; 28, 24, 19, 15, 10 and 6 are the lowest totals for 7 down to 2. This was read in a school's document, not in one of the IB. The Diploma also grades 1 to 7, with limits that differ
  per subject and session.
- Assumption: a school marks on 0 to 100, as every subject here does, and sets its own limits. If wrong: it needs marks per
  criterion, see Non-Goals.
- No sample report card of an SPK was found. The card therefore keeps the national layout and adds to it.

## Non-Goals

- Marks per criterion for the Middle Years, theory of knowledge, the extended essay and the total of 45 points.
- Predicted grades, examination entries and results from Cambridge or the IB. They need an agreement and an interface.
- A learner profile, effort grades, or a layout of the school's own.
- Checking which subjects a pupil must take by citizenship. The class list decides it today.
- Translating what a teacher writes. The product sends no text about a child to a translation service.
- Primary scales. Cambridge Primary and Lower Secondary Checkpoint could not be verified.

## Requirements

- FR-001: When an operator or principal saves a scored subject, academic shall keep an optional English name and an optional
  scale with the lowest score of each grade.
- FR-002: If the limits do not fall strictly from the best grade to the last, lie outside 1 to 100, or do not match the
  number of grades of the scale, then academic shall refuse the subject and name the limits.
- FR-003: When a teacher opens a subject with a scale, grading shall show the grade beside each final score.
- FR-004: When grading composes a report card, it shall freeze the grade, the scale and the English name of each subject
  into the card. An issued card stays as it is when the school later changes its limits.
- FR-005: When a subject has an English name and the teacher wrote no description, grading shall compose the description in
  both languages.
- FR-006: While a card holds a subject with an English name, the print shall give every fixed text in Indonesian with the
  English under it. Otherwise the card looks as before. The report book of an MDT (0062) stays in Indonesian and Arabic.
- FR-007: When a guardian or pupil opens the card, the portal shall show the grade, and the names and descriptions in
  English to somebody who reads the portal in English.
- FR-008: When staff export the scores of a class, the worksheet shall hold the grade in its own column,
  empty for a subject without a scale.

## Business Rules

- BR-001: The grade is the best one whose limit the final score reaches. Below every limit a Cambridge scale gives `U`
  (ungraded) and an IB scale gives 1.
- BR-002: The final score stays the source. The grade is computed from it and nobody types a grade.
- BR-003: The form suggests limits for Cambridge A* to G, A Level and AS Level from the guide above, and for the Middle
  Years from the totals of 32 as a percentage, rounded up. For 9 to 1 and the Diploma it suggests none.
- BR-004: A subject reported in words has no scale.
- BR-005: A card without a scale or an English name is stored exactly as before, so this release makes no new revision.
- BR-006: A description a teacher wrote prints once, in the language they chose.

## Scales

| Key         | Name on screen       | Grades              |
| ----------- | -------------------- | ------------------- |
| `igcse`     | Cambridge IGCSE A*–G | A* A B C D E F G U  |
| `igcse_9_1` | Cambridge IGCSE 9–1  | 9 8 7 6 5 4 3 2 1 U |
| `as_level`  | Cambridge AS Level   | a b c d e U         |
| `a_level`   | Cambridge A Level    | A* A B C D E U      |
| `ib_myp`    | IB Middle Years      | 7 6 5 4 3 2 1       |
| `ib_dp`     | IB Diploma           | 7 6 5 4 3 2 1       |

## User Experience

- UX-001: The scale and its limits are in the subject form, closed to schools that choose `Tanpa skala`.
- UX-002: On paper the English is smaller and quieter, directly under or beside the Indonesian, and marked as English for
  screen readers.
- UX-003: Under the scores the card names the scales it uses and says that the school sets the limits.

## Contract

No new operation. These shapes grow by optional members:

| Schema        | New members                                           |
| ------------- | ----------------------------------------------------- |
| `Subject`     | `nameEnglish`, `scale`, `gradeLimits`                 |
| `Gradebook`   | `grades`: each grade with its lowest score            |
| `CardSubject` | `nameEnglish`, `grade`, `scale`, `descriptionEnglish` |

Everything stays behind `grading.report_cards`, which is off.

## Data

`academic.subject` gets `name_en`, `scale` and `grade_limits`. No table is added. Permissions stay those of 0033.

## Acceptance criteria

- AC-001 (FR-002): limits that rise, repeat, miss or exceed are refused; a narrative subject with a scale is refused.
- AC-002 (BR-001): a higher score never gets a lower grade, every score gets one, and each limit gives its own grade
  (property test).
- AC-003 (FR-001, FR-003): a subject keeps its scale on real Postgres, and the teacher's book shows its grades.
- AC-004 (FR-004, BR-005): an issued card keeps its grade after the limits change; a card without a scale or an English
  name holds none of the new members.
- AC-005 (FR-005, BR-006): the composed description comes in both languages, a teacher's own text only once.
- AC-006 (FR-007): the guardian reads the grade of the own child, and no other child's.
- AC-007 (FR-008): the worksheet holds the grade.
- AC-008: operator, teacher, homeroom teacher, principal and guardian finish the journey, from the scale to the printed
  card and the portal in English, on the live stack at 360 and 1280 px.

## Open Questions

1. Does the school's permit or partner prescribe a layout? A sample card of an SPK would answer it.
2. Do the first schools need marks per criterion for the Middle Years?
