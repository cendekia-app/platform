import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";

export const readOptions = { cache: "no-store", redirect: "error" } as const;
export function writeOptions(key: string) {
  return { ...readOptions, headers: { "Idempotency-Key": key } };
}
/** For a change to a record someone else may have changed since it was read. */
export function matchOptions(version: number) {
  return { ...readOptions, headers: { "If-Match": `"${version}"` } };
}
export function forbidden(error: unknown) {
  return error instanceof ApiError && (error.status === 401 || error.status === 403);
}
export function consoleError(error: unknown) {
  if (forbidden(error)) return m.console_denied();
  if (error instanceof ApiError && error.status === 501) return m.console_unavailable();
  return m.activation_failed();
}
/** A change refused for a reason the console can put in words itself. */
export class Refusal extends Error {}

/** What a refused change says: the server's own sentence when it wrote one for people. */
export function changeError(error: unknown) {
  if (error instanceof Refusal) return error.message;
  if (!(error instanceof ApiError) || error.status >= 500 || forbidden(error))
    return consoleError(error);
  return error.status === 412 ? m.prepaid_refused() : error.title;
}

export type Page<T> = { items: T[]; nextCursor?: string };
type Success<R> = R extends { status: 200 | 201 | 204; data: infer D } ? D : never;

/** The body of a successful answer; `apiFetch` has already thrown for every refusal. */
export async function ok<R extends { status: number; data: unknown }>(request: Promise<R>) {
  return (await request).data as Success<R>;
}

/** Every page of a short list, such as the foundations. Stops at 50 pages so a broken cursor cannot loop. */
export async function everyPage<T>(load: (cursor?: string) => Promise<Page<T>>): Promise<T[]> {
  const items: T[] = [];
  let cursor: string | undefined;
  for (let i = 0; i < 50; i++) {
    const page = await load(cursor);
    items.push(...page.items);
    cursor = page.nextCursor;
    if (!cursor) break;
  }
  return items;
}
