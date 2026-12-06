# @cendekia/core

Rules every Cendekia frontend shares, with no framework and no I/O: what counts as a valid NISN, which grades an MTs
has, which school year a date falls in, what a person may type as a rupiah amount. Not the product's Core module
([ADR 0018](../../docs/adrs/0018-name-packages-for-what-they-hold-and-add-them-on-a-second-consumer.md)).

```ts
import { schoolYearOf } from "@cendekia/core/academic";
import { parseRupiah } from "@cendekia/core/finance";
import { nisn } from "@cendekia/core/identity";
import { levelInfo } from "@cendekia/core/organization";
```

| Folder          | Holds                                                                  |
| --------------- | ---------------------------------------------------------------------- |
| `identity/`     | People's numbers (NISN, NIK, KK, NIP, NUPTK, NPWP), phone, postal code |
| `organization/` | Unit levels (shared with the backend), NPSN and NSM                    |
| `academic/`     | School year and semester                                               |
| `finance/`      | Rupiah as people type it                                               |
| `validation/`   | Internal schema helpers; not exported                                  |

## Rules

- A domain folder's `index.ts` is its public API, and `package.json` exports only those. Import from
  `@cendekia/core/<domain>`, never from a file inside it.
- Only `zod` and relative imports: no React, no `fetch`, no storage. `package.test.ts` checks both rules.
- Validation messages are plain Indonesian for the person filling in the form. Formatting for display (dates,
  numbers, rupiah) belongs in `@cendekia/i18n`.
- Rules the backend also enforces name the backend source, and a test compares the two (`levels.test.ts`).
- A new folder starts with its first real rule, is named for its domain (never `utils`, `types` or `constants`), and
  gets an `index.ts` and an export.
- One test file per source file, next to it.
