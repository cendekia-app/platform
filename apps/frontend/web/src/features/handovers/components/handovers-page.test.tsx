import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { it, expect, vi, afterEach } from "vitest";

import { demoHandovers } from "../hooks/demo-handovers";
import { Board, HandoversPage } from "./handovers-page";

vi.mock("@tanstack/react-router", () => ({
  Link: ({ children, to }: { children: React.ReactNode; to: string }) => (
    <a href={to}>{children}</a>
  ),
}));
afterEach(() => vi.unstubAllEnvs());
const clickClass = () => fireEvent.click(screen.getByRole("button", { name: /Kelas 4B/ }));
it("keeps live custody unavailable even for a writer", () => {
  vi.stubEnv("VITE_API_MOCK", "false");
  render(<HandoversPage canAct />);
  expect(screen.getByText(m.handover_live())).toBeVisible();
  expect(screen.queryByRole("button")).toBeNull();
});
it("filters late envelopes and keeps uncounted totals blind in both views", () => {
  render(<Board repository={demoHandovers()} canAct={false} />);
  expect(screen.getAllByRole("heading", { level: 2 })).toHaveLength(4);
  expect(screen.queryByText(formatRupiah(670000))).toBeNull();
  fireEvent.click(screen.getByRole("tab", { name: "Daftar" }));
  expect(screen.queryByText(formatRupiah(670000))).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: /Terlambat 1/ }));
  expect(screen.getAllByRole("listitem")).toHaveLength(1);
  fireEvent.click(screen.getByRole("button", { name: /Kelas 6C/ }));
  expect(screen.queryByText(m.handover_remind())).toBeNull();
});
it.each([670000, 660000])("locks a blind count of %i without posting or returning", (counted) => {
  render(<Board repository={demoHandovers()} canAct />);
  clickClass();
  const sheet = within(screen.getByRole("dialog"));
  expect(sheet.queryByText(formatRupiah(670000))).toBeNull();
  expect(sheet.queryByText(m.handover_details())).toBeNull();
  const compare = sheet.getByRole("button", { name: m.handover_compare() });
  expect(compare).toBeDisabled();
  fireEvent.change(sheet.getByLabelText(m.handover_amount()), {
    target: { value: String(counted) },
  });
  fireEvent.click(compare);
  expect(sheet.getByText(formatRupiah(670000))).toBeVisible();
  expect(sheet.getByText(m.handover_details())).toBeVisible();
  expect(
    sheet.getByText(
      counted === 670000 ? m.handover_match() : m.handover_delta({ amount: formatRupiah(-10000) }),
    ),
  ).toBeVisible();
  expect(sheet.getByRole("button", { name: /Masukkan/ })).toBeDisabled();
  expect(sheet.getByRole("button", { name: m.handover_return() })).toBeDisabled();
  fireEvent.click(sheet.getByRole("button", { name: m.dialog_close() }));
  clickClass();
  expect(screen.queryByRole("textbox")).toBeNull();
});
it("rejects fractional, unsafe and repeated comparisons", () => {
  const repo = demoHandovers();
  const id = "ST-0187";
  for (const invalid of [0, -1, 1.5, Number.MAX_SAFE_INTEGER + 1])
    expect(repo.compare(id, invalid)[0]?.result).toBeUndefined();
  repo.compare(id, 1);
  expect(repo.compare(id, 670000)[0]?.status).toBe("mismatch");
});

it("adds a temporary manual envelope without exposing the recorded amount", () => {
  render(<Board repository={demoHandovers()} canAct />);
  fireEvent.click(screen.getByRole("button", { name: m.nav_handovers() }));
  const sheet = within(screen.getByRole("dialog"));
  for (const [label, value] of [
    [m.handover_code(), "7A"],
    [m.handover_name(), "Wali 7A"],
    [m.handover_number(), "2"],
  ] as const) {
    fireEvent.change(sheet.getByLabelText(label), { target: { value } });
  }
  fireEvent.change(sheet.getByRole("textbox", { name: /Jumlah uang/ }), {
    target: { value: "123000" },
  });
  fireEvent.click(sheet.getByText(m.handover_add()));
  expect(screen.getByRole("button", { name: /Kelas 7A/ })).toHaveTextContent(m.handover_hidden());
  expect(screen.queryByText(formatRupiah(123000))).toBeNull();
});
it("leads from the board to closing the day, also for a reader", () => {
  render(<Board repository={demoHandovers()} canAct={false} />);
  expect(screen.getByRole("link", { name: m.handover_close_day() })).toHaveAttribute(
    "href",
    "/savings/closing",
  );
});
