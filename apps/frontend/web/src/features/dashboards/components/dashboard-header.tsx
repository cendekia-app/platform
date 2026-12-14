import { formatDate, formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { type ReactNode, useState } from "react";

import { PageHeader } from "~/components/page/page";

import { firstName, greetingFor } from "../model/period";
import { PeriodPicker } from "./period-picker";

/**
 * Dashboard header: the greeting with today's date beside it, the period every figure on the page follows, and up to
 * two actions (`children`) on the right, all in the slim page bar. No banner (Fariz, 7 Dec 2026).
 */
export function DashboardHeader({
  person,
  children,
}: {
  person: string | null;
  children?: ReactNode;
}) {
  // Read once when the page opens, so the greeting and date hold still while the page is open.
  const [now] = useState(() => new Date());
  const title = person ? greetingFor(now.getHours(), firstName(person)) : m.home_title();
  const actions = (
    <>
      <PeriodPicker today={formatIsoDate(now)} />
      {children}
    </>
  );
  return <PageHeader title={title} meta={[formatDate(now, { weekday: true })]} actions={actions} />;
}
