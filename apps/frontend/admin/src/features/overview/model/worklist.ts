import type { ChainBreak } from "@cendekia/api-client/audit";
import type { ConsoleTopUpRequest, Signup, SupportTicket } from "@cendekia/api-client/billing";
import type { Agreement } from "@cendekia/api-client/entitlement";
import type { ReconciliationRun } from "@cendekia/api-client/finance";
import type { Incident } from "@cendekia/api-client/privacy";

import { agreementState } from "~/lib/agreement-state";

/** The records the overview reads; each list is empty while it loads or when it could not be read. */
export type Sources = {
  breaks: ChainBreak[];
  incidents: Incident[];
  runs: ReconciliationRun[];
  topUps: ConsoleTopUpRequest[];
  signUps: Signup[];
  tickets: SupportTicket[];
  agreements: Agreement[];
};

export type Task =
  | { kind: "break"; id: string; about: string; at: string }
  | { kind: "notice"; id: string; about: string; at: string }
  | { kind: "difference"; id: string; about: string; at: string }
  | { kind: "top-up"; id: string; about: string; at: string; amount: number }
  /** Not a customer yet, so it carries the name itself instead of the id of a foundation. */
  | { kind: "sign-up"; id: string; name: string; at: string }
  | { kind: "ticket"; id: string; about: string; at: string }
  | { kind: "renewal"; id: string; about: string; at: string };

/** The latest check of each school, when it did not balance. An older difference that a later check cleared is gone. */
function unbalanced(runs: ReconciliationRun[]) {
  const latest = new Map<string, ReconciliationRun>();
  for (const run of runs) {
    const seen = latest.get(run.unitId);
    if (!seen || seen.startedAt < run.startedAt) latest.set(run.unitId, run);
  }
  return [...latest.values()].filter((run) => run.status !== "ok");
}

/** A foundation whose next licence is already signed needs no reminder. */
function renewals(agreements: Agreement[], today: string) {
  return agreements.filter(
    (item) =>
      agreementState(item, today) === "ending" &&
      !agreements.some(
        (other) => other.foundationId === item.foundationId && other.endsOn > item.endsOn,
      ),
  );
}

/**
 * What needs a person today, the most serious kind first and the oldest first within a kind: a broken record,
 * a legal deadline, money that does not add up, a payment to check, a school that
 * wants to join, a school waiting for help, then a licence running out.
 */
export function worklist(from: Sources, today: string): Task[] {
  const oldest = (tasks: Task[]) => tasks.toSorted((a, b) => a.at.localeCompare(b.at));
  return [
    ...oldest(
      from.breaks
        .filter((item) => !item.resolved)
        .map((item) => ({ kind: "break", id: item.id, about: item.unitId, at: item.detectedAt })),
    ),
    ...oldest(
      from.incidents.flatMap((incident) =>
        incident.notices
          .filter((notice) => notice.status !== "sent")
          .map((notice) => ({
            kind: "notice" as const,
            id: notice.id,
            about: incident.foundationId,
            at: notice.dueAt,
          })),
      ),
    ),
    ...oldest(
      unbalanced(from.runs).map((run) => ({
        kind: "difference",
        id: run.id,
        about: run.unitId,
        at: run.startedAt,
      })),
    ),
    ...oldest(
      from.topUps.map((item) => ({
        kind: "top-up",
        id: item.id,
        about: item.foundationId,
        at: item.requestedAt,
        amount: item.amount,
      })),
    ),
    ...oldest(
      from.signUps.map((item) => ({
        kind: "sign-up",
        id: item.id,
        name: item.foundationName,
        at: item.submittedAt,
      })),
    ),
    ...oldest(
      from.tickets
        .filter((item) => item.status === "open")
        .map((item) => ({
          kind: "ticket",
          id: item.id,
          about: item.foundationId,
          at: item.receivedAt,
        })),
    ),
    ...oldest(
      renewals(from.agreements, today).map((item) => ({
        kind: "renewal",
        id: item.id,
        about: item.foundationId,
        at: item.endsOn,
      })),
    ),
  ];
}
