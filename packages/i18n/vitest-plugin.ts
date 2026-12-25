import { createHash } from "node:crypto";
import { readdirSync, readFileSync } from "node:fs";
import { basename, dirname, join } from "node:path";

import type { Plugin } from "vitest/config";

const index = /\/paraglide\/messages\/_index\.js$/;

/**
 * Serves every message as one module. Paraglide writes one file per message, which lets a build drop the unused ones,
 * but a test file would load all of them, thousands of modules, before its first case.
 */
export function messagesInOneModule(): Plugin {
  return {
    name: "cendekia:messages-in-one-module",
    enforce: "pre",
    configureVitest({ defineCacheKeyGenerator }) {
      // The index only lists the messages, so without this a changed wording would keep its old cached module.
      defineCacheKeyGenerator(({ id }) =>
        index.test(id) ? createHash("sha256").update(allMessages(id)).digest("hex") : undefined,
      );
    },
    load(id) {
      return index.test(id) ? allMessages(id) : null;
    },
  };
}

function allMessages(id: string) {
  const folder = dirname(id);
  const imports = new Set<string>();
  const messages = readdirSync(folder)
    .filter((file) => file.endsWith(".js") && file !== basename(id))
    .map((file) =>
      readFileSync(join(folder, file), "utf8").replace(/^import .*$/gm, (line) => {
        imports.add(line);
        return "";
      }),
    );
  return [...imports, ...messages].join("\n");
}
