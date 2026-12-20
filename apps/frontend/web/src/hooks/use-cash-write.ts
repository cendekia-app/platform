import { ApiError } from "@cendekia/api-client";
import { useMutation, useQueryClient } from "@tanstack/react-query";

type Request<T> = (headers: Record<string, string>) => Promise<T>;

/** A retry repeats the exact body, unit, version and key of the uncertain request. */
export function useCashWrite<T>(unit: string, onSaved?: (data: T) => void) {
  const client = useQueryClient();
  const mutation = useMutation({
    mutationFn: ({ request, headers }: { request: Request<T>; headers: Record<string, string> }) =>
      request(headers),
    retry: false,
    onSuccess: async (data) => {
      onSaved?.(data);
      await Promise.all([
        client.invalidateQueries({ queryKey: ["cash", unit] }),
        client.invalidateQueries({ queryKey: ["savings", "accounts", unit] }),
        client.invalidateQueries({ queryKey: ["savings-accounts", "live", unit] }),
      ]);
    },
  });
  const uncertain =
    mutation.isError &&
    (!(mutation.error instanceof ApiError) ||
      (mutation.error.status >= 500 && mutation.error.status !== 501));
  return {
    data: mutation.data,
    error: mutation.error,
    busy: mutation.isPending || uncertain,
    reset: mutation.reset,
    retry: uncertain ? () => mutation.mutate(mutation.variables) : undefined,
    send(request: Request<T>, version?: number) {
      if (mutation.isPending || uncertain) return;
      mutation.mutate({
        request,
        headers: {
          "X-Unit-ID": unit,
          "Idempotency-Key": crypto.randomUUID(),
          ...(version !== undefined && { "If-Match": `"${version}"` }),
        },
      });
    },
  };
}
