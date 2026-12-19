import { ApiError } from "@cendekia/api-client";
import { createTellerDeposit, listDepositSuggestions } from "@cendekia/api-client/finance";

import type { DeskStudent, TellerDepositRepository } from "../model/teller-deposit-repository";

const PAGE = 200;
/** A unit has a few thousand accounts at most; the cap stops a cursor that never ends. */
const MAX_PAGES = 25;

const unitHeaders = (unitId: string | null) => (unitId ? { "X-Unit-ID": unitId } : undefined);

/** The teller desk's deposit repository on the finance API. */
export const tellerApi: TellerDepositRepository = {
  async listStudents(unitId) {
    const headers = unitHeaders(unitId);
    const readPage = async (cursor: string | undefined, page: number): Promise<DeskStudent[]> => {
      const res = await listDepositSuggestions(
        { limit: PAGE, ...(cursor && { cursor }) },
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
  async deposit({ accountId, amount, cardCode }, unitId) {
    // The contract names the scanned card `cardId`; the desk passes the code the card shows as it is.
    const res = await createTellerDeposit(
      { accountId, amount, ...(cardCode && { cardId: cardCode }) },
      { headers: unitHeaders(unitId) },
    );
    // apiFetch throws ApiError for any non-2xx status, so this is always 201.
    if (res.status !== 201) throw new Error(`Unexpected status: ${res.status}`);
    return res.data;
  },
};
