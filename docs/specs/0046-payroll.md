# 0046. Payroll: monthly pay, PPh 21, BPJS and payslips

Status: Adopted for build under Fariz's delegation, 2026-12-25; awaiting his review
Owner: Fariz
Lane: 3
Release: v0.8.0
Epics: EP-56
Modules: payroll, academic, people, access, audit
Depends on: 0005 (permissions), 0006 (flags), 0007 (staff), 0009 (audit), 0035 (teaching journal)
Updated: 2026-12-25

## Objective

The treasurer prepares the pay of one month in minutes, the principal sees what changed since last month and approves, and every staff
member reads their own payslip on a phone. Tax and BPJS follow the rules in force in that month, and the same month always gives the same
result.

## Evidence and assumptions

All texts were opened and read on 25 December 2026.

- Monthly PPh 21 is the monthly average rate (TER) times gross income; category A, B or C follows the PTKP status on 1 January.
  [PP 58/2023](https://peraturan.go.id/files/pp-no-58-tahun-2023.pdf), article 2 and annex, in force since 1 January 2024.
- In December, or in the last month of work, the tax of the whole year is calculated at the article 17 rates and the tax withheld before is
  taken off. What was withheld too much goes back to the employee.
  [PMK 168/2023](https://jdih.kemenkeu.go.id/api/download/e60a82e0-b218-40f5-9d18-b924aa1e11ce/2023pmkeuangan168.pdf), articles 15 and 21.
- Gross income includes the employer's JKK, JKM and JKN premiums, not its JHT and pension contributions (same, articles 5 and 7). Deducted
  are job cost of 5%, at most Rp500.000 a month and Rp6.000.000 a year (article 10), the employee's own JHT and pension contributions, and
  compulsory zakat paid through the employer. Taxable income is rounded down to whole thousands (article 8).
- A married woman counts as TK/0 unless she shows that her husband has no income (article 9).
- Somebody who is not a permanent employee and is paid monthly pays TER times gross, without a yearly calculation (articles 12 and 16).
- PTKP is Rp54.000.000, plus Rp4.500.000 when married and for each of at most 3 dependants. Rates are 5% to Rp60 million, 15% to Rp250
  million, 25% to Rp500 million, 30% to Rp5 billion and 35% above.
  [UU 7/2021](https://peraturan.go.id/files/uu7-2021bt.pdf).
- JKK is 0,24, 0,54, 0,89, 1,27 or 1,74% by risk class; JKM is 0,30%; the wage is basic pay plus fixed allowances.
  [PP 44/2015](https://peraturan.go.id/files3/pp-no-44-tahun-2015_asli.pdf), articles 16, 18 and 19.
- JHT is 3,7% by the employer and 2% by the employee (PP 46/2015, article 16). Pension is 2% and 1%, up to a wage ceiling that BPJS sets every
  year (PP 45/2015, articles 28 and 29).
- JKN is 4% by the employer and 1% by the employee (Perpres 64/2020, article 30), on a wage of at least the minimum wage of the regency or
  province and at most Rp12.000.000 (Perpres 59/2024, article 32).
- **Not settled:** the pension wage ceiling of 2026. The [BPJS page](https://www.bpjsketenagakerjaan.go.id/penerima-upah.html) still
  shows Rp10.547.400; Rp11.086.300 was found only in press quoting BPJS. So the school enters the ceiling itself, with its source.
- Coretax takes monthly withholding (BPMP) as XML with the NIK of every employee and the NPWP of the withholder
  ([official template](https://pajak.go.id/id/kenali-coretax/spt-tahunan/template-xml)). Cendekia keeps neither.
- Assumption: contributions are rounded to the nearest rupiah and tax is rounded down. No text read says how.

## Non-Goals

- Bank account numbers and transfer files. The office exports names with net pay.
- The Coretax XML file and BPJS upload files. The tax screen lists the columns of the BPMP template, without NIK and NPWP.
- Tax borne by the school (gross-up, tax allowance), foreign employees, daily wages and pensions.
- Postings into the books. The run shows the journal; [0053](0053-institution-accounting.md) owns the books.
- Loans to staff, overtime and pay by attendance.

## Requirements

### Setup

- FR-001: The treasurer shall keep pay components: fixed earnings, changing earnings, pay per lesson, deductions and zakat.
- FR-002: The treasurer shall keep for each staff member the tax status, permanent or not, the BPJS programmes and an amount per component.
- FR-003: Where a person was paid by this school before Cendekia in the same year, the treasurer shall enter the months, gross income,
  pension contributions, zakat and tax so far, for the yearly calculation.
- FR-004: The treasurer shall keep the school's JKK rate, pension wage ceiling and minimum wage, each time with a first month and a source.
- FR-005: Payroll shall show the national rates in force with their legal source and first day. No user can change them.

### A month

- FR-006: When the treasurer opens a month, payroll shall make a slip for everyone with a pay setup who worked at the school in that month,
  and name who worked there without one.
- FR-007: Lessons on a slip shall start from the lessons taught in the teaching journal of that month. The treasurer may change them.
- FR-008: While the run is a draft, the treasurer shall change the lines of a slip, such as a holiday allowance or a correction, and mark
  somebody's last month of work.
- FR-009: If a needed rate is missing for that month, then payroll shall refuse and say which.
- FR-010: In December, and in the last month of work, payroll shall calculate the tax of the year for permanent employees and give back what
  was withheld too much.
- FR-011: If somebody's net pay is below zero, or an earlier month of the year is not approved, then payroll shall refuse to submit.
- FR-012: When the treasurer submits, the principal shall see totals, each person's net pay and the difference from the month before, and
  approve, or return it with a note.
- FR-013: Who submitted a run shall never approve it. An approved run shall never change.
- FR-014: When an approved run turns out wrong before payment, the principal shall void it with a reason, unless a later month exists. After
  payment a correction goes into a later month.
- FR-015: When the treasurer marks a run as paid, each person shall see their payslip.

### Reading

- FR-016: Staff shall read and print only their own payslips.
- FR-017: The treasurer and the principal shall see the tax and BPJS amounts of a month per person, and export them.
- FR-018: The run shall show a balanced journal: pay and employer contributions against net pay, tax, BPJS and other deductions.
- FR-019: When any write succeeds, payroll shall audit it in the same transaction without names and amounts of a person.

## Business Rules

- BR-001: Net pay is earnings minus the employee's contributions, deductions, zakat and tax.
- BR-002: The BPJS wage is the sum of fixed earnings. A minimum wage counts for JKN, the ceilings for JKN and pension.
- BR-003: Runs of one year go in order. A month cannot start while an earlier run of that year is open.
- BR-004: A slip keeps the rates it used. Later changes of a rate or a setup never touch it.
- BR-005: A changing earning may be negative on a slip, to take back what was paid too much. The earnings together are never negative.

## User experience

- UX-001: "Penggajian" opens on the month that needs work, with one main action for its state.
- UX-002: The principal sees the largest differences without searching: a column with the change from the month before.
- UX-003: A payslip shows net pay first, then earnings and deductions, and in the last month how the yearly tax was calculated.
- UX-004: Words: Gaji bersih, Penghasilan, Potongan, Slip gaji, Ajukan, Setujui, Kembalikan, Batalkan, Tandai sudah dibayar.

## Contract

Base `/api/v1/payroll`. Changes take `If-Match`; creations take `Idempotency-Key`.

| Operation            | Method and path                   | Permission             | Success | Errors (codes)                                                        | Covers                 |
| -------------------- | --------------------------------- | ---------------------- | ------- | --------------------------------------------------------------------- | ---------------------- |
| `listPayComponents`  | GET /components                   | `payroll.setup.read`   | 200     | —                                                                     | FR-001                 |
| `createPayComponent` | POST /components                  | `payroll.setup.update` | 201     | `payroll-component-exists`                                            | FR-001                 |
| `updatePayComponent` | PUT /components/{componentId}     | `payroll.setup.update` | 200     | `payroll-component-exists`                                            | FR-001                 |
| `listPaySetups`      | GET /staff                        | `payroll.setup.read`   | 200     | —                                                                     | FR-002                 |
| `getPaySetup`        | GET /staff/{staffId}              | `payroll.setup.read`   | 200     | `not-found`                                                           | FR-002, FR-003         |
| `savePaySetup`       | PUT /staff/{staffId}              | `payroll.setup.update` | 200     | `not-found`                                                           | FR-002, FR-003         |
| `getPayRates`        | GET /rates                        | `payroll.setup.read`   | 200     | —                                                                     | FR-004, FR-005         |
| `savePayRates`       | PUT /rates/{month}                | `payroll.setup.update` | 200     | —                                                                     | FR-004                 |
| `listPayRuns`        | GET /runs                         | `payroll.run.read`     | 200     | —                                                                     | FR-012                 |
| `createPayRun`       | POST /runs                        | `payroll.run.update`   | 201     | `payroll-month-exists`, `payroll-month-order`, `payroll-rate-missing` | FR-006, FR-007, FR-009 |
| `getPayRun`          | GET /runs/{runId}                 | `payroll.run.read`     | 200     | `not-found`                                                           | FR-012, FR-017, FR-018 |
| `rebuildPayRun`      | POST /runs/{runId}/rebuild        | `payroll.run.update`   | 200     | `payroll-run-closed`, `payroll-rate-missing`                          | FR-006                 |
| `savePaySlip`        | PUT /runs/{runId}/slips/{staffId} | `payroll.run.update`   | 200     | `payroll-run-closed`, `payroll-rate-missing`                          | FR-008, FR-010         |
| `submitPayRun`       | POST /runs/{runId}/submission     | `payroll.run.update`   | 200     | `payroll-run-closed`, `payroll-net-negative`                          | FR-011                 |
| `decidePayRun`       | POST /runs/{runId}/decision       | `payroll.run.approve`  | 200     | `payroll-own-run`, `payroll-run-closed`, `payroll-month-order`        | FR-012 to FR-014       |
| `payPayRun`          | POST /runs/{runId}/payment        | `payroll.run.update`   | 200     | `payroll-run-closed`                                                  | FR-015                 |
| `listMyPayslips`     | GET /my-payslips                  | `payroll.payslip.read` | 200     | `payroll-no-staff-record`                                             | FR-016                 |

Everything needs the flag `payroll.pay_runs`, off by default. Without it an operation answers `payroll-off`.

Permissions: the treasurer prepares, the principal reads and approves, and all staff roles read their own payslips. The operator, tellers and
teachers see nobody else's pay.

## Data

| Table                   | Holds                                                                                  |
| ----------------------- | -------------------------------------------------------------------------------------- |
| `payroll.national_rate` | Dated legal rates with their source. Same for every school; the app role only reads it |
| `payroll.school_rate`   | The school's dated JKK rate, pension ceiling and minimum wage with a source            |
| `payroll.component`     | Pay components                                                                         |
| `payroll.setup`         | One row per paid staff member, with what was paid before Cendekia                      |
| `payroll.setup_amount`  | Amount per component and person                                                        |
| `payroll.run`           | One row per month that is not void                                                     |
| `payroll.slip`          | One row per person and run: lines, contributions, tax, net pay and rates used          |

All but `national_rate` carry `unit_id`, `FORCE ROW LEVEL SECURITY` and the tenancy policy, and join the school data copy. A trigger refuses
any change of a slip outside a draft run. Money is `bigint`, rates are whole hundredths of a percent.

## Threat model

| Risk                                    | Control                                                                                    |
| --------------------------------------- | ------------------------------------------------------------------------------------------ |
| Staff read a colleague's pay            | Own payslips only, found by the caller's staff record; reading a run or setup is audited   |
| Treasurer raises their own pay          | A second account approves; the approver sees the difference; both kept by a database check |
| A run changes after approval            | Database trigger and state check under a lock                                              |
| Two people start or move the same month | One lock per school and a unique month                                                     |
| A wrong or old rate                     | Rates carry source and first day; slips keep what they used; missing rates stop the run    |
| Pay amounts in logs or audit            | Audit holds states, months and counts only                                                 |
| Another unit reads anything             | Forced row-level security                                                                  |

## Acceptance Criteria

- AC-001 (FR-010): the worked example of a permanent employee in PMK 168/2023 gives the same tax in every month and in December.
- AC-002 (FR-001 to FR-005): the treasurer sets up pay; others are refused; national rates name their source.
- AC-003 (FR-006 to FR-009): slips follow setup, journal and rates in force; a missing rate is named.
- AC-004 (FR-011 to FR-014): a run moves only through its states, in order of months, by two accounts, also when requests race.
- AC-005 (BR-001, FR-018): for any pay, parts add up to net pay, the journal balances, and tax over the year equals the yearly calculation.
- AC-006 (FR-013): the database refuses to change a slip of an approved run.
- AC-007 (FR-015, FR-016, FR-019): a teacher reads only their own paid slips; another unit sees nothing; audit holds no name or amount.
- AC-008: set up, run, approve, pay and read a payslip at 360 px and 1280 px on the real API.

## Open Questions

- For Fariz: who approves the pay of the principal? Built as: the principal approves the whole run, their own slip included.
- For Fariz: somebody paid by two schools of one foundation has one withholder for tax. Each school calculates apart today, so the tax of
  such a person must be combined by hand. Decide before a foundation with shared teachers uses this.
- For Fariz: may Cendekia keep the NIK of staff and the NPWP of the school? Without them there is no Coretax file.
- For Fariz: a tax adviser should check this spec once before a school pays with it, also for civil servants with extra pay from the school.
- For Fariz: how long are pay data kept? Nothing removes them yet.

## Changes

- 25 December 2026: first version.
