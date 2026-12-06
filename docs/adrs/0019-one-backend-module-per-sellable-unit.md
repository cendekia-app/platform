# 0019. One backend module per sellable unit

- Status: Proposed
- Date: 2026-12-05
- Deciders: Fariz

## Context

The PRD sells Cendekia in units: a free platform and core data, 12 daily modules, institution packs, operations packs
and foundation modules ([PRD](../../PRD.md)). `entitlement` switches each unit on per foundation. The backend needs a
module list that fits that model, stays small enough for one developer, and matches how schools think about the
product.

A survey of widely used school systems (OpenEMIS, Fedena, Gibbon, Frappe Education, Infinite Campus, Veracross,
Blackbaud and Indonesian suites) found recurring boundaries: student records, attendance, timetable inside academics,
one gradebook with report cards, exams beside it, fees apart from general accounting, and one communication module.
Discipline, counselling and health are sub-features of student life, not modules of their own. Library, inventory,
transport and hostel are add-ons. The pesantren boundaries (tahfizh, boarding) have no commercial benchmark yet.

## Decision

- **One module per thing a school buys or every school gets**, so a module's manifest, schema and entitlement key are
  the same name. A module is created by `pnpm new:module` with its kind and what it owns; it stays a manifest until
  its first epic gives it tables and routes.
- **Names** are one lowercase Go word, singular, after the product's own term (`admission`, not `admissions` or
  `spmb`).
- **A module may hold more than one sellable entitlement when they share data.** Central admissions is part of
  `admission`, foundation planning part of `quality`, the school health room part of `affairs`, the boarding health
  post part of `boarding`, timetable and curriculum part of `academic`, assignments part of `learning`.
- **People are one module, roles another.** Students, guardians and staff are `people`; their class membership and
  history are `roster`; what they may do is `access`; employment (contracts, leave) is the `hr` pack. There is no
  `teachers`, `employees` or `users` module.
- **Outside systems are adapters, not modules**: Dapodik, EMIS, e-Rapor, ARKAS, SIPLah, payment gateways and WhatsApp
  live in `apps/backend/adapters/`.

The modules, by kind:

| Kind       | Modules                                                                                                                                                                                                                        |
| ---------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Platform   | `auth`, `access`, `audit`, `privacy`, `entitlement`, `billing`, `setting`, `notify`, `document`, `search`                                                                                                                      |
| Foundation | `org`, `people`, `roster`, `importer`                                                                                                                                                                                          |
| Daily      | `academic`, `attendance`, `grading`, `learning`, `exam`, `finance`, `communication`, `affairs`, `administration`, `library`, `admission`, `quality`                                                                            |
| Pack       | institution: `tahfizh`, `diniyah`, `boarding`, `vocational`, `preschool`, `inclusive`, `pkbm`, `course`; operations: `hr`, `payroll`, `accounting`, `procurement`, `canteen`, `coop`, `transport`; foundation: `consolidation` |

## Consequences

- A sale, an entitlement, a schema and a folder share one name, so ownership and pricing questions have one answer.
- Each module's package comment says what it owns, so a new feature's home is a lookup, not a debate.
- 42 modules is a lot for one developer. Unbuilt modules cost nothing (a manifest each, booted by
  `TestEachModuleBootsAlone`), and a module that turns out to hide no decision of its own is merged into its
  neighbour before it gets tables.
- Accepted risk: the pesantren packs follow the PRD, not a market benchmark. Their boundaries are checked with the
  first pesantren client before they get tables.

## Alternatives considered

- **A module per screen or noun** (`students`, `guardians`, `teachers`, `timetable`, `report-cards`, `assignments`,
  `announcements`, `messaging`, ...). Many modules would share the same tables and call each other for every change,
  which is coupling without a boundary.
- **Few broad modules** (`sis`, `academics`, `finance`, `operations`). They would not match what is sold, so
  entitlement would need its own map from modules to features, and each module would grow without limit.
- **Separate `health`, `alumni`, `inventory` and `facilities` modules.** Not sold on their own in the PRD; health
  lives with student affairs and boarding, alumni are people whose status is graduated, inventory and maintenance are
  part of `procurement`, and rooms belong to `org`.
