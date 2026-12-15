import { createHash } from "node:crypto";

const PLATFORM = { id: 1468131782, name: "cendekia-app/platform" };
const LABELER_BLOB = "19a447c4e98c0810bce1be30bf6f6cfc8c15556c";
const RULEBOOK_SHA256 = "0fba4ef3ba2a72eb02954aaabaaf168a79426784a98a5f8be408f320bf68b1b3";
const GITHUB_LABEL_CAP = 100;
const GITHUB_PR_FILES_CAP = 3000;
const FULL_SHA = /^[0-9a-f]{40}$/;
const isSha = (value) => typeof value === "string" && value.length === 40 && FULL_SHA.test(value);

function assertInput(condition, message) {
  if (!condition) throw new TypeError(message);
}

const record = (x) => x !== null && typeof x === "object" && !Array.isArray(x);
const nonempty = (x) => typeof x === "string" && x.length > 0;
const literalSegment = (x) => /^[A-Za-z0-9_.-]+$/.test(x) && x !== "." && x !== "..";

function compileGlob(pattern) {
  // The reviewed config uses these POSIX dot:true shapes only, not a generic glob engine.
  assertInput(nonempty(pattern), "unsupported empty file glob");
  if (pattern === "**/*.md") return (path) => path.at(-1).endsWith(".md");

  const parts = pattern.split("/");
  if (parts.every(literalSegment)) return (path) => path.join("/") === pattern;

  assertInput(parts.pop() === "**" && parts.length > 0, "unsupported file glob");
  const middle = parts.indexOf("**");
  if (middle < 0) {
    assertInput(parts.every(literalSegment), "unsupported file glob prefix");
    return (path) => path.length > parts.length && parts.every((part, i) => path[i] === part);
  }

  const prefix = parts.slice(0, middle);
  const suffix = parts.slice(middle + 1);
  assertInput(
    prefix.length > 0 && suffix.length > 0 && [...prefix, ...suffix].every(literalSegment),
    "unsupported nested file glob",
  );
  return (path) => {
    // A terminal /** requires the path separator and at least one canonical filename segment.
    if (
      path.length <= prefix.length + suffix.length ||
      !prefix.every((part, i) => path[i] === part)
    ) {
      return false;
    }
    const lastStart = path.length - suffix.length - 1;
    for (let offset = prefix.length; offset <= lastStart; offset++) {
      if (suffix.every((part, i) => path[offset + i] === part)) return true;
    }
    return false;
  };
}

export function loadPolicy(source, generated) {
  // The checked-in YAML remains authoritative; both it and the reviewed projection must match.
  const yaml = Buffer.from(source);
  const yamlBlob = createHash("sha1")
    .update("blob " + yaml.length + "\0")
    .update(yaml)
    .digest("hex");
  assertInput(
    yamlBlob === LABELER_BLOB,
    "unreviewed labeler YAML; verify new rules before running",
  );

  const projection = Buffer.from(generated);
  assertInput(
    createHash("sha256").update(projection).digest("hex") === RULEBOOK_SHA256,
    "unreviewed rulebook; regenerate it against the pinned labeler matcher",
  );
  const { sourceGitBlob, rules } = JSON.parse(projection.toString("utf8"));
  assertInput(
    sourceGitBlob === LABELER_BLOB && Array.isArray(rules) && rules.length > 0,
    "unsupported label projection",
  );
  return rules.map(([label, mode, patterns]) => {
    assertInput(
      /^[a-z][a-z0-9:-]*$/.test(label) && Array.isArray(patterns) && patterns.length > 0,
      "unsupported label rule",
    );
    if (mode === "head") {
      assertInput(
        patterns.every((value) => nonempty(value) && /^\^[a-z][a-z0-9-]*\/$/.test(value)),
        "unsupported branch matcher",
      );
      return {
        label,
        matches: (branch) => patterns.some((value) => branch.startsWith(value.slice(1))),
      };
    }
    assertInput(mode === "files", "unsupported match clause; review upstream any/all semantics");
    const matchers = patterns.map(compileGlob);
    return { label, matches: (_branch, paths) => matchers.some((match) => paths.some(match)) };
  });
}

const sameRepo = (repo) => repo?.id === PLATFORM.id && repo?.full_name === PLATFORM.name;
const skip = (reason) => ({ status: "skipped", reason, labelsToAdd: [] });

function checkEvent(input) {
  assertInput(record(input), "invalid provider event");
  if (input.event_name !== "pull_request") return skip("event");
  if (!["opened", "ready_for_review"].includes(input.action)) return skip("action");
  if (!sameRepo(input.repository)) return skip("repository");
  return null;
}

function checkReadiness(pr, sender) {
  assertInput(
    record(pr) && Number.isSafeInteger(pr.number) && pr.number > 0,
    "invalid PR identity",
  );
  assertInput(typeof pr.draft === "boolean" && nonempty(pr.state), "invalid PR readiness metadata");
  assertInput(nonempty(sender?.login), "invalid event sender");
  if (pr.draft) return skip("draft");
  if (pr.state !== "open") return skip("closed");
  if (sender.login === "dependabot[bot]") return skip("dependabot");
  return null;
}

function checkTuple(pr) {
  assertInput(typeof pr.head?.repo?.fork === "boolean", "invalid PR fork metadata");
  if (pr.head.repo.fork) return skip("fork");
  if (!sameRepo(pr.head.repo) || !sameRepo(pr.base?.repo)) return skip("repository");
  assertInput(
    nonempty(pr.head.ref) && nonempty(pr.base.ref) && isSha(pr.head.sha) && isSha(pr.base.sha),
    "invalid pinned head/base identity",
  );
  return null;
}

function verifiedPaths(pr, changed) {
  assertInput(
    changed?.complete === true &&
      Number.isSafeInteger(pr.changed_files) &&
      pr.changed_files >= 0 &&
      pr.changed_files <= GITHUB_PR_FILES_CAP &&
      Array.isArray(changed.entries) &&
      changed.entries.length === pr.changed_files,
    "missing, truncated or incomplete GitHub PR files snapshot",
  );
  assertInput(
    changed.head_sha === pr.head.sha && changed.base_sha === pr.base.sha,
    "stale PR files snapshot",
  );
  const seen = new Set();
  return changed.entries.map((file) => {
    // GitHub's labeler uses current filename for every row, including renames and removals.
    const name = file?.filename;
    assertInput(nonempty(name) && !name.includes("\0"), "invalid filename in PR file list");
    const path = name.split("/");
    assertInput(
      path.every((part) => part !== "" && part !== "." && part !== ".."),
      "invalid filename in PR file list",
    );
    assertInput(!seen.has(name), "duplicate filename in PR file list");
    seen.add(name);
    return path;
  });
}

function existingLabelSet(labels) {
  assertInput(
    Array.isArray(labels) &&
      labels.length <= GITHUB_LABEL_CAP &&
      labels.every((label) => nonempty(label?.name)),
    "invalid existing PR labels snapshot",
  );
  return new Set(labels.map(({ name }) => name));
}

export function planLabels(policy, input) {
  const eventSkip = checkEvent(input);
  if (eventSkip) return eventSkip;
  const pr = input.pull_request;
  const prSkip = checkReadiness(pr, input.sender) ?? checkTuple(pr);
  if (prSkip) return prSkip;

  const paths = verifiedPaths(pr, input.files);
  const existing = existingLabelSet(pr.labels);
  const matching = policy
    .filter(({ matches }) => matches(pr.head.ref, paths))
    .map(({ label }) => label);
  const labelsToAdd = matching
    .filter((label) => !existing.has(label))
    .slice(0, GITHUB_LABEL_CAP - existing.size);
  return {
    status: "eligible",
    prNumber: pr.number,
    base: pr.base.sha,
    head: pr.head.sha,
    matching,
    labelsToAdd,
    allLabels: [...existing, ...labelsToAdd],
  };
}
