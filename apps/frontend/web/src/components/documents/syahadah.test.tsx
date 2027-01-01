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
