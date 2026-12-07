// Checks that the feature specs in docs/specs fit together and can be built from: every operation, schema reference,
// requirement, acceptance criterion, story and dependency resolves, nothing collides, and nothing depends on a later
// release. The rules come from docs/specs/conventions.md.
//   node tools/specs/lint-specs.mjs
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";

import { parse } from "yaml";

const DIR = "docs/specs";
const RELEASES = ["v0.1.0", "v0.2.0", "v0.2.x", "v0.3.0", "v0.4.0", "v0.5.0"];
const rank = (name) => {
  const i = RELEASES.indexOf(name);
  return i < 0 ? RELEASES.length : i;
};

const problems = [];
const report = (file, line, message) => problems.push(`${file}:${line}: ${message}`);

const specs = readdirSync(DIR)
  .filter((name) => /^\d{4}-.*\.md$/.test(name))
  .toSorted((a, b) => a.localeCompare(b))
  .map(read);

const byNumber = new Map(specs.map((spec) => [spec.number, spec]));
const permissions = matrixPermissions(byNumber.get("0005"));
const schemas = new Set(specs.flatMap((spec) => [...spec.schemas.keys()]));
const stories = new Map();
for (const spec of specs) {
  for (const story of spec.stories) {
    if (stories.has(story.id))
      report(
        spec.file,
        story.line,
        `story ${story.id} is also in ${stories.get(story.id).spec.file}`,
      );
    else stories.set(story.id, { ...story, spec });
  }
}

checkHeaders();
checkRequirements();
checkOperations();
checkSchemas();
checkStories();
checkSpecDependencies();

for (const problem of problems) console.error(problem);
console.log(`Specs: ${specs.length} checked, ${problems.length} problems`);
process.exitCode = problems.length ? 1 : 0;

function read(name) {
  const file = join(DIR, name);
  const lines = readFileSync(file, "utf8").split("\n");
  const spec = {
    file,
    number: name.slice(0, 4),
    lines,
    header: {},
    ids: new Map(),
    acs: [],
    operations: [],
    schemas: new Map(),
    refs: [],
    stories: [],
    dependsOn: [],
  };
  const state = { section: "", module: "", table: null, yaml: null };
  lines.forEach((text, i) => readLine(spec, state, text, i + 1));
  spec.dependsOn = (spec.header["Depends on"]?.value ?? "").match(/\b\d{4}\b/g) ?? [];
  return spec;
}

function readLine(spec, state, text, line) {
  const header = text.match(/^(Status|Lane|Release|Depends on|Modules):\s*(.*)$/);
  if (header && !state.section) spec.header[header[1]] = { value: header[2], line };
  if (text.startsWith("## ")) {
    state.section = text.slice(3).trim();
    state.table = null;
  }
  if (state.yaml) {
    if (/^\s*```\s*$/.test(text)) {
      collectSchemas(spec, state.yaml);
      state.yaml = null;
    } else state.yaml.body.push(text);
    return;
  }
  if (state.section === "Contract" && /^\s*```ya?ml\s*$/.test(text)) {
    state.yaml = { line: line + 1, body: [] };
    return;
  }
  readIds(spec, text, line);
  const operations = text.match(/^#{3,4} Operations \(`([\w-]+)`\)/);
  if (operations) state.module = operations[1];
  if (text.startsWith("|")) readTableRow(spec, state, text, line);
  else state.table = null;
}

function readIds(spec, text, line) {
  const requirement = text.match(/^- \*{0,2}((?:FR|BR|NFR|UX)-\d{3})\*{0,2}:/);
  if (requirement) addId(spec, requirement[1], line);
  const ac = text.match(/^#{3,4} (AC-\d{3})\b/);
  if (ac) {
    addId(spec, ac[1], line);
    spec.acs.push({ id: ac[1], line, covers: null });
  }
  const covers = text.match(/^Covers:\s*(.*)$/);
  if (covers && spec.acs.length && spec.acs.at(-1).covers === null) {
    spec.acs.at(-1).covers = { ids: ids(covers[1]), line };
  }
}

function readTableRow(spec, state, text, line) {
  const cells = text
    .split("|")
    .slice(1, -1)
    .map((cell) => cell.trim());
  if (!state.table) {
    state.table = cells.map((cell) => cell.toLowerCase());
    return;
  }
  if (cells.every((cell) => /^:?-+:?$/.test(cell))) return;
  const row = Object.fromEntries(state.table.map((key, n) => [key, cells[n] ?? ""]));
  if (state.section === "Contract" && "operation" in row && "method and path" in row) {
    spec.operations.push({ module: state.module, line, ...row });
  }
  if (state.section === "Stories" && /^ST-\d+\.\d+$/.test(row.story ?? "")) {
    spec.stories.push({
      id: row.story,
      line,
      delivers: row.delivers ?? "",
      dependsOn: (row["depends on"] ?? "").match(/ST-\d+\.\d+/g) ?? [],
      release: row.release || null,
    });
  }
}

function addId(spec, id, line) {
  if (spec.ids.has(id))
    report(spec.file, line, `${id} is defined twice (first at line ${spec.ids.get(id)})`);
  else spec.ids.set(id, line);
}

function ids(text) {
  return text.match(/\b(?:\d{4}\/)?(?:FR|BR|NFR|UX|AC)-\d{3}\b/g) ?? [];
}

function collectSchemas(spec, block) {
  let doc;
  try {
    doc = parse(block.body.join("\n"));
  } catch (error) {
    report(
      spec.file,
      block.line,
      `Contract yaml does not parse: ${String(error.message).split("\n")[0]}`,
    );
    return;
  }
  const found = doc?.components?.schemas ?? {};
  for (const name of Object.keys(found)) {
    if (spec.schemas.has(name))
      report(spec.file, block.line, `schema ${name} is defined twice in this spec`);
    spec.schemas.set(name, block.line);
  }
  walkRefs(doc, (ref) => spec.refs.push({ ref, line: block.line }));
}

function walkRefs(node, visit) {
  if (Array.isArray(node)) node.forEach((item) => walkRefs(item, visit));
  else if (node && typeof node === "object") {
    for (const [key, value] of Object.entries(node)) {
      if (key === "$ref" && typeof value === "string") visit(value);
      else walkRefs(value, visit);
    }
  }
}

function matrixPermissions(spec) {
  const found = new Set();
  for (const text of spec?.lines ?? []) {
    const match = text.match(/^\|\s*`([a-z_]+\.[a-z_.]+)`\s*\|/);
    if (match) found.add(match[1]);
  }
  return found;
}

function checkHeaders() {
  for (const spec of specs) {
    for (const name of ["Status", "Lane", "Release", "Depends on"]) {
      if (!spec.header[name]) report(spec.file, 1, `missing the "${name}:" line`);
    }
  }
}

function checkRequirements() {
  for (const spec of specs) {
    const covered = new Set();
    for (const ac of spec.acs) {
      if (!ac.covers) {
        report(spec.file, ac.line, `${ac.id} has no "Covers:" line`);
        continue;
      }
      for (const id of ac.covers.ids) {
        if (id.includes("/")) continue;
        if (!spec.ids.has(id))
          report(
            spec.file,
            ac.covers.line,
            `${ac.id} covers ${id}, which this spec does not define`,
          );
        covered.add(id);
      }
    }
    for (const [id, line] of spec.ids) {
      if (/^(FR|BR)-/.test(id) && !covered.has(id))
        report(spec.file, line, `${id} is covered by no acceptance criterion`);
    }
  }
}

function checkOperations() {
  const seenId = new Map();
  const seenRoute = new Map();
  for (const spec of specs) {
    for (const op of spec.operations) {
      const name = op.operation.replace(/`/g, "");
      const route = op["method and path"];
      if (!/^`(GET|POST|PUT|PATCH|DELETE) \/\S*`$/.test(route)) {
        report(spec.file, op.line, `${name}: write the method and path as \`METHOD /path\``);
      }
      const routeKey = `${op.module} ${route.replace(/`/g, "").replace(/\{[^}]+\}/g, "{}")}`;
      const idKey = name;
      for (const [map, key, what] of [
        [seenId, idKey, `operation name ${name}`],
        [seenRoute, routeKey, `route ${route}`],
      ]) {
        const first = map.get(key);
        if (first && first.spec !== spec.number) {
          report(
            spec.file,
            op.line,
            `${what} in module ${op.module} is also defined in ${first.file}:${first.line}`,
          );
        } else if (first) {
          report(spec.file, op.line, `${what} is defined twice in this spec (line ${first.line})`);
        } else map.set(key, { spec: spec.number, file: spec.file, line: op.line });
      }
      checkOperationRefs(spec, op, name);
    }
  }
}

function checkOperationRefs(spec, op, name) {
  for (const permission of op.permission.match(/`([a-z_]+\.[a-z_.]+)`/g) ?? []) {
    const bare = permission.replace(/`/g, "");
    if (permissions.size && !permissions.has(bare)) {
      report(spec.file, op.line, `${name}: permission ${bare} is not in the 0005 matrix`);
    }
  }
  for (const id of ids(op.covers ?? "")) {
    if (!id.includes("/") && !spec.ids.has(id))
      report(spec.file, op.line, `${name} covers ${id}, which this spec does not define`);
  }
}

function checkSchemas() {
  for (const spec of specs) {
    for (const { ref, line } of spec.refs) {
      const match = ref.match(/^#\/components\/schemas\/(\w+)$/);
      if (match && !schemas.has(match[1]))
        report(spec.file, line, `$ref ${ref} names a schema no spec defines`);
    }
  }
}

function checkStories() {
  for (const spec of specs) {
    const delivered = new Set();
    for (const story of spec.stories) {
      for (const id of acList(story.delivers)) {
        if (!spec.ids.has(id))
          report(
            spec.file,
            story.line,
            `${story.id} delivers ${id}, which this spec does not define`,
          );
        delivered.add(id);
      }
      for (const dep of story.dependsOn) {
        const target = stories.get(dep);
        if (!target) {
          report(spec.file, story.line, `${story.id} depends on ${dep}, which no spec defines`);
          continue;
        }
        const mine = story.release ?? spec.header.Release?.value;
        const theirs = target.release ?? target.spec.header.Release?.value;
        if (rank(release(theirs)) > rank(release(mine))) {
          report(
            spec.file,
            story.line,
            `${story.id} (${release(mine)}) depends on ${dep} (${release(theirs)}), a later release`,
          );
        }
      }
    }
    for (const ac of spec.acs) {
      if (!delivered.has(ac.id)) report(spec.file, ac.line, `${ac.id} is delivered by no story`);
    }
  }
  for (const cycle of cycles(new Map([...stories].map(([id, story]) => [id, story.dependsOn])))) {
    const first = stories.get(cycle[0]);
    report(
      first.spec.file,
      first.line,
      `stories depend on each other in a cycle: ${cycle.join(", ")}`,
    );
  }
}

function checkSpecDependencies() {
  for (const spec of specs) {
    for (const dep of spec.dependsOn) {
      const target = byNumber.get(dep);
      if (!target) continue;
      const mine = release(spec.header.Release?.value);
      const theirs = release(target.header.Release?.value);
      if (rank(theirs) > rank(mine)) {
        report(
          spec.file,
          spec.header["Depends on"].line,
          `depends on ${dep} (${theirs}), a later release than ${mine}`,
        );
      }
    }
  }
  const graph = new Map(
    specs.map((spec) => [
      spec.number,
      spec.dependsOn.filter((dep) => byNumber.has(dep) && dep !== spec.number),
    ]),
  );
  for (const cycle of cycles(graph)) {
    const first = byNumber.get(cycle[0]);
    report(
      first.file,
      first.header["Depends on"]?.line ?? 1,
      `specs depend on each other in a cycle: ${cycle.join(", ")}`,
    );
  }
}

function release(value) {
  return (value ?? "").match(/v\d+\.\d+\.[\dx]+/)?.[0] ?? "unknown";
}

// AC IDs in a cell, with ranges such as "AC-001–AC-005" expanded.
function acList(text) {
  const found = [];
  for (const [, from, , to] of text.matchAll(/AC-(\d{3})(\s*[–-]\s*AC-(\d{3}))?/g)) {
    const last = to ? Number(to) : Number(from);
    for (let n = Number(from); n <= last; n++) found.push(`AC-${String(n).padStart(3, "0")}`);
  }
  return found;
}

// Groups of nodes that depend on each other (strongly connected components with more than one node).
function cycles(graph) {
  let next = 0;
  const index = new Map();
  const low = new Map();
  const stack = [];
  const onStack = new Set();
  const found = [];
  const visit = (node) => {
    index.set(node, next);
    low.set(node, next++);
    stack.push(node);
    onStack.add(node);
    for (const dep of graph.get(node) ?? []) {
      if (!graph.has(dep)) continue;
      if (!index.has(dep)) {
        visit(dep);
        low.set(node, Math.min(low.get(node), low.get(dep)));
      } else if (onStack.has(dep)) low.set(node, Math.min(low.get(node), index.get(dep)));
    }
    if (low.get(node) === index.get(node)) {
      const group = [];
      let member;
      do {
        member = stack.pop();
        onStack.delete(member);
        group.push(member);
      } while (member !== node);
      if (group.length > 1) found.push(group.toSorted((a, b) => a.localeCompare(b)));
    }
  };
  for (const node of graph.keys()) if (!index.has(node)) visit(node);
  return found;
}
