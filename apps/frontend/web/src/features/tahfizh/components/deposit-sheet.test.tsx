import { type PupilTahfizh, recordDeposit } from "@cendekia/api-client/tahfizh";
import type * as Tahfizh from "@cendekia/api-client/tahfizh";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { useState } from "react";
import { beforeEach, expect, it, vi } from "vitest";

import { DepositSheet, type Kind } from "./deposit-sheet";

vi.mock("@cendekia/api-client/tahfizh", async (load) => ({
  ...(await load<typeof Tahfizh>()),
  recordDeposit: vi.fn<typeof recordDeposit>(),
}));

const onSaved = vi.fn<() => void>();
const onTest = vi.fn<(book: string) => void>();
const pupil = {
  studentId: "c1",
  studentName: "Murid Contoh",
  verses: 11,
  completeJuz: 0,
  next: { surah: 67, ayah: 12 },
  lastRead: {
    heardOn: "2027-01-10",
    kind: "reading",
    fluency: "fluent",
    pages: { bookId: "b1", first: 39, last: 40 },
    note: "",
  },
  readOn: { page: { bookId: "b1", page: 40 }, testDue: true },
} satisfies PupilTahfizh;
const books = [
  { id: "b1", name: "Jilid 1", pages: 40, archived: false },
  { id: "b2", name: "Jilid 2", pages: 40, archived: false },
];

/** The page keeps the kind that a teacher hears from one pupil to the next. */
function Sheet() {
  const [kind, setKind] = useState<Kind>("new");
  return (
    <DepositSheet
      unit="u1"
      pupil={pupil}
      kind={kind}
      onKind={setKind}
      juz={[{ juz: 30, first: { surah: 78, ayah: 1 }, last: { surah: 114, ayah: 6 } }]}
      books={books}
      today="2027-01-11"
      onSaved={onSaved}
      onOpenPupil={vi.fn<() => void>()}
      onTest={onTest}
      onClose={vi.fn<() => void>()}
    />
  );
}

beforeEach(() => {
  vi.clearAllMocks();
  vi.mocked(recordDeposit).mockResolvedValue({
    status: 201,
    headers: new Headers(),
    data: {
      id: "d1",
      heardOn: "2027-01-11",
      recordedAt: "2027-01-11T01:00:00Z",
      kind: "new",
      fluency: "repeat",
      verses: { first: { surah: 67, ayah: 12 }, last: { surah: 67, ayah: 20 } },
      note: "",
    },
  });
  render(
    <QueryClientProvider client={new QueryClient()}>
      <Sheet />
    </QueryClientProvider>,
  );
});

const verses = () => screen.getAllByLabelText<HTMLInputElement>("Ayat");
const send = () => fireEvent.click(screen.getByRole("button", { name: "Catat setoran" }));

it("goes on where the pupil stopped and says that Ulang does not count", async () => {
  expect(verses()[0]!.value).toBe("12");
  fireEvent.change(verses()[1]!, { target: { value: "20" } });
  fireEvent.click(screen.getByRole("button", { name: "Ulang" }));
  expect(screen.getByText(/belum dihitung/)).toBeVisible();
  send();
  await waitFor(() => expect(onSaved).toHaveBeenCalled());
  expect(vi.mocked(recordDeposit).mock.calls[0]![0]).toEqual({
    studentId: "c1",
    kind: "new",
    fluency: "repeat",
    verses: { first: { surah: 67, ayah: 12 }, last: { surah: 67, ayah: 20 } },
    heardOn: "2027-01-11",
    note: "",
  });
});

it("refuses a verse the surah does not have, and a passage that runs backwards", async () => {
  fireEvent.change(verses()[1]!, { target: { value: "31" } });
  send();
  expect(await screen.findByText("Surah ini punya 30 ayat")).toBeVisible();
  fireEvent.change(verses()[1]!, { target: { value: "3" } });
  send();
  expect(await screen.findByRole("alert")).toHaveTextContent(
    "Ayat terakhir tidak boleh sebelum ayat pertama.",
  );
  expect(recordDeposit).not.toHaveBeenCalled();
});

it("asks no fluency or day for what the pupil knew before", async () => {
  fireEvent.click(screen.getByRole("button", { name: "Sudah hafal" }));
  expect(screen.queryByRole("button", { name: "Ulang" })).toBeNull();
  expect(screen.queryByText("Tanggal")).toBeNull();
  fireEvent.change(verses()[1]!, { target: { value: "30" } });
  send();
  await waitFor(() => expect(recordDeposit).toHaveBeenCalled());
  expect(vi.mocked(recordDeposit).mock.calls[0]![0]).toMatchObject({
    kind: "earlier",
    fluency: "fluent",
  });
});

it("writes down the pages a pupil reads, and offers the test at the end of a book", async () => {
  fireEvent.click(screen.getByRole("button", { name: "Membaca" }));
  expect(screen.getByText(/Jilid 1, hal. 39–40/)).toBeVisible();
  const from = screen.getByLabelText<HTMLInputElement>("Dari halaman");
  expect(from.value).toBe("40");
  fireEvent.change(from, { target: { value: "38" } });
  fireEvent.change(screen.getByLabelText("Sampai halaman"), { target: { value: "41" } });
  send();
  expect(await screen.findByText(/40 halaman/)).toBeVisible();
  fireEvent.change(screen.getByLabelText("Sampai halaman"), { target: { value: "37" } });
  send();
  expect(await screen.findByRole("alert")).toBeVisible();
  expect(recordDeposit).not.toHaveBeenCalled();
  fireEvent.change(screen.getByLabelText("Sampai halaman"), { target: { value: "40" } });
  send();
  await waitFor(() => expect(recordDeposit).toHaveBeenCalled());
  expect(vi.mocked(recordDeposit).mock.calls[0]![0]).toMatchObject({
    kind: "reading",
    pages: { bookId: "b1", first: 38, last: 40 },
  });
  fireEvent.click(screen.getByRole("button", { name: "Catat tes" }));
  expect(onTest).toHaveBeenCalledWith("b1");
});
