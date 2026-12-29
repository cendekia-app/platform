import type { MyChild } from "@cendekia/api-client/access";
import type { ChildSavings } from "@cendekia/api-client/finance";
import { formatIsoDate } from "@cendekia/i18n";
import { http, HttpResponse } from "msw";

import { activeDemoPersona } from "./shell";
import type { DemoStore } from "./store";

export function portalHandlers(store: DemoStore) {
  const data = store.read();
  const unit = data.units.find((u) => u.modules.finance?.includes("savings")) ?? data.units[0]!;
  const pupil = data.students.find((s) => s.unitId === unit.id)!;
  const enrolment = data.enrolments.find((e) => e.studentId === pupil.id);
  const child: MyChild = {
    id: pupil.id,
    fullName: pupil.fullName,
    unitId: unit.id,
    unitName: unit.name,
    className: data.classGroups.find((g) => g.id === enrolment?.classGroupId)?.name,
    self: activeDemoPersona() === "student",
  };
  const visible = () => activeDemoPersona() !== "homeroom_teacher";
  const absent = () =>
    HttpResponse.json({ status: 403, title: "Bagian ini belum tersedia." }, { status: 403 });
  return [
    http.get("*/api/v1/access/my-children", () =>
      HttpResponse.json({ items: visible() ? [child] : [] }),
    ),
    http.get("*/api/v1/attendance/family/attendance", ({ request }) =>
      visible() && request.headers.get("X-Child-ID") === child.id
        ? HttpResponse.json({
            hadir: 0,
            sakit: 0,
            izin: 0,
            alpa: 0,
            late: 0,
            days: [],
            unexplained: [],
          })
        : absent(),
    ),
    http.get("*/api/v1/finance/family/savings", ({ request }) => {
      const current = store.read();
      const account = current.savingsAccounts.find((a) => a.studentId === child.id);
      if (!visible() || !account || child.self || request.headers.get("X-Child-ID") !== child.id)
        return absent();
      let balance = 0;
      const items = current.ledger
        .filter((line) => line.accountId === account.id)
        .map((line) => {
          balance += line.amount;
          return {
            id: line.id,
            amount: line.amount,
            balanceAfter: balance,
            postedOn: formatIsoDate(new Date()),
            kind: line.reverses ? ("correction_reversal" as const) : ("deposit" as const),
          };
        })
        .reverse();
      const params = new URL(request.url).searchParams;
      const start = Number(params.get("cursor"));
      const end = start + Number(params.get("limit") ?? 5);
      return HttpResponse.json<ChildSavings>({
        balance,
        status: "active",
        items: items.slice(start, end),
        nextCursor: end < items.length ? String(end) : undefined,
      });
    }),
    http.get("*/api/v1/:module/family/*", absent),
    http.get("*/api/v1/coop/family", absent),
    http.get("*/api/v1/transport/child", absent),
  ];
}
