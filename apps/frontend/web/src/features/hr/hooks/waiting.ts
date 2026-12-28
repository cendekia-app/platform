import { hrApi } from "./hr-api";

/** Requests for leave this person may decide. */
export const leavesToDecide = async (unit: string) => ({
  items: (await hrApi.leaves(unit, "requested")).items.filter(({ canDecide }) => canDecide),
});
