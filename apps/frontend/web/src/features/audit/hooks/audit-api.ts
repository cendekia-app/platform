import { listMemberships, listSupportGrants } from "@cendekia/api-client/access";
import {
  createAuditExport,
  getAuditChainStatus,
  getAuditExport,
  listAuditEntries,
  listSensitiveReads,
  type AuditExportCreate,
} from "@cendekia/api-client/audit";

import { allPages } from "~/api/all-pages";

import type { Filter, Person } from "../model/filter";

const scope = (unit: string) => ({ cache: "no-store" as const, headers: { "X-Unit-ID": unit } });
const pageSize = 50;

/** One page of what changed in the unit, newest first. */
export async function changes(unit: string, filter: Filter, cursor?: string) {
  const result = await listAuditEntries(
    {
      from: filter.from || undefined,
      to: filter.to || undefined,
      actorSubject: filter.person || undefined,
      action: filter.action || undefined,
      targetId: filter.record || undefined,
      cursor,
      limit: pageSize,
    },
    scope(unit),
  );
  if (result.status !== 200) throw new Error("listAuditEntries");
  return result.data;
}

/** One page of who opened personal data, newest first. */
export async function reads(unit: string, filter: Filter, cursor?: string) {
  const result = await listSensitiveReads(
    {
      from: filter.from || undefined,
      to: filter.to || undefined,
      actorSubject: filter.person || undefined,
      cursor,
      limit: pageSize,
    },
    scope(unit),
  );
  if (result.status !== 200) throw new Error("listSensitiveReads");
  return result.data;
}

export async function chainStatus(unit: string) {
  const result = await getAuditChainStatus(scope(unit));
  if (result.status !== 200) throw new Error("getAuditChainStatus");
  return result.data;
}

/** Everyone who has or had access to the unit: the log names an account, this list its owner. */
export async function people(unit: string): Promise<Person[]> {
  const lists = await Promise.all(
    (["active", "revoked"] as const).map((status) =>
      allPages(async (cursor) => {
        const result = await listMemberships({ status, cursor, limit: 200 }, scope(unit));
        if (result.status !== 200) throw new Error("listMemberships");
        return result.data;
      }),
    ),
  );
  const names = new Map<string, string>();
  for (const member of lists.flat())
    if (member.displayName) names.set(member.accountId, member.displayName);
  return [...names]
    .map(([id, name]) => ({ id, name }))
    .toSorted((a, b) => a.name.localeCompare(b.name, "id"));
}

/** The support access the unit gave, to say until when a read by Cendekia was allowed. */
export const supportGrants = (unit: string) =>
  allPages(async (cursor) => {
    const result = await listSupportGrants({ cursor, limit: 100 }, scope(unit));
    if (result.status !== 200) throw new Error("listSupportGrants");
    return result.data;
  });

/** Asks for the file; the same key never starts it twice. */
export async function requestExport(unit: string, key: string, body: AuditExportCreate) {
  const result = await createAuditExport(body, {
    headers: { "X-Unit-ID": unit, "Idempotency-Key": key },
  });
  if (result.status !== 202) throw new Error("createAuditExport");
  return result.data;
}

export async function exportJob(unit: string, id: string) {
  const result = await getAuditExport(id, scope(unit));
  if (result.status !== 200) throw new Error("getAuditExport");
  return result.data;
}
