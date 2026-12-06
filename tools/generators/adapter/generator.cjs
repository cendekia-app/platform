// pnpm new:adapter <name> [--system="Display name"]
// Creates an integration with an outside system in apps/backend/adapters/<name>.
const path = require("node:path");
const { formatFiles, generateFiles } = require("@nx/devkit");
const { API, assertGoName } = require("../lib.cjs");

/** @param {import("@nx/devkit").Tree} tree */
module.exports = async function adapterGenerator(tree, options) {
  const { name, system = name } = options;
  assertGoName(name, "adapter");
  const dir = `${API}/adapters/${name}`;
  if (tree.exists(dir)) throw new Error(`${dir} already exists.`);
  generateFiles(tree, path.join(__dirname, "files"), dir, { name, system, tmpl: "" });
  await formatFiles(tree);
  return () => {
    console.log(`\nAdapter ${name} created in ${dir}.`);
    console.log("Next:");
    console.log(
      "  1. Declare the port the module needs in its internal/application/ports.go and export it",
    );
    console.log(
      "     from contract.go, for example: type PaymentGateway = application.PaymentGateway",
    );
    console.log(`  2. Implement it in ${dir}, tested against net/http/httptest.`);
    console.log(
      `  3. Bind them in cmd/: fx.Annotate(${name}.New, fx.As(new(<module>.PaymentGateway)))`,
    );
  };
};
