import { env } from "~/lib/env";

// A scoped worker would take over requests from the mock service worker.
export function registerPortalWorker() {
  if (!env.VITE_API_MOCK)
    void navigator.serviceWorker
      ?.register("/portal-worker.js", { scope: "/my-children" })
      .catch(() => undefined);
}
