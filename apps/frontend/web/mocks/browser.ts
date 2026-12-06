import { setupWorker } from "msw/browser";

import { handlers } from "./handlers";

/** The fake API in the browser for local work without the backend (VITE_API_MOCK=true). */
export const worker = setupWorker(...handlers);
