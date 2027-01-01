import { ApiError } from "@cendekia/api-client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import { apiRepositories } from "~/api/repositories";
import { RepositoriesProvider } from "~/providers/repositories";

import { demoSettings } from "../../../../mocks/demo/settings";
import type { SettingsRepository } from "../model/settings-repository";
import { NumberingPage } from "./numbering-page";

vi.mock("~/hooks", () => ({ useActiveUnit: () => ["unit-a"] }));

const january = () => demoSettings(() => new Date("2027-01-11T03:00:00Z"));

function show(settings: SettingsRepository, canEdit = true) {
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <RepositoriesProvider repositories={{ ...apiRepositories, settings }}>
        <NumberingPage canEdit={canEdit} />
      </RepositoriesProvider>
    </QueryClientProvider>,
  );
}

async function openReceipts() {
  fireEvent.click(await screen.findByRole("button", { name: /Kuitansi/ }));
  return within(screen.getByRole("dialog"));
}

const type = (form: ReturnType<typeof within>, label: string, value: string) =>
  fireEvent.change(form.getByLabelText(label), { target: { value } });

it("lists each document with its format and next number, and opens nothing for a reader", async () => {
  show(january(), false);
  expect(await screen.findByText("KW/{tahun}/{urut:6}")).toBeInTheDocument();
  expect(screen.getByText("KW/2026/004813")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: /Kuitansi/ })).toBeNull();
});

it("shows the example while typing and saves the format the server knows (0010 AC-017)", async ({
  onTestFinished,
}) => {
  vi.useFakeTimers({ now: new Date("2026-12-31T17:00:00Z"), toFake: ["Date"] });
  onTestFinished(() => {
    vi.useRealTimers();
  });
  const demo = january();
  const renumber = vi.fn<SettingsRepository["renumber"]>((...args) => demo.renumber(...args));
  show({ ...demo, renumber });
  const form = await openReceipts();
  type(form, "Format", "kwt/{tahun}/");
  expect(form.getByRole("status")).toHaveTextContent("Contoh: –");
  fireEvent.click(form.getByRole("button", { name: "Nomor urut" }));
  expect(form.getByRole("status")).toHaveTextContent("Contoh: KWT/2027/0001");
  fireEvent.click(form.getByRole("button", { name: "Simpan nomor" }));
  expect(await screen.findByText("KWT/{tahun}/{urut:4}")).toBeInTheDocument();
  // The period and the start stay out of the request: a used series would refuse them.
  expect(renumber.mock.calls[0]?.[2]).toEqual({ format: "KWT/{YYYY}/{SEQ:4}" });
});

const refuse = () =>
  Promise.reject(
    new ApiError(
      422,
      "seri tahunan harus memuat {YYYY} atau {YY}",
      undefined,
      "https://cendekia.app/problems/invalid-number-format",
    ),
  );

it("puts the server's reason under the field, in the words of the form", async () => {
  show({ ...january(), renumber: refuse });
  const form = await openReceipts();
  type(form, "Format", "KW/{urut:6}");
  fireEvent.click(form.getByRole("button", { name: "Simpan nomor" }));
  const reason = await form.findByText("seri tahunan harus memuat {tahun} atau {tahun:2}");
  expect(form.getByLabelText("Format")).toHaveAccessibleDescription(
    expect.stringContaining(reason.textContent),
  );
  expect(form.getAllByRole("alert")).toHaveLength(1);
});
