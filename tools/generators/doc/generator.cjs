// pnpm new:adr "<title>" · pnpm new:spec "<title>" · pnpm new:runbook "<title>"
// Copies the folder's template.md to the next numbered file (runbooks are named after
// the task), fills in the title and date, and adds a row to the folder's index.
const { formatFiles } = require("@nx/devkit");
const { nextNumber, slug, today, addIndexRow } = require("../lib.cjs");

const kinds = {
  adr: { dir: "docs/adrs", numbered: true, row: (n, f, t) => `| [${n}](${f}) | ${t} | Proposed |` },
  spec: { dir: "docs/specs", numbered: true, row: (n, f, t) => `| ${n} | [${t}](${f}) | Draft |` },
  runbook: {
    dir: "docs/runbooks",
    numbered: false,
    row: (_, f, t) => `| [${t}](${f}) | — | Not yet |`,
  },
};

function fill(template, kind, number, title) {
  let out = template.replace(
    /^# .*$/m,
    kind === "runbook" ? `# ${title}` : `# ${number}. ${title}`,
  );
  out = out.replace(/YYYY-MM-DD/, today());
  if (kind === "adr") out = out.replace(/^- Status: .*$/m, "- Status: Proposed");
  if (kind === "spec") out = out.replace(/^Status: .*$/m, "Status: Draft");
  return out;
}

const make = (kind) =>
  /** @param {import("@nx/devkit").Tree} tree */
  async function docGenerator(tree, { title }) {
    const k = kinds[kind];
    if (!title || !title.trim()) throw new Error("A title is required.");
    const template = `${k.dir}/template.md`;
    if (!tree.exists(template)) throw new Error(`${template} is missing.`);
    const number = k.numbered ? nextNumber(tree, k.dir) : "";
    const file = k.numbered ? `${number}-${slug(title)}.md` : `${slug(title)}.md`;
    if (tree.exists(`${k.dir}/${file}`)) throw new Error(`${k.dir}/${file} already exists.`);
    tree.write(`${k.dir}/${file}`, fill(tree.read(template, "utf-8"), kind, number, title.trim()));
    const indexed = addIndexRow(tree, `${k.dir}/README.md`, k.row(number, file, title.trim()));
    await formatFiles(tree);
    return () => {
      console.log(`\nCreated ${k.dir}/${file}${indexed ? " and added it to the index" : ""}.`);
      if (!indexed) console.log(`  ! Add it to ${k.dir}/README.md by hand.`);
    };
  };

module.exports = { make };
