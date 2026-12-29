# Take in a support request

- Purpose: record every school request, answer it on time, and spot incidents early
- When to use: a school or foundation contacts Cendekia by any channel
- Environments: production
- Owner: the support officer on duty
- Last tested: not yet

Open **Tiket bantuan** (`/support`) in the admin console. If the console is unavailable, use the restricted
support log and enter the ticket later with its original receipt time.

## Impact

None on the system. Support runs on working days, 08.00–16.00 WIB; a suspected breach or a unit-wide outage is handled
at any hour.

## Before you start

A console account with the `console_staff` role. You do not need, and must not ask for, database access or a user's
password, PIN or one-time code.

## Steps

1. Ask what the person was trying to do, what they saw, since when, and whether others have it too.

2. Check [incident severity](respond-to-an-incident.md#severity) immediately, including for a wrong balance.
   A suspected breach, data loss or a unit-wide failure of sign-in, deposit, handover or daily close is critical.
   A flow degraded for some users, a failed backup or restore drill, or a reconciliation difference is major.
   For either severity, alert the incident lead and **open an incident at once**, even outside support hours.
   Follow [Respond to an incident](respond-to-an-incident.md#steps). Confirm the restricted incident record
   shows the detection time, severity and lead before continuing. Never wait for GitHub or Monday.

3. Open the existing ticket or choose **Catat tiket**. Record foundation, unit, channel, category, reporter's
   role, time received, and a summary. Write the role, never a name, NISN, NIK, phone number or email.

   Check: the summary makes sense to a colleague and identifies nobody.

4. Reply with what you understood and when you will write again. Open the ticket and choose **Catat balasan**
   to record the first reply time.

   Check: the ticket shows a first response time.

5. Solve it, or pass it on.

   | Request                                       | Do                                                                                      |
   | --------------------------------------------- | --------------------------------------------------------------------------------------- |
   | Cannot sign in                                | [Configure staff sign-in](configure-sign-in.md); the school confirms who the person is  |
   | Someone needs access or a role                | The school's own administrator grants it; Cendekia does not                             |
   | Wrong amount recorded                         | The school records a correction; nobody edits an entry                                  |
   | Wants to see, correct or delete personal data | The school records it as a data subject request; it has its own deadline                |
   | You need to see a school's data to help       | Ask the school for time-limited support access; without it, work from their description |
   | A fault or a request that needs a change      | [File the change](#file-the-change) within one working day of receipt                   |

6. Choose **Selesaikan** after the reporter confirms, or after two unanswered reminders on different working days.

## File the change

The duty officer checks **Jenis** on receipt. For every Pilot **Kesalahan aplikasi** (`bug`), **Tabungan**
(`savings_flow`) or **Pertanyaan** (`question`) that needs a change, complete these steps within **one working day**
of receipt. Count Monday to Friday in WIB, excluding national holidays and joint leave. Answer questions that
need no change on the ticket.

1. In [GitHub Issues](https://github.com/cendekia-app/platform/issues), search open issues first. Reuse an exact
   match or choose **New issue → Bug report** for a defect, **Feature** for a new capability or **Task** for
   another change. Describe the
   role, expected and actual behaviour and steps using synthetic data only. Keep ticket text, identifiers,
   screenshots, logs and school details out of public issues and comments. Route sensitive disclosures through
   [SECURITY.md](../../SECURITY.md).
2. On the issue, use **Projects → Cendekia delivery**. Set **Effort** to Low (S), Medium (M) or High (L or XL).
   Record the size in the description. In **Labels**, check `needs-triage` for new work and apply the intake
   label required by [FR-040](../specs/0016-pilot-onboarding-and-proof.md#hardening-from-real-use-ep-22).
3. Reopen the issue and check its text, labels and Effort. Record the issue URL, size and receipt time against
   the ticket in the restricted support log. Never link back to the ticket from GitHub.

If a required label is missing, file on time anyway. Record the intended disposition in the log, flag the gap
to the repository owner immediately under [Issues and labels](../../CONTRIBUTING.md#issues-and-labels) and
recheck **Labels** after sync. Apply the outstanding label and verify it before marking that check complete.

## Monday triage

Before sprint planning each Monday, the duty officer opens every undecided issue from the restricted log,
including any awaiting labels. Fariz decides each one. Record the dated decision in the log and a public-safe
comment on the issue. Remove `needs-triage` and check the issue against the decision.

| Decision     | Action on the GitHub issue                                                                                                                        |
| ------------ | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| This sprint  | Keep the intake label and set **Iteration** to this week in **Cendekia delivery → All items**.                                                    |
| Next release | Replace the intake label with the next-release label from FR-041. Leave it out of this week's iteration.                                          |
| Declined     | Remove the intake label, explain why in the comment, apply `wontfix` and close the issue. Mark it due in the foundation's next report in the log. |

On the first working day of the month, before preparing the next monthly report, the release owner checks
the log for every decline still due for that foundation. Include each request, decision and reason in plain
Indonesian in the report's notes. Compare the PDF with the log before sending. After delivery, record the
report month and send time against each decline. Carry forward any item decided after the last send.

## Check the sprint reserve

While v0.2.x is open, Fariz plans the Monday–Friday sprint in **Cendekia delivery → All items** after triage.

1. Check this week's **Iteration** against the sprint plan. Record total available hours after absences in
   a dated planning entry in the restricted support log. Reserve
   at least 40% for Pilot changes before selecting features. List issue numbers and estimated hours alongside
   each other. Effort sizes are categories, so do not count issues or add sizes.
2. Schedule ready Pilot issues first. Use spare reserve for ready next-release Pilot items before new features.
   When pulling one forward, change its decision to this sprint and update its labels and iteration.
3. Check that `100 × scheduled Pilot hours ÷ available hours` is at least 40% and total planned hours fit.
   If short, move features out and pull in ready Pilot work. If both queues run out, show the original reserve,
   hours used and unused hours released separately. Never count feature hours toward Pilot coverage.

## Verify

No ticket from today lacks a first response, and every open one has a next date.

## Roll back

Reopen a ticket closed too early; its history stays. If personal data was written in a summary, correct it at once and
tell the incident lead: a summary is the wrong place for it.

For a wrong decision, have Fariz correct the issue comment, labels, iteration and log, then recheck the reserve
and pending report notes. If personal data reached GitHub, start the incident procedure immediately.

## Escalation

The same fault from two units in one day, or a request about money, a child's data or a complaint to an authority, goes
to the owner the same day.

## References

[Support tickets](../specs/0002-core-platform-for-the-pilot.md) (FR-044, FR-045, UX-003, NFR-006)
· [Pilot triage](../specs/0016-pilot-onboarding-and-proof.md#ac-018-c8-notice-pilot-feedback-reaches-triage) (AC-018)
· [Sprint planning](../ROADMAP.md#sprint-rhythm)
