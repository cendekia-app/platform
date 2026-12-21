import { ApiError } from "@cendekia/api-client";
import {
  createTellerDeposit,
  getDepositReceipts,
  getReceipt,
  listReceipts,
  type Receipt,
  listDepositSuggestions,
  lookupSavingsCard,
} from "@cendekia/api-client/finance";

import type { DeskStudent, TellerDepositRepository } from "../model/teller-deposit-repository";

const PAGE = 200;
/** A unit has a few thousand accounts at most; the cap stops a cursor that never ends. */
const MAX_PAGES = 25;

const unitHeaders = (unitId: string | null) => (unitId ? { "X-Unit-ID": unitId } : undefined);

const options = (unit: string | null) => ({ headers: unit ? { "X-Unit-ID": unit } : undefined });

async function readReceipt(row: Receipt, unit: string | null) {
  const r = await getReceipt(row.id, options(unit));
  if (r.status !== 200 || r.data.depositId !== row.depositId || r.data.number !== row.number)
    throw new Error("Receipt unavailable");
  return r.data;
}

/** The teller desk's deposit repository on the finance API. */
export const tellerApi: TellerDepositRepository = {
  receipt: readReceipt,
  async mine(unit, filter) {
    const r = await listReceipts({ ...filter, mine: true, limit: 20 }, options(unit));
    if (r.status !== 200) throw new Error("Receipt list unavailable");
    return r.data;
  },
  async print(depositId, unit) {
    const r = await getDepositReceipts(depositId, options(unit));
    if (r.status !== 200) throw new Error("Receipt print unavailable");
    return r.data;
  },
  async listStudents(unitId, classGroupId) {
    const headers = unitHeaders(unitId);
    const readPage = async (cursor: string | undefined, page: number): Promise<DeskStudent[]> => {
      const res = await listDepositSuggestions(
        { classGroupId, limit: PAGE, ...(cursor && { cursor }) },
        { headers },
      );
      if (res.status !== 200) throw new Error(`Unexpected status: ${res.status}`);
      const next = res.data.nextCursor;
      return next && page + 1 < MAX_PAGES
        ? [...res.data.items, ...(await readPage(next, page + 1))]
        : res.data.items;
    };
    try {
      return await readPage(undefined, 0);
    } catch (error) {
      // 501 not-implemented: the server has no suggestions yet, which the desk says instead of showing no students.
      if (error instanceof ApiError && error.status === 501) return null;
      throw error;
    }
  },
  async scanCard(code, unitId) {
    const res = await lookupSavingsCard({ cardCode: code }, { headers: unitHeaders(unitId) }).catch(
      (error: unknown) => {
        if (error instanceof ApiError && error.status === 404) return null;
        throw error;
      },
    );
    if (!res) return null;
    if (res.status !== 200) throw new Error(`Unexpected status: ${res.status}`);
    const account = res.data.items[0];
    if (!account?.card) return null;
    const scanned = {
      accountId: account.id,
      studentName: account.studentName ?? account.studentId,
      cardId: account.card.id,
      blocked: account.card.status === "blocked",
    };
    if (scanned.blocked) return scanned;
    // The usual amount is a convenience: the server asks for the account alone here, never for a class. Whatever
    // goes wrong with it (the network included), the card was found, so the desk still opens without amounts.
    const hint = await listDepositSuggestions(
      { accountId: account.id, limit: 1 },
      { headers: unitHeaders(unitId) },
    ).catch(() => null);
    const found = hint?.status === 200 ? hint.data.items[0] : undefined;
    return found
      ? {
          ...scanned,
          suggestedAmount: found.suggestedAmount,
          depositedTodayAmount: found.depositedTodayAmount,
        }
      : scanned;
  },
  async deposit({ accountId, amount, cardId }, idempotencyKey, unitId) {
    // The contract's cardId is the card's UUID, taken from the scan, never the printed code.
    const res = await createTellerDeposit(
      { accountId, amount, ...(cardId && { cardId }) },
      { headers: { "Idempotency-Key": idempotencyKey, ...unitHeaders(unitId) } },
    );
    // apiFetch throws ApiError for any non-2xx status, so this is always 201.
    if (res.status !== 201) throw new Error(`Unexpected status: ${res.status}`);
    return res.data;
  },
};
