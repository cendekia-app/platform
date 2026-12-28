import { ApiError } from "@cendekia/api-client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { NuqsTestingAdapter } from "nuqs/adapters/testing";
import { expect, it, vi } from "vitest";

import { apiRepositories } from "~/api/repositories";
import { RepositoriesProvider } from "~/providers/repositories";

import { demoSettings } from "../../../../mocks/demo/settings";
import type { SettingsRepository } from "../model/settings-repository";
import { NumberingPage, SeriesTable } from "./numbering-page";
import { PoliciesPage, type PoliciesPageProps } from "./policies-page";

vi.mock("~/hooks", () => ({ useActiveUnit: () => ["unit-a"] }));

function show(settings: SettingsRepository, props: PoliciesPageProps = {}) {
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <RepositoriesProvider repositories={{ ...apiRepositories, settings }}>
        <NuqsTestingAdapter hasMemory>
          <PoliciesPage {...props} />
        </NuqsTestingAdapter>
      </RepositoriesProvider>
    </QueryClientProvider>,
  );
}

const refuseAsDecided = () => Promise.reject(new ApiError(409, "Perubahan ini sudah diputuskan"));

/** Holds a request until the test lets it finish. */
function gate() {
  let open!: () => void;
  const wait = new Promise<void>((resolve) => (open = resolve));
  return { wait, open };
}

const operator = { canPropose: true, accountId: "demo-operator" };

async function openProposal(label: string) {
  fireEvent.click(await screen.findByRole("button", { name: `Usulkan ${label}` }));
  return within(screen.getByRole("dialog"));
}

it("lets readers see the rule in force without any write control", async () => {
  show(demoSettings());
  expect(await screen.findByText("Pecahan uang yang diterima")).toBeVisible();
  expect(screen.queryByRole("button", { name: /Usulkan|Setujui|Tolak|Ubah|Tarik/ })).toBeNull();
});

it("shows old and new to the principal and applies an approval", async () => {
  show(demoSettings(), { canApprove: true, accountId: "demo-principal" });
  const card = within(
    await screen.findByRole("listitem", { name: "Batas penarikan per transaksi" }),
  );
  expect(card.getByText("Rp 500.000")).toBeVisible();
  expect(card.getByText("Rp 750.000")).toBeVisible();
  expect(await card.findByText(/Diajukan oleh Siti Rahmawati/)).toBeVisible();
  fireEvent.click(card.getByRole("button", { name: "Setujui" }));
  expect(await screen.findByRole("status")).toHaveTextContent("Perubahan disetujui");
});

it("tells a principal their own proposal needs another principal", async () => {
  show(demoSettings(), { canApprove: true, canPropose: true, accountId: "demo-bendahara" });
  expect(await screen.findByText("Perlu disetujui kepala sekolah lain.")).toBeVisible();
  expect(screen.queryByRole("button", { name: "Setujui" })).toBeNull();
});

it("says what is missing instead of disabling the button, then shows who decides next", async () => {
  show(demoSettings(), operator);
  fireEvent.click(await screen.findByRole("button", { name: /Penarikan dan potongan/ }));
  const sheet = await openProposal("Batas potongan per murid");
  fireEvent.click(sheet.getByRole("button", { name: "Ajukan perubahan" }));
  expect(sheet.getByText("Nilai masih sama dengan yang berlaku. Ubah dulu.")).toBeVisible();
  expect(sheet.getByText("Tulis alasan, paling sedikit 3 huruf.")).toBeVisible();
  fireEvent.click(sheet.getByRole("checkbox", { name: "Tanpa batas" }));
  fireEvent.change(sheet.getByLabelText("Nilai baru"), { target: { value: "300000" } });
  fireEvent.change(sheet.getByLabelText("Alasan"), { target: { value: "Keputusan rapat" } });
  fireEvent.click(sheet.getByRole("button", { name: "Ajukan perubahan" }));
  expect(await screen.findByText(/Menunggu persetujuan kepala sekolah\. Setelah/)).toBeVisible();
});

it("retries an unknown outcome with the same key and body", async () => {
  const demo = demoSettings();
  const propose = vi
    .fn<SettingsRepository["propose"]>()
    .mockRejectedValueOnce(new DOMException("timeout", "TimeoutError"))
    .mockImplementation((...args) => demo.propose(...args));
  show({ ...demo, propose }, operator);
  const sheet = await openProposal("Pecahan uang yang diterima");
  fireEvent.click(sheet.getByRole("checkbox", { name: "Koin Rp 100" }));
  fireEvent.change(sheet.getByLabelText("Alasan"), { target: { value: "Koin jarang dipakai" } });
  fireEvent.click(sheet.getByRole("button", { name: "Ajukan perubahan" }));
  expect(await sheet.findByText(/Belum pasti tersimpan/)).toBeVisible();
  fireEvent.click(sheet.getByRole("button", { name: "Kirim ulang" }));
  expect(await screen.findByText("Usulan terkirim")).toBeVisible();
  expect(propose.mock.calls[1]).toEqual(propose.mock.calls[0]);
});

it("reloads and explains a proposal someone else already decided", async () => {
  const demo = demoSettings();
  show({ ...demo, approve: refuseAsDecided }, { canApprove: true, accountId: "demo-principal" });
  fireEvent.click(await screen.findByRole("button", { name: "Setujui" }));
  expect(await screen.findByText("Perubahan ini sudah diputuskan")).toBeVisible();
});

it("asks before closing with input that was not sent", async () => {
  show(demoSettings(), operator);
  const sheet = await openProposal("Hari sekolah");
  fireEvent.change(sheet.getByLabelText("Alasan"), { target: { value: "Lima hari" } });
  fireEvent.click(sheet.getByRole("button", { name: "Batal" }));
  expect(await screen.findByText("Tutup tanpa menyimpan?")).toBeVisible();
});

it("offers a retry when the rules cannot load, and says so without permission", async () => {
  const demo = demoSettings();
  const policies = vi
    .fn<SettingsRepository["policies"]>()
    .mockRejectedValue(new TypeError("offline"));
  show({ ...demo, policies });
  fireEvent.click(await screen.findByRole("button", { name: "Muat ulang" }));
  await waitFor(() => expect(policies).toHaveBeenCalledTimes(2));
});

it("shows no access and the empty state", async () => {
  const demo = demoSettings();
  show({ ...demo, policies: () => Promise.reject(new ApiError(403, "Anda tidak punya akses")) });
  expect(await screen.findByText("Anda tidak punya akses")).toBeVisible();
});

it("says when a school has no rules yet", async () => {
  const demo = demoSettings();
  show({ ...demo, policies: () => Promise.resolve([]) });
  expect(await screen.findByText("Belum ada aturan untuk sekolah ini.")).toBeVisible();
});

it("preserves the preview examples, formats and zero-padded next numbers", async () => {
  render(<SeriesTable series={(await demoSettings().numbering("unit-a"))!} />);
  const table = within(screen.getByRole("table", { name: "Seri nomor" }));
  expect(table.getAllByRole("row")).toHaveLength(6);
  expect(table.getByText("KW/{tahun}/{urut:6}")).toBeVisible();
  expect(table.getByText("Contoh: KW/2026/004812")).toBeVisible();
  expect(table.getByText("004813")).toBeVisible();
});

it("keeps the numbering screen unavailable on the live API", async () => {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <RepositoriesProvider repositories={apiRepositories}>
        <NumberingPage />
      </RepositoriesProvider>
    </QueryClientProvider>,
  );
  expect(await screen.findByText("Pengaturan ini belum tersedia.")).toBeVisible();
  expect(screen.queryByRole("table")).toBeNull();
});

it("shows an approved upcoming value next to a pending proposal", async () => {
  let account = "demo-operator";
  const demo = demoSettings(undefined, undefined, () => account);
  const body = { key: "finance.deposit_line_max_amount", reason: "Rapat komite" };
  const next = await demo.propose(
    "unit-a",
    { ...body, value: { amount: 2_000_000 }, effectiveFrom: "2099-01-05" },
    "first",
  );
  account = "demo-principal";
  await demo.approve("unit-a", next.id);
  await demo.propose(
    "unit-a",
    { ...body, value: { amount: 3_000_000 }, effectiveFrom: "2099-02-02" },
    "second",
  );
  show(demo);
  fireEvent.click(await screen.findByRole("button", { name: /^Setoran/ }));
  const row = (await screen.findByText(/Nanti Rp 2\.000\.000 mulai/)).closest("li")!;
  expect(within(row).getByText("Menunggu persetujuan kepala sekolah")).toBeVisible();
});

it("keeps a newer draft when an earlier approval finishes", async () => {
  const demo = demoSettings();
  const held = gate();
  const approve: SettingsRepository["approve"] = async (unit, id) => {
    await held.wait;
    return demo.approve(unit, id);
  };
  show({ ...demo, approve }, { canApprove: true, canPropose: true, accountId: "demo-principal" });
  fireEvent.click(await screen.findByRole("button", { name: "Setujui" }));
  const sheet = await openProposal("Hari sekolah");
  fireEvent.change(sheet.getByLabelText("Alasan"), { target: { value: "Lima hari" } });
  held.open();
  await waitFor(() => expect(screen.queryByText(/menunggu keputusan/i)).toBeNull());
  expect(screen.getByLabelText("Alasan")).toHaveValue("Lima hari");
});

it("keeps a newer draft when a closed sheet's submission finishes", async () => {
  const demo = demoSettings();
  const held = gate();
  const propose: SettingsRepository["propose"] = async (unit, body, key) => {
    await held.wait;
    return demo.propose(unit, body, key);
  };
  show({ ...demo, propose }, operator);
  const first = await openProposal("Pecahan uang yang diterima");
  fireEvent.click(first.getByRole("checkbox", { name: "Koin Rp 100" }));
  fireEvent.change(first.getByLabelText("Alasan"), { target: { value: "Koin jarang dipakai" } });
  fireEvent.click(first.getByRole("button", { name: "Ajukan perubahan" }));
  fireEvent.click(first.getByRole("button", { name: "Batal" }));
  fireEvent.click(await screen.findByRole("button", { name: "Buang isian" }));
  const second = await openProposal("Hari sekolah");
  fireEvent.change(second.getByLabelText("Alasan"), { target: { value: "Lima hari" } });
  held.open();
  await waitFor(() => expect(screen.queryByText(/Usulkan Pecahan/)).toBeNull());
  await new Promise((resolve) => setTimeout(resolve, 20));
  expect(screen.queryByText("Usulan terkirim")).toBeNull();
  expect(screen.getByLabelText("Alasan")).toHaveValue("Lima hari");
});

it("returns focus to the proposal trigger on Escape", async () => {
  show(demoSettings(), operator);
  const button = await screen.findByRole("button", { name: "Usulkan Hari sekolah" });
  button.focus();
  fireEvent.click(button);
  fireEvent.keyDown(screen.getByRole("dialog"), { key: "Escape" });
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  await waitFor(() => expect(button).toHaveFocus());
});

it("rechecks the effective date when submitting across midnight in Jakarta", async () => {
  vi.setSystemTime(new Date("2027-02-12T16:59:59Z"));
  try {
    show(demoSettings(), operator);
    const sheet = await openProposal("Hari sekolah");
    fireEvent.change(sheet.getByLabelText("Alasan"), { target: { value: "Keputusan rapat" } });
    vi.setSystemTime(new Date("2027-02-12T17:00:01Z"));
    fireEvent.click(sheet.getByRole("button", { name: "Ajukan perubahan" }));
    expect(await sheet.findByText("Pilih hari ini atau sesudahnya.")).toBeVisible();
  } finally {
    vi.useRealTimers();
  }
});

it("identifies settings that do not yet affect operations", async () => {
  show(demoSettings(), operator);
  expect(
    await screen.findByText("Batas ini belum dipakai untuk menandai serah terima yang terlambat."),
  ).toBeVisible();
  fireEvent.click(screen.getByRole("button", { name: /^Setoran/ }));
  expect(
    screen.getByText(
      "Pilihan ini belum mengubah cara kirim kuitansi. Email tetap perlu persetujuan.",
    ),
  ).toBeVisible();
});

it("omits duplicate pending count chip beside the page title and puts an icon on sheet primary buttons", async () => {
  show(demoSettings(), operator);
  await screen.findByText("Pecahan uang yang diterima");
  expect(screen.queryByText(/^\d+ menunggu keputusan/i)).toBeNull();
  const sheet = await openProposal("Hari sekolah");
  const submit = sheet.getByRole("button", { name: "Ajukan perubahan" });
  expect(submit.querySelector("svg")).not.toBeNull();
  expect(submit).toHaveClass("pointer-coarse:min-h-11");
});
