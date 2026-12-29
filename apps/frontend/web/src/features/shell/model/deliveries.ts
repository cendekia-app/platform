import { m } from "@cendekia/i18n/messages";

export const deliveryLabels = {
  queued: m.notify_queued,
  rate_limited: m.notify_rate_limited,
  sent: m.notify_sent,
  delivered: m.notify_delivered,
  bounced: m.notify_bounced,
  complained: m.notify_complained,
  failed: m.notify_failed,
  suppressed: m.notify_suppressed,
  coalesced: m.notify_coalesced,
  no_address: m.notify_no_address,
};
export const templateLabels = {
  invitation: m.notify_invitation,
  sign_in_reset: m.notify_sign_in_reset,
  sign_in_moved: m.notify_sign_in_moved,
  verification_pending: m.notify_verification_pending,
  approval_requested: m.notify_approval_requested,
  finance_status: m.notify_finance_status,
  weekly_report_ready: m.notify_weekly_report_ready,
  work_status: m.notify_work_status,
  incident_notice: m.notify_incident_notice,
};
export type DeliveryStatus = keyof typeof deliveryLabels;
type Delivery = {
  id: string;
  status: DeliveryStatus;
  template: keyof typeof templateLabels;
  queuedAt: string;
  maskedAddress: string;
  recipient?: string;
  retryOf?: string;
};
export interface DeliveryLog {
  list(
    unit: string,
    status: DeliveryStatus | undefined,
    cursor?: string,
  ): Promise<{ items: Delivery[]; nextCursor?: string }>;
  retry(unit: string, id: string, key: string): Promise<void>;
}
