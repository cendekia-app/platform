# Erase a notification address

- Owner is the privacy operations team.
- Use this procedure for an approved erasure in development, staging or production.
- Staging verification is pending.

## Impact

This permanently removes suppression and every matching delivery in one unit, including pending mail, encrypted links
and address hashes. Other units and the staff inbox stay unchanged. New mail can be sent if the address is added again.

## Before you start

Only an authorized maintenance operator may run this job. Verify the approved deletion request, unit and address in the
restricted case record. The job records a request ID for traceability. It cannot check approval against the unfinished
privacy request API. Stop if approval or scope is uncertain.

Remove the address from upstream sources and let outstanding writes finish. Use the target environment's protected
maintenance runner with the application database role and the same digest key used to queue mail. Keep the address out
of arguments, environment variables, shell history and logs.

## Steps

1. Connect a protected input stream containing just the approved address to standard input. Run the job binary in the
   approved environment with the two UUIDs from the case.

   ```sh
   job erase-address <unit-id> <approved-request-id>
   ```

2. Check for exit code zero and a log entry saying `notification address erased` with both IDs. Record that receipt in
   the case. A repeat after successful erasure also succeeds. A receipt confirms the transaction committed, including
   when there were no matching rows.
3. On failure, check the target environment, role and approval again before retrying. Repeat only for other units
   explicitly covered by the approval. Continue the remaining privacy actions separately.

## Rollback

Deletion is irreversible. For a mistaken erasure, stop further runs and notify the privacy lead with the request and unit
IDs. Do not replay deleted mail.
