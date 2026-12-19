import type { SupportGrant, SupportGrantForm } from "./support-grant";

/** The support access port (spec 0005 `listSupportGrants`, `createSupportGrant`, `revokeSupportGrant`). */
export interface SupportAccessRepository {
  /** The unit's grants, newest first. */
  list(unitId: string | null): Promise<SupportGrant[]>;
  /** Grants access; one Idempotency-Key per submission. Refused with `support-grant-active` while one is in force. */
  create(form: SupportGrantForm, key: string, unitId: string | null): Promise<SupportGrant>;
  /** Ends the grant now; refused with `support-grant-ended` when it already ended. */
  revoke(grantId: string, unitId: string | null): Promise<void>;
}
