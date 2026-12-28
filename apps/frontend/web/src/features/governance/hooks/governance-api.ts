import {
  answerAuditFinding,
  closeFoundationAudit,
  confirmFoundationPolicy,
  createAuditFinding,
  createFoundationAudit,
  createFoundationPolicy,
  decideAuditFinding,
  getFoundationGovernance,
  getFoundationProfile,
  issueFoundationPolicy,
  listFoundationAudits,
  listFoundationPolicies,
  saveFoundationProfile,
  sendAuditFinding,
  updateAuditFinding,
  updateFoundationAudit,
  updateFoundationPolicy,
  withdrawAuditFinding,
  withdrawFoundationPolicy,
  type AuditFinding,
  type AuditForm,
  type FindingForm,
  type FoundationAudit,
  type FoundationAuditList,
  type FoundationGovernance,
  type FoundationPolicy,
  type FoundationPolicyList,
  type FoundationProfile,
  type FoundationProfileForm,
  type PolicyForm,
} from "@cendekia/api-client/consolidation";
import { queryOptions } from "@tanstack/react-query";

import { json, ok } from "~/api/desk-requests";

import { waitingFindings } from "../model/audit";
import { toConfirm } from "../model/policy";
import type { Governed, Reader } from "../model/reader";

type Ref = { id: string; version: number };

const at = (unit: string, version: number) => ({
  headers: { "X-Unit-ID": unit, "If-Match": `"${version}"` },
});
/** A retry after a lost answer carries the same key, so nothing is recorded twice. */
const once = (unit: string, key: string) => ({
  headers: { "X-Unit-ID": unit, "Idempotency-Key": key },
});

const listed = <T>(list: {
  items: T[];
  schools: Governed<T>["schools"];
  office: boolean;
  today: string;
}): Governed<T> => ({
  items: list.items,
  schools: list.schools,
  viewer: list.office ? "office" : "school",
  today: list.today,
});

const board = (foundation: string) =>
  ok<FoundationGovernance>(getFoundationGovernance({ headers: { "X-Foundation-ID": foundation } }));

export const governanceKey = (reader: Reader) =>
  "unit" in reader ? ["governance", reader.unit] : ["governance", "board", reader.foundation];

/** The board reads all three parts in one answer; a unit reads each on its own. */
export const governanceQueries = {
  policies: (reader: Reader) =>
    queryOptions({
      queryKey: [...governanceKey(reader), "policies"],
      queryFn: async (): Promise<Governed<FoundationPolicy>> => {
        if ("unit" in reader)
          return listed(await ok<FoundationPolicyList>(listFoundationPolicies(json(reader.unit))));
        const { policies, today } = await board(reader.foundation);
        return { items: policies, schools: [], viewer: "board", today };
      },
    }),
  audits: (reader: Reader) =>
    queryOptions({
      queryKey: [...governanceKey(reader), "audits"],
      queryFn: async (): Promise<Governed<FoundationAudit>> => {
        if ("unit" in reader)
          return listed(await ok<FoundationAuditList>(listFoundationAudits(json(reader.unit))));
        const { audits, today } = await board(reader.foundation);
        return { items: audits, schools: [], viewer: "board", today };
      },
    }),
  profile: (reader: Reader) =>
    queryOptions({
      queryKey: [...governanceKey(reader), "profile"],
      queryFn: async (): Promise<FoundationProfile | null> =>
        "unit" in reader
          ? ok<FoundationProfile>(getFoundationProfile(json(reader.unit)))
          : ((await board(reader.foundation)).profile ?? null),
    }),
};

export const governanceApi = {
  saveProfile: (unit: string, version: number, body: FoundationProfileForm) =>
    ok<FoundationProfile>(saveFoundationProfile(body, at(unit, version))),

  addPolicy: (unit: string, key: string, body: PolicyForm) =>
    ok<FoundationPolicy>(createFoundationPolicy(body, once(unit, key))),
  changePolicy: (unit: string, one: Ref, body: PolicyForm) =>
    ok<FoundationPolicy>(updateFoundationPolicy(one.id, body, at(unit, one.version))),
  issuePolicy: (unit: string, one: Ref, schoolIds: string[]) =>
    ok<FoundationPolicy>(issueFoundationPolicy(one.id, { schoolIds }, at(unit, one.version))),
  withdrawPolicy: (unit: string, one: Ref, reason: string) =>
    ok<FoundationPolicy>(withdrawFoundationPolicy(one.id, { reason }, at(unit, one.version))),
  confirmPolicy: (unit: string, one: Ref) =>
    ok<FoundationPolicy>(confirmFoundationPolicy(one.id, at(unit, one.version))),

  planAudit: (unit: string, key: string, body: AuditForm) =>
    ok<FoundationAudit>(createFoundationAudit(body, once(unit, key))),
  changeAudit: (unit: string, one: Ref, body: AuditForm) =>
    ok<FoundationAudit>(updateFoundationAudit(one.id, body, at(unit, one.version))),
  closeAudit: (unit: string, one: Ref, conclusion: string) =>
    ok<FoundationAudit>(closeFoundationAudit(one.id, { conclusion }, at(unit, one.version))),

  addFinding: (unit: string, key: string, audit: string, body: FindingForm) =>
    ok<AuditFinding>(createAuditFinding(audit, body, once(unit, key))),
  changeFinding: (unit: string, one: Ref, body: FindingForm) =>
    ok<AuditFinding>(updateAuditFinding(one.id, body, at(unit, one.version))),
  sendFinding: (unit: string, one: Ref) =>
    ok<AuditFinding>(sendAuditFinding(one.id, at(unit, one.version))),
  answerFinding: (unit: string, one: Ref, answer: string) =>
    ok<AuditFinding>(answerAuditFinding(one.id, { answer }, at(unit, one.version))),
  decideFinding: (unit: string, one: Ref, accept: boolean, reason = "") =>
    ok<AuditFinding>(decideAuditFinding(one.id, { accept, reason }, at(unit, one.version))),
  withdrawFinding: (unit: string, one: Ref, reason: string) =>
    ok<AuditFinding>(withdrawAuditFinding(one.id, { reason }, at(unit, one.version))),
};

/** What waits on the tasks page: policies a principal has not confirmed. */
export async function policiesToRead(unit: string) {
  const { items, office } = await ok<FoundationPolicyList>(listFoundationPolicies(json(unit)));
  return { items: office ? [] : items.filter(toConfirm) };
}

const turnOf = async (unit: string, viewer: "office" | "school") => {
  const { items, office } = await ok<FoundationAuditList>(listFoundationAudits(json(unit)));
  if (office !== (viewer === "office")) return { items: [] };
  const state = viewer === "office" ? "answered" : "sent";
  return {
    items: waitingFindings(items, viewer).filter(({ finding }) => finding.state === state),
  };
};

/** Findings the principal of a school has to answer. */
export const findingsToAnswer = (unit: string) => turnOf(unit, "school");
/** Answers of schools that the office has to check. */
export const answersToCheck = (unit: string) => turnOf(unit, "office");
