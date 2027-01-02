# Runbooks

A runbook is a step-by-step procedure for operating Cendekia: something to do under pressure, at 2 a.m., by someone
who did not build the system. It says what to run and how to tell that it worked, not why the system is designed
that way (that is in the [ADRs](../adrs/README.md) and [specs](../specs/README.md)).

## When to write one

- Every alert that can page someone links to a runbook.
- Every routine operation that touches production: deploys, migrations, backups and restores, rotating secrets,
  quota changes.
- After an incident, for any step that had to be worked out on the spot.

## How

1. Copy [template.md](template.md) to `short-title.md` (named after the task, for example `restore-from-backup.md`).
2. Use exact commands with placeholders in `<angle-brackets>`, and say which environment each step targets.
3. Every step that changes something has a check that proves it worked, and the runbook ends with a rollback.
4. Test it in staging before it is merged, and record the date under "Last tested". Update it whenever a step turns
   out to be wrong; a runbook that is out of date is worse than none.

Never put secrets, real personal data, or customer names in a runbook; refer to where the secret lives instead.

## Index

| Runbook                                                         | Purpose                                                          | Last tested |
| --------------------------------------------------------------- | ---------------------------------------------------------------- | ----------- |
| [Mark environment database](mark-environment-database.md)       | Set `cendekia.environment` on development/staging Neon databases | —           |
| [Configure staff sign-in](configure-sign-in.md)                 | Verify invitations, MFA and session limits                       | Not yet     |
| [Seed console membership](seed-console-membership.md)           | Grant or remove approved console access                          | Not yet     |
| [Replay a dead-lettered event](replay-a-dead-lettered-event.md) | —                                                                | Not yet     |
| [Investigate a ledger difference](ledger-difference.md)         | Triage a failed check or ledger mismatch                         | Not yet     |
| [Pay out savings](pay-out-savings.md)                           | Run a payout day and find a pupil who is missing from it         | Not yet     |
| [Purge superseded identifiers](purge-identifiers.md)            | Retry retention after failure or restore                         | Not yet     |
| [Purge expired uploads](purge-uploads.md)                       | Configure the files bucket and retry failed deletions            | Not yet     |
| [Resolve blocked custody](resolve-blocked-custody.md)           | Handle credits blocked by closed accounts                        | Not yet     |
| [Respond to an incident](respond-to-an-incident.md)             | Contain an incident, keep evidence, notify on time               | Not yet     |
| [Send a breach notice](send-a-breach-notice.md)                 | Written notice within 24 hours, with Indonesian templates        | Not yet     |
| [Release a version](release-a-version.md)                       | Move a tested version to staging, then production                | Not yet     |
| [Roll back a release](roll-back-a-release.md)                   | Return traffic to the last version that worked                   | Not yet     |
| [First production deploy](first-production-deploy.md)           | Bring up production once and rehearse it with made-up data       | Not yet     |
| [Take in a support request](take-in-a-support-request.md)       | Answer tickets, triage Pilot changes and reserve sprint capacity | Not yet     |
| [Restore from backup](restore-from-backup.md)                   | Check a missed backup and recover to an isolated database        | Not yet     |
| [Run the monthly restore drill](restore-drill.md)               | Verify the recovery time and investigate failed steps            | Not yet     |
| [Pay out savings](pay-out-savings.md)                           | Run a payout day and find a pupil who is missing from it         | Not yet     |
| [Erase a notification address](erase-notification-address.md)   | Remove delivery and suppression records for an approved request  | Not yet     |
| [First staging deploy](first-staging-deploy.md)                 | Bring up staging once with made-up data                          | Not yet     |
