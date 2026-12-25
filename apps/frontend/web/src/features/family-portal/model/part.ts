import { ApiError } from "@cendekia/api-client";

/** Why a part has nothing to show, in the server's own words. */
type Absent = { absent: string };
export type Part<T> = T | Absent;

/** A part the school has switched off, or savings never opened, is an answer; anything else stays a failure. */
export async function orAbsent<T extends object>(read: () => Promise<T>): Promise<Part<T>> {
  try {
    return await read();
  } catch (error) {
    if (error instanceof ApiError && isAbsence(error)) return { absent: error.title };
    throw error;
  }
}

const isAbsence = ({ status, type }: ApiError) =>
  status === 403 ||
  (status === 404 && type?.endsWith("/problems/savings-not-opened")) ||
  (status === 409 && type?.endsWith("/problems/central-off"));

/** The first page with the rows of every page. */
export function joinPages<P extends { items: unknown[] }>({
  pages,
}: {
  pages: Part<P>[];
}): Part<P> {
  const [first] = pages;
  if (!first || "absent" in first) return first ?? { absent: "" };
  return { ...first, items: pages.flatMap((page) => ("absent" in page ? [] : page.items)) };
}
