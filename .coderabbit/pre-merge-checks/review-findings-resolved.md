---
id: review-findings-resolved
name: Serious findings resolved
mode: error
report: platform
---

Use the review comments CodeRabbit posted on this pull request.

A Critical or Major CodeRabbit review thread fails when it is not resolved, or when it is resolved and none of
these is true:

- its code status is addressed;
- a person replied with the commit or change that fixed it, and the current code still contains that fix;
- a person replied with a reason the finding does not apply, for example because the file was deleted or
  rewritten, and the current code supports that reason.

Fail if any thread fails, and list every failing thread, resolved or not, with its file, line and severity. Pass
if no thread fails, or there are none.
