# Erase a notification address

- Owner is the privacy operations team.
- Use this procedure for an approved erasure in development, staging or production.
- Staging verification is pending.

## Impact

This permanently removes suppression and every matching delivery in one unit, including pending mail, encrypted links
and address hashes. Other units and the staff inbox stay unchanged. New mail can be sent if the address is added again.

## Before you start

Only Fariz may hold the job-invoker IAM role. IAM controls access. The job cannot verify approval against the privacy
request API. Verify the approved deletion request, units and address in the restricted case record. Use the support
ticket ID as the receipt reference for traceability. Stop if approval or scope is uncertain.

The address digest is global, but each transaction deletes rows in one unit. Run the job once for every unit that
holds the address, after confirming that the approval covers each unit.

Remove the address from upstream sources and let outstanding writes finish. Use the target environment's protected
maintenance runner with the application database role and the same digest key used to queue mail. Keep the address out
of arguments, environment variables, shell history and logs.

## Steps

1. Connect a protected input stream containing just the approved address to standard input. Run the job binary in the
   approved environment with the two UUIDs from the case.

   ```sh
   job erase-address <unit-id> <receipt-ref>
   ```

2. Check for exit code zero and a log entry saying `notification address erased` with only the receipt reference. Record each unit and receipt in
   the case. A repeat after successful erasure also succeeds. A receipt confirms the transaction committed, including
   when there were no matching rows.
3. On failure, check the target environment, role and approval again before retrying. Repeat only for other units
   explicitly covered by the approval. Continue the remaining privacy actions separately.

## Rollback

Deletion is irreversible. For a mistaken erasure, stop further runs and notify the privacy lead with the request and unit
IDs. Do not replay deleted mail.
