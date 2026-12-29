# @cendekia/core

Use these rules when an app accepts school data or calculates a school period.
Keep React, network calls, storage and feature policy in the app. Use
`@cendekia/i18n` for display and generated contracts for endpoint-specific limits.

| Job                                        | Import from                   | Use                                                                                                                                                             |
| ------------------------------------------ | ----------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Constrain a bare student number in a form  | `@cendekia/core/identity`     | Spread `nisnInput` on the input.                                                                                                                                |
| Read a national identifier with separators | `@cendekia/core/identity`     | Parse with `nisn`, `nik`, `nkk`, `nip`, `nuptk` or `npwp`.                                                                                                      |
| Look up or validate a phone                | `@cendekia/core/identity`     | Normalize with `phoneNumber` for a lookup. Use `phone.safeParse` to validate too.                                                                               |
| Enter a school number                      | `@cendekia/core/organization` | Use `npsnPattern` or `nsmPattern` for strict fields. Parse typed values with `npsn` or `nsm` to normalize them.                                                 |
| List levels and show their labels          | `@cendekia/core/organization` | Iterate `LEVELS` in order, narrow a code with `isLevel` and read `levelInfo` for its label, grades and ministry. Types are `Level`, `LevelInfo` and `Ministry`. |
| Find the local school period               | `@cendekia/core/academic`     | Use `schoolYearOf` and `semesterOf` for a local date. Use `schoolYearDates` for its boundaries.                                                                 |
| Read or write a school year                | `@cendekia/core/academic`     | `parseSchoolYear` reads consecutive years into a `SchoolYear`. `formatSchoolYear` writes the slash form.                                                        |
| Check or read whole rupiah                 | `@cendekia/core/finance`      | Check a nonnegative number with `isRupiah`. Use `parseRupiah` for text and handle `null` for invalid input.                                                     |

Import through each domain's `index.ts`. Only Zod and relative imports belong here.
Keep tests beside the rule. The level tests compare codes, order, labels and ministries
with the backend. See [ADR 0018](../../docs/adrs/0018-name-packages-for-what-they-hold-and-add-them-on-a-second-consumer.md).
