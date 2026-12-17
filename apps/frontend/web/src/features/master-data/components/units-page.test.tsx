import { m } from "@cendekia/i18n/messages";
import { fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";

import { demoUnits } from "../hooks/demo-units";
import { validProfile } from "../model/unit-repository";
import { Directory, UnitsPage } from "./units-page";

const workspace = {
  units: [
    { id: "a", name: "SD A" },
    { id: "b", name: "MI B", level: "MI" },
  ],
  foundation: "Demo",
  acrossUnits: true,
  person: null,
  trial: null,
};

afterEach(() => vi.unstubAllEnvs());

it("keeps live profiles unavailable", () => {
  vi.stubEnv("VITE_API_MOCK", "false");
  render(<UnitsPage unit={null} canAct />);
  expect(screen.getByText(m.institution_units_live())).toBeVisible();
});

it("scopes before searching and rejects malformed identifiers", () => {
  expect(demoUnits(workspace, "unknown").list()).toEqual([]);
  const repo = demoUnits(workspace, "b");
  expect(repo.list().map((p) => p.name)).toEqual(["MI B"]);
  expect(validProfile({ ...repo.blank(), name: "SD", npsn: "12" })).toBe(false);
  expect(validProfile({ ...repo.blank(), name: "SD", nsm: "bad" })).toBe(false);
});

it("filters and opens a read-only profile", () => {
  render(<Directory repository={demoUnits(workspace, null)} canAct={false} canAdd />);
  fireEvent.change(screen.getByPlaceholderText("Cari lembaga"), { target: { value: "EMIS" } });
  expect(screen.queryByText("SD A")).toBeNull();
  fireEvent.click(screen.getByText("MI B"));
  expect(screen.getByText("Jabatan Anda hanya bisa melihat data ini.")).toBeVisible();
});

it("edits and archives in the demo session", () => {
  render(<Directory repository={demoUnits(workspace, null)} canAct canAdd />);
  fireEvent.click(screen.getByText("SD A"));
  fireEvent.click(screen.getByRole("button", { name: "Ubah" }));
  fireEvent.change(screen.getByLabelText(m.institution_units_name()), {
    target: { value: "SD C" },
  });
  fireEvent.click(screen.getByRole("button", { name: /Simpan/i }));
  expect(screen.getAllByText("SD C").length).toBeGreaterThan(0);
  fireEvent.click(screen.getByRole("button", { name: "Arsipkan" }));
  fireEvent.click(screen.getByRole("button", { name: "Tutup" }));
  fireEvent.click(screen.getByText("Arsip"));
  expect(screen.getAllByText("SD C").length).toBeGreaterThan(0);
});
