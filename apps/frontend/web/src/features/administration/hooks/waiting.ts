import { officeApi } from "./office-api";

/** Letters that wait for the principal's signature. */
export const lettersToIssue = (unit: string) => officeApi.letters(unit, "", "submitted");

export const graduationsToIssue = async (unit: string) => ({
  items: (await officeApi.graduations(unit)).filter(({ state }) => state === "submitted"),
});
