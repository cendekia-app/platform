import {
  createDeductionPurpose,
  listDeductionPurposes,
  requestPurposeDeactivation,
  requestPurposeReactivation,
  type DeductionPurpose,
} from "@cendekia/api-client/finance";

import { json, ok } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";

import type { PurposeRepository, SavingsPurpose } from "../model/purpose-repository";

const purposeOf = (row: DeductionPurpose): SavingsPurpose => ({
  id: row.id,
  name: row.name,
  maxAmount: row.maxAmount ?? null,
  status: row.status,
  pending: row.pendingAction ?? null,
  proposer: row.proposedByName ?? null,
  proposedByViewer: row.proposedByYou ?? null,
  uses: row.useCount,
  held: row.payableBalance ?? null,
  rejection: row.decisionReason ?? null,
  version: row.version,
});

export const purposeApi: PurposeRepository = {
  async list(unit) {
    const rows = await readAll<DeductionPurpose>((page) => listDeductionPurposes(page, json(unit)));
    return rows.map(purposeOf);
  },
  async propose(input, headers) {
    return purposeOf(await ok<DeductionPurpose>(createDeductionPurpose(input, { headers })));
  },
  async requestChange(id, action, headers) {
    const send = action === "deactivate" ? requestPurposeDeactivation : requestPurposeReactivation;
    return purposeOf(await ok<DeductionPurpose>(send(id, { headers })));
  },
};
