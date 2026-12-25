import { formatDate, formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { PageHeader } from "@cendekia/ui/components/page";
import { type ReactNode, useState } from "react";

import { firstName, greetingFor } from "../model/period";
import { PeriodPicker } from "./period-picker";

/**
 * Dashboard header: the greeting and today's date, with the school attendance picker only when requested.
 * Additional actions (`children`) sit on the right.
 */
export function DashboardHeader({
  person,
  showAttendancePeriod = false,
  children,
}: {
  person: string | null;
  showAttendancePeriod?: boolean;
  children?: ReactNode;
}) {
  // Read once when the page opens, so the greeting and date hold still while the page is open.
  const [now] = useState(() => new Date());
  const title = person ? greetingFor(now.getHours(), firstName(person)) : m.home_title();
  const actions = (
    <>
      {showAttendancePeriod && <PeriodPicker today={formatIsoDate(now)} />}
      {children}
    </>
  );
  return <PageHeader title={title} meta={[formatDate(now, { weekday: true })]} actions={actions} />;
}
