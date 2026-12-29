export const unitRequest = (unit: string) => ({ headers: { "X-Unit-ID": unit } });

export const json = (unit: string) => ({
  headers: { ...unitRequest(unit).headers, Accept: "application/json" },
});

/** Keep pupil and financial records out of the browser cache. */
export const uncachedJson = (unit: string) => ({ ...json(unit), cache: "no-store" as const });

export const atVersion = (unit: string, version: number) => ({
  headers: { ...unitRequest(unit).headers, "If-Match": `"${version}"` },
});

export const jsonAtVersion = (unit: string, version: number) => ({
  headers: { ...atVersion(unit, version).headers, Accept: "application/json" },
});

/** A retry after a lost answer carries the same key, so nothing is recorded twice. */
export const idempotent = (unit: string, key: string) => ({
  headers: { ...unitRequest(unit).headers, "Idempotency-Key": key },
});

export const idempotentJson = (unit: string, key: string) => ({
  headers: { ...idempotent(unit, key).headers, Accept: "application/json" },
});

export const uncachedUnit = (unit: string, version?: number) => ({
  ...(version ? atVersion(unit, version) : unitRequest(unit)),
  cache: "no-store" as const,
});
