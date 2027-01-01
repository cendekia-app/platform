import type { AidRecord } from "@cendekia/api-client/affairs";
import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import { apiRepositories } from "~/api/repositories";
import { RepositoriesProvider } from "~/providers/repositories";

import { AidPaste } from "./aid-paste";

const record: AidRecord = {
  id: "a",
  studentId: "p",
  name: "Fixture",
  nisn: "0".repeat(10),
  source: "kemendikdasmen",
  period: "2026",
  proposedOn: "2026-01-01",
  ground: "KIP",
  decision: "pending",
  version: 1,
};
const table = `NISN;Nominal\n${record.nisn};450000`;

function setup() {
  const saveAid = vi.fn<typeof apiRepositories.affairs.saveAid>();
  const repositories = { ...apiRepositories, affairs: { ...apiRepositories.affairs, saveAid } };
  render(
    <QueryClientProvider client={new QueryClient()}>
      <RepositoriesProvider repositories={repositories}>
        <AidPaste unit="unit" records={[record]} onSaved={() => {}} onClose={() => {}} />
      </RepositoriesProvider>
    </QueryClientProvider>,
  );
  const input = document.querySelector<HTMLInputElement>('input[type="file"]')!;
  const select = (name: string, text: Promise<string>) => {
    const file = new File([""], name, { type: "text/csv" });
    Object.defineProperty(file, "text", { value: () => text });
    fireEvent.change(input, { target: { files: [file] } });
  };
  return { select, saveAid };
}

it("sends the exact checked identity only upon confirmation", async () => {
  const { select, saveAid } = setup();
  select("result.csv", Promise.resolve(table));
  const confirm = await screen.findByRole("button", { name: "Simpan 1 keputusan" });
  expect(saveAid).not.toHaveBeenCalled();
  fireEvent.click(confirm);
  await waitFor(() => expect(saveAid).toHaveBeenCalledOnce());
  const body = saveAid.mock.calls[0]?.[2];
  expect(body?.expectedNisn === record.nisn).toBe(true);
  expect(body?.amount).toBe(450000);
});

it("invalidates an old preview while reading its replacement and ignores a removed file", async () => {
  const { select, saveAid } = setup();
  select("a.csv", Promise.resolve(table));
  await screen.findByRole("button", { name: "Simpan 1 keputusan" });
  const next = Promise.withResolvers<string>();
  select("b.csv", next.promise);
  expect(screen.queryByRole("button", { name: "Simpan 1 keputusan" })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: /Simpan .* keputusan/ }));
  await act(async () => {});
  expect(saveAid).not.toHaveBeenCalled();
  fireEvent.click(screen.getByRole("button", { name: m.file_drop_remove({ name: "b.csv" }) }));
  await act(async () => next.resolve(table));
  expect(screen.queryByRole("button", { name: "Simpan 1 keputusan" })).toBeNull();
});

it("does not overwrite a newer paste with a late file and reports unreadable files", async () => {
  const { select, saveAid } = setup();
  const next = Promise.withResolvers<string>();
  select("late.csv", next.promise);
  const input = screen.getByRole("textbox");
  fireEvent.change(input, { target: { value: table } });
  await act(async () => next.resolve(""));
  expect(input).toHaveValue(table);
  const failure = Promise.withResolvers<string>();
  select("bad.csv", failure.promise);
  await act(async () => failure.reject(new Error("unreadable")));
  expect(await screen.findByRole("alert")).toHaveTextContent("Berkas tidak bisa dibaca");
  expect(saveAid).not.toHaveBeenCalled();
});
