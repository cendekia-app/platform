// Shared helpers for the Cendekia generators.
const { names } = require("@nx/devkit");

const API = "apps/backend";
// Import path of the backend: the root Go module plus the backend folder (docs/adrs/0018).
const GO_MODULE = "github.com/cendekia-app/platform/apps/backend";

// Words that would clash with a Go standard package or keyword as a package name.
const reserved = new Set([
  "sync",
  "log",
  "http",
  "time",
  "errors",
  "context",
  "type",
  "switch",
  "import",
  "class",
  "func",
  "go",
  "map",
  "range",
  "select",
  "string",
  "test",
  "testing",
  "net",
  "os",
  "sort",
]);

/** Throws unless name is one lowercase word that is safe as a Go package name. */
function assertGoName(name, what) {
  if (!/^[a-z][a-z0-9]*$/.test(name))
    throw new Error(`The ${what} name must be one lowercase word.`);
  if (reserved.has(name))
    throw new Error(`The name "${name}" clashes with a Go standard package or keyword.`);
}

/** Finds a backend module by name in modules/; returns its directory. */
function findModule(tree, module) {
  const dir = `${API}/modules/${module}`;
  if (tree.exists(`${dir}/module.go`)) return { dir };
  throw new Error(`Backend module "${module}" not found in ${API}/modules.`);
}

/** Next free four-digit number among files named NNNN-* or NNNN_* in dir. */
function nextNumber(tree, dir) {
  const used = (tree.exists(dir) ? tree.children(dir) : [])
    .map((f) => /^(\d{4})[-_]/.exec(f))
    .filter(Boolean)
    .map((m) => Number(m[1]));
  return String((used.length ? Math.max(...used) : 0) + 1).padStart(4, "0");
}

/** "Restore from backup!" -> "restore-from-backup" (sep "-") or "restore_from_backup" (sep "_"). */
function slug(text, sep = "-") {
  const s = text
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, sep)
    .replace(new RegExp(`^${sep}+|${sep}+$`, "g"), "");
  if (!s) throw new Error("The title must contain letters or digits.");
  return s;
}

function today() {
  return new Date().toISOString().slice(0, 10);
}

// Kinds that are listed first in the catalog: what every school gets.
const BASE_KINDS = new Set(["platform", "foundation"]);

/** The manifest kind of an existing module, read from its module.go. */
function kindOf(tree, module) {
  const file = `${API}/modules/${module}/module.go`;
  if (!tree.exists(file)) return undefined;
  const m = /Kind: app\.(\w+)/.exec(tree.read(file, "utf-8"));
  return m ? m[1].toLowerCase() : undefined;
}

/**
 * Registers a module in modules/catalog.go: adds its import and its `<name>.Module,`
 * entry. Platform and foundation modules go before the first daily or pack module,
 * keeping the "what every school gets first" order. Returns false if catalog.go has
 * an unexpected shape.
 */
function registerModule(tree, name, kind) {
  const file = `${API}/modules/catalog.go`;
  if (!tree.exists(file)) return false;
  let src = tree.read(file, "utf-8");
  const importLine = `\t"${GO_MODULE}/modules/${name}"`;
  if (src.includes(importLine)) return true;

  const imports = /import \(\n([\s\S]*?)\n\)/.exec(src);
  const list = /var Catalog = \[\]app\.Unit\{\n([\s\S]*?)\n\}/.exec(src);
  if (!imports || !list) return false;

  // Keep the module import block sorted.
  const lines = imports[1].split("\n");
  const ours = lines.filter((l) => l.includes(`"${GO_MODULE}/modules/`));
  if (!ours.length) return false;
  const sorted = [...ours, importLine].toSorted();
  const start = lines.indexOf(ours[0]);
  lines.splice(start, ours.length, ...sorted);
  src = src.replace(imports[0], `import (\n${lines.join("\n")}\n)`);

  const entries = list[1].split("\n");
  const entry = `\t${name}.Module,`;
  if (BASE_KINDS.has(kind)) {
    const firstPaid = entries.findIndex((l) => {
      const m = /^\t(\w+)\.Module,$/.exec(l);
      const k = m && kindOf(tree, m[1]);
      return k && !BASE_KINDS.has(k);
    });
    entries.splice(firstPaid === -1 ? entries.length : firstPaid, 0, entry);
  } else {
    entries.push(entry);
  }
  src = src.replace(list[0], `var Catalog = []app.Unit{\n${entries.join("\n")}\n}`);
  tree.write(file, src);
  return true;
}

/** Appends a row to the index table of a README: the first table under "## Index", or else the last table. */
function addIndexRow(tree, file, row) {
  if (!tree.exists(file)) return false;
  const src = tree.read(file, "utf-8");
  const lines = src.split("\n");
  const heading = lines.findIndex((l) => l.trim() === "## Index");
  let end = -1;
  for (let i = heading === -1 ? 0 : heading; i < lines.length; i++) {
    const inTable = lines[i].startsWith("|");
    if (inTable) end = i;
    if (!inTable && end !== -1 && heading !== -1) break;
  }
  if (end === -1) return false;
  lines.splice(end + 1, 0, row);
  tree.write(file, lines.join("\n"));
  return true;
}

module.exports = {
  API,
  names,
  assertGoName,
  findModule,
  nextNumber,
  slug,
  today,
  registerModule,
  addIndexRow,
};
