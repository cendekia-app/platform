// pnpm new:module <name> --description="owns ..." [--kind=platform|foundation|daily|pack]
// Creates a backend module (module.go only, with its manifest) and registers it in
// modules/catalog.go. Its files arrive
// with its first resource (pnpm new:resource) and table (pnpm new:migration), each named
// for what it holds; a web feature arrives with its first screen (pnpm new:feature).
const path = require("node:path");
const { formatFiles, generateFiles } = require("@nx/devkit");
const { API, assertGoName, registerModule } = require("../lib.cjs");

/** Wraps text as a Go line comment at 120 columns, as gofmt leaves it. */
function goComment(text, width = 120) {
  const lines = [];
  let line = "//";
  for (const word of text.split(/\s+/)) {
    if (line.length + 1 + word.length > width && line !== "//") {
      lines.push(line);
      line = "//";
    }
    line += ` ${word}`;
  }
  return [...lines, line].join("\n");
}

/** @param {import("@nx/devkit").Tree} tree */
module.exports = async function moduleGenerator(tree, options) {
  const { name, kind = "daily" } = options;
  const description = (options.description ?? "").trim().replace(/\.?$/, ".");
  assertGoName(name, "module");
  if (description.length < 10)
    throw new Error('Say what the module owns: --description="owns attendance records ..."');
  const kinds = { platform: "Platform", foundation: "Foundation", daily: "Daily", pack: "Pack" };
  if (!kinds[kind]) throw new Error(`--kind must be one of: ${Object.keys(kinds).join(", ")}.`);
  const dir = `${API}/modules/${name}`;
  if (tree.exists(dir)) throw new Error(`${dir} already exists.`);

  generateFiles(tree, path.join(__dirname, "files"), dir, {
    name,
    doc: goComment(`Package ${name} ${description}`),
    kind: kinds[kind],
    tmpl: "",
  });
  const registered = registerModule(tree, name, kind);
  await formatFiles(tree);

  return () => {
    console.log(`\nModule ${name} created in ${dir}.`);
    if (!registered)
      console.log(`  ! Add ${name}.Module to Catalog in ${API}/modules/catalog.go by hand.`);
    console.log("Next:");
    console.log(
      `  pnpm new:resource <name> --module=${name}                 domain, use case, HTTP`,
    );
    console.log(`  pnpm new:migration <description> --module=${name} --table=<table>`);
  };
};
