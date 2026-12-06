import { MutationCache, QueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { reporter } from "~/lib/reporter";

import { errorMessage, isClientError, isNetworkError } from "./errors";

/**
 * The app's one query client. A failed change (mutation) is always told to the person in a toast, and anything that
 * is not their mistake or a dropped connection is reported. Refusals are never retried: retrying cannot fix them.
 */
export const queryClient = new QueryClient({
  mutationCache: new MutationCache({
    onError: (error) => {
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
