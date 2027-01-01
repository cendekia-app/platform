import type { Browser } from "@playwright/test";

import { call } from "./lessons";
import { asRole, school } from "./stack";

export async function enrolForPosting(browser: Browser, pupils: Record<string, number[]>) {
  const desk = await asRole(browser, "treasurer", { width: 1280 });
  const { today, postingDate } = await call<{ today: string; postingDate: string }>(
    desk,
    "GET",
    "/finance/savings/business-day",
  );
  await desk.context().close();
  if (postingDate === today) return;

  const office = await asRole(browser, "operator", { width: 1280 });
  const term = await call<{ id: string; startsOn: string }>(
    office,
    "GET",
    `/roster/semesters/current?on=${postingDate}`,
  );
  if (term.startsOn > today) {
    const placed = await call<{ items: { studentId: string }[] }>(
      office,
      "GET",
      `/roster/enrolments?semesterId=${term.id}`,
    );
    for (const [group, indices] of Object.entries(pupils)) {
      for (const index of indices) {
        const { studentId } = school().students[group]![index]!;
        if (placed.items.some((row) => row.studentId === studentId)) continue;
        await call(office, "POST", "/roster/enrolments", {
          studentId,
          semesterId: term.id,
          classGroupId: school().classes[group],
          effectiveFrom: term.startsOn,
        });
      }
    }
  }
  await office.context().close();
}
