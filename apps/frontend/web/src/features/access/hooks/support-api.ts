import {
  createSupportGrant,
  listSupportGrants,
  revokeSupportGrant,
  type SupportGrant as ApiSupportGrant,
} from "@cendekia/api-client/access";

import type { SupportGrant } from "../model/support-grant";
import type { SupportAccessRepository } from "../model/support-repository";

const unitHeader = (unitId: string | null): Record<string, string> =>
  unitId ? { "X-Unit-ID": unitId } : {};

function toGrant(grant: ApiSupportGrant): SupportGrant {
  return {
    id: grant.id,
    level: grant.access,
    reason: grant.reason,
    startsAt: new Date(grant.startsAt),
    expiresAt: new Date(grant.expiresAt),
    active: grant.status === "active",
  };
}

/** The support access repository on the access API. apiFetch throws ApiError for any non-2xx status. */
export const supportAccessApi: SupportAccessRepository = {
  async list(unitId) {
    const res = await listSupportGrants({ limit: 20 }, { headers: unitHeader(unitId) });
    if (res.status !== 200) throw new Error(`Unexpected status: ${res.status}`);
    return res.data.items.filter((grant) => grant.kind === "support").map(toGrant);
  },
  async create(form, key, unitId) {
    const res = await createSupportGrant(
      { access: form.level, hours: form.hours, reason: form.reason.trim() },
      { headers: { "Idempotency-Key": key, ...unitHeader(unitId) } },
    );
    if (res.status !== 201) throw new Error(`Unexpected status: ${res.status}`);
    return toGrant(res.data);
  },
  async revoke(grantId, unitId) {
    const res = await revokeSupportGrant(grantId, { headers: unitHeader(unitId) });
    if (res.status !== 200) throw new Error(`Unexpected status: ${res.status}`);
  },
};
