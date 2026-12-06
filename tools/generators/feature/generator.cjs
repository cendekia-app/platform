// pnpm new:feature <name> --route=/<module>/<name> --title="Judul" --description="Satu kalimat."
// Creates a web feature with its first screen: features/<name>/{index.ts, components/<name>-page.tsx},
// the file route that shows it, and the screen's copy in its own namespace, packages/i18n/src/locales/<locale>/<name>.json
// (Indonesian filled in; other locales fall back to it until translated).
// hooks/ and model/ are added with the feature's first API call and first rule.
const path = require("node:path");
const { formatFiles, generateFiles, updateJson } = require("@nx/devkit");
const { names } = require("../lib.cjs");

const WEB = "apps/frontend/web";
const I18N = "packages/i18n";
const SETTINGS = `${I18N}/project.inlang/settings.json`;

/** @param {import("@nx/devkit").Tree} tree */
module.exports = async function featureGenerator(tree, options) {
  const { name, route, title, description } = options;
  if (!/^[a-z][a-z0-9-]*$/.test(name))
    throw new Error("The feature name must be lowercase kebab-case.");
  if (!/^(\/[a-z0-9-]+)+$/.test(route ?? ""))
    throw new Error("--route must be a path such as /finance/savings.");
  if (!title || !description)
    throw new Error("--title and --description are the screen's Indonesian copy.");
  const dir = `${WEB}/src/features/${name}`;
  const routeFile = `${WEB}/src/app/routes${route}.tsx`;
  const namespace = `./src/locales/{locale}/${name}.json`;
  const settings = JSON.parse(tree.read(SETTINGS, "utf-8"));
  const { locales, "plugin.inlang.messageFormat": format } = settings;
  for (const f of [dir, routeFile, `${I18N}/src/locales/id/${name}.json`])
    if (tree.exists(f)) throw new Error(`${f} already exists.`);

  const n = names(name);
  const key = name.replaceAll("-", "_");
  generateFiles(tree, path.join(__dirname, "files"), dir, { ...n, name, key, tmpl: "" });
  tree.write(
    routeFile,
    `import { createFileRoute } from "@tanstack/react-router";\n\nimport { ${n.className}Page } from "~/features/${name}";\n\n` +
      `export const Route = createFileRoute("${route}")({ component: ${n.className}Page });\n`,
  );
  const schema = "https://inlang.com/schema/inlang-message-format";
  for (const locale of locales) {
    const copy =
      locale === settings.baseLocale
        ? { [`${key}_title`]: title, [`${key}_description`]: description }
        : {};
    tree.write(
      `${I18N}/src/locales/${locale}/${name}.json`,
      JSON.stringify({ $schema: schema, ...copy }, null, 2) + "\n",
    );
  }
  updateJson(tree, SETTINGS, (s) => {
    s["plugin.inlang.messageFormat"].pathPattern = [...format.pathPattern, namespace];
    return s;
  });
  await formatFiles(tree);
  return () => {
    console.log(`\nFeature ${name} created in ${dir}, shown at ${route}.`);
    console.log(
      "Next: pnpm gen (route tree and messages), then add it to the menu in features/shell/components/app-shell.tsx.",
    );
  };
};
