# Replay a dead-lettered event

- Purpose: find the events a handler gave up on and run them through that handler again.
- When to use: the worker logged `event dead-lettered`, or a module's effect of an event (an opened savings account, an access cache change) is missing.
- Environments: development | staging | production
- Owner: the engineer on call; production access needs Fariz.
- Last tested: not yet in an environment. The replay itself is covered by `TestRelayDeadLettersPoison` and `TestRelayRedeliveryIsProtectedByOnce`.

## Impact

Nothing changes for users until the event is replayed. The replay runs the handler again on the next relay pass, a few seconds later. No alert fires for a dead letter yet: it is only a log line (see References).

## Before you start

- Use an approved database login with the [relay privileges](../../apps/backend/modules/finance/migrations/0004_outbox_relay.sql) and [failure table grants](../../apps/backend/modules/finance/migrations/0013_add_outbox_failure.sql). The replay needs permission to delete a failure and update `published_at` under forced row-level security. Set `RELAY_DATABASE_URL` in the session to that connection. Never use the application role.
- Fix the cause first. A poison event (a payload the handler cannot decode, an unknown value, a unit mismatch) fails again until the handler or the data is corrected. A handler that only failed during an outage can be replayed at once.
- Tell the module's owner before replaying in production.

## Steps

1. List the dead letters of a module. Each module with an outbox has its own `outbox_failure` table (`finance`, `people`, `roster`, `billing`). No payload is stored; use the event ID to read the event from `outbox`.

   ```sh
   psql "$RELAY_DATABASE_URL" -c "SELECT event_id, handler, event_name, unit_id, attempts, error_class, dead_at
     FROM finance.outbox_failure WHERE dead_at IS NOT NULL ORDER BY dead_at"
   ```

   Check: the row for the event and handler you expect, with its `error_class` (for example `*json.SyntaxError`).

2. Replay one dead letter: delete its failure row and mark the event unpublished again. One transaction, so the relay never sees one without the other.

   ```sh
   psql "$RELAY_DATABASE_URL" <<'SQL'
   BEGIN;
   DELETE FROM finance.outbox_failure WHERE event_id = '<event-id>' AND handler = '<handler>';
   UPDATE finance.outbox SET published_at = NULL WHERE id = '<event-id>';
   COMMIT;
   SQL
   ```

   Check: both statements report one row.

3. Wait one relay pass. The relay delivers the event again to every handler that has no dead letter for it. A handler that already did its work skips it, because it records itself with `event.Once`. Handlers that do not use `event.Once` must be idempotent by their own means.

## Verify

```sh
psql "$RELAY_DATABASE_URL" -c "SELECT published_at FROM finance.outbox WHERE id = '<event-id>'"
psql "$RELAY_DATABASE_URL" -c "SELECT * FROM finance.outbox_failure WHERE event_id = '<event-id>'"
```

`published_at` is set again and no failure row remains. If a new row appears with `dead_at` set, the cause is not fixed: go back to Before you start.

## Roll back

Replaying changes no history: the outbox row and the handlers' own records stay. If the replay fails again the event is dead-lettered again, which is where it started. To leave an event dead on purpose, do nothing.

## Escalation

The module's owner for a handler that keeps failing; Fariz for production database access.

## References

- `kernel/event/relay.go`: attempts, backoff (one second doubling to ten minutes) and the rules for giving up (10 failures and an hour of failing, or `event.Poison` at once).
- docs/architecture/system-design.md, on events.
- Follow-up: a log-based alert on the `event dead-lettered` log line needs infrastructure work and Fariz's approval.
