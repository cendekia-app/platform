import type { Pupil, RegisterPreview } from "@cendekia/api-client/attendance";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, renderHook } from "@testing-library/react";
import type { ReactNode } from "react";
import { expect, it, vi } from "vitest";

import { useRegister } from "./use-register";

const day = "2026-12-14";
const leave = { kind: "sakit" as const, firstDay: day, lastDay: day };
const pupils: Pupil[] = [
  { id: "a", name: "A", leave },
  { id: "b", name: "B" },
  { id: "c", name: "C" },
  { id: "d", name: "D" },
];
const preview: RegisterPreview = {
  basis: "a".repeat(64),
  editable: true,
  eligible: true,
  pupils,
  routineThrough: day,
  semesterId: "s",
  stale: false,
  voided: false,
  departed: [],
};
function roll() {
  const client = new QueryClient();
  const sent = vi.fn<(corrected: boolean) => void>();
  return renderHook(
    (data: RegisterPreview) => useRegister({ unit: "u", classGroup: "4A", day }, data, sent),
    {
      initialProps: preview,
      wrapper: ({ children }: { children: ReactNode }) => (
        <QueryClientProvider client={client}>{children}</QueryClientProvider>
      ),
    },
  );
}

it("starts everyone present except whom a guardian wrote about", () => {
  const { result } = roll();
  expect(result.current.shown).toEqual({ a: "sakit", b: "hadir", c: "hadir", d: "hadir" });
  expect(result.current.dirty).toBe(false);
});

it("brings the class back to its start and keeps the guardian's notice", () => {
  const { result } = roll();
  act(() => result.current.pick("a", "hadir"));
  act(() => result.current.pick("c", "izin"));
  expect(result.current.shown).toEqual({ a: "hadir", b: "hadir", c: "izin", d: "hadir" });
  expect(result.current.dirty).toBe(true);
  act(() => result.current.reset());
  expect(result.current.shown).toEqual({ a: "sakit", b: "hadir", c: "hadir", d: "hadir" });
  expect(result.current.dirty).toBe(false);
});

it("lets a new guardian notice replace the assumed mark, never the teacher's own", () => {
  const { result, rerender } = roll();
  act(() => result.current.pick("c", "izin"));
  rerender({ ...preview, pupils: pupils.map(({ id, name }) => ({ id, name, leave })) });
  expect(result.current.shown).toEqual({ a: "sakit", b: "sakit", c: "izin", d: "sakit" });
});

it("assumes nothing in a correction about a pupil without a mark", () => {
  const { result, rerender } = roll();
  rerender({
    ...preview,
    accepted: {
      id: "r",
      version: 1,
      submittedAt: "2026-12-14T00:30:00Z",
      correctThrough: day,
      marks: ["a", "b", "c"].map((studentId) => ({ studentId, status: "hadir", late: false })),
    },
  });
  act(() => result.current.correct());
  expect(result.current.shown.d).toBeUndefined();
  act(() => result.current.submit());
  expect(result.current.problem).toBe("missing");
});
