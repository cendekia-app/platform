import type {
  ApiKey,
  ApiKeyDataItem,
  Webhook,
  WebhookDelivery,
} from "@cendekia/api-client/integration";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import { shortPlainDay } from "~/lib/day-text";

type Standing = { label: string; tone: BadgeTone };

/** The parts of a school's records a key can open: a short name, and what the receiver really gets. */
export const dataKinds: Record<ApiKeyDataItem, { name: () => string; about: () => string }> = {
  classes: { name: m.api_data_classes, about: m.api_data_classes_about },
  students: { name: m.api_data_students, about: m.api_data_students_about },
  attendance: { name: m.api_data_attendance, about: m.api_data_attendance_about },
};
export const allData = Object.keys(dataKinds) as ApiKeyDataItem[];

/** In the order of the form, whatever order the server keeps. */
export const dataNames = (data: readonly ApiKeyDataItem[]) =>
  allData.filter((kind) => data.includes(kind)).map((kind) => dataKinds[kind].name());

export const events: Record<WebhookDelivery["event"], () => string> = {
  "student.created": m.api_event_created,
  "student.status_changed": m.api_event_status,
  "student.class_changed": m.api_event_class,
  "webhook.test": m.api_event_test,
};
export const chosenEvents = [
  "student.created",
  "student.status_changed",
  "student.class_changed",
] as const satisfies Webhook["events"];

export const isLive = ({ state }: ApiKey) => state === "waiting" || state === "active";

/** A test key reads no school, so its use is not kept. */
export function lastUse({ lastUsedOn, test }: ApiKey) {
  if (lastUsedOn) return shortPlainDay(lastUsedOn);
  return test ? "–" : m.api_never_used();
}

export function keyStanding(key: ApiKey): Standing {
  switch (key.state) {
    case "waiting":
      return { label: m.api_key_waiting(), tone: "warning" };
    case "active":
      return { label: m.api_key_active(), tone: "success" };
    case "expired":
      return { label: m.api_key_expired(), tone: "neutral" };
    case "ended":
      // A request that was refused or taken back never worked.
      return {
        label: key.test || key.approvedAt ? m.api_key_ended() : m.api_key_cancelled(),
        tone: "neutral",
      };
  }
}

export function webhookStanding({ on, failed, retrying }: Webhook): Standing {
  if (failed) return { label: m.api_hook_failed(), tone: "danger" };
  if (!on) return { label: m.api_hook_off(), tone: "neutral" };
  if (retrying) return { label: m.api_hook_retrying(), tone: "warning" };
  return { label: m.api_hook_on(), tone: "success" };
}

export function deliveryStanding({ outcome, attempts }: WebhookDelivery): Standing {
  if (outcome === "delivered") return { label: m.api_sent(), tone: "success" };
  if (outcome === "failed") return { label: m.api_not_sent(), tone: "danger" };
  return attempts
    ? { label: m.api_hook_retrying(), tone: "warning" }
    : { label: m.api_sending(), tone: "info" };
}

/** Why the last try failed; nothing before the first try or once it arrived. */
export function deliveryProblem({ outcome, attempts, status }: WebhookDelivery) {
  if (outcome === "delivered" || !attempts) return undefined;
  return status ? m.api_answered({ code: status }) : m.api_no_answer();
}

/** What a program asked for, by the name of the operation. */
const operations: Partial<Record<string, () => string>> = {
  readOpenSchool: m.api_open_school,
  listOpenClassGroups: m.api_open_classes,
  listOpenSchoolDays: m.api_open_days,
  listOpenStudents: m.api_open_students,
  listOpenAbsences: m.api_open_absences,
};
export const operationName = (operation: string) => operations[operation]?.() ?? operation;

/** What a developer can ask for: the path below the base address, and the data the key needs. */
export const openPaths: { path: string; about: () => string; data: ApiKeyDataItem }[] = [
  { path: "/school", about: m.api_open_school, data: "classes" },
  { path: "/class-groups", about: m.api_open_classes, data: "classes" },
  { path: "/school-days?from=…&to=…", about: m.api_open_days, data: "classes" },
  { path: "/class-groups/{classGroupId}/students", about: m.api_open_students, data: "students" },
  {
    path: "/class-groups/{classGroupId}/absences?from=…&to=…",
    about: m.api_open_absences,
    data: "attendance",
  },
];
