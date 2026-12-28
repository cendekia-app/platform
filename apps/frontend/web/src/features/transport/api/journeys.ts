import {
  type FeeBillPreview,
  listFeePlans,
  previewFeeBillRun,
  issueFeeBillRun,
} from "@cendekia/api-client/finance";
import * as api from "@cendekia/api-client/transport";

import { allPages } from "~/api/all-pages";
import { json, ok } from "~/api/desk-requests";

import { forBilling, type PendingMark } from "../model/manifest";

export function dispatch(unit: string) {
  const read = { ...json(unit), cache: "no-store" as const };
  const write = (key: string, version?: number) => ({
    headers: {
      ...json(unit).headers,
      "Idempotency-Key": key,
      ...(version === undefined ? {} : { "If-Match": '"' + version + '"' }),
    },
  });
  return {
    routes: () => ok<api.ShuttleList>(api.listShuttles(read)),
    riders: () => ok<api.RiderList>(api.listRiders(read)),
    save: (key: string, plan: api.ShuttlePlan, row?: api.ShuttleSaved) =>
      ok<api.ShuttleSaved>(
        row
          ? api.changeShuttle(row.id, plan, write(key, row.version))
          : api.addShuttle(plan, write(key)),
      ),
    start: (key: string, row: api.ShuttleSaved, direction: api.ShuttleDeparture["direction"]) =>
      ok<api.ShuttleSaved>(api.departShuttle(row.id, { direction }, write(key, row.version))),
    mark: (id: string, p: PendingMark) =>
      ok<api.ShuttleSaved>(api.markRider(id, p.mark, write(p.key, p.version))),
    finish: (key: string, row: api.ShuttleSaved) =>
      ok<api.ShuttleSaved>(api.finishShuttle(row.id, { swept: true }, write(key, row.version))),
    plans: () =>
      allPages(async (cursor) => {
        const result = await listFeePlans({ cursor, status: "published", limit: 100 }, read);
        if (result.status !== 200) throw new Error("listFeePlans");
        return result.data;
      }),
    preview: (key: string, group: api.RiderGroup, plan: string) =>
      ok<FeeBillPreview>(previewFeeBillRun(forBilling(group, plan), write(key))),
    issue: async (key: string, feePlanId: string, { previewId, previewDigest }: FeeBillPreview) => {
      const result = await issueFeeBillRun(
        { feePlanId, occurrence: "once", previewId, previewDigest },
        write(key),
      );
      if (result.status !== 201 && result.status !== 202) throw new Error("issueFeeBillRun");
      return result.data;
    },
  };
}
