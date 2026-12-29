import { MutationCache, QueryCache, QueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { clearDrafts, expireDrafts } from "~/lib/deposit-draft";
import { reporter } from "~/lib/reporter";
import { clearTextDrafts } from "~/lib/text-draft";

import { errorMessage, FormError, isClientError, isNetworkError } from "./errors";

expireDrafts();
function refreshAccess(error: unknown, key?: readonly unknown[]) {
  if (!isClientError(error)) return;
  if (error.status === 401) {
    clearDrafts();
    clearTextDrafts();
  }
  if (error.status !== 403 || !error.type?.match(/\/problems\/module-(?:not-active|read-only)$/))
    return;
  // Mutations already display their own title. A failed context refresh must not trigger itself.
  if (key) toast.error(error.title);
  if (key?.[0] === "shell" && key[1] === "context") return;
  void queryClient.invalidateQueries({ queryKey: ["shell", "context"] }, { cancelRefetch: false });
}

/**
 * The app's one query client. A failed change (mutation) is told to the person in a toast, unless its
 * `meta.toldInPlace` says that the screen does, and anything that
 * is not their mistake or a dropped connection is reported. Refusals are never retried: retrying cannot fix them.
 */
export const queryClient = new QueryClient({
  queryCache: new QueryCache({ onError: (error, query) => refreshAccess(error, query.queryKey) }),
  mutationCache: new MutationCache({
    onError: (error, _input, _context, mutation) => {
      if (error instanceof FormError) return;
      refreshAccess(error);
      if (!mutation.meta?.toldInPlace) toast.error(errorMessage(error));
      if (!isClientError(error) && !isNetworkError(error))
        reporter.capture(error, { source: "mutation" });
    },
  }),
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      retry: (count, error) => !isClientError(error) && count < 2,
    },
  },
});
