import {
  createContribution,
  endContribution,
  listContributions,
  listUnitTransfers,
  receiveUnitTransfer,
  refuseUnitTransfer,
  sendUnitTransfer,
  takeBackUnitTransfer,
  type Contribution,
  type ContributionForm,
  type ContributionList,
  type UnitTransfer,
  type UnitTransferForm,
  type UnitTransferList,
  type UnitTransferReceipt,
} from "@cendekia/api-client/accounting";

import { json, ok } from "~/api/desk-requests";
import { atVersion, idempotent } from "~/api/unit-requests";

import type { Ref } from "./books-api";

export const transferKeys = {
  waiting: (unit: string) => ["accounting", unit, "transfers", "waiting"],
  all: (unit: string) => ["accounting", unit, "transfers", "all"],
  contributions: (unit: string) => ["accounting", unit, "contributions"],
};

export const transfersApi = {
  waiting: (unit: string) =>
    ok<UnitTransferList>(listUnitTransfers({ waiting: true, limit: 100 }, json(unit))),
  list: (unit: string, cursor?: string) =>
    ok<UnitTransferList>(
      listUnitTransfers({ limit: 30, ...(cursor ? { cursor } : {}) }, json(unit)),
    ),
  send: (unit: string, key: string, body: UnitTransferForm) =>
    ok<UnitTransfer>(sendUnitTransfer(body, idempotent(unit, key))),
  receive: (unit: string, one: Ref, body: UnitTransferReceipt) =>
    ok<UnitTransfer>(receiveUnitTransfer(one.id, body, atVersion(unit, one.version))),
  refuse: (unit: string, one: Ref, reason: string) =>
    ok<UnitTransfer>(refuseUnitTransfer(one.id, { reason }, atVersion(unit, one.version))),
  takeBack: (unit: string, one: Ref, reason: string) =>
    ok<UnitTransfer>(takeBackUnitTransfer(one.id, { reason }, atVersion(unit, one.version))),

  contributions: (unit: string) => ok<ContributionList>(listContributions(json(unit))),
  ask: (unit: string, key: string, body: ContributionForm) =>
    ok<Contribution>(createContribution(body, idempotent(unit, key))),
  end: (unit: string, one: Ref, lastMonth: string) =>
    ok<Contribution>(endContribution(one.id, { lastMonth }, atVersion(unit, one.version))),
};

/** Transfers that this unit has to check, for the tasks page. */
export const transfersToCheck = (unit: string) => transfersApi.waiting(unit);
