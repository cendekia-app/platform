import { fileURLToPath, URL } from "node:url";

import { mergeConfig } from "vite";

import base from "../../vite.config";

/** The console as built for a server, with Clerk's widgets replaced: a real one needs an account and a network. */
export default mergeConfig(base, {
  resolve: {
    alias: { "@clerk/react": fileURLToPath(new URL("fake-clerk.tsx", import.meta.url)) },
  },
});
