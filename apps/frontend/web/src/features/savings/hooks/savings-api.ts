import { ApiError } from "@cendekia/api-client";
import { getMyAccount } from "@cendekia/api-client/auth";
import {
  createCollectiveDeposit,
  listDepositSuggestions,
  listSavingsAccounts,
  type SavingsAccount,
} from "@cendekia/api-client/finance";
import { listClassGroups } from "@cendekia/api-client/roster";

import type { SavingsAccountOption, SavingsRepository } from "../model/savings-repository";

const PAGE = 200;
/** A unit has a few thousand accounts at most; the cap stops a cursor that never ends. */
const MAX_PAGES = 25;

const unitHeaders = (unitId: string | null) => (unitId ? { "X-Unit-ID": unitId } : undefined);

function toOption(account: SavingsAccount, classNames: Map<string, string>): SavingsAccountOption {
  return {
    id: account.id,
    studentName: account.studentName ?? account.studentId,
    // The finance API carries the student id, not the NIS; the roll number is not shown until it does.
    nis: "",
    classGroup: (account.classGroupId && classNames.get(account.classGroupId)) || "",
  };
}

/** The savings repository on the finance API. */
export const savingsApi: SavingsRepository = {
  async collection(unit, group) {
    const headers = unitHeaders(unit);
    const [me, records] = await Promise.all([
      getMyAccount({ headers }),
      listDepositSuggestions({ classGroupId: group, limit: PAGE }, { headers }),
    ]);
    if (me.status !== 200 || !me.data.account || records.status !== 200 || records.data.nextCursor)
      throw new Error("Class roster unavailable");
    return { user: me.data.account.id, roster: records.data };
  },
  async listAccounts(unitId, classGroupId) {
    try {
      return await listAllAccounts(unitId, classGroupId ?? null);
    } catch (error) {
      // 501 not-implemented: the server has no account list yet, which the page says instead of showing an empty unit.
      if (error instanceof ApiError && error.status === 501) return null;
      throw error;
    }
  },
  async recordCollectiveDeposit(form, idempotencyKey, unitId) {
    const res = await createCollectiveDeposit(form, {
      headers: { "Idempotency-Key": idempotencyKey, ...unitHeaders(unitId) },
    });
    // apiFetch throws ApiError for any non-2xx status, so this is always 201.
    if (res.status !== 201) throw new Error(`Unexpected status: ${res.status}`);
    return res.data;
  },
};

async function listAllAccounts(unitId: string | null, classGroupId: string | null) {
  const headers = unitHeaders(unitId);
  // Class names are a display nicety: a caller the roster refuses still gets the accounts, by class id.
  const groups = await listClassGroups({ limit: PAGE }, { headers }).catch(() => null);
  const classNames = new Map(
    groups?.status === 200 ? groups.data.items.map((g) => [g.id, g.name]) : [],
  );
  const readPage = async (
    cursor: string | undefined,
    page: number,
  ): Promise<SavingsAccountOption[]> => {
    const res = await listSavingsAccounts(
      { limit: PAGE, ...(classGroupId && { classGroupId }), ...(cursor && { cursor }) },
      { headers },
    );
    if (res.status !== 200) throw new Error(`Unexpected status: ${res.status}`);
    const items = res.data.items
      .filter((a) => !classGroupId || a.classGroupId === classGroupId)
      .map((a) => toOption(a, classNames));
    const next = res.data.nextCursor;
    return next && page + 1 < MAX_PAGES ? [...items, ...(await readPage(next, page + 1))] : items;
  };
  return readPage(undefined, 0);
}
