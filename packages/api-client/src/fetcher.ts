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

/** Problem detail (RFC 9457) from the backend. `title` is already in Indonesian for users. */
export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly title: string,
    readonly detail?: string,
  ) {
    super(detail ?? title);
    this.name = "ApiError";
  }
}

export async function apiFetch<T>(url: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  const token = await context.getToken();
  if (token) headers.set("Authorization", `Bearer ${token}`);
  const unit = context.getUnitId();
  if (unit) headers.set("X-Unit-ID", unit);

  const res = await fetch(`${context.baseUrl}${url}`, { ...init, headers });
  const mediaType = res.headers.get("content-type")?.split(";")[0]?.trim().toLowerCase();
  let body: unknown;
  if (res.status !== 204) {
    body =
      res.ok && mediaType === "application/pdf"
        ? await res.blob()
        : await res.json().catch(() => undefined);
  }
  if (!res.ok) {
    const p = (body ?? {}) as { title?: string; detail?: string };
    throw new ApiError(res.status, p.title ?? "Terjadi kesalahan", p.detail);
  }
  return { data: body, status: res.status, headers: res.headers } as T;
}
