import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

export const recordedTime = (value?: string) =>
  value ? formatDateTime(value) : m.console_not_yet();
