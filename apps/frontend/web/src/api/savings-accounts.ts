import { listSavingsAccounts, type SavingsAccount } from "@cendekia/api-client/finance";
import { listClassGroups } from "@cendekia/api-client/roster";

import { allPages } from "./all-pages";

const PAGE = 200;

const json = (unit: string) => ({ headers: { "X-Unit-ID": unit, Accept: "application/json" } });

/** Every item of a paged list. A school has at most a few thousand rows, and searching by name needs them all. */
export const readAll = <T>(
  load: (cursor: { cursor?: string }) => Promise<{ status: number; data: unknown }>,
) =>
  allPages<T>(async (cursor) => {
    const response = await load(cursor ? { cursor } : {});
    if (response.status !== 200) throw new Error("Request failed");
    return response.data as { items: T[]; nextCursor?: string };
  });

/** Every savings account of the unit that the signed-in person may read. */
export const readSavingsAccounts = (unit: string) =>
  readAll<SavingsAccount>((page) => listSavingsAccounts({ limit: PAGE, ...page }, json(unit)));

/** Class names by id. A role that may not read the roster still sees the rest of the screen, so a refusal is empty. */
export async function readClassNames(unit: string): Promise<Map<string, string>> {
  const groups = await readAll<{ id: string; name: string }>((page) =>
    listClassGroups({ limit: PAGE, ...page }, json(unit)),
  ).catch(() => []);
  return new Map(groups.map((group) => [group.id, group.name]));
}
