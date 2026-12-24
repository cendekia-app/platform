# 0062. Hijri dates, diniyah units and Arabic on report cards

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.6.0
Epics: EP-39, EP-43
Modules: org, roster, academic, grading, setting, packages/i18n, packages/core, apps/frontend/web
Depends on: 0004 (units), 0007 (calendar), 0010 (policies), 0033 (report cards), 0036 (family portal)
Updated: 2026-12-25

## Objective

A foundation that runs a madrasah diniyah takmiliyah (MDT) beside its school sets it up with the right classes and
subjects, scores its pupils, and prints a report book the parents recognise, with the subject names in Arabic. Every
Islamic school can show the Hijri date beside the calendar and on what it prints.

## Evidence and assumptions

- The ministry's guide for MDT
  ([SK Dirjen Pendis 3633/2023](https://kemenagpontianak.com/wp-content/uploads/2024/10/SK-Dirjen-Pendis-Nomor-3633-Tahun-2023-Tentang-Perubahan-Atas-Keputusan-Dirjen-Pendis-Nomor-2230-Tahun-2022-Tentang-Pedoman-Penyelenggaraan-Madrasah-Diniyah-Takmiliyah.pdf))
  has three levels for school age: Ula (4 or 6 years), Wustha and Ulya (2 or 3 years each). It lists the subjects of
  each, with local content such as Arab Pegon and Imla.
- Its sample report books (appendices 21, 24 and 27) show for each subject a score, a letter and the class average, then
  conduct, diligence and cleanliness as A, B, C or K, the days away, a note and three signatures. The letters follow a
  table for a passing score of 65, 70, 75 or 80.
- The sample also has a rank in the class. Cendekia shows none (0033, Non-Goals).
- Hijri months begin after the ministry's session (sidang isbat) for Ramadan, Syawal and Zulhijah, and by its calendar
  for the others. Organisations may begin a month a day earlier. Calculation alone does not give the official date.
- The month starts for 2026 and 2027 come from two publications that reproduce the ministry's calendar
  ([detik](https://www.detik.com/hikmah/khazanah/d-8261375/kalender-hijriah-1447-1448-h-jadwal-puasa-dan-hari-besar-islam-lengkap),
  [Mamikos](https://mamikos.com/info/kalender-hijriyah-qna-gnr/)). The ministry's own file could not be opened.
- No public format or interface of EMIS or RDM was found ([external systems](../architecture/external-systems.md)).

## Non-Goals

- EMIS and RDM exports. They need a confirmed template or an agreement with the ministry; the class worksheet of 0033
  stays the way to copy scores.
- MDT Al Jami'ah, the programme inside a formal school, the diploma, and the final examination.
- Prayer times, fasting days and holidays computed from the Hijri date.
- A Hijri date in forms, filters or stored records. Every date is stored in the common calendar.

## Requirements

### Hijri dates

- FR-001: When the office or the principal sets the Hijri calendar of the school to the ministry's, one day earlier or one day later,
  setting shall keep it as a policy with its first day. It starts as not shown.
- FR-002: While the policy shows Hijri dates, the calendar page shall show the Hijri day in every cell, the Hijri months
  above the grid and the full Hijri date of a picked day.
- FR-003: While the policy shows Hijri dates, a report card and a tahfizh report that staff print shall carry the Hijri
  date under the date of issue.
- FR-004: If a day lies outside the months the product knows, then it shall show no Hijri date there.

### Diniyah units

- FR-005: When a unit is created, org shall accept the levels MDT Ula, MDT Wustha and MDT Ulya, under the ministry of
  religious affairs. Roster shall offer the classes 1 to 4 for Ula and 1 and 2 for the others; the school adds years.
- FR-006: When an operator adds the subjects of an MDT level, academic shall add those of the guide for the shorter
  course, with Arab Pegon and Imla as local content.
- FR-007: When an operator or principal saves a subject, academic shall keep an optional Arabic name. The subjects of the
  guide and the religious subjects of a madrasah come with one.

### Report book

- FR-008: When grading composes a report card, it shall freeze the Arabic name of each subject into the card, and the
  print shall show it under the Indonesian name.
- FR-009: When the unit is an MDT, grading shall add to each scored subject the letter for its score and the class
  average, and to the card the words for conduct, diligence and cleanliness.
- FR-010: When a homeroom teacher of an MDT class fills in a pupil, grading shall offer conduct, diligence and
  cleanliness, each A, B, C or K. If one is missing, then grading shall refuse to send the class to the principal.
- FR-011: When a guardian opens the card in the portal, it shall show the same letters, averages and Arabic names.

## Business Rules

- BR-001: The letter compares the score with the score to reach (KKM): below it D. For 65, 70, 75 and 80 the limits are
  those of the guide; for another value the rest up to 100 is divided in three equal parts.
- BR-002: The class average of a subject is the mean of the final scores in the class, rounded half up. It is left out
  when fewer than five pupils have a score, because it would tell a family another child's score.
- BR-003: A card already issued never changes. When a corrected score moves an average, the pupils whose card differs get
  the next revision (0033 FR-012).
- BR-004: An MDT card has no learning phase and no word such as `Capaian`; those belong to the national curriculum.
- BR-005: The Hijri correction is a number of days of the whole calendar, from the first day of the policy.

## User Experience

- UX-001: The Hijri day is small and quiet beside the day of the month. The Hijri month names stand under the title, both
  when the month holds two.
- UX-002: The choice reads `Tidak ditampilkan`, `Menurut Kemenag`, `Sehari lebih awal`, `Sehari lebih lambat`.
- UX-003: Arabic text runs from right to left and is marked as Arabic for screen readers.

## Contract

No new operation. These shapes grow, each by optional members:

| Schema                         | New members                                          |
| ------------------------------ | ---------------------------------------------------- |
| `Subject`                      | `nameArabic`                                         |
| `CardSubject`                  | `nameArabic`, `letter`, `classAverage`               |
| `CardContent`                  | `diniyah`, `conduct`, `diligence`, `cleanliness`     |
| `ReportEntry`                  | `conduct`, `diligence`, `cleanliness`                |
| `ClassReport`                  | `diniyah`                                            |
| Policy `roster.hijri_calendar` | `choice`: `hidden`, `official`, `earlier` or `later` |

The levels appear only when a unit of that level is created by the console. Subjects and report cards stay behind
`grading.report_cards`, which is off.

## Data

`academic.subject` gets `name_ar`. `grading.pupil_report` gets `conduct`, `diligence` and `cleanliness`. The level check
of `org.unit` gets three values. No table is added.

## Acceptance criteria

- AC-001 (FR-002, FR-004): every known month start gives day 1 of its month, the day before gives 29 or 30, each month has
  29 or 30 days, and a day outside the list gives nothing.
- AC-002 (FR-001, BR-005): one day earlier and one day later move the date by one day.
- AC-003 (FR-005): a unit of each MDT level gets its classes and subjects on real Postgres; the lists in Go and
  TypeScript agree.
- AC-004 (BR-001): the letters follow the table of the guide at every limit, and a higher score never gets a lower letter
  (property test).
- AC-005 (BR-002): four scored pupils give no average, five give the rounded mean.
- AC-006 (FR-008 to FR-010): an MDT class cannot be sent without the three words; the issued card holds letters, averages,
  words and Arabic names; a card of another level holds none of the MDT parts.
- AC-007 (FR-011): the guardian reads the same card, and no other child's.
- AC-008: homeroom teacher, principal and guardian finish the journey, from scores to the printed book and the portal, and
  the calendar shows Hijri dates, on the live stack at 360 and 1280 px.

## Open Questions

1. Does the school decide per month whether it follows the ministry or its organisation? The policy changes on a day, so
   it can, but someone has to remember it.
2. Who checks the month starts after each isbat session? The list ends with 1449 H, in January 2028.
