import type { Browser, Page } from "@playwright/test";

import { call } from "./lessons";
import { asRole, school } from "./stack";

async function withPage<T>(page: Page, run: (page: Page) => Promise<T>) {
  let result: T;
  try {
    result = await run(page);
  } catch (error) {
    await page
      .context()
      .close()
      .catch(() => {});
    throw error;
  }
  await page.context().close();
  return result;
}

export async function enrolForPosting(browser: Browser, pupils: Record<string, number[]>) {
  const { today, postingDate } = await withPage(
    await asRole(browser, "treasurer", { width: 1280 }),
    (desk) =>
      call<{ today: string; postingDate: string }>(desk, "GET", "/finance/savings/business-day"),
  );
  if (postingDate === today) return;

  await withPage(await asRole(browser, "operator", { width: 1280 }), async (office) => {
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
  });
}
