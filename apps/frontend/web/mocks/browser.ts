import { http, passthrough } from "msw";
import { setupWorker } from "msw/browser";

import { demoAccountHandler } from "./demo/fees";
import { handlers } from "./handlers";

/** The fake API in the browser for local work without the backend (VITE_API_MOCK=true). */
export const worker = setupWorker(
  // Some document routes share their path with a generated API endpoint. The page's own files pass first too: comparing
  // each of them with every handler made a start take seconds.
  http.get("*", ({ request }) =>
    request.mode === "navigate" || !new URL(request.url).pathname.startsWith("/api/")
      ? passthrough()
      : undefined,
  ),
  demoAccountHandler,
  ...handlers,
);
