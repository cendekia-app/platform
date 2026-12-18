---
id: client-copy
name: Client-facing copy
mode: error
paths:
  - "apps/frontend/**"
  - "packages/i18n/**"
  - "packages/ui/**"
  - "apps/backend/**/adapters/http/**"
  - "apps/backend/kernel/server/**"
  - "apps/backend/**/templates/**"
---

Client-facing text is what a school user sees: UI strings, Paraglide messages, problem titles in HTTP responses,
email and notification templates.

Fail if new client-facing text:

- contains the word "pilot" in any case (it must be "uji coba");
- is not plain Indonesian in the base locale (`packages/i18n/src/locales/id/`), a component, a template or an HTTP
  problem `title`.
  Translations in the other locales of `packages/i18n/project.inlang/settings.json` (`en`, `ar`) are expected to be
  in their own language;
- is a hard-coded string in a component instead of a Paraglide message.

Code identifiers, comments, logs and test names are not client-facing. Pass otherwise.
