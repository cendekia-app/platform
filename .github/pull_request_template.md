<!--
Title: type(scope): outcome, for example `feat(finance): record collective deposits`. It becomes the squash commit.
One concern per pull request, about 400 changed lines at most (generated code and lockfiles excluded).
Area labels are added automatically from the changed paths. Open as a draft until it is ready for review.
-->

## Summary

<!-- What changes and why, in one to three sentences. -->

Closes #

## Spec

<!-- Spec and story this PR delivers, and every acceptance criterion it proves with the test that proves it.
Lane 0 and 1 changes without a spec write "None". -->

- Spec: docs/specs/NNNN-… · Story: ST-nn.m · Lane: 0 / 1 / 2 / 3
- AC-nnn: `TestName` (path)

## Changes

<!-- The main changes as a short list. Point out anything a reviewer could easily miss. -->

-

## Testing

<!-- What you ran and the result, failure paths tried, and anything not tested and why. -->

-

## Risk

<!-- Write "None" for each line that does not apply. -->

| Question                           | Answer                                                                                      |
| ---------------------------------- | ------------------------------------------------------------------------------------------- |
| Environments affected              | None / development / staging / production                                                   |
| Database migration                 | None / safe with the previous release (expand) / needs the previous release gone (contract) |
| Money, sign-in, or tenant boundary | None / what is touched (add the `safety` label)                                             |
| Breaking API or behaviour change   | None / what callers must change (add the `breaking` label)                                  |
| How to roll back                   | Redeploy the previous image / switch off flag `…` / other                                   |

## Screenshots

<!-- UI changes only: before and after. Delete this section otherwise. -->

## Checklist

- [ ] Every listed acceptance criterion is an automated test that passes; a contract change is listed under Risk
- [ ] Tests cover the change (unit beside the code; integration or e2e in the project's `tests/`)
- [ ] `openapi.yaml`, migrations, and generated code change together with the code that uses them
- [ ] No secrets, environment-specific values, or personal data (names, NISN, NIK, phone numbers) in code, logs, or fixtures
- [ ] New settings are in `.env.example` and `infra/`; new dependencies are justified and at least three days old
- [ ] Docs (README, ADR, runbook) updated where behaviour or operations change
