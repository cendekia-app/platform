# Live specs: the real API on local PostgreSQL

Needs Docker, `pnpm install` and `pnpm exec playwright install chromium`. Data is synthetic.

## Live stack: several roles at once

Every module and the outbox relay on a fresh database, one seeded foundation (SD and SMP units), and one
`127.0.0.1` origin per role that serves the real web build (`VITE_API_MOCK=false`). The origin adds that
role's session, so any browser acts as a role by opening its URL. Run from the repository root:

```sh
pnpm nx run backend:live-test   # run the *.stack.spec.ts specs
pnpm nx run backend:live        # stay up, print URLs, account IDs and guardian PIN; Ctrl-C stops
```

Ports are free ones unless `CDK_LIVE_PORT=4310` sets the first of seven. `CDK_LIVE_DIST=<folder>` keeps the
web builds and reuses them on the next run (delete it after changing the web app).

Roles: `operator` (both units), `treasurer`, `teller`, `homeroom_teacher` (class 4A), `principal`,
`foundation_board` (read-only, both units), `counselor` and `librarian` (teachers with that position) and `console` (the admin app). Class 4B starts with balances of
Rp50.000, Rp100.000 and Rp150.000, 4A with none. The guardian PIN is `739214`.

The session middleware, account lookup and permission checks are production code. The only fake is Clerk's
key set: the test signs tokens itself (`apps/backend/tests/live/identity_test.go`).

In a spec, `asRole(browser, "treasurer", { width: 360 })` from `./stack` returns a signed-in page. Add
`?unit=` to deep links, as the app's own links do.

Every page from `asRole` is watched for broken layout (`./layout`): text against the edge of a card, text cut off, text
over text, and controls outside their box. A defect fails the test and leaves a picture with its results.

`guardian`, `second_guardian`, `student` and `second_student` have a verified address (`<role>@example.test`) and no account until a school invites
them. `GET /_live/invitation?email=` on any origin returns the newest invitation link sent to that address. `asRole` gives
every family, student, applicant and visitor page an internet address of its own, since the limit on opening invitations counts
per address.

Not included: notification delivery and file storage.

## Savings suites with one identity

Run from `apps/backend`, one after the other (they share port 4183):

```sh
go test -tags=e2e,web -run '^TestSavingsBrowser$' -v ./tests/e2e
go test -tags=integration,web -run '^TestSavingsRoles$' -v ./tests/integration
```

The first starts the API binary with Clerk off, where every request is one local treasurer. The second uses
the integration suite's synthetic identities. In both, a 501 assertion records an unavailable operation:
replace it with the successful journey when the provider ships. Neither verifies Clerk.

For responsive layout and lost-response checks only, run
`pnpm exec playwright test --config=playwright.custody.config.ts` in `apps/frontend/web`.
