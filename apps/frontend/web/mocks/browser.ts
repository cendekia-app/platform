import { http, passthrough } from "msw";
import { setupWorker } from "msw/browser";

import type { Repositories } from "~/api/repositories";

import { cashHandlers } from "./demo/cash";
import { demoAccountHandler } from "./demo/fees";
import { portalHandlers } from "./demo/portal";
import { savingsHandlers } from "./demo/savings-handlers";
import { calendarPolicyHandlers } from "./demo/settings";
import type { DemoStore } from "./demo/store";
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

export const scenarioHandlers = (store: DemoStore, settings: Repositories["settings"]) => [
  ...cashHandlers(store, settings),
  ...calendarPolicyHandlers(settings),
  ...portalHandlers(store),
  ...savingsHandlers(store),
];
