import { ApiError } from "@cendekia/api-client";
import type { OwnApplication } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import type { ReactElement } from "react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";

import { ownApplicationApi } from "../hooks/own-application-api";
import { ApplyPage } from "./apply-page";
import { FollowPage } from "./follow-page";

vi.mock("../hooks/own-application-api");

const code = "AAAA-BBBB-CCCC-DDDD";
const wave: OwnApplication["wave"] = {
  id: "wave-1",
  name: "Gelombang 1",
  gradeLevel: "Kelas 1",
  schoolYear: "2027/2028",
  endsOn: "2027-02-28",
  documents: ["family_card"],
  laterDocuments: [],
  steps: [],
  ownPapers: [],
  language: "id",
};
const own: OwnApplication = {
  schoolName: "SD Contoh",
  wave,
  state: "waiting",
  sentAt: "2027-02-12T03:00:00Z",
  child: { name: "Bima", gender: "male", birthDate: "2020-02-02" },
  guardian: { name: "Wali Bima", relationship: "mother", phone: "+6281234567890" },
  photos: [],
  sections: [],
  missing: [],
  steps: [],
};
const open = (page: ReactElement) => {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return { client, ...render(<QueryClientProvider client={client}>{page}</QueryClientProvider>) };
};
const missing = (name: string) =>
  new ApiError(404, name, undefined, "https://cendekia.app/problems/own-application-not-found");

beforeEach(() => vi.resetAllMocks());
afterEach(() => window.history.replaceState(null, "", "/"));

it("tells nobody why a page does not open", async () => {
  vi.mocked(ownApplicationApi.page).mockRejectedValue(missing("Halaman tidak ditemukan"));
  open(<ApplyPage address="sd-contoh" />);
  expect(await screen.findByText("Halaman ini tidak ditemukan")).toBeVisible();
});

it("asks for a wave when there are several, and shows what is still missing", async () => {
  vi.mocked(ownApplicationApi.page).mockResolvedValue({
    schoolName: "SD Contoh",
    waves: [wave, { ...wave, id: "wave-2", name: "Gelombang 2" }],
  });
  open(<ApplyPage address="sd-contoh" />);
  expect(await screen.findByText("Daftar ke SD Contoh")).toBeVisible();
  expect(screen.getAllByRole("radio", { name: /Gelombang/ })).toHaveLength(2);
  fireEvent.click(screen.getByRole("button", { name: "Simpan dan lanjut" }));
  expect((await screen.findAllByText("Wajib diisi.")).length).toBeGreaterThan(3);
  expect(ownApplicationApi.start).not.toHaveBeenCalled();
});

it("speaks English for a wave in English, and Indonesian again once the page is gone", async () => {
  vi.mocked(ownApplicationApi.page).mockResolvedValue({
    schoolName: "Contoh School",
    waves: [{ ...wave, language: "en" }],
  });
  const { unmount } = open(<ApplyPage address="contoh" />);
  expect(await screen.findByText("Apply to Contoh School")).toBeVisible();
  expect(screen.getByText(/Applications until 28 February 2027/)).toBeVisible();
  expect(document.documentElement.lang).toBe("en");
  unmount();
  expect(m.apply_label()).toBe("Pendaftaran murid baru");
  expect(document.documentElement.lang).not.toBe("en");
});

it("opens the application of the code in the link and keeps the code out of the cache", async () => {
  window.history.replaceState(null, "", `/pendaftaran#${code}`);
  vi.mocked(ownApplicationApi.read).mockResolvedValue(own);
  const { client } = open(<FollowPage />);
  expect(await screen.findByText("Menunggu diperiksa sekolah")).toBeVisible();
  expect(ownApplicationApi.read).toHaveBeenCalledWith(code);
  const kept = client.getQueryCache().getAll();
  expect(JSON.stringify(kept.map(({ queryKey, state }) => [queryKey, state]))).not.toContain(code);
});

it("asks for the code again when it is wrong", async () => {
  vi.mocked(ownApplicationApi.read).mockRejectedValue(missing("Kode pendaftaran tidak cocok"));
  open(<FollowPage />);
  const field = screen.getByLabelText("Kode pendaftaran");
  fireEvent.change(field, { target: { value: "abc" } });
  fireEvent.click(screen.getByRole("button", { name: "Buka pendaftaran" }));
  expect(screen.getByText("Kode terdiri dari 16 huruf dan angka.")).toBeVisible();
  fireEvent.change(field, { target: { value: "aaaabbbbccccdddd" } });
  fireEvent.click(screen.getByRole("button", { name: "Buka pendaftaran" }));
  expect(await screen.findByText("Kode pendaftaran tidak cocok")).toBeVisible();
});

it("offers the seat once and sends the answer", async () => {
  window.history.replaceState(null, "", `/pendaftaran#${code}`);
  vi.mocked(ownApplicationApi.read).mockResolvedValue({
    ...own,
    state: "offered",
    offerUntil: "2027-02-20",
  });
  vi.mocked(ownApplicationApi.answer).mockResolvedValue({ ...own, state: "accepted" });
  open(<FollowPage />);
  expect(await screen.findByText("Dapat kursi")).toBeVisible();
  expect(screen.queryByRole("button", { name: "Ubah data" })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Ambil kursi" }));
  expect(await screen.findByText("Kursi sudah diambil")).toBeVisible();
  expect(ownApplicationApi.answer).toHaveBeenCalledWith(code, "accept");
});

it("leads through the form, names what is missing and sends once it is whole", async () => {
  window.history.replaceState(null, "", `/pendaftaran#${code}`);
  const child: OwnApplication["sections"][number] = {
    key: "child",
    label: "Anak",
    labelEn: "Child",
    sensitive: false,
    needsAgreement: false,
    agreed: false,
    hidden: false,
    answers: [],
    fields: [
      {
        key: "nickname",
        kind: "line",
        label: "Nama panggilan",
        labelEn: "Preferred name",
        choices: [],
        min: 0,
        max: 120,
        later: false,
        required: true,
      },
    ],
  };
  const draft: OwnApplication = {
    ...own,
    wave: { ...wave, documents: [] },
    state: "draft",
    sections: [child],
    missing: ["child.nickname"],
  };
  const answers = [{ key: "nickname", value: "Bim" }];
  vi.mocked(ownApplicationApi.read).mockResolvedValue(draft);
  vi.mocked(ownApplicationApi.saveAnswers)
    .mockResolvedValueOnce(draft)
    .mockResolvedValueOnce({ ...draft, sections: [{ ...child, answers }], missing: [] });
  vi.mocked(ownApplicationApi.send).mockResolvedValue({ ...draft, state: "waiting", missing: [] });
  open(<FollowPage />);

  // The first step was saved with the form, so the family goes on with the next one.
  expect(await screen.findByText("Langkah 2 dari 3")).toBeVisible();
  fireEvent.click(screen.getByRole("button", { name: "Simpan dan lanjut" }));
  expect(await screen.findByText("Isi dulu sebelum mengirim")).toBeVisible();
  expect(screen.getByText("Nama panggilan")).toBeVisible();
  expect(screen.getByRole("button", { name: "Kirim pendaftaran" })).toBeDisabled();

  fireEvent.click(screen.getByRole("button", { name: "Kembali" }));
  fireEvent.change(screen.getByLabelText("Nama panggilan"), { target: { value: "Bim" } });
  fireEvent.click(screen.getByRole("button", { name: "Simpan dan lanjut" }));
  await vi.waitFor(() =>
    expect(ownApplicationApi.saveAnswers).toHaveBeenLastCalledWith(code, "child", {
      answers,
      agreed: false,
    }),
  );
  fireEvent.click(await screen.findByRole("button", { name: "Kirim pendaftaran" }));
  expect(await screen.findByText("Menunggu diperiksa sekolah")).toBeVisible();
});
