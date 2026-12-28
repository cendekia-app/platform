/**
 * Fetcher used by every generated hook. Adds the Clerk token and the active
 * unit, and turns problem+json responses into ApiError.
 */
export interface ApiContext {
  baseUrl: string;
  getToken: () => Promise<string | null>;
  getUnitId: () => string | null;
}

let context: ApiContext = {
  baseUrl: "",
  getToken: () => Promise.resolve(null),
  getUnitId: () => null,
};

/** Called once in the app shell after Clerk and the active unit are ready. */
export function configureApi(next: Partial<ApiContext>): void {
  context = { ...context, ...next };
}

/** The unit API calls act on now (the X-Unit-ID they send), for adapters that answer without a request. */
export function activeUnitId(): string | null {
  return context.getUnitId();
}

/**
 * Problem detail (RFC 9457) from the backend. `title` is already in Indonesian for users; `type` names the problem
 * (`https://cendekia.app/problems/<code>`, spec conventions "Errors") so the app can tell refusals apart.
 */
export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly title: string,
    readonly detail?: string,
    readonly type?: string,
    /** Field problems of a validation refusal: `location` is a path such as `body.lines[2].accountId`. */
    readonly errors: readonly { location?: string; message?: string }[] = [],
    readonly candidateIds: readonly string[] = [],
    readonly lockedUntil?: string,
    readonly attemptsLeft?: number,
  ) {
    super(detail ?? title);
    this.name = "ApiError";
  }
}

function duplicateIds(p: { type?: string; candidateIds?: unknown }): string[] {
  return p.type === "https://cendekia.app/problems/possible-duplicate" &&
    Array.isArray(p.candidateIds) &&
    p.candidateIds.length <= 5 &&
    p.candidateIds.every(
      (id: unknown) =>
        typeof id === "string" && /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i.test(id),
    )
    ? p.candidateIds
    : [];
}

function toApiError(status: number, body: unknown): ApiError {
  const p = (body ?? {}) as {
    title?: string;
    detail?: string;
    type?: string;
    errors?: { location?: string; message?: string }[];
    candidateIds?: unknown;
    lockedUntil?: unknown;
    attemptsLeft?: unknown;
  };
  return new ApiError(
    status,
    p.title ?? "Terjadi kesalahan",
    p.detail,
    p.type,
    Array.isArray(p.errors) ? p.errors : [],
    duplicateIds(p),
    pinLockDeadline(status, p),
    typeof p.attemptsLeft === "number" ? p.attemptsLeft : undefined,
  );
}

export async function apiFetch<T>(url: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  const token = await context.getToken();
  if (token) headers.set("Authorization", `Bearer ${token}`);
  // A caller that names its unit keeps it: a write made for one unit must not follow the shell to another.
  const unit = context.getUnitId();
  if (unit && !headers.has("X-Unit-ID")) headers.set("X-Unit-ID", unit);

  const res = await fetch(`${context.baseUrl}${url}`, { ...init, headers });
  const mediaType = res.headers.get("content-type")?.split(";")[0]?.trim().toLowerCase();
  let body: unknown;
  if (res.status !== 204) {
    body =
      res.ok &&
      (mediaType === "application/pdf" ||
        mediaType === "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
        ? await res.blob()
        : await res.json().catch(() => undefined);
  }
  if (!res.ok) throw toApiError(res.status, body);
  return { data: body, status: res.status, headers: res.headers } as T;
}

function pinLockDeadline(status: number, p: { type?: string; lockedUntil?: unknown }) {
  return status === 429 &&
    p.type === "https://cendekia.app/problems/pin-locked" &&
    typeof p.lockedUntil === "string" &&
    Number.isFinite(Date.parse(p.lockedUntil))
    ? p.lockedUntil
    : undefined;
}
