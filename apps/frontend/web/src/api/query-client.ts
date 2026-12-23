import { MutationCache, QueryCache, QueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { clearDrafts, expireDrafts } from "~/lib/deposit-draft";
import { reporter } from "~/lib/reporter";

import { errorMessage, FormError, isClientError, isNetworkError } from "./errors";

expireDrafts();
function clearOnSignOut(error: unknown) {
  if (isClientError(error) && error.status === 401) clearDrafts();
}

/**
 * The app's one query client. A failed change (mutation) is always told to the person in a toast, and anything that
 * is not their mistake or a dropped connection is reported. Refusals are never retried: retrying cannot fix them.
 */
export const queryClient = new QueryClient({
  queryCache: new QueryCache({ onError: clearOnSignOut }),
  mutationCache: new MutationCache({
    onError: (error) => {
      if (error instanceof FormError) return;
      clearOnSignOut(error);
      toast.error(errorMessage(error));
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
