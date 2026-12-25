import { formatRupiah } from "./formatters/currency";
import { formatDate, formatDateTime } from "./formatters/date";
import { m } from "./paraglide/messages.js";

type Words = Partial<Record<string, () => string>>;

const things: Words = {
  "access.membership": m.audit_thing_access_membership,
  "access.onboarding_grant": m.audit_thing_access_onboarding_grant,
  "access.support_grant": m.audit_thing_access_support_grant,
  "attendance.correction": m.audit_thing_attendance_correction,
  "attendance.register": m.audit_thing_attendance_register,
  "audit.entry": m.audit_thing_audit_entry,
  "auth.account": m.audit_thing_auth_account,
  "auth.invitation": m.audit_thing_auth_invitation,
  "auth.board_invitation": m.audit_thing_auth_board_invitation,
  "billing.activation_record": m.audit_thing_billing_activation_record,
  "billing.credit": m.audit_thing_billing_credit,
  "billing.plan": m.audit_thing_billing_plan,
  "billing.support_ticket": m.audit_thing_billing_support_ticket,
  "billing.tariff": m.audit_thing_billing_tariff,
  "billing.topup": m.audit_thing_billing_topup,
  "entitlement.activation": m.audit_thing_entitlement_activation,
  "entitlement.agreement": m.audit_thing_entitlement_agreement,
  "entitlement.flag": m.audit_thing_entitlement_flag,
  "finance.account": m.audit_thing_finance_account,
  "finance.bank_account": m.audit_thing_finance_bank_account,
  "finance.cash_transfer": m.audit_thing_finance_cash_transfer,
  "finance.correction": m.audit_thing_finance_correction,
  "finance.deduction": m.audit_thing_finance_deduction,
  "finance.day_close": m.audit_thing_finance_day_close,
  "finance.deposit": m.audit_thing_finance_deposit,
  "finance.handover": m.audit_thing_finance_handover,
  "finance.passbook": m.audit_thing_finance_passbook,
  "finance.purpose": m.audit_thing_finance_purpose,
  "finance.purpose_payment": m.audit_thing_finance_purpose_payment,
  "finance.receipt": m.audit_thing_finance_receipt,
  "finance.regional_check": m.audit_thing_finance_regional_check,
  "finance.report": m.audit_thing_finance_report,
  "finance.savings_card": m.audit_thing_finance_savings_card,
  "finance.shortage": m.audit_thing_finance_shortage,
  "finance.withdrawal": m.audit_thing_finance_withdrawal,
  "importer.export": m.audit_thing_importer_export,
  "importer.import": m.audit_thing_importer_import,
  "notify.delivery": m.audit_thing_notify_delivery,
  "org.foundation": m.audit_thing_org_foundation,
  "org.institution": m.audit_thing_org_institution,
  "org.official": m.audit_thing_org_official,
  "org.unit": m.audit_thing_org_unit,
  "org.unit_identity": m.audit_thing_org_unit_identity,
  "people.guardian": m.audit_thing_people_guardian,
  "people.guardian_link": m.audit_thing_people_guardian_link,
  "people.staff": m.audit_thing_people_staff,
  "people.staff_assignment": m.audit_thing_people_staff_assignment,
  "people.student": m.audit_thing_people_student,
  "people.transfer": m.audit_thing_people_transfer,
  "privacy.consent": m.audit_thing_privacy_consent,
  "privacy.incident": m.audit_thing_privacy_incident,
  "privacy.incident_notice": m.audit_thing_privacy_incident_notice,
  "privacy.request": m.audit_thing_privacy_request,
  "roster.class_group": m.audit_thing_roster_class_group,
  "roster.enrolment": m.audit_thing_roster_enrolment,
  "roster.grade_level": m.audit_thing_roster_grade_level,
  "roster.school_year": m.audit_thing_roster_school_year,
  "roster.semester": m.audit_thing_roster_semester,
  "setting.numbering": m.audit_thing_setting_numbering,
  "setting.policy": m.audit_thing_setting_policy,
};
const verbs: Words = {
  accept: m.audit_verb_accept,
  activate: m.audit_verb_activate,
  adjust: m.audit_verb_adjust,
  approve: m.audit_verb_approve,
  archive: m.audit_verb_archive,
  assign_homeroom: m.audit_verb_homeroom,
  block: m.audit_verb_block,
  cancel: m.audit_verb_cancel,
  commit: m.audit_verb_commit,
  correct: m.audit_verb_correct,
  count: m.audit_verb_count,
  create: m.audit_verb_create,
  deactivate: m.audit_verb_deactivate,
  decline: m.audit_verb_decline,
  end: m.audit_verb_end,
  expire: m.audit_verb_expire,
  expiry_refused: m.audit_verb_expiry_refused,
  export: m.audit_verb_export,
  graduate: m.audit_verb_graduate,
  homeroom: m.audit_verb_homeroom,
  lock: m.audit_verb_lock,
  move: m.audit_verb_move,
  recount: m.audit_verb_recount,
  record: m.audit_verb_record,
  refuse: m.audit_verb_decline,
  pin_failure: m.audit_verb_pin_failure,
  propose: m.audit_verb_propose,
  reactivate: m.audit_verb_reactivate,
  reinstate: m.audit_verb_reactivate,
  reject: m.audit_verb_decline,
  relink: m.audit_verb_relink,
  resend: m.audit_verb_resend,
  reset: m.audit_verb_reset,
  reset_pin: m.audit_verb_reset_pin,
  resolve: m.audit_verb_resolve,
  retry: m.audit_verb_resend,
  revoke: m.audit_verb_revoke,
  send: m.audit_verb_send,
  set_pin: m.audit_verb_set_pin,
  settle: m.audit_verb_settle,
  status: m.audit_verb_status,
  transfer: m.audit_verb_move,
  update: m.audit_verb_update,
  update_status: m.audit_verb_status,
  use: m.audit_verb_use,
  verify: m.audit_verb_verify,
  withdraw: m.audit_verb_withdraw,
};
const fields: Words = {
  name: m.audit_field_name,
  npsn: m.audit_field_npsn,
  nsm: m.audit_field_nsm,
  level: m.audit_field_level,
  institutionId: m.audit_field_institution_id,
  foundationId: m.audit_field_foundation_id,
  timeZone: m.audit_field_time_zone,
  status: m.audit_field_status,
  severity: m.audit_field_severity,
  processorAwareAt: m.audit_field_processor_aware_at,
  controllerAwareAt: m.audit_field_controller_aware_at,
  publicNoticeRequired: m.audit_field_public_notice_required,
  affectedSubjectCount: m.audit_field_affected_subject_count,
  recipient: m.audit_field_recipient,
  channel: m.audit_field_channel,
  summary: m.audit_field_summary,
  roles: m.audit_field_roles,
  startsOn: m.audit_field_starts_on,
  endsOn: m.audit_field_ends_on,
  reference: m.audit_field_reference,
  planCode: m.audit_field_plan_code,
  studentQuota: m.audit_field_student_quota,
  module: m.audit_field_module,
  unitId: m.audit_field_unit_id,
  enabled: m.audit_field_enabled,
  phone: m.audit_field_phone,
  email: m.audit_field_email,
  address: m.audit_field_address,
  value: m.audit_field_value,
  effectiveFrom: m.audit_field_effective_from,
  effectiveOn: m.audit_field_effective_on,
  classGroupId: m.audit_field_class_group_id,
  fullName: m.audit_field_name,
  birthDate: m.audit_field_birth_date,
  birthPlace: m.audit_field_birth_place,
  gender: m.audit_field_gender,
  nik: m.audit_field_nik,
  nis: m.audit_field_nis,
  nisn: m.audit_field_nisn,
  pin: m.audit_field_pin,
  position: m.audit_field_position,
  reason: m.audit_field_reason,
  amount: m.audit_field_amount,
  receivedAmount: m.audit_field_received_amount,
  receivedOn: m.audit_field_received_on,
  bankReference: m.audit_field_bank_reference,
  decision: m.audit_field_decision,
  label: m.audit_field_name,
  code: m.audit_field_code,
  archived: m.audit_state_archived,
  active: m.audit_state_active,
  capacity: m.audit_field_capacity,
  schoolYearId: m.audit_field_school_year_id,
  gradeLevelId: m.audit_field_grade_level_id,
  staffId: m.audit_field_staff_id,
  semester1StartsOn: m.audit_field_semester1_starts_on,
  semester1EndsOn: m.audit_field_semester1_ends_on,
  semester2StartsOn: m.audit_field_semester2_starts_on,
  semester2EndsOn: m.audit_field_semester2_ends_on,
  identifierKind: m.audit_field_identifier_kind,
  relationship: m.audit_field_relationship,
  isPrimary: m.audit_field_is_primary,
  nip: m.audit_field_nip,
  nuptk: m.audit_field_nuptk,
  format: m.audit_field_format,
  resetPeriod: m.audit_field_reset_period,
  kind: m.audit_field_kind,
  source: m.audit_field_source,
  version: m.audit_field_version,
  marks: m.audit_field_marks,
  record: m.audit_field_record,
  students: m.audit_field_students,
  guardians: m.audit_field_guardians,
  staff: m.audit_field_staff,
  class_groups: m.audit_field_class_group_id,
  create: m.audit_field_created,
  created: m.audit_field_created,
  update: m.audit_field_updated,
  updated: m.audit_field_updated,
  unchanged: m.audit_field_unchanged,
  excluded: m.audit_field_excluded,
  warning: m.audit_field_warnings,
  error: m.audit_field_errors,
};
const states: Words = {
  active: m.audit_state_active,
  approved: m.audit_state_approved,
  archived: m.audit_state_archived,
  blocked: m.audit_state_blocked,
  cancelled: m.audit_state_cancelled,
  closed: m.audit_state_closed,
  counted: m.audit_state_counted,
  deactivated: m.audit_state_deactivated,
  disputed: m.audit_state_disputed,
  ended: m.audit_state_ended,
  graduated: m.audit_state_graduated,
  locked: m.audit_state_locked,
  open: m.audit_state_open,
  pending: m.audit_state_pending,
  proposed: m.audit_state_pending,
  rejected: m.audit_state_rejected,
  resolved: m.audit_state_resolved,
  revoked: m.audit_state_revoked,
  settled: m.audit_state_settled,
  transferred_out: m.audit_state_transferred_out,
  withdrawn: m.audit_state_withdrawn,
};

// People, classes and schools are added, not made.
const added = /^(access|org|people|roster)\./;

/** An audited action such as "org.unit.move" in words; one without words yet keeps its code. */
export function actionName(action: string) {
  const dot = action.lastIndexOf(".");
  const thing = things[action.slice(0, dot)];
  const name = action.slice(dot + 1);
  const verb = name === "create" && added.test(action) ? m.audit_verb_add : verbs[name];
  return verb && thing ? m.audit_action({ verb: verb(), thing: thing() }) : action;
}

/** A recorded field in words. A nested one ("counts.students.create") is named by the parts that have words. */
export function fieldName(field: string): string {
  const parts = field.split(".").flatMap((part) => words(part) ?? []);
  return parts.length ? parts.join(", ") : field;
}
const words = (part: string) => fields[part]?.();

const day = /^\d{4}-\d{2}-\d{2}$/;
const moment = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}/;
const id = /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i;

/** A recorded value as text: words for states, yes and no, a dash for nothing, JSON for anything nested. */
export function valueText(field: string, value: unknown): string {
  if (value === undefined || value === null || value === "") return "–";
  // Some modules record every value as text.
  if (value === true || value === "true") return m.console_yes();
  if (value === false || value === "false") return m.console_no();
  if (typeof value === "number")
    return /amount$/i.test(field) ? formatRupiah(value) : String(value);
  return typeof value === "string" ? recordedText(field, value) : JSON.stringify(value);
}
function recordedText(field: string, value: string) {
  if (day.test(value)) return formatDate(new Date(`${value}T12:00:00+07:00`));
  if (moment.test(value)) return formatDateTime(new Date(value));
  // An internal ID says nothing to a reader, only that the record points at another one now.
  if (id.test(value)) return m.audit_value_reference();
  return (field === "status" && states[value]?.()) || value;
}
