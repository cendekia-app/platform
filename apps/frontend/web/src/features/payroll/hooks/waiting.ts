import { payApi } from "./pay-api";

/** Months that wait for the approval of the principal. */
export const paysToApprove = async (unit: string) => ({
  items: (await payApi.runs(unit)).items.filter(({ state }) => state === "submitted"),
});
