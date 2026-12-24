import { http, passthrough } from "msw";
import { setupWorker } from "msw/browser";

import { demoAccountHandler } from "./demo/fees";
import { handlers } from "./handlers";

/** The fake API in the browser for local work without the backend (VITE_API_MOCK=true). */
export const worker = setupWorker(
  // Some document routes share their path with a generated API endpoint.
  http.get("*", ({ request }) => (request.mode === "navigate" ? passthrough() : undefined)),
  demoAccountHandler,
  ...handlers,
);
