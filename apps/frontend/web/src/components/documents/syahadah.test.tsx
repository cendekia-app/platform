import { ApiError } from "@cendekia/api-client";
import type { Syahadah } from "@cendekia/api-client/tahfizh";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import { SyahadahButton } from "./syahadah";

const facts: Syahadah = {
  school: "Sekolah Contoh",
  pupil: "Murid ".repeat(10),
  principal: "Kepala Contoh",
  staffNumber: "NIY. 123",
  heldOn: "2027-01-02",
  issuedOn: "2027-01-03",
  mark: 90,
  subject: "Juz 29–30",
  cancelled: false,
  replacement: false,
};

async function cancelPaper(error: Error) {
  const issued = { ...facts, number: "SYH-000001", id: "paper" };
  const read = vi
    .fn<() => Promise<Syahadah>>()
    .mockResolvedValueOnce(issued)
    .mockResolvedValue({ ...issued, cancelled: true });
  const cancel = vi.fn<() => Promise<void>>().mockRejectedValue(error);
  render(
    <QueryClientProvider client={new QueryClient()}>
      <SyahadahButton read={read} cancel={cancel} />
    </QueryClientProvider>,
  );
  fireEvent.click(screen.getByRole("button", { name: "Syahadah" }));
  const name = "Batalkan syahadah";
  fireEvent.click(await screen.findByRole("button", { name }));
  const form = within(await screen.findByRole("dialog", { name }));
  fireEvent.change(form.getByLabelText("Alasan"), { target: { value: "Salah ujian" } });
  fireEvent.click(form.getByRole("button", { name }));
  return { read, cancel };
}

it("hides the last valid paper after a lost cancellation and only reads to recover", async () => {
  const { read, cancel } = await cancelPaper(new TypeError("offline"));
  expect(await screen.findByRole("alert")).toHaveTextContent("Pembatalan belum terkonfirmasi.");
  expect(screen.queryByText("Berlaku")).toBeNull();
  expect(screen.queryByRole("article")).toBeNull();
  expect(screen.queryByRole("button", { name: "Cetak" })).toBeNull();
  expect(read).toHaveBeenCalledTimes(1);
  fireEvent.click(screen.getByRole("button", { name: "Periksa hasil" }));
  expect(await screen.findByRole("article")).toHaveTextContent("Dibatalkan");
  expect(read).toHaveBeenCalledTimes(2);
  expect(cancel).toHaveBeenCalledTimes(1);
});

it("rechecks an already cancelled paper automatically", async () => {
  const { read, cancel } = await cancelPaper(
    new ApiError(
      409,
      "Sudah dibatalkan",
      undefined,
      "https://cendekia.app/problems/tahfizh-voided",
    ),
  );
  expect(await screen.findByRole("heading", { name: "Dibatalkan" })).toBeVisible();
  expect(read).toHaveBeenCalledTimes(2);
  expect(cancel).toHaveBeenCalledTimes(1);
});

it("keeps other cancellation refusals in the dialog", async () => {
  const { read } = await cancelPaper(new ApiError(403, "Tidak diizinkan"));
  expect(await screen.findByRole("alert")).toHaveTextContent("Tidak diizinkan");
  expect(screen.getByLabelText("Alasan")).toHaveValue("Salah ujian");
  expect(read).toHaveBeenCalledTimes(1);
});

it("checks the result of a lost response without issuing twice", async () => {
  const read = vi
    .fn<() => Promise<Syahadah>>()
    .mockResolvedValueOnce({ ...facts, review: "a".repeat(64) })
    .mockResolvedValueOnce({ ...facts, number: "SYH-000001" });
  const lost = Promise.withResolvers<Syahadah>();
  const issue = vi.fn<() => Promise<Syahadah>>(() => lost.promise);
  render(
    <QueryClientProvider client={new QueryClient()}>
      <SyahadahButton read={read} issue={issue} />
    </QueryClientProvider>,
  );
  fireEvent.click(screen.getByRole("button", { name: "Syahadah" }));
  const name = "Terbitkan syahadah";
  fireEvent.click(await screen.findByRole("button", { name }));
  const confirm = within(await screen.findByRole("alertdialog")).getByRole("button", { name });
  fireEvent.click(confirm);
  fireEvent.click(confirm);
  lost.reject(new TypeError("offline"));
  expect(await screen.findByRole("alert")).toHaveTextContent("Penerbitan belum terkonfirmasi.");
  fireEvent.click(screen.getByRole("button", { name: "Periksa hasil" }));
  expect(await screen.findByRole("article")).toHaveTextContent("SYH-000001");
  expect(issue).toHaveBeenCalledTimes(1);
  expect(read).toHaveBeenCalledTimes(2);
});

it("does not print a replacement in place of the paper the child viewed", async () => {
  const read = vi
    .fn<() => Promise<Syahadah>>()
    .mockResolvedValueOnce({ ...facts, number: "SYH-000001" })
    .mockResolvedValueOnce({ ...facts, number: "SYH-000002" });
  render(<SyahadahButton read={read} />);
  fireEvent.click(screen.getByRole("button", { name: "Syahadah" }));
  expect(await screen.findByRole("article")).toHaveTextContent("SYH-000001");
  fireEvent.click(screen.getByRole("button", { name: "Cetak" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("Syahadah berubah");
  expect(screen.getByRole("article")).toHaveTextContent("SYH-000002");
  expect(document.querySelector(".doc-print")).toBeNull();
  expect(screen.queryByRole("button", { name: "Batalkan syahadah" })).toBeNull();
});
