import { ApiError } from "@cendekia/api-client";
import type { DataSubjectRequest, DataSubjectRequestCreate } from "@cendekia/api-client/privacy";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

export type SubjectKind = DataSubjectRequest["subjectType"];
export type Relation = DataSubjectRequestCreate["requesterRelation"];
type Status = DataSubjectRequest["status"];

export const requestTypes: Record<DataSubjectRequest["type"], () => string> = {
  access: m.privacy_type_access,
  correction: m.privacy_type_correction,
  deletion: m.privacy_type_deletion,
  restriction: m.privacy_type_restriction,
  portability: m.privacy_type_portability,
  objection: m.privacy_type_objection,
  other: m.privacy_type_other,
};
export const subjectKinds: Record<SubjectKind, () => string> = {
  student: m.privacy_subject_student,
  guardian: m.privacy_subject_guardian,
  staff: m.privacy_subject_staff,
};
export const relations: Record<Relation, () => string> = {
  self: m.privacy_relation_self,
  guardian_of_student: m.privacy_relation_guardian,
  legal_representative: m.privacy_relation_legal,
};
/** Who may ask about each kind of person, the usual one first. */
export const relationsFor: Record<SubjectKind, readonly Relation[]> = {
  student: ["guardian_of_student", "self", "legal_representative"],
  guardian: ["self", "legal_representative"],
  staff: ["self", "legal_representative"],
};
export const identityChecks: Record<DataSubjectRequest["identityCheck"], () => string> = {
  identity_card_seen: m.privacy_identity_card,
  known_guardian_in_person: m.privacy_identity_known,
  other: m.privacy_identity_other,
};
export const statuses: Record<Status, { label: () => string; tone: BadgeTone }> = {
  received: { label: m.privacy_status_received, tone: "warning" },
  in_progress: { label: m.privacy_status_in_progress, tone: "info" },
  completed: { label: m.privacy_status_completed, tone: "success" },
  refused: { label: m.privacy_status_refused, tone: "neutral" },
};

export const isOpen = ({ status }: Pick<DataSubjectRequest, "status">) =>
  status === "received" || status === "in_progress";

const minute = 60_000;
const hour = 60 * minute;
const soon = 48 * hour;

/** How long is left, in words: hours for the last two days, whole days before that, never rounded up. */
function span(ms: number): string {
  if (ms < hour) return m.privacy_minutes({ count: Math.max(1, Math.floor(ms / minute)) });
  if (ms < soon) return m.privacy_hours({ count: Math.floor(ms / hour) });
  return m.privacy_days({ count: Math.floor(ms / (24 * hour)) });
}

/** "Jatuh tempo dalam 5 jam" or "Terlambat 2 jam"; a request needs attention from 48 hours before (UX-004). */
export function due(
  dueAt: string,
  now: number,
): { label: string; tone: "warning" | "danger" | undefined } {
  const left = Date.parse(dueAt) - now;
  if (left <= 0) return { label: m.privacy_late({ span: span(-left) }), tone: "danger" };
  return { label: m.privacy_due({ span: span(left) }), tone: left <= soon ? "warning" : undefined };
}

/** The server takes a request up to seven days after it came in. */
export const oldestReceipt = (now: Date) => new Date(now.getTime() - 6 * 24 * hour);

/** The moment a day and a clock time name in Jakarta, or undefined when it is not one the server takes. */
export function receivedAt(day: string, time: string, now: number): string | undefined {
  const at = Date.parse(`${day}T${time}:00+07:00`);
  return Number.isNaN(at) || at > now || at < now - 7 * 24 * hour
    ? undefined
    : new Date(at).toISOString();
}

/** Whether Cendekia has not opened this part for the school yet: the server answers 501. */
export const isNotOpen = (error: unknown) => error instanceof ApiError && error.status === 501;
/** Whether the foundation has published no notice yet. */
export const isMissing = (error: unknown) => error instanceof ApiError && error.status === 404;
