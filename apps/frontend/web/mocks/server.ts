import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";

import { calendarPolicyHandlers } from "./demo/settings";
import { handlers } from "./handlers";

/**
 * The fake API for tests (vitest.setup.ts). A test overrides one answer with server.use(...). Nobody waits to be counted
 * by default: the generated answer holds thousands of random deposits, and every page with waiting work would build it.
 */
export const server = setupServer(
  ...calendarPolicyHandlers(),
  http.get("*/api/v1/finance/savings/handovers", () => HttpResponse.json({ items: [] })),
  ...handlers,
);
