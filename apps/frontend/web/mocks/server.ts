import { setupServer } from "msw/node";

import { calendarPolicyHandlers } from "./demo/settings";
import { handlers } from "./handlers";

/** The fake API for tests (vitest.setup.ts). A test overrides one answer with server.use(...). */
export const server = setupServer(...calendarPolicyHandlers(), ...handlers);
