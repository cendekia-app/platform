import type { SupportGrant } from "@cendekia/api-client/access";
import type { AuditChange, AuditEntry, SensitiveRead } from "@cendekia/api-client/audit";
import { fieldName, valueText } from "@cendekia/i18n/audit";
import { m } from "@cendekia/i18n/messages";

import type { Person } from "./filter";

/** How the settings screens name a policy and write its value, so the log says the same. */
export type PolicyWords = { label: (key: string) => string; value: (value: unknown) => string };

const roles: Partial<Record<string, () => string>> = {
  foundation_board: m.access_role_foundation_board,
  principal: m.access_role_principal,
  operator: m.access_role_operator,
  treasurer: m.access_role_treasurer,
  teller: m.access_role_teller,
  homeroom_teacher: m.access_role_homeroom_teacher,
  teacher: m.access_role_teacher,
  guardian: m.access_role_guardian,
};
const kinds = {
  staff: m.audit_someone,
  console: m.audit_kind_console,
  system: m.audit_kind_system,
  guardian: m.audit_kind_guardian,
  guardian_pin: m.audit_kind_guardian,
  student: m.audit_kind_student,
};

/** The server's name for a family that acts on its own application without an account (spec 0039). */
const applicant = "system:applicant";

/** Who did it, by name when the account belongs to someone who has or had access here. */
export function whoDid(
  item: Pick<AuditEntry, "actorKind" | "actorName" | "actorSubject" | "role">,
  people: readonly Person[],
) {
  if (item.actorSubject === applicant) return { name: m.audit_kind_applicant(), role: undefined };
  // Several roles together can have allowed one read, written "teller,homeroom_teacher".
  const held = (item.role ?? "").split(",").flatMap((name) => roles[name]?.() ?? []);
  const role = held.length ? held.join(", ") : undefined;
  if (item.actorKind !== "staff") return { name: kinds[item.actorKind](), role: undefined };
  const name = item.actorName ?? people.find((person) => person.id === item.actorSubject)?.name;
  // Without a name the role still says who it was; it is not repeated next to itself.
  return name ? { name, role } : { name: role ?? kinds.staff(), role: undefined };
}

type Shown = {
  key: string;
  field: string;
  hidden: boolean;
  old: string | undefined;
  new: string | undefined;
};

const isPolicy = (entry: AuditEntry) => entry.action.startsWith("setting.policy.");
const absent = (value: unknown) => value === undefined || value === null || value === "";

/** A policy's value is recorded part by part ("value.amount"); together the parts read as the settings write them. */
function policyChange(entry: AuditEntry, parts: AuditChange[], policy: PolicyWords): Shown {
  const side = (pick: (change: AuditChange) => unknown) => {
    const set = parts.filter((part) => !absent(pick(part)));
    // Only the changed items of a list are recorded, so a list has no whole value to show.
    if (set.length === 0 || set.some((part) => part.field.includes("["))) return undefined;
    return policy.value(
      Object.fromEntries(set.map((part) => [part.field.slice("value.".length), pick(part)])),
    );
  };
  return {
    key: "value",
    field: entry.note ? policy.label(entry.note) : fieldName("value"),
    hidden: false,
    old: side((part) => part.old),
    new: side((part) => part.new),
  };
}

// What says most about a record comes first.
const order = ["label", "value", "status", "position", "classGroupId"];
const place = ({ key }: Shown) => (order.includes(key) ? order.indexOf(key) : order.length);

/** What changed, in words. A hidden value only says that it changed, and a side without a value is left out. */
export function shownChanges(entry: AuditEntry, policy: PolicyWords): Shown[] {
  const parts = isPolicy(entry) ? entry.changes.filter((c) => c.field.startsWith("value.")) : [];
  const shown = entry.changes
    // The version only counts writes; it tells a reader nothing.
    .filter((change) => change.field !== "version" && !parts.includes(change))
    .map((change) => {
      const write = (value: unknown) =>
        change.secret || absent(value) ? undefined : valueText(change.field, value);
      return {
        key: change.field,
        field: fieldName(change.field),
        hidden: change.secret,
        old: write(change.old),
        new: write(change.new),
      };
    });
  if (parts.length) shown.push(policyChange(entry, parts, policy));
  return shown.toSorted((a, b) => place(a) - place(b));
}

/** The first change in one line, and how many more there are. */
export function changeSummary(entry: AuditEntry, policy: PolicyWords): string | undefined {
  const [first, ...rest] = shownChanges(entry, policy);
  if (!first) return undefined;
  const line = oneChange(first, entry.action.endsWith(".create"));
  return rest.length ? `${line}, ${m.audit_change_more({ count: rest.length })}` : line;
}

function oneChange({ field, old, new: next }: Shown, created: boolean) {
  if (next === undefined) return (created ? m.audit_change_filled : m.audit_change_only)({ field });
  return old === undefined
    ? `${field}: ${next}`
    : m.audit_change_from_to({ field, old, new: next });
}

const opened: Partial<Record<string, () => string>> = {
  "people.student": m.audit_read_student,
  "people.guardian": m.audit_read_guardian,
  "people.staff": m.audit_read_staff,
  "finance.savings_account": m.audit_read_savings,
  "finance.deposit": m.audit_read_deposit,
  "finance.receipt": m.audit_read_receipt,
  "finance.report": m.audit_read_report,
  "finance.savings_card": m.audit_read_card,
  "finance.day_close": m.audit_read_day_close,
  "finance.withdrawal": m.audit_read_request,
  "finance.deduction": m.audit_read_request,
  "finance.correction": m.audit_read_request,
  "importer.import": m.audit_read_import,
  "importer.export": m.audit_read_export,
  "privacy.request": m.audit_read_privacy,
  "privacy.consent_decision": m.audit_read_consent,
  "audit.entry": m.audit_read_log,
  "audit.read_entry": m.audit_read_log,
};
/** What was opened, in words. */
export const openedData = (read: SensitiveRead) =>
  (opened[read.targetType] ?? m.audit_read_other)();

export const purposes = {
  view: m.audit_purpose_view,
  export: m.audit_purpose_export,
  print: m.audit_purpose_print,
  support: m.audit_purpose_support,
};

/** When the support access a read ran under ends or ended; undefined when no grant covers the read. */
export function supportUntil(
  read: SensitiveRead,
  grants: readonly Pick<SupportGrant, "startsAt" | "expiresAt" | "revokedAt">[],
): Date | undefined {
  if (read.purpose !== "support") return undefined;
  const at = Date.parse(read.occurredAt);
  const end = (grant: (typeof grants)[number]) => Date.parse(grant.revokedAt ?? grant.expiresAt);
  const grant = grants.find((item) => Date.parse(item.startsAt) <= at && at < end(item));
  return grant && new Date(end(grant));
}
