import type {
  SupportTicketCategory,
  SupportTicketChannel,
  SupportTicketReporterRole,
  SupportTicketStatus,
} from "@cendekia/api-client/billing";
import type { FeatureFlagValue } from "@cendekia/api-client/entitlement";
import type {
  IncidentNoticeChannel,
  IncidentNoticeRecipient,
  IncidentSeverity,
  IncidentStatus,
} from "@cendekia/api-client/privacy";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

type Words<T extends string> = Record<T, () => string>;
type States<T extends string> = Record<T, { label: () => string; tone: BadgeTone }>;

export const ticketCategories: Words<SupportTicketCategory> = {
  sign_in: m.console_ticket_sign_in,
  data_import: m.console_ticket_data_import,
  savings_flow: m.console_ticket_savings_flow,
  report: m.console_ticket_report,
  bug: m.console_ticket_bug,
  question: m.console_ticket_question,
  privacy: m.console_ticket_privacy,
  other: m.console_other,
};
/** Ways staff record by hand; a question from the app files itself. */
export const enteredChannels = {
  whatsapp: m.console_channel_whatsapp,
  email: m.console_channel_email,
  phone: m.console_channel_phone,
  in_person: m.console_channel_in_person,
};
export const ticketChannels: Words<SupportTicketChannel> = {
  ...enteredChannels,
  app: m.console_channel_app,
};
export const reporterRoles: Words<SupportTicketReporterRole> = {
  operator: m.access_role_operator,
  treasurer: m.access_role_treasurer,
  teller: m.access_role_teller,
  homeroom_teacher: m.access_role_homeroom_teacher,
  teacher: m.access_role_teacher,
  principal: m.access_role_principal,
  foundation_board: m.access_role_foundation_board,
  guardian: m.access_role_guardian,
  other: m.console_other,
};
export const ticketStates: States<SupportTicketStatus> = {
  open: { label: m.console_ticket_open, tone: "warning" },
  responded: { label: m.console_ticket_responded, tone: "info" },
  resolved: { label: m.console_ticket_resolved, tone: "success" },
};

export const severities: States<IncidentSeverity> = {
  critical: { label: m.console_severity_critical, tone: "danger" },
  major: { label: m.console_severity_major, tone: "warning" },
  minor: { label: m.console_severity_minor, tone: "neutral" },
};
export const incidentStates: States<IncidentStatus> = {
  open: { label: m.console_incident_open, tone: "danger" },
  contained: { label: m.console_incident_contained, tone: "warning" },
  closed: { label: m.console_incident_closed, tone: "success" },
};
export const noticeRecipients: Words<IncidentNoticeRecipient> = {
  foundation: m.console_foundation,
  data_subjects: m.console_recipient_subjects,
  authority: m.console_recipient_authority,
  public: m.console_recipient_public,
};
export const noticeChannels: Words<IncidentNoticeChannel> = {
  email: m.console_channel_email,
  letter: m.console_channel_letter,
  statutory_portal: m.console_channel_portal,
  public_notice: m.console_channel_public,
};

/** The label of each state, for a form that offers them as choices. */
export function labels<T extends string>(states: States<T>) {
  return Object.fromEntries(
    Object.entries<States<T>[T]>(states).map(([key, state]) => [key, state.label]),
  ) as Words<T>;
}

export const switched = (value: Pick<FeatureFlagValue, "enabled"> | boolean | undefined) =>
  (typeof value === "object" ? value.enabled : value) ? m.console_on() : m.console_off();
