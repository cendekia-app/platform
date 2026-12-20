# Seed console membership

Use this procedure for an approved internal support account. Record the approval reference, account UUID and
administrator UUID in the restricted access log. Verify the account belongs to the internal console and has MFA.
School accounts are ineligible. Stop if the account or the approval cannot be verified.

1. Have the database administrator use the controlled provisioning connection that can write through forced RLS.
   The application and console logins cannot seed membership. In psql, bind `account_id` and `administrator_id`
   to the verified UUIDs.
2. Run the transaction below. Verify that one row was inserted with the expected IDs. Use `COMMIT` if they match
   or `ROLLBACK` otherwise. A duplicate means membership already exists. Roll back and verify the original approval.

   ```sql
   BEGIN;
   INSERT INTO access.console_member (account_id, created_by)
   VALUES (:'account_id'::uuid, :'administrator_id'::uuid)
   RETURNING account_id, created_by, created_at;
   ```

3. Ask the support operator to sign in with MFA and confirm they can open the ticket list. Membership alone does
   not authorize support access to a school. Record the result in the access log.

## Rollback and offboarding

Remove the provisioned row using the same controlled connection. Check the returned UUID before committing.
Confirm the console rejects a new ticket list request and record the removal.

```sql
BEGIN;
DELETE FROM access.console_member WHERE account_id = :'account_id'::uuid RETURNING account_id;
-- COMMIT after verification, otherwise ROLLBACK.
```
