import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";

import { loadPolicy, planLabels } from "./pr-label-plan.mjs";

const read = (name) => readFileSync(new URL(name, import.meta.url));
const yaml = read("../labeler.yml");
const projection = read("./fixtures/pr-label-rules.json");
const policy = loadPolicy(yaml, projection);

const repo = { id: 1468131782, full_name: "cendekia-app/platform", fork: false };
const head = "1".repeat(40);
const base = "2".repeat(40);
function eventFor(paths = [], branch = "chore/fixture") {
  return {
    event_name: "pull_request",
    action: "opened",
    repository: { ...repo },
    sender: { login: "maintainer" },
    pull_request: {
      number: 42,
      state: "open",
      draft: false,
      changed_files: paths.length,
      labels: [],
      head: { sha: head, ref: branch, repo: { ...repo } },
      base: { sha: base, ref: "develop", repo: { ...repo } },
    },
    files: {
      complete: true,
      head_sha: head,
      base_sha: base,
      entries: paths.map((filename) => ({ filename, status: "modified" })),
    },
  };
}

test("parity with checked-in path and head-branch rules", () => {
  const table = [
    [[".github/.review"], "fix/area", ["area:ci", "bug"]],
    [
      ["README.md", "packages/.hidden/ref.md"],
      "debt/cleanup",
      ["area:packages", "area:docs", "debt"],
    ],
    [["apps/backend/migrations/001.sql"], "sec/schema", ["area:backend", "safety", "security"]],
    [
      ["apps/backend/modules/x/migrations/.state"],
      "feat/schema",
      ["area:backend", "safety", "feature"],
    ],
    [["apps/backend/migrations"], "Fix/case", ["area:backend"]],
    [[".circleci/config.yml"], "ci/workspace", []],
    [[], "feat/branch-only", ["feature"]],
  ];
  for (const [paths, branch, expected] of table) {
    assert.deepEqual(planLabels(policy, eventFor(paths, branch)).labelsToAdd, expected);
  }
});

test("verified immediate PR filenames only, including renames and removals", () => {
  const tip = eventFor(["docs/tip.md"]);
  tip.pull_request.base.ref = "feat/lower-backend";
  tip.files.entries[0] = {
    filename: "docs/tip.md",
    previous_filename: "apps/backend/old.go",
    status: "renamed",
  };
  assert.deepEqual(planLabels(policy, tip).labelsToAdd, ["area:docs"]);

  const removal = eventFor(["apps/backend/modules/auth/old.go"]);
  removal.files.entries[0].status = "removed";
  assert.deepEqual(planLabels(policy, removal).labelsToAdd, ["area:backend", "safety"]);
});

test("event actor, readiness and same-repo gates return explicit skips", () => {
  const cases = [
    [{ event_name: "push" }, {}, "event"],
    [{ action: "synchronize" }, {}, "action"],
    [{}, { draft: true }, "draft"],
    [{}, { state: "closed" }, "closed"],
    [{ sender: { login: "dependabot[bot]" } }, {}, "dependabot"],
    [{ repository: { ...repo, id: 91 } }, {}, "repository"],
    [{}, { head: { repo: { ...repo, fork: true } } }, "fork"],
    [{}, { base: { repo: { ...repo, id: 91 } } }, "repository"],
  ];
  for (const [event, pr, reason] of cases) {
    const data = Object.assign(eventFor(), event);
    Object.assign(data.pull_request, pr);
    assert.deepEqual(planLabels(policy, data), { status: "skipped", reason, labelsToAdd: [] });
  }
  const ready = eventFor([], "feat/scope");
  ready.action = "ready_for_review";
  ready.pull_request.user = { login: "dependabot[bot]" };
  assert.deepEqual(planLabels(policy, ready).labelsToAdd, ["feature"]);
});

test("unreviewed YAML/projection and incomplete, corrupt or stale files fail closed", () => {
  assert.throws(
    () => loadPolicy(Buffer.concat([yaml, Buffer.from("# drift\n")]), projection),
    /unreviewed labeler/,
  );
  assert.throws(
    () => loadPolicy(yaml, Buffer.from('{"rules":[["x","all",["**"]]]}')),
    /unreviewed rulebook/,
  );

  for (const patch of [
    { complete: false },
    { head_sha: "3".repeat(40) },
    { base_sha: "3".repeat(40) },
    { entries: [] },
    { entries: [{ filename: "../outside" }] },
  ]) {
    const input = eventFor(["README.md"]);
    Object.assign(input.files, patch);
    assert.throws(() => planLabels(policy, input), /incomplete|stale|invalid filename/);
  }
  const duplicate = eventFor(["README.md", "README.md"]);
  assert.throws(() => planLabels(policy, duplicate), /duplicate filename/);
  const malformed = eventFor();
  malformed.pull_request.head.sha += "\n";
  assert.throws(() => planLabels(policy, malformed), /invalid pinned head\/base/);
});

test("new labels are append-only, idempotent and bounded by remaining capacity", () => {
  const input = eventFor(["apps/frontend/web/card.tsx", "docs/a.md"]);
  input.pull_request.labels = ["manual", "area:web"].map((name) => ({ name }));
  const plan = planLabels(policy, input);
  assert.deepEqual(plan.labelsToAdd, ["area:docs"]);
  assert.deepEqual(plan.allLabels, ["manual", "area:web", "area:docs"]);

  input.pull_request.labels = Array.from({ length: 99 }, (_, i) => ({ name: "human-" + i }));
  assert.deepEqual(planLabels(policy, input).labelsToAdd, ["area:web"]);
  input.pull_request.labels = planLabels(policy, input).allLabels.map((name) => ({ name }));
  assert.deepEqual(planLabels(policy, input).labelsToAdd, []);
});
