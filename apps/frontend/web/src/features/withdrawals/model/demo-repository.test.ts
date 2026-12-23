import { m } from "@cendekia/i18n/messages";
import { describe, expect, it } from "vitest";

import { demoWithdrawals } from "../../../../mocks/demo/withdrawals";

const approve = { approve: true, guardianId: "g", pin: "135790" };

describe("demo withdrawals", () => {
  it("keeps each unit's requests and balances apart", async () => {
    const demo = demoWithdrawals();
    await demo.decide("demo-412", approve, { "X-Unit-ID": "unit-a" });
    expect((await demo.get("unit-a", "demo-412")).status).toBe("approved");
    expect((await demo.get("unit-b", "demo-412")).status).toBe("pending");
    const balance = async (unit: string) => (await demo.students(unit))[0]!.balance;
    expect(await balance("unit-a")).toBe(320_000);
    expect(await balance("unit-b")).toBe(470_000);
  });

  it("gives a receipt that opens as a PDF using Paraglide labels", async () => {
    const text = await (await demoWithdrawals().receipt("unit-a", "demo-409")).text();
    expect(text.startsWith("%PDF-1.4\n")).toBe(true);
    expect(text.endsWith("%%EOF")).toBe(true);
    for (const fact of [
      m.withdrawal_receipt_demo_title().replace(/[\\()]/g, "\\$&"),
      m.withdrawal_receipt_line_student({ student: "Bima Pratama, 5A" }),
      "Rp 250.000",
      "-0409",
    ])
      expect(text).toContain(fact);
    const table = Number(/startxref\n(\d+)/.exec(text)![1]);
    expect(text.slice(table, table + 4)).toBe("xref");
    const offsets = [...text.matchAll(/^(\d{10}) 00000 n /gm)].map((match) => Number(match[1]));
    offsets.forEach((offset, index) =>
      expect(text.slice(offset).startsWith(`${index + 1} 0 obj`)).toBe(true),
    );
  });
});
