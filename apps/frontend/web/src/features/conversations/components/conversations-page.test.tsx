import {
  listGuardianContacts,
  listGuardianMessages,
  listGuardianThreads,
  markGuardianMessagesSeen,
  sendGuardianMessage,
} from "@cendekia/api-client/communication";
import { getUnitProfile } from "@cendekia/api-client/org";
import { listEnrolments } from "@cendekia/api-client/roster";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";

import { newConversations } from "../hooks/conversations-api";
import { ConversationsPage } from "./conversations-page";

vi.mock("@cendekia/api-client/communication", () => ({
  listGuardianContacts: vi.fn<typeof listGuardianContacts>(),
  listGuardianMessages: vi.fn<typeof listGuardianMessages>(),
  listGuardianThreads: vi.fn<typeof listGuardianThreads>(),
  markGuardianMessagesSeen: vi.fn<typeof markGuardianMessagesSeen>(),
  sendGuardianMessage: vi.fn<typeof sendGuardianMessage>(),
}));
vi.mock("@cendekia/api-client/org", () => ({ getUnitProfile: vi.fn<typeof getUnitProfile>() }));
vi.mock("@cendekia/api-client/roster", () => ({
  listEnrolments: vi.fn<typeof listEnrolments>(),
}));

const ok = <T,>(data: T) => ({ status: 200 as const, data, headers: new Headers() });
const thread = {
  studentId: "s1",
  studentName: "Murid Contoh",
  guardianId: "g1",
  guardianName: "Wali Contoh",
  classGroupName: "4A",
  lastAt: "2027-01-08T03:00:00Z",
  new: true,
};
const message = {
  id: "m1",
  author: "guardian" as const,
  body: "Izin bertanya",
  sentAt: "2027-01-08T03:00:00.5Z",
  reachesAt: "2027-01-08T03:00:00.5Z",
};

beforeEach(() => {
  Element.prototype.scrollIntoView = vi.fn<Element["scrollIntoView"]>();
  vi.mocked(getUnitProfile).mockRejectedValue(new Error("not needed"));
  vi.mocked(listGuardianThreads).mockResolvedValue(
    ok({ items: [thread, { ...thread, studentId: "s2", new: false }] }),
  );
  vi.mocked(listGuardianMessages).mockResolvedValue(ok({ items: [message] }));
  vi.mocked(markGuardianMessagesSeen).mockResolvedValue({
    status: 204,
    data: undefined,
    headers: new Headers(),
  });
});
afterEach(() => vi.resetAllMocks());

const open = () =>
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <ConversationsPage unit="u1" />
    </QueryClientProvider>,
  );
const sheet = async () => within(await screen.findByRole("dialog"));
const inUnit = { headers: { "X-Unit-ID": "u1", Accept: "application/json" } };

it("opens a conversation, marks what was shown and keeps an unsent text", async () => {
  open();
  const [row] = await screen.findAllByRole("button", { name: /Wali Contoh/ });
  expect(row).toHaveTextContent("Baru");
  fireEvent.click(row!);
  expect(await (await sheet()).findByText("Izin bertanya")).toBeVisible();
  expect(await screen.findByRole("dialog")).toHaveTextContent("4A");
  await waitFor(() =>
    expect(markGuardianMessagesSeen).toHaveBeenCalledExactlyOnceWith(
      { studentId: "s1", guardianId: "g1", until: "2027-01-08T03:00:00.5Z" },
      inUnit,
    ),
  );
  fireEvent.change((await sheet()).getByLabelText("Pesan baru"), { target: { value: "Silakan" } });
  fireEvent.click((await sheet()).getByRole("button", { name: "Tutup" }));
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  const [draft, other] = screen.getAllByRole("button", { name: /Wali Contoh/ });
  expect(draft).toHaveTextContent("Draf");
  expect(draft).not.toHaveTextContent("Silakan");
  expect(other).not.toHaveTextContent("Draf");
  fireEvent.click(draft!);
  expect(await (await sheet()).findByLabelText("Pesan baru")).toHaveValue("Silakan");
});

it("starts a conversation with a guardian who can read it", async () => {
  vi.mocked(listGuardianThreads).mockResolvedValue(ok({ items: [] }));
  vi.mocked(listGuardianMessages).mockResolvedValue(ok({ items: [] }));
  const enrolled = { studentId: "s3", studentName: "Murid Baru", studentNis: "33" };
  vi.mocked(listEnrolments).mockResolvedValue(ok({ items: [enrolled, enrolled] }) as never);
  vi.mocked(listGuardianContacts).mockResolvedValue(
    ok({ items: [{ guardianId: "g3", name: "Wali Baru" }] }),
  );
  vi.mocked(sendGuardianMessage).mockResolvedValue({ ...ok(message), status: 201 });
  open();
  expect(await screen.findByText("Belum ada percakapan")).toBeVisible();
  fireEvent.click(screen.getAllByRole("button", { name: "Tulis pesan" })[0]!);
  const search = (await sheet()).getByRole("searchbox", { name: "Murid" });
  fireEvent.change(search, { target: { value: "Murid" } });
  fireEvent.keyDown(search, { key: "Enter" });
  fireEvent.click(await (await sheet()).findByRole("button", { name: /Murid Baru/ }));
  fireEvent.click(await (await sheet()).findByRole("button", { name: "Wali Baru" }));
  const field = await (await sheet()).findByLabelText("Pesan baru");
  fireEvent.change(field, { target: { value: "Selamat pagi" } });
  fireEvent.click((await sheet()).getByRole("button", { name: "Kirim" }));
  await waitFor(() =>
    expect(sendGuardianMessage).toHaveBeenCalledExactlyOnceWith(
      { studentId: "s3", guardianId: "g3", body: "Selamat pagi" },
      expect.anything(),
    ),
  );
});

it("counts only conversations with something new for Tugas", async () => {
  expect((await newConversations("u1")).items).toEqual([thread]);
});
