import { renderHook } from "@testing-library/react";
import type { ReactNode } from "react";
import { describe, expect, it } from "vitest";

import { captureIdentity } from "../model/deposit-receipt";
import { PendingDepositsProvider, usePendingDeposits } from "./use-pending-deposits";

const wrapper = ({ children }: { children: ReactNode }) => (
  <PendingDepositsProvider>{children}</PendingDepositsProvider>
);
const lines = [{ accountId: "a1", amount: 10_000 }];
const account = (name: string, classGroup: string) => [
  { id: "a1", studentName: name, nis: "", classGroup },
];

describe("pending deposit identity", () => {
  it("keeps the class and names first sent with the key for every resend", () => {
    const { result } = renderHook(() => usePendingDeposits(), { wrapper });
    const pending = result.current;
    const first = pending.send(
      "unit",
      lines,
      "class-a",
      captureIdentity("Kelas 4A", account("Aisyah Putri", "4A"), ["a1"]),
    );
    // A resend after the person switched to class B must still describe class A.
    const resent = pending.send(
      "unit",
      lines,
      "class-b",
      captureIdentity("Kelas 5B", account("Lain", "5B"), ["a1"]),
    );
    expect(resent).toBe(first);
    expect(resent.identity.className).toBe("Kelas 4A");
    expect(resent.identity.students.get("a1")).toBe("Aisyah Putri");
  });
});
