---
id: docs-no-tool-names
name: No assistant names in docs
mode: warning
paths:
  - "docs/**"
  - "PRD.md"
  - "README.md"
  - "CONTRIBUTING.md"
  - "GLOSSARY.md"
---

Fail if a changed line in these documents names an AI coding assistant or agent product (for example a chat
assistant, a code-generation tool or an agent framework by its product name). Generic phrases such as "agents" or
"automated review" pass. Name the file and line.
