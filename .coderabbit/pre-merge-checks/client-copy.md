---
id: client-copy
name: Client-facing copy
mode: error
paths:
  - "apps/frontend/**"
  - "packages/i18n/**"
  - "packages/ui/**"
  - "apps/backend/**/adapters/http/**"
  - "apps/backend/**/templates/**"
---

Client-facing text is what a school user sees: UI strings, Paraglide messages, problem titles in HTTP responses,
email and notification templates.

Fail if new client-facing text:

- contains the word "pilot" in any case (it must be "uji coba");
- is written in English where the user is a school user (it must be plain Indonesian);
- is a hard-coded string in a component instead of a Paraglide message.

Code identifiers, comments, logs and test names are not client-facing. Pass otherwise.
