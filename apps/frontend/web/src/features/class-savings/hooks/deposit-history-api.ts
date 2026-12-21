import { getMyAccount } from "@cendekia/api-client/auth";
import { getDeposit, getReceipt, listDeposits } from "@cendekia/api-client/finance";

import type { DepositHistoryRepository } from "../model/class-savings-repository";

const options = (unit: string) => ({ headers: { "X-Unit-ID": unit } });

export const depositHistoryApi: DepositHistoryRepository = {
  async list(unit, group, cursor) {
    const me = await getMyAccount(options(unit));
    const staff = me.status === 200 && me.data.account?.staffId;
    if (!staff) throw new Error("Staff identity unavailable");
    const res = await listDeposits(
      {
        classGroupId: group,
        recordedBy: staff,
        channel: "collective",
        limit: 20,
        ...(cursor && { cursor }),
      },
      options(unit),
    );
    if (
      res.status !== 200 ||
      res.data.items.some((d) => d.recordedBy !== staff || d.classGroupId !== group)
    )
      throw new Error("Class history unavailable");
    return res.data;
  },
  async detail(unit, row) {
    const res = await getDeposit(row.id, options(unit));
    if (
      res.status !== 200 ||
      res.data.id !== row.id ||
      res.data.classGroupId !== row.classGroupId ||
      res.data.recordedBy !== row.recordedBy
    )
      throw new Error("Deposit unavailable");
    return res.data;
  },
  async receipt(unit, id) {
    const res = await getReceipt(id, options(unit));
    if (res.status !== 200 || res.data.id !== id) throw new Error("Receipt unavailable");
    return res.data;
  },
};
