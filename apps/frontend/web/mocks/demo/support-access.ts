import { ApiError } from "@cendekia/api-client";

import type { SupportAccessRepository, SupportGrant } from "~/features/access";

const problem = (status: number, title: string, code: string) =>
  new ApiError(status, title, undefined, `https://cendekia.app/problems/${code}`);

const hour = 3_600_000;

/**
 * The demo support access adapter: grants per unit in memory, refusing like the API does: a second grant while one
 * is in force, and ending one that already ended. A repeated Idempotency-Key returns the grant it made.
 */
export function createDemoSupportAccess(
  now: () => Date = () => new Date(),
  newId: () => string = () => crypto.randomUUID(),
): SupportAccessRepository {
  const units = new Map<string, SupportGrant[]>();
  const keys = new Map<string, SupportGrant>();
  const of = (unitId: string | null) => {
    const key = unitId ?? "";
    let list = units.get(key);
    if (!list) units.set(key, (list = []));
    return list;
  };
  const inForce = (grant: SupportGrant) => grant.active && grant.expiresAt > now();
  return {
    list: async (unitId) => structuredClone(of(unitId)),
    async create(form, key, unitId) {
      const seen = keys.get(`${unitId}:${key}`);
      if (seen) return structuredClone(seen);
      const list = of(unitId);
      if (list.some(inForce))
        throw problem(409, "Sudah ada akses dukungan yang berlaku", "support-grant-active");
      const startsAt = now();
      const grant: SupportGrant = {
        id: newId(),
        level: form.level,
        reason: form.reason.trim(),
        startsAt,
        expiresAt: new Date(startsAt.getTime() + form.hours * hour),
        active: true,
      };
      list.unshift(grant);
      keys.set(`${unitId}:${key}`, grant);
      return structuredClone(grant);
    },
    async revoke(grantId, unitId) {
      const grant = of(unitId).find((g) => g.id === grantId);
      if (!grant) throw problem(404, "Tidak ditemukan", "not-found");
      if (!inForce(grant)) throw problem(409, "Akses ini sudah berakhir", "support-grant-ended");
      grant.active = false;
    },
  };
}
