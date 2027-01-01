import type { Page } from "@playwright/test";

import { call } from "./lessons";

export async function confirmCalendar(office: Page, head: Page) {
  const day = await call<{ calendar: string; today: string }>(head, "GET", "/attendance/classes");
  if (day.calendar !== "unconfirmed") return;
  const change = await call<{ id: string }>(office, "POST", "/setting/policy-changes", {
    key: "attendance.calendar_confirmed",
    value: { boolean: true },
    effectiveFrom: day.today,
    reason: "Kalender dinas sudah dicocokkan.",
  });
  await call(head, "POST", `/setting/policy-changes/${change.id}/approve`, {});
}
