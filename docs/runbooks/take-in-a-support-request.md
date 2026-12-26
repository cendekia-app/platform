# Take in a support request

- Purpose: record every school request, answer it on time, and spot incidents early
- When to use: a school or foundation contacts Cendekia by any channel
- Environments: production
- Owner: the support officer on duty
- Last tested: not yet

The ticket operations work, but the console has no ticket screen yet. Until it ships, keep the same fields in the
restricted support log and enter them later.

## Impact

None on the system. Support runs on working days, 08.00–16.00 WIB; a suspected breach or a unit-wide outage is handled
at any hour.

## Before you start

A console account with the `console_staff` role. You do not need, and must not ask for, database access or a user's
password, PIN or one-time code.

## Steps

1. Ask what the person was trying to do, what they saw, since when, and whether others have it too.

2. Decide whether it is an incident. Any of these goes straight to
   [Respond to an incident](respond-to-an-incident.md): someone saw another person's data, a balance is wrong, data is
   missing, or nobody in a unit can sign in, deposit, hand over or close the day.

3. Record the ticket: foundation, unit, channel, category, reporter's role, time received, and a summary. Write the
   role, never a name, NISN, NIK, phone number or email.

   Check: the summary makes sense to a colleague and identifies nobody.

4. Reply, then record the time of that first reply. It should say what you understood and when you will write again.

   Check: the ticket shows a first response time.

5. Solve it, or pass it on.

   | Request                                       | Do                                                                                      |
   | --------------------------------------------- | --------------------------------------------------------------------------------------- |
   | Cannot sign in                                | [Configure staff sign-in](configure-sign-in.md); the school confirms who the person is  |
   | Someone needs access or a role                | The school's own administrator grants it; Cendekia does not                             |
   | Wrong amount recorded                         | The school records a correction; nobody edits an entry                                  |
   | Wants to see, correct or delete personal data | The school records it as a data subject request; it has its own deadline                |
   | You need to see a school's data to help       | Ask the school for time-limited support access; without it, work from their description |
   | A fault in the product                        | Open a bug with steps on synthetic data; link the ticket number only                    |

6. Resolve the ticket after the reporter confirms, or after two unanswered reminders on different working days.

## Verify

No ticket from today lacks a first response, and every open one has a next date.

## Roll back

Reopen a ticket closed too early; its history stays. If personal data was written in a summary, correct it at once and
tell the incident lead: a summary is the wrong place for it.

## Escalation

The same fault from two units in one day, or a request about money, a child's data or a complaint to an authority, goes
to the owner the same day.

## References

[Support tickets](../specs/0002-core-platform-for-the-pilot.md) (FR-044, FR-045, UX-003, NFR-006)
