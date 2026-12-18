---
id: web-app
name: Web and admin apps
paths:
  - "apps/frontend/**"
  - "packages/ui/**"
  - "packages/core/**"
  - "packages/i18n/**"
exclude:
  - "**/route-tree.gen.ts"
  - "packages/i18n/src/paraglide/**"
---

Review against apps/frontend/web/AGENTS.md.

- Server state lives in TanStack Query through the generated hooks in `packages/api-client`; no hand-written fetch
  for an API operation. Forms use TanStack Form with the generated zod schemas from `packages/contracts`.
- Business logic sits in pure functions under `model/` with Vitest tests, not in components.
- Every user-facing string is a Paraglide message in plain Indonesian. Client-facing text never says "pilot" (use
  "uji coba"). Money, dates and numbers use the `packages/i18n` formatters (WIB, rupiah).
- Components come from `packages/ui` (shadcn, Radix) and its design tokens before anything new is added.
- Accessibility: every control has an accessible name, focus is visible, colour is never the only signal, and
  tables and forms work with a keyboard and a screen reader.
- TypeScript is strict: no `any`, no non-null assertions to silence a type, no `@ts-ignore`.
