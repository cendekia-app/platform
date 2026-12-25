// Paraglide downloads its message plugin on the first compile. Without it the compiler only warns, writes no
// messages and exits 0, and Nx then caches the empty result. This makes that a failure.
import { readFileSync } from "node:fs";

const index = readFileSync(new URL("src/paraglide/messages/_index.js", import.meta.url), "utf8");
if (!/^export /m.test(index)) {
  console.error("Paraglide compiled no messages. Check the warning above, then run gen again.");
  process.exitCode = 1;
}
