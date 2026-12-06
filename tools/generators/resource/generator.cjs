// pnpm new:resource <name> --module=<module>
// Adds a resource to a backend module: a domain entity, a use case with its repository
// port and a unit test, and an HTTP adapter with a GET operation. The PostgreSQL adapter
// is written by hand (queries.sql + sqlc), then wired in module.go.
const path = require("node:path");
const { formatFiles, generateFiles } = require("@nx/devkit");
const { names, findModule } = require("../lib.cjs");

/** @param {import("@nx/devkit").Tree} tree */
module.exports = async function resourceGenerator(tree, options) {
  const { name, module } = options;
  if (!/^[a-z][a-z0-9]*(-[a-z0-9]+)*$/.test(name))
    throw new Error(
      "The resource name must be lowercase kebab-case, for example collective-deposit.",
    );
  const { dir } = findModule(tree, module);
  const file = name.replaceAll("-", "_");
  for (const layer of ["domain", "application", "adapters/http"]) {
    if (tree.exists(`${dir}/internal/${layer}/${file}.go`))
      throw new Error(`${dir}/internal/${layer}/${file}.go already exists.`);
  }
  const n = names(name);
  generateFiles(tree, path.join(__dirname, "files"), dir, {
    ...n,
    module,
    file,
    words: name.replaceAll("-", " "),
    path: `${name}s`,
    tmpl: "",
  });
  await formatFiles(tree);

  return () => {
    const c = n.className;
    console.log(`\nResource ${name} added to ${dir}. To finish it:`);
    console.log(
      `  1. Implement application.${c}Repository in internal/adapters/postgres/${file}.go (SQL in queries.sql, sqlc block in sqlc.yaml).`,
    );
    console.log(`  2. Wire it in module.go:`);
    console.log(
      `       fx.Provide(fx.Private, fx.Annotate(postgres.New${c}Repository, fx.As(new(application.${c}Repository))),`,
    );
    console.log(`         application.New${c}s, http.New${c}s)`);
    console.log(`     and call (*http.${c}s).Register from the module's app.ProvideRoutes.`);
    console.log(
      "  3. pnpm gen (openapi.yaml and the TypeScript client), then pnpm nx run backend:test.",
    );
  };
};
