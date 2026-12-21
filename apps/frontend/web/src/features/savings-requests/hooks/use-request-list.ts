import { useInfiniteQuery } from "@tanstack/react-query";

type Failure = {
  status:
    | 400
    | 401
    | 403
    | 404
    | 405
    | 406
    | 408
    | 409
    | 410
    | 412
    | 413
    | 415
    | 422
    | 423
    | 428
    | 429
    | 500
    | 501
    | 502
    | 503
    | 504;
  data: unknown;
};
export async function saved<T>(result: Promise<{ status: 200 | 201; data: T } | Failure>) {
  const response = await result;
  if (response.status !== 200 && response.status !== 201) throw new Error("Request failed");
  return response.data;
}
type Page<T> = { items: T[]; nextCursor?: string };
export function useRequestList<T>(
  unit: string,
  resource: string,
  load: (
    params: { cursor?: string },
    options: { headers: Record<string, string> },
  ) => Promise<{ status: 200; data: Page<T> } | Failure>,
) {
  const query = useInfiniteQuery({
    queryKey: ["cash", unit, "requests", resource],
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) => {
      const result = await load(pageParam ? { cursor: pageParam } : {}, {
        headers: { "X-Unit-ID": unit },
      });
      if (result.status !== 200) throw new Error("Request list failed");
      return result.data;
    },
    getNextPageParam: (page) => page.nextCursor,
  });
  return { items: query.data?.pages.flatMap((page) => page.items) ?? [], query };
}
