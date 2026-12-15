# PR label rule projection

`../../labeler.yml` is the canonical policy. The JSON projects its rules into ordered
`[label, mode, patterns]` rows: `head` copies the sole `head-branch` clause and `files`
copies the sole `any-glob-to-any-file` clause, wrapping scalar patterns in an array.

When changing policy, parse the canonical YAML with the pinned labeler action and
compare decisions against its matcher before updating either digest in
`pr-label-plan.mjs`. The projection records its YAML blob and oracle revision.
New rule shapes need an explicit implementation and parity tests; do not translate
them into a supported shape by approximation.

Run the proof with `node --test .github/scripts/pr-label-plan.test.mjs`.
It plans additions only; no workflow invokes it or writes labels.
