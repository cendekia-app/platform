# 0086. School meals

Status: Adopted for build under Fariz's delegation, 2026-12-27; awaiting his review
Owner: Fariz
Lane: 3
Release: v1.0.0
Epics: EP-70
Modules: meals, roster, access, audit, org, privacy, people, apps/frontend/web
Updated: 2026-12-27

## Objective

Prepare a week's menus. Let the school officer reconcile each delivery from a Satuan Pelayanan Pemenuhan Gizi (SPPG) or a service from the boarding kitchen, from planned portions to class handoff and returns. Preserve the distinction between a missing allergy record and an affirmative statement from the family. See [D106](../plans/decisions.md#d106).

## Evidence

Read on 27 December 2026. Programme documents give programme years, not an academic year. No publication date or school year found on undated product pages.

- [BGN decision 401.1/2025](https://cdn-web.bgn.go.id/juknis/01KFZQGR85YKY1HRMNDK4RRM1P.pdf), 29 December 2025 for FY 2026, describes alternatives for food restrictions. Distinguish the school receiving food from an SPPG accounting for funding.
- [Kemendikdasmen's implementation guide](https://repositori.kemendikdasmen.go.id/35485/1/2NthF0FLQZSVcwEnUwtWWhLykMArPPgeQOdW07QU.pdf#page=28) describes transit, a sample check before eating, class distribution, returns and incident reporting. The [2025 training module, pp. 81–82](https://sma.kemendikdasmen.go.id/cms-sma/flip/ebook/2026/93719d90-5d0c-46d7-b6a1-c0d67f618a63/44270aa6-96d9-4462-9ed1-b35007cef126-1502045321.pdf#page=92) illustrates school reporting of time, packaging, general and special portions, rejection reasons and special events. Schools still use the official channel for names, contacts, health reporting and evidence. Confirm current local forms before enabling.
- [MTsN 10 Sleman](https://mtsn10sleman.sch.id/mtsn-10-sleman-sambut-antusias-program-makanan-bergizi-gratis-mbg/), 9 September 2025, describes a handoff per class. [IDN Boarding School](https://psb.idn.sch.id/faq), undated, describes breakfast, lunch, dinner, changes for fasting, and family allergy information. A kitchen needs more than a single lunch column.
- [Connecticut school nutrition](https://portal.ct.gov/sde/nutrition/production-records-for-school-nutrition-programs/required-elements) distinguishes planned quantities from substitutions. [LINQ](https://content.linq.com/sn/Content/Menus/Production%20Records%20Entry.htm) separates planned and leftover meals. [SchoolGrid](https://schoolgrid.co.uk/products/kitchengrid/) connects safety logs with portions. [ParentPay](https://www.parentpay.com/wp-content/uploads/2021/05/ParentPay-Meal-Manager-.pdf#page=4) illustrates ordering by class with special diets. These are examples from abroad.

## Requirements and user experience

- FR-001. The office chooses a service on a Monday to Sunday menu, with navigation across weeks. Select a school date, a meal including dawn or breaking the fast, and the school kitchen or MBG with SPPG name. Enter a menu, an alternative for special portions, classes and counts per class. Suggest current enrolment. Count standard and special portions separately. Allow copying the plan to another day, editing until receipt and cancellation before receipt. The planning operator is the duty officer. The principal can review the register.
- FR-002. For an open service today, only its duty officer can deliberately open the allergy check for a planned, unserved class. Use active enrolment for today. Show just the name and allergy field from health biodata for pupils with current processing permission for school_meals. Show incomplete coverage. Keep unknown values separate from recorded answers. Recheck on each open. Close when hidden. No automatic request, retry, persistent cache, printing or overlay of other medical data. All access is audited before release. The officer still verifies the arrangement with the family and the health team.
- FR-003. At receipt count general and special portions. Note the time, packaging, refused quantities, reason and the outcome of the school's checks. Separate the two available balances. Record a failed check as a stop. For MBG include the handover document reference. A kitchen uses the same checklist at dispatch. A note records observations and follow-up. The app makes no safety determination.
- FR-004. Use the plan as a handoff checklist on the phone. Enter actual regular and special portions and affirm that restrictions were checked. Include zero for an absent class. Show shortages and keep other class counts intact when correcting one. A failed check prevents every handoff.
- FR-005. Close after accounting for every class or a stop. Record container returns, leftovers and incident action or the reference to a separate report without individual names or symptoms. Print the school's summary with menu, source, plan, check, class totals, rejects, remainder and follow-up. No personal health information in that report. The school retains and submits source documents.
- BR-001. Use the unit's day. No handoff before receipt, on a stopped batch, on another day, over plan or over available stock of either kind. Outstanding paperwork can be closed later. Keep a closed service immutable. Every change requires an active unit employee with a permitted role.
- BR-002. Keep health data in People. Require the existing sensitive permission and biodata flag in addition to meals access and duty. Do not parse the health post's mixed narrative. Never infer that an unrecorded allergy means a meal is safe. Do not create individual diet classifications.
- NFR-001. Optional pack and flag meals.kitchen off by default. Unit isolation, audit without free text, no clinical advice, anthropometry, automatic government submission, nutrition score, external service, catering stock ledger, finance or menu matching. The school handles emergency response, detailed incident reports, contact information and required educational reporting separately.

## Contract

Under `/meals`. The week query takes optional `day` to select the school week. GET returns 200 and private, no-store responses. POST takes Idempotency-Key and returns 201 with MealSaved (id, version). Changes require If-Match, 428 if missing and 412 if stale. See [0005](0005-roles-and-permissions.md).

| Method and path                                | Operation         | Permission             | Body             |
| ---------------------------------------------- | ----------------- | ---------------------- | ---------------- |
| GET `/servings`                                | listMealWeek      | `meals.service.read`   | MealWeek         |
| GET `/servings/{id}/classes/{group}/allergies` | readMealAllergies | `meals.allergy.read`   | AllergyCheck     |
| POST `/servings`                               | planMeal          | `meals.service.create` | MealPlan         |
| POST `/servings/{id}/revise`                   | reviseMeal        | `meals.service.update` | MealPlan         |
| POST `/servings/{id}/cancel`                   | cancelMeal        | `meals.service.cancel` | MealCancellation |
| POST `/servings/{id}/receive`                  | receiveMeal       | `meals.receipt.create` | MealReceipt      |
| POST `/servings/{id}/distribute`               | distributeMeal    | `meals.handoff.update` | MealHandoff      |
| POST `/servings/{id}/finish`                   | finishMeal        | `meals.service.close`  | MealReturn       |

| Status | Problem              | Title                                                     |
| ------ | -------------------- | --------------------------------------------------------- |
| 403    | meals-off            | Sekolah belum membuka layanan makan                       |
| 409    | meals-staff          | Akun Anda belum terhubung ke data pegawai                 |
| 404    | not-found            | Menu tidak ditemukan                                      |
| 422    | idempotency-conflict | Catatan berbeda sudah memakai nomor kiriman ini           |
| 403    | meals-duty           | Minta petugas yang bertanggung jawab memeriksa data       |
| 422    | meals-fields         | Periksa menu, rombel, dan jumlah porsi                    |
| 409    | meals-repeat         | Menu sudah ada. Buka menu yang tersimpan                  |
| 409    | meals-stage          | Periksa tanggal dan tahap pembagian                       |
| 422    | meals-balance        | Porsi melebihi jatah atau sisa makanan. Periksa jumlahnya |
| 422    | meals-incomplete     | Catat pembagian untuk setiap rombel lebih dulu            |

## Data and threats

- Meals owns serving and meal_request. Persist the dated menu, staff ID, named class allocations, receipt and returns, plus a version and call receipts with digests. No list of individual participants or copied allergy data. Keep unit-specific export and forced RLS. Scope replay to the actor and payload, reject stale changes and serialise writers.
- One active service per school day, meal slot and source. Preserve cancellation reasons. Restrict changes to the duty officer. No money or approval workflow. A stopped service cannot be approved for distribution by anyone. Record any replacement separately after closing the stop.
- Minimise exposure of health information. Check the source permission, class, duty, consent and current active pupils before revealing records. Do not return other health answers. Fail closed on audit errors. Reopen for a fresh check. Assign no safety meaning to an empty answer, a count or a checkmark.

## Acceptance

- AC-001. Plan a week with multiple slots and sources. Edit before receipt, reject duplicate service, support cancellation, use school day.
- AC-002. Read allergies with consent for a scheduled class only, audit each read and exclude other fields. Deny other staff, classes, inactive pupils, revoked consent, switched-off biodata and completed work.
- AC-003. Record intake and checks. Reject impossible quantities, block failed batches, race handoffs, correct counts and reconcile both balances including zero.
- AC-004. Require all classes or a stop for closure. Keep a frozen summary for the school, without pupil details.
- AC-005. Verify unit and family isolation, role and staff, switch, lapse, idempotency, conflicting key, contention, stale version, audit, matrix and school copy.
- AC-006. Run the school journey on the real API at 360 and 1280 px, including explicit allergy review and the printable record.
