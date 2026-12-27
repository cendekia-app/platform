import { listMemberships } from "@cendekia/api-client/access";

import { allPages } from "./all-pages";

/** Names by account ID for everyone who has or had access to the unit; an account without a name is left out. */
export async function memberNames(unit: string): Promise<Map<string, string>> {
  const lists = await Promise.all(
    (["active", "revoked"] as const).map((status) =>
      allPages(async (cursor) => {
        const result = await listMemberships(
          { status, cursor, limit: 200 },
          { headers: { "X-Unit-ID": unit }, cache: "no-store" },
        );
        if (result.status !== 200) throw new Error("listMemberships");
        return result.data;
      }),
    ),
  );
  return new Map(
    lists
      .flat()
      .flatMap(({ accountId, displayName }) => (displayName ? [[accountId, displayName]] : [])),
  );
}
