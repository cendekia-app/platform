# 0096. Score rubrics

Status: Adopted for build under Fariz's delegation, 2026-12-30; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.6.0
Epics: EP-40
Modules: grading, learning, exam, audit, apps/frontend/web
Depends on: 0033 (grade book, report cards), 0036 (family scope), 0038 (student accounts), 0040 (essay marking), 0041 (assignments), 0047 (work on screen)
Updated: 2026-12-30

## Objective

A teacher writes a rubric once, as criteria with levels and points, and judges an assignment, an essay answer or a
project score with it. The pupil sees why they got the number, and two teachers judge by the same words. Success: the
score is the sum of the chosen levels, and nobody adds it up or types it a second time.

## Evidence and assumptions

- A teacher who gives one number for a project or an essay cannot show why, and two teachers judge differently (issue
  #983).
- How the national assessment guides word rubrics, and whether they ask for a number of levels: not checked. This spec
  ships no ready-made rubric and prescribes no scale.
- Assumption: a school that uses a small scale (for example 1 to 4 per criterion) can write its levels as points that add
  up to what the work is worth. If wrong: a conversion rule is needed (see Open Questions).

## Non-Goals

- Ready-made national rubrics, and scoring by AI.
- A rubric for a short answer, for narrative subjects or for preschool observation.
- Rubric levels on the printed report card.
- A rubric score for exams typed on paper without essay questions.

## Requirements

- FR-001: When a teacher saves a rubric, grading shall keep its title and its criteria, each with a name and its levels of
  a name, an optional description and whole points. Whoever reads a grade book in the unit reads every rubric. Only the one
  who wrote a rubric changes or retires it. A copy is a new rubric of the one who copies.
- FR-002: When a teacher puts a rubric on a grade book column, an assignment or an essay question of a class, the owner of
  that work shall keep a copy of the rubric's wording with it. Changing or retiring the rubric later shall leave the copy
  as it is.
- FR-003: If the highest total of a rubric differs from the most the work can get, then putting it there shall be refused.
- FR-004: If a score was already given on the work, then putting a rubric on it, taking it off or changing it shall be
  refused.
- FR-005: When a teacher picks one level for every criterion, the system shall set the score to the sum of their points.
  That is the only score: a different number typed by hand shall be refused, and clearing the score clears the levels.
- FR-006: While a column of the grade book came from an assignment or an exam, grading shall refuse a rubric on it: the
  rubric belongs to the assignment or the question.
- FR-007: When a score is published to a family, the system shall keep what the family reads as it was at that moment: for
  an assignment when the work is recorded, for an essay when the marks go to the grade book, for a grade book column when
  the report cards of the class are published.
- FR-008: When a pupil or a guardian opens the portal, the system shall show the level reached per criterion only for
  published scores of that child. Exams stay closed to guardians (0047).
- FR-009: When any of these writes succeeds, the module that owns it shall audit it in the same transaction without
  names, scores or texts.

## Business Rules

- BR-001: A rubric has 1 to 10 criteria, each 2 to 6 levels. Points are whole numbers from 0 to 100, and the highest
  total is from 1 to 100. Two criteria of a rubric, or two levels of a criterion, never share a name.
- BR-002: A grade book column and an assignment take a rubric whose highest total is 100. An essay takes one whose highest
  total is the points of the question.
- BR-003: A retired rubric stays readable and can be copied, but cannot be put on new work.
- BR-004: A remedial score stays a number of its own, typed by hand, as in 0033.

## User Experience

- UX-001: `Rubrik` is one page: the list with its empty, loading, error and refused states, a form to write or copy one
  that shows the highest total while typing, and retiring with a confirmation.
- UX-002: On work with a rubric the teacher picks levels and sees the total at once; the score field cannot be typed in.
- UX-003: A family sees each criterion, the level reached and its points under the score.
- UX-004: Words: `Rubrik`, `Kriteria`, `Tingkat`, `Skor`, `Salin`, `Pensiunkan`, `Nilai dengan rubrik`.

## Contract

Changes take `If-Match`; creations take `Idempotency-Key`. `listRubrics` and `listChildRubricResults` are paged, newest
first. Everything stays behind `grading.report_cards`, and each
caller behind its own flags.

### Operations (`grading`)

| Operation                | Method and path                                                             | Permission                 | Errors (codes)                                                       | Covers                         |
| ------------------------ | --------------------------------------------------------------------------- | -------------------------- | -------------------------------------------------------------------- | ------------------------------ |
| `listRubrics`            | GET /rubrics                                                                | `grading.gradebook.read`   | —                                                                    | FR-001                         |
| `createRubric`           | POST /rubrics                                                               | `grading.gradebook.update` | `idempotency-key-reused`                                             | FR-001                         |
| `updateRubric`           | PATCH /rubrics/{rubricId}                                                   | `grading.gradebook.update` | `not-found`                                                          | FR-001, BR-003                 |
| `setAssessmentRubric`    | PUT /gradebooks/{teachingId}/{semesterId}/assessments/{assessmentId}/rubric | `grading.gradebook.update` | `rubric-points`, `rubric-scored`, `rubric-retired`, `rubric-sourced` | FR-002, FR-003, FR-004, FR-006 |
| `listChildRubricResults` | GET /family/rubric-results                                                  | `grading.report_card.read` | `child-not-found`                                                    | FR-007, FR-008                 |

The rubric operations use the grade book permissions of 0033, so no role gains or loses a permission.

`saveScores` takes `levels` per score and `getGradebook` gives the rubric of each column and the levels of each pupil.

### Operations (`learning`, `exam`)

| Operation             | Method and path                                 | Permission                   | Errors (codes)                                                          | Covers                 |
| --------------------- | ----------------------------------------------- | ---------------------------- | ----------------------------------------------------------------------- | ---------------------- |
| `setAssignmentRubric` | PUT /assignments/{assignmentId}/rubric          | `learning.assignment.update` | `rubric-points`, `rubric-scored`, `rubric-retired`, `learning-unscored` | FR-002, FR-003, FR-004 |
| `setExamItemRubric`   | PUT /sittings/{sittingId}/items/{number}/rubric | `exam.result.update`         | `rubric-points`, `rubric-scored`, `rubric-retired`                      | FR-002, FR-003, FR-004 |

`saveAssignmentWork` takes `levels` per pupil, `saveExamAnswers` per essay answer. `getAssignment` and `getExamSitting`
give the rubric and the levels. `listChildAssignments` and `listStudentExams` give the published levels.

### Errors

| Code             | Status | Title                                     | When   |
| ---------------- | ------ | ----------------------------------------- | ------ |
| `rubric-points`  | 422    | Skor tertinggi rubrik tidak cocok         | FR-003 |
| `rubric-scored`  | 409    | Sudah ada skor, rubrik tidak bisa diganti | FR-004 |
| `rubric-retired` | 409    | Rubrik ini sudah dipensiunkan             | BR-003 |
| `rubric-sourced` | 409    | Kolom ini diisi dari tugas atau ujian     | FR-006 |

A level outside the rubric, a score that differs from its levels and levels without a rubric are `validation-failed`.

### Module contracts

Grading offers `Rubrics` to exam and learning, each call inside the caller's tenant transaction: put a rubric on a part of
their work or take it off, read the copy and the levels, turn levels into a score, publish, read what was published for a
child, and forget what belonged to work that was thrown away.

```go
type RubricUses interface {
	// Put copies the rubric onto the work, or takes it off with a zero rubric. scored: the owner holds a score already.
	Put(ctx context.Context, work RubricWork, rubric value.ID, most int32, scored bool) error
	On(ctx context.Context, kind string, works []value.ID) ([]RubricUse, error)
	Keep(ctx context.Context, work RubricWork, levels map[value.ID][]int32) error
	Publish(ctx context.Context, kind string, work value.ID, p RubricPublication) error
	Forget(ctx context.Context, kind string, works []value.ID) error
	Child(ctx context.Context, kind string, works []value.ID) ([]RubricResult, error)
	ChildPage(ctx context.Context, kind string, before value.ID, limit int) ([]RubricResult, error)
}
```

`scored` counts every stored score, also of a pupil who left the class. `Publish` names the question by its place on the
paper at that moment, and publishes only the pupils it is given: a class's report cards publish nothing about a pupil who
left it.

## Data

| Table                 | Holds                                                                                        |
| --------------------- | -------------------------------------------------------------------------------------------- |
| `grading.rubric`      | Author, title, criteria, retired, version                                                    |
| `grading.rubric_use`  | The copy of a rubric on one piece of work: kind, work, part, its criteria                    |
| `grading.rubric_mark` | The levels of one pupil on one use, and what was published. No score: it stays with the work |

All carry `unit_id`, `FORCE ROW LEVEL SECURITY` and the tenancy policy. The family role reads only the published column of
its own child's rows.

## Threat model

| Risk                                           | Control                                                                     |
| ---------------------------------------------- | --------------------------------------------------------------------------- |
| A family sees levels before the score is given | The family role reads only what was published, of its own child             |
| A teacher scores work of another class         | The owner of the work checks the teacher first, as for any score            |
| A rubric changes under a score                 | The work keeps its own copy; the copy cannot change once a level is chosen  |
| Two different numbers for one score            | No total is stored with the levels; a hand-typed different score is refused |
| Another unit reads anything                    | Forced row-level security                                                   |

## Acceptance Criteria

- AC-001 (FR-001, BR-001, BR-003): a teacher writes, copies and retires a rubric; a colleague reads and copies it but
  cannot change it; a rubric with one level or a total above 100 is refused.
- AC-002 (FR-002, FR-004): after scores are given, changing and retiring the rubric leave the wording of the work as it
  was, and the rubric cannot be taken off the work.
- AC-003 (FR-003, FR-005, BR-002): the score equals the sum of the chosen levels in the grade book, the assignment and
  the exam mark; a different typed number is refused.
- AC-004 (FR-002, FR-006): a column, an assignment and an essay question each take a rubric; a sent column does not.
- AC-005 (FR-007, FR-008): a pupil and a guardian see the levels of a column only after the report cards are published,
  of an essay only after the marks were sent, and of an assignment once recorded; another child's never.
- AC-006 (FR-009): the trail holds no name, score or text; another unit sees nothing.
- AC-007 (UX-001 to UX-004): on the live stack a teacher writes a rubric, scores with it and the family reads it, with one
  refusal, at 360 and 1280 px.

## Open Questions

- For Fariz: should a rubric with its own scale (say 16 points) be converted to 0 to 100? Built as: no. The highest
  total must equal what the work is worth, so the number is always the sum a person would add by hand.
- For Fariz: should a teacher's rubric be private until shared, like a lesson plan? Built as: no, everybody who reads a
  grade book in the unit reads it. It holds nothing about a child.
- For Fariz: should a guardian see the levels of an exam essay? Built as: no, guardians do not see exams (0047).
- For Fariz: may a family see grade book columns at all, when the report card shows only the final score? Built as: only
  columns scored with a rubric, and only after the report cards are published.

## Changes

- 2026-12-30: first version.
