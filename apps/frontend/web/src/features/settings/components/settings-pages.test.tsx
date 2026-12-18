import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { expect, it } from "vitest";

import { demoSettings } from "../hooks/demo-settings";
import { SeriesTable } from "./numbering-page";
import { PolicyList } from "./policies-page";

it("shows the pending count and keeps the report rule locked", () => {
  render(<PolicyList settings={demoSettings} mode="operator" />);
  expect(screen.getByText("2 menunggu keputusan")).toBeVisible();
  fireEvent.click(screen.getByRole("button", { name: /Tagihan/ }));
  expect(screen.getByText("Tetap")).toBeVisible();
  expect(screen.queryByRole("button", { name: /Usulkan Rapor/ })).toBeNull();
});

it("requires the value and date, then returns focus on Escape", async () => {
  render(<PolicyList settings={demoSettings} mode="operator" />);
  const trigger = screen.getByRole("button", { name: "Usulkan Penarikan tunai" });
  trigger.focus();
  fireEvent.click(trigger);
  const dialog = within(screen.getByRole("dialog"));
  fireEvent.change(dialog.getByLabelText("Nilai baru"), { target: { value: "Tidak" } });
  expect(dialog.getByRole("button", { name: "Ajukan" })).toBeDisabled();
  fireEvent.keyDown(document, { key: "Escape" });
  await waitFor(() => expect(trigger).toHaveFocus());
});

it("lets a principal decide while readers have no write controls", () => {
  const view = render(<PolicyList settings={demoSettings} mode="reader" />);
  expect(screen.queryByRole("button", { name: /Usulkan|Setujui|Tolak|Ubah/ })).toBeNull();
  view.rerender(<PolicyList settings={demoSettings} mode="principal" />);
  fireEvent.click(screen.getByRole("button", { name: "Setujui" }));
  expect(screen.getByText("Terjadwal")).toBeVisible();
  expect(screen.getByText("1 menunggu keputusan")).toBeVisible();
});

it("preserves the preview examples, formats and zero-padded next numbers", () => {
  render(<SeriesTable series={demoSettings.series} />);
  const table = within(screen.getByRole("table", { name: "Seri nomor" }));
  expect(table.getAllByRole("row")).toHaveLength(6);
  expect(table.getByText("KW/{tahun}/{urut:6}")).toBeVisible();
  expect(table.getByText("Contoh: KW/2026/004812")).toBeVisible();
  expect(table.getByText("004813")).toBeVisible();
});
