import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { PageHeader } from "@cendekia/ui/components/page";
import { type ReactNode, useState } from "react";

import { firstName, greetingFor } from "../model/period";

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
  return (
    <PageHeader title={title} meta={[formatDate(now, { weekday: true })]} actions={children} />
  );
}
