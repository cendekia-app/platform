import type { OnwardChild, OnwardTrip, OnwardWave } from "@cendekia/api-client/admission";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, expect, it, vi } from "vitest";

import { answerOnward, sendOnward } from "../hooks/child-api";
import { ChildOnward } from "./child-onward";

const read = vi.hoisted(() => vi.fn<() => Promise<OnwardChild | { absent: string }>>());
vi.mock("../hooks/child-api", () => ({
  childOnwardQuery: (child: string) => ({ queryKey: ["onward", child], queryFn: read }),
  sendOnward: vi.fn<typeof sendOnward>(),
  answerOnward: vi.fn<typeof answerOnward>(),
}));

const code = "AAAA-BBBB-CCCC-DDDD";
const wave: OnwardWave = {
  id: "wave-1",
  schoolId: "sd",
  schoolName: "SD Contoh",
  name: "Jalur yayasan",
  gradeLevel: "Kelas 1",
  schoolYear: "2027/2028",
  endsOn: "2027-02-28",
  ownPupils: true,
  documents: ["family_card"],
  laterDocuments: [],
  steps: [],
  ownPapers: [],
  language: "id",
};
const trip: OnwardTrip = {
  id: "trip-1",
  intakeId: "wave-1",
  schoolName: "SD Contoh",
  waveName: "Jalur yayasan",
  gradeLevel: "Kelas 1",
  schoolYear: "2027/2028",
  byFamily: true,
  sentAt: "2027-02-12T03:00:00Z",
  state: "waiting",
};

function open(onward: OnwardChild | { absent: string }) {
  read.mockResolvedValue(onward);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <ChildOnward child="child-1" name="Bima" />
    </QueryClientProvider>,
  );
  return client;
}

beforeEach(() => vi.clearAllMocks());

it("stays away where the foundation has no next school", async () => {
  open({ absent: "" });
  await waitFor(() => expect(read).toHaveBeenCalled());
  expect(screen.queryByText("Lanjut ke sekolah berikutnya")).toBeNull();
});

it("sends the child after the guardian agrees, and keeps the code out of the cache", async () => {
  const client = open({ waves: [wave], applications: [] });
  vi.mocked(sendOnward).mockResolvedValue({ waves: [wave], applications: [trip], code });
  fireEvent.click(await screen.findByRole("button", { name: "Daftarkan Bima" }));
  const dialog = await screen.findByRole("dialog");
  fireEvent.click(within(dialog).getByRole("button", { name: "Kirim pendaftaran" }));
  expect(await within(dialog).findByRole("alert")).toHaveTextContent("Centang persetujuan");
  expect(sendOnward).not.toHaveBeenCalled();
  fireEvent.click(within(dialog).getByRole("checkbox"));
  fireEvent.click(within(dialog).getByRole("button", { name: "Kirim pendaftaran" }));
  expect(await screen.findByText(code)).toBeVisible();
  expect(sendOnward).toHaveBeenCalledWith("child-1", expect.any(String), wave);
  expect(JSON.stringify(client.getQueryData(["onward", "child-1"]))).not.toContain(code);
  expect(screen.getByRole("link", { name: "Tambah foto dokumen" })).toHaveAttribute(
    "href",
    `/pendaftaran#${code}`,
  );
});

it("takes the offered seat, and offers the wave again only after a withdrawal", async () => {
  open({ waves: [wave], applications: [{ ...trip, state: "offered", offerUntil: "2027-03-05" }] });
  vi.mocked(answerOnward).mockResolvedValue({
    waves: [wave],
    applications: [{ ...trip, state: "withdrawn" }],
  });
  expect(await screen.findByText("Dapat kursi")).toBeVisible();
  expect(screen.queryByRole("button", { name: "Daftarkan Bima" })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Batalkan pendaftaran" }));
  const asked = await screen.findByRole("alertdialog");
  fireEvent.click(within(asked).getByRole("button", { name: "Batalkan pendaftaran" }));
  expect(await screen.findByRole("button", { name: "Daftarkan Bima" })).toBeVisible();
  expect(answerOnward).toHaveBeenCalledWith("child-1", "trip-1", "withdraw");
});
