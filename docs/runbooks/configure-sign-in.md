# Configure and verify staff sign-in

- Purpose: Restrict sign-in to invited staff and board members and verify recovery.
- When to use: Before enabling a new environment and after changing identity settings.
- Environments: Development and staging. Production requires a separately approved release.
- Owner: Identity operations
- Last tested: Pending a staging Clerk instance

## Impact

A shorter session lifetime can sign users out. Disabling a sign-in method can lock out operators.
Schedule the change with school support and retain a second authorized administrator for recovery.

## Before you start

Use the Clerk dashboard for the target instance. Confirm its application origin and the environment's secret
references for the API, worker and reconciliation job. Record the previous settings without keys, login addresses,
tickets or recovery codes. Use only synthetic identities in a sandbox.

## Steps

1. Restrict registration to invitations. Enable Google and email codes, and disable password sign-in.
   Confirm that an uninvited address cannot register and no password prompt appears.
2. Enable authenticator apps and recovery codes. Verify that an invited operator must complete a second factor
   before opening the unit. Keep role enforcement in the application.
3. Confirm the session limits with the release owner. Spec 0003 proposes seven days maximum and twelve hours idle.
   Set both limits in the target instance and read them back.
4. Send an invitation in the application. Check that exactly one message arrives. Resend it and verify the first
   link fails. Accept the second link using the intended verified address, then repeat with Google on another account.
5. Reset a synthetic account from another authorized account. Verify that old sessions end, the user must enrol
   again and a replacement address can sign in only after accepting the relink.

6. For the internal console, put a Cloudflare Access policy that admits only Cendekia staff in front of the admin
   site. Build it with `VITE_APP_ENV`, the environment's https `VITE_API_URL` and its Clerk publishable key; a build
   without them refuses to start. Add the console's origin to the API's `CORS_ORIGINS`, then seed the first member
   with [Seed console membership](seed-console-membership.md).

## Recover a sign-in nobody at the school may move

A school with one principal has nobody who may move that principal's sign-in to a new address, and neither may anybody
move the sign-in of a person who holds a role in a school where the caller holds none.

1. Confirm the person's identity outside email: call the school's number on the signed agreement and have the foundation
   confirm the request in writing. Record who confirmed it and when.
2. In the Clerk dashboard, open the existing user. Add the new address, have the person verify it, make it primary and
   remove the old one. Do not create a second user: the account in Cendekia stays linked to this one.
3. End the user's sessions and remove the second factor, so the person enrols again.
4. Tell the foundation's contact that the address changed.

## Verify

For the console, open its address in a private window and expect the Access page first. Sign in with three synthetic
accounts and expect the entry card, never a menu or a record: a school account, a console account without a second
factor, and a console account without membership. Then a full member reaches the page they asked for.

After inactivity exceeds the configured limit, request a protected page. Expect HTTP 401 and a return to sign-in.
Repeat at the absolute lifetime with an active session. Verify that deactivation denies writes immediately and reads
within one minute. Check for one audit entry per transition. Record the instance environment, date and outcomes only.

## Roll back

Restore the recorded instance settings and repeat the administrator sign-in check. Revoked sessions and removed
factors cannot be restored. Have affected users sign in and enrol again.

## Escalation

If bans fail, keep the local denial in place. Check worker delivery and the nightly reconciliation job. Escalate
persistent provider failures to identity operations with the environment and failure time. Follow the
[dead-letter procedure](replay-a-dead-lettered-event.md) for failed relay deliveries.

## References

[Identity and sign-in, spec 0003](../specs/0003-identity-and-sign-in.md)
