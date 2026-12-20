# Savings against local PostgreSQL

Run these from `apps/backend` with Docker, the workspace dependencies and Playwright Chromium available.
Both tests create disposable databases. Run them in sequence because the web builds share a preview port.

```sh
go test -tags=e2e,web -run '^TestSavingsBrowser$' -v ./tests/e2e
go test -tags=integration,web -run '^TestSavingsRoles$' -v ./tests/integration
```

The first command builds and starts the API binary. It runs the migration and seed jobs, including
`seed --entitlements` for the selected unit. With Clerk disabled the API uses one local subject.
The fixture links that subject to a treasurer. The scenario's opening balances have no ledger links,
so the class list is empty and the local deposit follows the legacy path.

The second command uses the integration suite's synthetic sign-in identities with the real HTTP
handlers, authorization, roster, ledger and database. It serves the web build on the same origin
as the test API. Only the test handler understands the identity header. The browser submits a class
deposit. Playwright sends the teller request with an active card and checks balances under each role.

Both use `playwright.live.config.ts` with browser service workers blocked and `VITE_API_MOCK=false`.
A 501 assertion records an unavailable operation. Replace it with a successful journey assertion
when the provider ships. Passing these tests does not establish readiness for real money or verify Clerk.

The teller starts with a known empty staff custody account. The role test checks the pending amount
before submission, verifies that the open handover hides it, then records a short count. It checks
the holder name and confirms that only the teller receives the disputed deposit's receipt choice.
The local binary uses a synthetic handover ID and expects a missing-record response. Its legacy
opening-balance deposit has no printable receipt. The role fixture checks a real receipt PDF.

For responsive layout and lost-response checks only, run
`pnpm exec playwright test --config=playwright.custody.config.ts` in `apps/frontend/web`.
That suite supplies HTTP fixtures and saves screenshots in the Playwright results directory.
