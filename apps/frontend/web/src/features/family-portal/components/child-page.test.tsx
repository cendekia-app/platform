import { ApiError } from "@cendekia/api-client";
import {
  type answerChildOnward,
  getChildOnward,
  type sendChildOnward,
} from "@cendekia/api-client/admission";
import {
  cancelChildLeaveNotice,
  createChildLeaveNotice,
  getChildAttendance,
  listChildLeaveNotices,
} from "@cendekia/api-client/attendance";
import {
  type askChildLeave,
  cancelChildLeave,
  type ChildLeave,
  getChildBoarding,
  listChildHealthVisits,
  listChildLeaves,
  setChildPickup,
} from "@cendekia/api-client/boarding";
import { getChildPocketMoney, setChildLimit } from "@cendekia/api-client/canteen";
import {
  listChildAnnouncements,
  listTeacherMessages,
  markTeacherMessagesSeen,
  openChildAnnouncement,
  sendTeacherMessage,
} from "@cendekia/api-client/communication";
import { type cancelChildOrder, getChildCoop, orderForChild } from "@cendekia/api-client/coop";
import { listChildCourses } from "@cendekia/api-client/course";
import { listStudentExams } from "@cendekia/api-client/exam";
import { getChildSavings } from "@cendekia/api-client/finance";
import { listChildReportCards, listChildRubricResults } from "@cendekia/api-client/grading";
import { answerChildPlan, listChildPlans } from "@cendekia/api-client/inclusive";
import { handInAssignment, listChildAssignments } from "@cendekia/api-client/learning";
import {
  createChildCollector,
  getChildPickup,
  listChildDiary,
  withdrawChildCollector,
} from "@cendekia/api-client/preschool";
import { getChildTahfizh } from "@cendekia/api-client/tahfizh";
import { childRides } from "@cendekia/api-client/transport";
import { getChildVocational, writeJournalEntry } from "@cendekia/api-client/vocational";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";

import { ChildPage } from "./child-page";

vi.mock("@cendekia/api-client/transport", () => ({ childRides: vi.fn<typeof childRides>() }));
vi.mock("@cendekia/api-client/admission", () => ({
  answerChildOnward: vi.fn<typeof answerChildOnward>(),
  getChildOnward: vi.fn<typeof getChildOnward>(),
  sendChildOnward: vi.fn<typeof sendChildOnward>(),
}));
vi.mock("@tanstack/react-router", () => ({
  Link: ({ params, children }: { params: { examId: string }; children: ReactNode }) => (
    <a href={`/exams/${params.examId}`}>{children}</a>
  ),
}));
vi.mock("@cendekia/api-client/attendance", () => ({
  cancelChildLeaveNotice: vi.fn<typeof cancelChildLeaveNotice>(),
  createChildLeaveNotice: vi.fn<typeof createChildLeaveNotice>(),
  getChildAttendance: vi.fn<typeof getChildAttendance>(),
  listChildLeaveNotices: vi.fn<typeof listChildLeaveNotices>(),
}));
vi.mock("@cendekia/api-client/boarding", () => ({
  askChildLeave: vi.fn<typeof askChildLeave>(),
  cancelChildLeave: vi.fn<typeof cancelChildLeave>(),
  getChildBoarding: vi.fn<typeof getChildBoarding>(),
  listChildHealthVisits: vi.fn<typeof listChildHealthVisits>(),
  listChildLeaves: vi.fn<typeof listChildLeaves>(),
  setChildPickup: vi.fn<typeof setChildPickup>(),
}));
vi.mock("@cendekia/api-client/canteen", async (original) => ({
  ...(await original<object>()),
  getChildPocketMoney: vi.fn<typeof getChildPocketMoney>(),
  setChildLimit: vi.fn<typeof setChildLimit>(),
}));
vi.mock("@cendekia/api-client/coop", async (original) => ({
  ...(await original<object>()),
  cancelChildOrder: vi.fn<typeof cancelChildOrder>(),
  getChildCoop: vi.fn<typeof getChildCoop>(),
  orderForChild: vi.fn<typeof orderForChild>(),
}));
vi.mock("@cendekia/api-client/communication", () => ({
  listChildAnnouncements: vi.fn<typeof listChildAnnouncements>(),
  listTeacherMessages: vi.fn<typeof listTeacherMessages>(),
  markTeacherMessagesSeen: vi.fn<typeof markTeacherMessagesSeen>(),
  openChildAnnouncement: vi.fn<typeof openChildAnnouncement>(),
  sendTeacherMessage: vi.fn<typeof sendTeacherMessage>(),
}));
vi.mock("@cendekia/api-client/vocational", () => ({
  getChildVocational: vi.fn<typeof getChildVocational>(),
  writeJournalEntry: vi.fn<typeof writeJournalEntry>(),
}));
vi.mock("@cendekia/api-client/course", () => ({
  listChildCourses: vi.fn<typeof listChildCourses>(),
}));
vi.mock("@cendekia/api-client/exam", () => ({
  listStudentExams: vi.fn<typeof listStudentExams>(),
}));
vi.mock("@cendekia/api-client/learning", () => ({
  handInAssignment: vi.fn<typeof handInAssignment>(),
  listChildAssignments: vi.fn<typeof listChildAssignments>(),
}));
vi.mock("@cendekia/api-client/finance", () => ({
  getChildSavings: vi.fn<typeof getChildSavings>(),
}));
vi.mock("@cendekia/api-client/grading", () => ({
  listChildReportCards: vi.fn<typeof listChildReportCards>(),
  listChildRubricResults: vi.fn<typeof listChildRubricResults>(),
}));
vi.mock("@cendekia/api-client/inclusive", () => ({
  answerChildPlan: vi.fn<typeof answerChildPlan>(),
  listChildPlans: vi.fn<typeof listChildPlans>(),
}));
vi.mock("@cendekia/api-client/preschool", () => ({
  createChildCollector: vi.fn<typeof createChildCollector>(),
  getChildPickup: vi.fn<typeof getChildPickup>(),
  listChildDiary: vi.fn<typeof listChildDiary>(),
  withdrawChildCollector: vi.fn<typeof withdrawChildCollector>(),
}));
vi.mock("@cendekia/api-client/tahfizh", () => ({
  getChildTahfizh: vi.fn<typeof getChildTahfizh>(),
}));

const child = {
  id: "c1",
  unitId: "u1",
  fullName: "Murid Contoh",
  className: "4A",
  unitName: "SD Contoh",
  self: false,
};
const ok = <T,>(data: T) => ({ status: 200 as const, data, headers: new Headers() });
const move = (id: string, amount: number, balanceAfter: number) => ({
  id,
  kind: "deposit" as const,
  postedOn: "2027-01-11",
  amount,
  balanceAfter,
});
const done = { status: 204 as const, data: undefined, headers: new Headers() };
const answer = {
  id: "g2",
  author: "teacher" as const,
  body: "Silakan, Bu.",
  sentAt: "2027-01-08T03:00:00.123456Z",
  reachesAt: "2027-01-08T03:00:00.123456Z",
};
const inbox = {
  teacherName: "Guru Contoh",
  conversation: "a".repeat(64),
  new: true,
  serviceHours: {
    days: [1, 2, 3, 4, 5],
    opensAt: "07:00",
    closesAt: "16:00",
    timeZone: "Asia/Makassar",
  },
  items: [answer, { ...answer, id: "g1", author: "guardian" as const, body: "Izin bertanya" }],
};
const notice = {
  id: "l1",
  kind: "izin" as const,
  firstDay: "2027-01-20",
  lastDay: "2027-01-21",
  reason: "Acara keluarga",
  sentAt: "2027-01-08T03:00:00Z",
  cancelled: false,
  canCancel: true,
};
const notices = {
  items: [notice],
  today: "2027-01-11",
  earliestDay: "2026-12-28",
  latestDay: "2027-04-11",
};
const day = (date: string, status: "hadir" | "alpa", late = false) => ({ day: date, status, late });

const noPreschool = () => new ApiError(403, "Layanan PAUD belum dibuka untuk sekolah ini");

beforeEach(() => {
  vi.mocked(getChildOnward).mockRejectedValue(
    new ApiError(409, "Belum dinyalakan", undefined, "https://cendekia.app/problems/central-off"),
  );
  vi.mocked(listStudentExams).mockResolvedValue(ok({ items: [] }));
  vi.mocked(listChildAssignments).mockResolvedValue(ok({ items: [] }));
  vi.mocked(listChildRubricResults).mockResolvedValue(ok({ items: [] }));
  vi.mocked(getChildPickup).mockRejectedValue(noPreschool());
  vi.mocked(listChildDiary).mockRejectedValue(noPreschool());
  vi.mocked(getChildTahfizh).mockRejectedValue(
    new ApiError(403, "Layanan tahfizh belum dibuka untuk sekolah ini"),
  );
  vi.mocked(getChildPocketMoney).mockRejectedValue(
    new ApiError(403, "Uang saku belum dibuka untuk sekolah ini"),
  );
  vi.mocked(childRides).mockRejectedValue(
    new ApiError(403, "Antar jemput belum dibuka untuk sekolah ini"),
  );
  vi.mocked(getChildCoop).mockRejectedValue(
    new ApiError(403, "Koperasi belum dibuka untuk sekolah ini"),
  );
  const noBoarding = new ApiError(403, "Layanan asrama belum dibuka untuk sekolah ini");
  vi.mocked(listChildPlans).mockRejectedValue(
    new ApiError(403, "Layanan inklusif belum dibuka untuk sekolah ini"),
  );
  vi.mocked(listChildCourses).mockRejectedValue(
    new ApiError(403, "Layanan kursus belum dibuka untuk sekolah ini"),
  );
  vi.mocked(getChildVocational).mockRejectedValue(
    new ApiError(403, "Layanan kejuruan belum dibuka untuk sekolah ini"),
  );
  vi.mocked(getChildBoarding).mockRejectedValue(noBoarding);
  vi.mocked(listChildHealthVisits).mockRejectedValue(noBoarding);
  vi.mocked(getChildSavings).mockResolvedValue(
    ok({ balance: 20_000, status: "active", items: [move("m2", 10_000, 20_000)], nextCursor: "n" }),
  );
  vi.mocked(getChildAttendance).mockResolvedValue(
    ok({
      hadir: 5,
      sakit: 0,
      izin: 0,
      alpa: 1,
      late: 1,
      unexplained: ["2027-01-04"],
      days: [
        day("2027-01-11", "hadir", true),
        ...[8, 7, 6, 5].map((n) => day(`2027-01-0${n}`, "hadir")),
        day("2027-01-04", "alpa"),
      ],
    }),
  );
  vi.mocked(listChildLeaveNotices).mockResolvedValue(ok(notices));
  vi.mocked(listChildReportCards).mockResolvedValue(ok({ items: [] }));
  vi.mocked(listChildAnnouncements).mockResolvedValue(
    ok({
      items: [
        {
          id: "a1",
          title: "Libur",
          body: "Senin libur.",
          publishedAt: "2027-01-10T02:00:00Z",
          opened: false,
        },
      ],
    }),
  );
  vi.mocked(listTeacherMessages).mockResolvedValue(ok(inbox));
  vi.mocked(markTeacherMessagesSeen).mockResolvedValue(done);
  vi.mocked(openChildAnnouncement).mockResolvedValue(done);
  Element.prototype.scrollIntoView = vi.fn<Element["scrollIntoView"]>();
});
afterEach(() => vi.resetAllMocks());

const open = (who = child) =>
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <ChildPage child={who} />
    </QueryClientProvider>,
  );
const part = (name: string) => within(screen.getByRole("region", { name }));

it("asks for every part of this child and never through the browser's cache", async () => {
  open();
  expect(await part("Tabungan").findByText("Setoran")).toBeVisible();
  const about = { cache: "no-store", headers: { "X-Child-ID": "c1" } };
  expect(getChildSavings).toHaveBeenCalledWith({ limit: 5 }, about);
  expect(listChildAnnouncements).toHaveBeenCalledWith({ limit: 5 }, about);
  expect(getChildAttendance).toHaveBeenCalledWith(about);
  expect(listChildReportCards).toHaveBeenCalledWith(about);
  expect(await part("Rapor").findByText("Belum ada rapor yang terbit.")).toBeVisible();
});

it("takes the guardian to this child's records without a dead link for missing bills", async () => {
  open();
  const index = within(await screen.findByRole("navigation", { name: child.fullName }));
  for (const [label, region] of [
    ["Saldo", "Tabungan"],
    ["Presensi", "Presensi"],
    ["Rapor", "Rapor"],
    ["Pesan", "Pesan"],
  ] as const) {
    const link = index.getByRole("link", { name: new RegExp(label) });
    const target = document.querySelector(link.getAttribute("href")!);
    expect(target).toContainElement(screen.getByRole("region", { name: region }));
    expect(target).toHaveAttribute("tabindex", "-1");
  }
  expect(index.queryByRole("link", { name: "Tagihan" })).toBeNull();
});

it("keeps the other parts when one fails and another is not used", async () => {
  vi.mocked(getChildAttendance).mockRejectedValue(
    new ApiError(403, "Presensi harian belum dibuka untuk sekolah ini"),
  );
  vi.mocked(listChildReportCards).mockRejectedValue(new ApiError(500, "x"));
  open();
  expect(await part("Presensi").findByText(/belum dibuka untuk sekolah ini/)).toBeVisible();
  expect(part("Presensi").queryByRole("alert")).toBeNull();
  expect(await part("Rapor").findByRole("button", { name: "Muat ulang" })).toBeVisible();
  expect(await part("Tabungan").findByText("Setoran")).toBeVisible();
  expect(await part("Pengumuman").findByText("Libur")).toBeVisible();
});

it("loads older savings below the newest and keeps them when the next page fails", async () => {
  open();
  const more = await part("Tabungan").findByRole("button", { name: "Tampilkan lagi" });
  vi.mocked(getChildSavings).mockRejectedValueOnce(new ApiError(500, "x"));
  fireEvent.click(more);
  expect(await part("Tabungan").findByRole("alert")).toBeVisible();
  expect(part("Tabungan").getByText("Setoran")).toBeVisible();
  vi.mocked(getChildSavings).mockResolvedValueOnce(
    ok({ balance: 20_000, status: "active", items: [move("m1", 10_000, 10_000)] }),
  );
  fireEvent.click(more);
  await waitFor(() => expect(part("Tabungan").getAllByText("Setoran")).toHaveLength(2));
  expect(getChildSavings).toHaveBeenLastCalledWith({ cursor: "n", limit: 20 }, expect.anything());
  expect(part("Tabungan").queryByRole("button")).toBeNull();
});

const emptyRoll = { hadir: 0, izin: 0, sakit: 0, late: 0, alpa: 0, unexplained: [], days: [] };

it("opens the diary before the teacher and the accounts, with no invented days", async () => {
  vi.mocked(getChildAttendance).mockResolvedValue(
    ok({
      ...emptyRoll,
      hadir: 1,
      alpa: 1,
      unexplained: ["2027-01-11"],
      days: [day("2027-01-11", "alpa"), day("2027-01-08", "hadir")],
    }),
  );
  open();
  const diary = part("Presensi");
  const days = await diary.findAllByRole("listitem");
  expect(days).toHaveLength(2);
  expect(days[0]).toHaveAccessibleName("Jumat, 8 Januari 2027, Hadir");
  expect(days[1]).toHaveAccessibleName("Senin, 11 Januari 2027, Tanpa keterangan");
  expect(await diary.findByRole("alert")).toContainElement(
    diary.getByRole("button", { name: "Kirim surat izin" }),
  );
  const teacher = await part("Pesan").findByText("Guru Contoh");
  const account = await part("Tabungan").findByText("Setoran");
  expect(days[1]?.compareDocumentPosition(teacher)).toBe(Node.DOCUMENT_POSITION_FOLLOWING);
  expect(teacher.compareDocumentPosition(account)).toBe(Node.DOCUMENT_POSITION_FOLLOWING);
});

it("names a single unexplained day once beside the letter action", async () => {
  const date = "2027-01-04";
  vi.mocked(getChildAttendance).mockResolvedValue(
    ok({ ...emptyRoll, alpa: 1, unexplained: [date], days: [day(date, "alpa")] }),
  );
  open();
  const diary = part("Presensi");
  const prompt = await diary.findByRole("alert");
  expect(prompt).toContainElement(await diary.findByRole("button", { name: "Kirim surat izin" }));
  expect(diary.getByRole("listitem")).toHaveTextContent(
    "Murid Contoh tercatat tanpa keterangan pada 4 Jan 2027.",
  );
  expect(diary.getAllByText(/4 Jan(uari)? 2027/)).toHaveLength(1);
});

it("keeps a sent letter in the diary without changing the mark or asking twice", async () => {
  vi.mocked(getChildAttendance).mockResolvedValue(
    ok({ ...emptyRoll, alpa: 1, days: [day("2027-01-04", "alpa")] }),
  );
  vi.mocked(listChildLeaveNotices).mockResolvedValue(
    ok({ ...notices, items: [{ ...notice, firstDay: "2027-01-03", lastDay: "2027-01-05" }] }),
  );
  open();
  const diary = part("Presensi");
  expect(await diary.findByText("Surat izin terkirim")).toBeVisible();
  expect(diary.getByRole("listitem")).toHaveTextContent("Alpa");
  expect(diary.queryByRole("button", { name: "Kirim surat izin" })).toBeNull();
  expect(diary.queryByText(notice.reason)).toBeNull();
});

it("keeps an empty diary beside the available records without making up a date", async () => {
  vi.mocked(getChildAttendance).mockResolvedValue(ok(emptyRoll));
  open();
  expect(await part("Presensi").findByText("Belum ada presensi yang dicatat.")).toBeVisible();
  expect(part("Presensi").queryByRole("listitem")).toBeNull();
  expect(await part("Pesan").findByText("Guru Contoh")).toBeVisible();
});

it("keeps the teacher available while the diary loads", async () => {
  vi.mocked(getChildAttendance).mockReturnValue(new Promise(() => {}));
  open();
  expect(await part("Pesan").findByText("Guru Contoh")).toBeVisible();
  expect(part("Presensi").getByRole("status", { name: "Memuat" })).toHaveAttribute(
    "aria-busy",
    "true",
  );
  expect(part("Presensi").queryByRole("alert")).toBeNull();
});

it("shows the newest days first and a late day as late, not absent", async () => {
  open();
  const attendance = part("Presensi");
  expect(await attendance.findByText("Telat")).toBeVisible();
  expect(attendance.getAllByRole("listitem")).toHaveLength(5);
  fireEvent.click(attendance.getByRole("button", { name: "Tampilkan lagi" }));
  expect(attendance.getAllByRole("listitem")[5]).toHaveTextContent("Alpa");
});

it("opens an announcement in full", async () => {
  open();
  fireEvent.click(await part("Pengumuman").findByRole("button", { name: /Libur/ }));
  expect(await screen.findByRole("dialog")).toHaveTextContent("Senin libur.");
});

it("marks an announcement as opened once the guardian reads it", async () => {
  open();
  const row = await part("Pengumuman").findByRole("button", { name: /Libur/ });
  expect(row).toHaveTextContent("Baru");
  expect(openChildAnnouncement).not.toHaveBeenCalled();
  fireEvent.click(row);
  await waitFor(() =>
    expect(openChildAnnouncement).toHaveBeenCalledExactlyOnceWith("a1", expect.anything()),
  );
});

it("opens the conversation, says when the teacher reads, and tells the server how far it was shown", async () => {
  open();
  const row = await part("Pesan").findByRole("button", { name: /Guru Contoh/ });
  expect(row).toHaveTextContent("Baru");
  expect(markTeacherMessagesSeen).not.toHaveBeenCalled();
  fireEvent.click(row);
  const sheet = within(await screen.findByRole("dialog"));
  expect(sheet.getByLabelText("Pesan baru")).toHaveAccessibleDescription(
    /Senin–Jumat, 07\.00–16\.00 WITA/,
  );
  expect(
    sheet.getAllByRole("listitem").map((item) => item.querySelector("p")?.textContent),
  ).toEqual(["Izin bertanya", "Silakan, Bu."]);
  await waitFor(() =>
    expect(markTeacherMessagesSeen).toHaveBeenCalledExactlyOnceWith(
      { until: "2027-01-08T03:00:00.123456Z" },
      expect.anything(),
    ),
  );
});

it("keeps the text and its key when sending gets no answer", async () => {
  open();
  fireEvent.click(await part("Pesan").findByRole("button", { name: /Guru Contoh/ }));
  const sheet = within(await screen.findByRole("dialog"));
  const field = sheet.getByLabelText("Pesan baru");
  fireEvent.change(field, { target: { value: "Anak saya sakit" } });
  vi.mocked(sendTeacherMessage).mockRejectedValueOnce(new TypeError("offline"));
  fireEvent.click(sheet.getByRole("button", { name: "Kirim" }));
  expect(await sheet.findByText("Belum ada konfirmasi. Coba lagi.")).toBeVisible();
  expect(field).toHaveValue("Anak saya sakit");
  vi.mocked(sendTeacherMessage).mockResolvedValueOnce({ ...ok(answer), status: 201 });
  fireEvent.click(sheet.getByRole("button", { name: "Kirim" }));
  await waitFor(() => expect(field).toHaveValue(""));
  const [first, second] = vi.mocked(sendTeacherMessage).mock.calls;
  expect(second).toEqual(first);
  expect(first?.[0]).toEqual({ body: "Anak saya sakit", conversation: inbox.conversation });
});

it("points to an unexplained absence and sends the reason for exactly that day", async () => {
  vi.mocked(createChildLeaveNotice).mockResolvedValue({ ...ok(notice), status: 201 });
  open();
  const alert = await screen.findByRole("alert");
  expect(alert).toHaveTextContent("Murid Contoh tercatat tanpa keterangan pada 4 Jan 2027.");
  fireEvent.click(await within(alert).findByRole("button", { name: "Kirim surat izin" }));
  const sheet = within(await screen.findByRole("dialog"));
  const send = sheet.getByRole("button", { name: "Kirim surat izin" });
  expect(send).toBeDisabled();
  fireEvent.change(sheet.getByLabelText("Alasan"), { target: { value: "Demam" } });
  fireEvent.click(send);
  await waitFor(() =>
    expect(createChildLeaveNotice).toHaveBeenCalledExactlyOnceWith(
      { kind: "sakit", firstDay: "2027-01-04", lastDay: "2027-01-04", reason: "Demam" },
      { headers: { "X-Child-ID": "c1", "Idempotency-Key": expect.any(String) } },
    ),
  );
  await waitFor(() => expect(getChildAttendance).toHaveBeenCalledTimes(2));
  expect(screen.queryByRole("dialog")).toBeNull();
});

it("keeps the reason on the screen when sending fails", async () => {
  vi.mocked(createChildLeaveNotice).mockRejectedValue(new ApiError(500, "x"));
  open();
  fireEvent.click(await part("Surat izin").findByRole("button", { name: "Kirim surat izin" }));
  const sheet = within(await screen.findByRole("dialog"));
  fireEvent.change(sheet.getByLabelText("Alasan"), { target: { value: "Demam" } });
  fireEvent.click(sheet.getByRole("button", { name: "Kirim surat izin" }));
  expect(await sheet.findByRole("alert")).toBeVisible();
  expect(sheet.getByLabelText("Alasan")).toHaveValue("Demam");
});

it("cancels a notice from its own sheet", async () => {
  vi.mocked(cancelChildLeaveNotice).mockResolvedValue(ok({ ...notice, cancelled: true }));
  open();
  fireEvent.click(await part("Surat izin").findByRole("button", { name: /Izin, 20–21 Jan 2027/ }));
  const sheet = within(await screen.findByRole("dialog"));
  expect(sheet.getByText("Acara keluarga")).toBeVisible();
  fireEvent.click(sheet.getByRole("button", { name: "Batalkan surat izin" }));
  await waitFor(() =>
    expect(cancelChildLeaveNotice).toHaveBeenCalledExactlyOnceWith("l1", expect.anything()),
  );
});

it("shows the absence without a button when the school takes no notices", async () => {
  vi.mocked(listChildLeaveNotices).mockRejectedValue(
    new ApiError(403, "Surat izin belum dibuka untuk sekolah ini"),
  );
  open();
  expect(await part("Surat izin").findByText(/belum dibuka/)).toBeVisible();
  expect(within(await screen.findByRole("alert")).queryByRole("button")).toBeNull();
});

it("shows a student their own record without money, messages or leave", async () => {
  open({ ...child, self: true });
  expect(await part("Presensi").findByText("Telat")).toBeVisible();
  expect(screen.queryByRole("navigation")).toBeNull();
  expect(part("Rapor")).toBeDefined();
  expect(part("Pengumuman")).toBeDefined();
  for (const name of ["Tabungan", "Pesan", "Surat izin", "Penjemputan", "Catatan harian"])
    expect(screen.queryByRole("region", { name })).toBeNull();
  expect(screen.queryByRole("alert")).toBeNull();
  expect(getChildSavings).not.toHaveBeenCalled();
  expect(listTeacherMessages).not.toHaveBeenCalled();
  expect(listChildLeaveNotices).not.toHaveBeenCalled();
  expect(getChildPickup).not.toHaveBeenCalled();
  expect(childRides).not.toHaveBeenCalled();
  expect(getChildOnward).not.toHaveBeenCalled();
});

it("leaves out the packs that the school of a child does not have", async () => {
  open();
  expect(await part("Presensi").findByText("Telat")).toBeVisible();
  await waitFor(() => expect(listChildDiary).toHaveBeenCalled());
  for (const name of [
    "Penjemputan",
    "Catatan harian",
    "Hafalan",
    "Asrama",
    "Pos kesehatan",
    "Rencana belajar",
    "Kursus dan kesetaraan",
  ])
    expect(screen.queryByRole("region", { name })).toBeNull();
});

const lesson = (id: string, on: string) => ({
  id,
  day: on,
  begins: "08:00",
  minutes: 90,
  mode: "face_to_face" as const,
  topic: "",
  place: "Ruang jahit",
});
const permit = {
  id: "p1",
  name: "Bibi Contoh",
  relationship: "relative" as const,
  firstDay: "2027-01-11",
  lastDay: "2027-01-11",
  givenBy: "guardian" as const,
};
const pickup = {
  today: "2027-01-11",
  permits: [permit],
  records: [
    {
      day: "2027-01-08",
      kind: "pickup" as const,
      recordedAt: "2027-01-08T03:30:00Z",
      collectorName: "Wali Contoh",
      relationship: "mother",
    },
  ],
};

it("shows who took the child home and lets a guardian name a collector for today", async () => {
  vi.mocked(getChildPickup).mockResolvedValue(ok(pickup));
  vi.mocked(createChildCollector).mockResolvedValue({ ...ok(permit), status: 201 });
  open();
  await screen.findByRole("region", { name: "Penjemputan" });
  const card = part("Penjemputan");
  expect(card.getByText("Dijemput Wali Contoh")).toBeVisible();
  expect(card.getByText("Izin dari wali lain")).toBeVisible();
  fireEvent.click(card.getByRole("button", { name: "Izinkan penjemput" }));
  const sheet = within(await screen.findByRole("dialog"));
  const send = sheet.getByRole("button", { name: "Izinkan penjemput" });
  fireEvent.change(sheet.getByLabelText("Nama penjemput"), { target: { value: "Bibi Contoh" } });
  fireEvent.click(send);
  expect(createChildCollector).not.toHaveBeenCalled();
  expect(sheet.getByText("Wajib diisi.")).toBeVisible();
  const relation = document.querySelector<HTMLSelectElement>('select[name="relationship"]');
  if (!relation) throw new Error("no relationship");
  fireEvent.change(relation, { target: { value: "relative" } });
  fireEvent.click(send);
  await waitFor(() =>
    expect(createChildCollector).toHaveBeenCalledExactlyOnceWith(
      {
        name: "Bibi Contoh",
        relationship: "relative",
        firstDay: "2027-01-11",
        lastDay: "2027-01-11",
      },
      { headers: { "X-Child-ID": "c1", "Idempotency-Key": expect.any(String) } },
    ),
  );
});

it("stops a permit after asking once", async () => {
  vi.mocked(getChildPickup).mockResolvedValue(ok(pickup));
  vi.mocked(withdrawChildCollector).mockResolvedValue(done);
  open();
  fireEvent.click(await screen.findByRole("button", { name: "Hentikan izin" }));
  const ask = within(await screen.findByRole("alertdialog"));
  expect(ask.getByText("Mulai sekarang Bibi Contoh tidak boleh lagi menjemput.")).toBeVisible();
  fireEvent.click(ask.getByRole("button", { name: "Hentikan izin" }));
  await waitFor(() =>
    expect(withdrawChildCollector).toHaveBeenCalledExactlyOnceWith("p1", expect.anything()),
  );
});

it("opens a day with what the teacher wrote about the child", async () => {
  vi.mocked(listChildDiary).mockResolvedValue(
    ok({
      items: [
        {
          day: "2027-01-11",
          activity: "Melukis daun",
          note: "Berani maju",
          meal: "some" as const,
          updatedAt: "2027-01-11T05:00:00Z",
        },
      ],
    }),
  );
  open();
  fireEvent.click(await screen.findByRole("button", { name: /Senin, 11 Januari 2027/ }));
  const sheet = within(await screen.findByRole("dialog"));
  expect(sheet.getByText("Berani maju")).toBeVisible();
  expect(sheet.getByText("Sebagian")).toBeVisible();
  expect(sheet.getByText("Melukis daun")).toBeVisible();
});

it("lets a pupil read an announcement without sending a guardian receipt", async () => {
  open({ ...child, self: true });
  const row = await part("Pengumuman").findByRole("button", { name: /Libur/ });
  expect(row).not.toHaveTextContent("Baru");
  fireEvent.click(row);
  expect(await screen.findByRole("dialog")).toHaveTextContent("Senin libur.");
  expect(openChildAnnouncement).not.toHaveBeenCalled();
});

it("shows how far the child is and what the teacher heard", async () => {
  const heard = { heardOn: "2027-01-08", recordedAt: "2027-01-08T01:00:00Z", note: "" };
  vi.mocked(getChildTahfizh).mockResolvedValue(
    ok({
      verses: 575,
      completeJuz: 1,
      goal: {
        learn: { first: { surah: 67, ayah: 1 }, last: { surah: 68, ayah: 52 } },
        read: { bookId: "b1", page: 40 },
        by: "2027-06-20",
        known: 11,
        size: 82,
      },
      books: [{ id: "b1", name: "Jilid 3", pages: 40, archived: false }],
      lastRead: {
        heardOn: "2027-01-08",
        kind: "reading",
        fluency: "fluent",
        pages: { bookId: "b1", first: 21, last: 22 },
        note: "",
      },
      readOn: { page: { bookId: "b1", page: 23 }, testDue: false },
      juz: Array.from({ length: 30 }, (_, i) => ({
        juz: i + 1,
        first: { surah: 78, ayah: 1 },
        last: { surah: 114, ayah: 6 },
        memorised: i === 29 ? 564 : 0,
        size: 564,
      })),
      deposits: [
        {
          ...heard,
          id: "d1",
          kind: "new",
          fluency: "hesitant",
          verses: { first: { surah: 67, ayah: 1 }, last: { surah: 67, ayah: 11 } },
        },
      ],
      exams: [
        {
          id: "e1",
          juz: { first: 30, last: 30 },
          heldOn: "2027-01-07",
          mark: 92,
          passed: true,
          note: "",
        },
      ],
      today: "2027-01-11",
    }),
  );
  open();
  await screen.findByRole("region", { name: "Al-Qur’an" });
  const card = part("Al-Qur’an");
  expect(card.getByText("Al-Mulk 1–11")).toBeVisible();
  expect(card.getByText("Hafalan baru, kurang lancar, Jumat, 8 Jan 2027")).toBeVisible();
  expect(card.getByText("Selesai: 30")).toBeVisible();
  expect(card.getByText(/Al-Mulk – Al-Qalam, 13%.*20 Juni 2027/)).toBeVisible();
  expect(card.getByText(/Jilid 3, hal. 40.*20 Juni 2027/)).toBeVisible();
  expect(card.getByText("Jilid 3, hal. 23")).toBeVisible();
  expect(card.getByText(/^Lulus, nilai 92/)).toBeVisible();
});

const stayLeave: ChildLeave = {
  id: "s1",
  kind: "home",
  reason: "Acara keluarga",
  begins: "2027-01-12",
  dueAt: "2027-01-13T10:00:00Z",
  company: "named",
  companionName: "Paman Contoh",
  companionRelationship: "relative",
  state: "asked",
  late: false,
  note: "",
  askedAt: "2027-01-11T01:00:00Z",
  askedBy: "you",
};

it("shows a boarder's room, asks for leave and takes it back", async () => {
  vi.mocked(getChildBoarding).mockResolvedValue(
    ok({ bed: { dormitory: "Asrama Abu Bakar", room: "Kamar 2" }, holidays: [] }),
  );
  vi.mocked(listChildLeaves).mockResolvedValue(ok({ items: [stayLeave], today: "2027-01-11" }));
  vi.mocked(cancelChildLeave).mockResolvedValue(done);
  open();
  expect(await screen.findByText("Asrama Abu Bakar, Kamar 2")).toBeVisible();
  fireEvent.click(await part("Asrama").findByRole("button", { name: /Pulang ke rumah/ }));
  const sheet = within(await screen.findByRole("dialog"));
  expect(sheet.getByText("Pergi bersama Paman Contoh (Kerabat)")).toBeVisible();
  fireEvent.click(sheet.getByRole("button", { name: "Batalkan izin" }));
  const ask = within(await screen.findByRole("alertdialog"));
  fireEvent.click(ask.getByRole("button", { name: "Batalkan izin" }));
  await waitFor(() => expect(cancelChildLeave).toHaveBeenCalledWith("s1", expect.anything()));
});

const holiday = {
  id: "h1",
  name: "Libur Ramadan",
  message: "Jemput di gerbang timur.",
  from: "2027-02-06T01:00:00Z",
  dueAt: "2027-02-20T10:00:00Z",
};

it("lets a guardian say who fetches the child for a holiday", async () => {
  vi.mocked(getChildBoarding).mockResolvedValue(
    ok({ bed: { dormitory: "Asrama Abu Bakar", room: "Kamar 2" }, holidays: [holiday] }),
  );
  const fetched: ChildLeave = { ...stayLeave, id: "s2", kind: "holiday", holidayId: "h1" };
  vi.mocked(listChildLeaves).mockResolvedValue(
    ok({ items: [fetched, { ...fetched, id: "s3", state: "cancelled" }], today: "2027-01-11" }),
  );
  vi.mocked(setChildPickup).mockResolvedValue(done);
  open();
  const card = await screen.findByRole("region", { name: "Libur bersama" });
  expect(within(card).getByText("Jemput di gerbang timur.")).toBeVisible();
  expect(within(card).getByText("Dijemput Paman Contoh (Kerabat)")).toBeVisible();
  // The replaced pickup and the running one are told with the holiday, not as leaves of their own.
  expect(part("Asrama").getByText("Belum ada izin keluar dalam 90 hari terakhir.")).toBeVisible();
  fireEvent.click(within(card).getByRole("button", { name: "Ubah penjemput" }));
  const dialog = within(await screen.findByRole("dialog"));
  fireEvent.click(dialog.getByRole("radio", { name: "Sendiri atau rombongan" }));
  fireEvent.click(dialog.getByRole("button", { name: "Simpan penjemput" }));
  await waitFor(() =>
    expect(setChildPickup).toHaveBeenCalledWith(
      "h1",
      { company: "alone", companionName: "", companionRelationship: "" },
      expect.anything(),
    ),
  );
});

it("shows a student their room and nothing about leave or health", async () => {
  vi.mocked(getChildBoarding).mockResolvedValue(
    ok({ bed: { dormitory: "Asrama Abu Bakar", room: "Kamar 2" }, holidays: [holiday] }),
  );
  open({ ...child, self: true });
  expect(await screen.findByText("Asrama Abu Bakar, Kamar 2")).toBeVisible();
  expect(screen.getByText("Libur Ramadan")).toBeVisible();
  expect(screen.queryByRole("button", { name: "Atur penjemput" })).toBeNull();
  expect(listChildLeaves).not.toHaveBeenCalled();
  expect(listChildHealthVisits).not.toHaveBeenCalled();
  expect(listChildPlans).not.toHaveBeenCalled();
});

it("shows what the health post did", async () => {
  vi.mocked(listChildHealthVisits).mockResolvedValue(
    ok({
      items: [
        {
          id: "v1",
          visitedAt: "2027-01-10T01:00:00Z",
          complaint: "Pusing",
          care: "Istirahat di kamar",
          medicine: "",
          outcome: "rest" as const,
          restUntil: "2027-01-12",
          facility: "",
        },
      ],
    }),
  );
  open();
  expect(await screen.findByText("Pusing")).toBeVisible();
  expect(part("Pos kesehatan").getByText("Istirahat sampai 12 Jan 2027")).toBeVisible();
});

/** Opens the shared plan, asks to talk first and sends the note. */
async function talkFirst() {
  vi.mocked(listChildPlans).mockResolvedValue(
    ok({
      today: "2027-01-11",
      items: [
        {
          id: "p1",
          version: 5,
          state: "shared" as const,
          assessedOn: "2027-01-04",
          strengths: "Lancar berhitung",
          barriers: "Huruf kecil sulit terbaca",
          needs: "Teks besar",
          begins: "2027-01-11",
          review: "2027-06-11",
          goals: [{ id: "g1", aim: "Membaca satu paragraf", steps: "", measure: "" }],
          accommodations: [{ kind: "time" as const, detail: "Tambah 15 menit" }],
          endReason: "",
          reviewDue: false,
          progress: [],
        },
      ],
    }),
  );
  open();
  expect(await screen.findByText("Menunggu Anda")).toBeVisible();
  fireEvent.click(part("Rencana belajar").getByRole("button", { name: /Membaca satu paragraf/ }));
  const sheet = within(await screen.findByRole("dialog"));
  expect(sheet.getByText("Tambah 15 menit")).toBeVisible();
  fireEvent.click(sheet.getByRole("button", { name: "Bicarakan dulu" }));
  const note = await screen.findByRole("textbox", { name: /Yang ingin dibicarakan/ });
  fireEvent.change(note, { target: { value: "Boleh pakai kacamata?" } });
  fireEvent.click(screen.getByRole("button", { name: "Kirim" }));
  await waitFor(() =>
    expect(answerChildPlan).toHaveBeenCalledWith(
      "p1",
      { version: 5, agreed: false, note: "Boleh pakai kacamata?" },
      expect.anything(),
    ),
  );
  return note;
}

it("sends a plan back with what the guardian wants to talk about", async () => {
  vi.mocked(answerChildPlan).mockResolvedValue(done);
  const note = await talkFirst();
  await waitFor(() => expect(note).not.toBeInTheDocument());
});

it("keeps the note and reads again when the plan changed after the guardian read it", async () => {
  vi.mocked(answerChildPlan).mockRejectedValue(
    new ApiError(409, "Rencana berubah", undefined, "https://cendekia.app/problems/plan-moved-on"),
  );
  const note = await talkFirst();
  expect(
    await screen.findByText("Rencana sudah berubah. Buka lagi dan baca versi terbaru."),
  ).toBeVisible();
  expect(note).toHaveValue("Boleh pakai kacamata?");
  await waitFor(() => expect(listChildPlans).toHaveBeenCalledTimes(2));
});

it("shows a learner the next session, attendance, scores and the certificate of a course", async () => {
  vi.mocked(listChildCourses).mockResolvedValue(
    ok({
      today: "2027-01-11",
      items: [
        {
          id: "k1",
          cohortName: "Menjahit pagi",
          programmeName: "Menjahit Dasar",
          kind: "skill" as const,
          pass: 70,
          share: 80,
          joined: "2027-01-04",
          progress: { held: 1, attended: 1 },
          materials: [{ name: "Membuat pola", score: 85 }, { name: "Menjahit rok" }],
          sessions: [
            { ...lesson("t1", "2027-01-04"), status: "present" as const },
            lesson("t2", "2027-01-18"),
          ],
        },
      ],
    }),
  );
  open({ ...child, self: true });
  await screen.findByRole("region", { name: "Kursus dan kesetaraan" });
  const row = part("Kursus dan kesetaraan").getByRole("button", { name: /Menjahit Dasar/ });
  expect(row).toHaveTextContent("Berikutnya Senin, 18 Jan 2027, 08.00–09.30");
  fireEvent.click(row);
  const sheet = await screen.findByRole("dialog");
  expect(sheet).toHaveTextContent("1 dari 1 sesi");
  expect(sheet).toHaveTextContent("Membuat pola85");
  expect(within(sheet).getByRole("region", { name: "Sesi berikutnya" })).toHaveTextContent(
    "18 Jan",
  );
  expect(sheet).not.toHaveTextContent("Bersertifikat");
  expect(sheet).not.toHaveTextContent("uji kesetaraan");
});

const internship = {
  id: "p1",
  partner: "Bengkel Contoh",
  address: "Jalan Contoh 1",
  contact: "",
  mentor: "Joko",
  supervisor: "Guru Contoh",
  starts: "2027-01-04",
  ends: "2027-03-31",
  mode: "onsite" as const,
  followed: [],
  journal: [
    { day: "2027-01-08", status: "sick" as const, text: "Demam", version: 3, read: false },
    { day: "2027-01-07", status: "present" as const, text: "Servis", version: 1, read: true },
  ],
  writable: ["2027-01-11", "2027-01-08"],
};
const vocational = {
  today: "2027-01-11",
  internships: [internship],
  tests: [],
  vacancies: [],
};

it("lets a pupil write today's journal", async () => {
  vi.mocked(getChildVocational).mockResolvedValue(ok(vocational));
  vi.mocked(writeJournalEntry).mockResolvedValue(done);
  open({ ...child, self: true });
  await screen.findByRole("region", { name: "PKL dan uji kompetensi" });
  fireEvent.click(part("PKL dan uji kompetensi").getByRole("button", { name: "Isi jurnal" }));
  const sheet = within(await screen.findByRole("dialog"));
  fireEvent.change(sheet.getByLabelText("Kegiatan hari itu"), { target: { value: " Ganti oli " } });
  fireEvent.click(sheet.getByRole("button", { name: "Simpan jurnal" }));
  await waitFor(() =>
    expect(writeJournalEntry).toHaveBeenCalledWith(
      "2027-01-11",
      { status: "present", text: "Ganti oli" },
      { headers: { "X-Child-ID": "c1", "If-Match": '"0"' } },
    ),
  );
});

it("keeps the journal open until the saved day is back, so the next change starts from it", async () => {
  const today = { ...internship, writable: ["2027-01-11"], journal: [] };
  const entry = { day: "2027-01-11", status: "present" as const, text: "Ganti oli", version: 1 };
  let arrive: (() => void) | undefined;
  vi.mocked(getChildVocational)
    .mockResolvedValueOnce(ok({ ...vocational, internships: [today] }))
    .mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          arrive = () =>
            resolve(
              ok({
                ...vocational,
                internships: [{ ...today, journal: [{ ...entry, read: false }] }],
              }),
            );
        }),
    );
  vi.mocked(writeJournalEntry).mockResolvedValue(done);
  open({ ...child, self: true });
  fireEvent.click(await screen.findByRole("button", { name: "Isi jurnal" }));
  fireEvent.change(await screen.findByLabelText("Kegiatan hari itu"), {
    target: { value: "Ganti oli" },
  });
  fireEvent.click(screen.getByRole("button", { name: "Simpan jurnal" }));
  await waitFor(() => expect(arrive).toBeDefined());
  expect(screen.getByRole("dialog")).toBeInTheDocument();
  arrive?.();
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  fireEvent.click(screen.getByRole("button", { name: "Isi jurnal" }));
  expect(await screen.findByLabelText("Kegiatan hari itu")).toHaveValue("Ganti oli");
});

it("opens an earlier day with what the pupil wrote, and saves over that version", async () => {
  vi.mocked(getChildVocational).mockResolvedValue(
    ok({ ...vocational, internships: [{ ...internship, writable: ["2027-01-08"] }] }),
  );
  vi.mocked(writeJournalEntry).mockResolvedValue(done);
  open({ ...child, self: true });
  fireEvent.click(await screen.findByRole("button", { name: "Isi jurnal" }));
  const sheet = within(await screen.findByRole("dialog"));
  const why = sheet.getByLabelText("Alasan tidak masuk");
  expect(why).toHaveValue("Demam");
  fireEvent.change(why, { target: { value: "Demam tinggi" } });
  fireEvent.click(sheet.getByRole("button", { name: "Simpan jurnal" }));
  await waitFor(() =>
    expect(writeJournalEntry).toHaveBeenCalledWith(
      "2027-01-08",
      { status: "sick", text: "Demam tinggi" },
      { headers: { "X-Child-ID": "c1", "If-Match": '"3"' } },
    ),
  );
});

it("shows a guardian the journal without a way to write it", async () => {
  vi.mocked(getChildVocational).mockResolvedValue(
    ok({ ...vocational, internships: [{ ...internship, writable: [] }] }),
  );
  open(child);
  await screen.findByRole("region", { name: "PKL dan uji kompetensi" });
  const card = part("PKL dan uji kompetensi");
  expect(card.queryByRole("button", { name: "Isi jurnal" })).toBeNull();
  fireEvent.click(card.getByRole("button", { name: /Bengkel Contoh/ }));
  const sheet = await screen.findByRole("dialog");
  expect(sheet).toHaveTextContent("Demam");
  expect(sheet).toHaveTextContent("Sudah dibaca guru");
});

const task = {
  id: "t1",
  title: "Latihan pecahan",
  topic: "Pecahan",
  instructions: "Kerjakan nomor 1.",
  subjectName: "Matematika",
  givenOn: "2027-01-10",
  dueOn: "2027-01-12",
  scored: true,
  onScreen: true,
  open: true,
};
const exam = {
  id: "e1",
  title: "Ulangan pecahan",
  subjectName: "Matematika",
  instructions: "",
  state: "open" as const,
  minutes: 60,
  questions: 4,
  secondsLeft: 0,
  opensAt: "2027-01-11T00:30:00Z",
  closesAt: "2027-01-11T01:45:00Z",
  guard: "none" as const,
  held: false,
};

it("lets a student hand in a task and puts the exam they can start before past ones", async () => {
  vi.mocked(listChildAssignments).mockResolvedValue(ok({ items: [task] }));
  vi.mocked(listStudentExams).mockResolvedValue(
    ok({ items: [{ ...exam, id: "e0", title: "Lama", state: "finished", mark: 80 }, exam] }),
  );
  vi.mocked(handInAssignment).mockResolvedValue(ok(task));
  open({ ...child, self: true });
  await screen.findByRole("region", { name: "Ujian" });
  const links = part("Ujian").getAllByRole("link");
  expect(links.map((link) => link.getAttribute("href"))).toEqual(["/exams/e1", "/exams/e0"]);
  fireEvent.click(await part("Tugas").findByRole("button", { name: /Latihan pecahan/ }));
  const dialog = within(await screen.findByRole("dialog"));
  fireEvent.change(dialog.getByRole("textbox", { name: "Jawaban" }), {
    target: { value: "Setengah" },
  });
  fireEvent.click(dialog.getByRole("button", { name: "Kumpulkan" }));
  await waitFor(() =>
    expect(handInAssignment).toHaveBeenCalledExactlyOnceWith(
      "t1",
      { text: "Setengah" },
      expect.anything(),
    ),
  );
});

it("lets a guardian read a task but not hand it in, and shows them no exam", async () => {
  vi.mocked(listChildAssignments).mockResolvedValue(ok({ items: [task] }));
  open();
  await screen.findByRole("region", { name: "Tugas" });
  fireEvent.click(part("Tugas").getByRole("button", { name: /Latihan pecahan/ }));
  const sheet = within(await screen.findByRole("dialog"));
  expect(sheet.getByText("Kerjakan nomor 1.")).toBeVisible();
  expect(sheet.queryByRole("textbox")).toBeNull();
  expect(listStudentExams).not.toHaveBeenCalled();
});

it("shows the pocket money of the child and sets a limit for a day", async () => {
  const bought = {
    id: "b1",
    kind: "sale" as const,
    amount: 15_000,
    corrected: false,
    day: "2027-01-11",
    late: true,
    lines: [{ name: "Roti isi", price: 5000, quantity: 3, learning: false }],
    note: "",
    recordedAt: "2027-01-11T03:00:00Z",
    stallName: "Kantin Contoh",
  };
  vi.mocked(getChildPocketMoney).mockResolvedValue(
    ok({ balance: 85_000, spentToday: 15_000, schoolLimit: 20_000, movements: [bought] }),
  );
  vi.mocked(setChildLimit).mockResolvedValue(done);
  open();
  await screen.findByRole("region", { name: "Uang saku" });
  const card = part("Uang saku");
  expect(await card.findByText("Rp 85.000")).toBeVisible();
  expect(card.getByText("Terkirim belakangan")).toBeVisible();
  fireEvent.click(card.getByRole("button", { name: "Atur batas jajan" }));
  const form = within(screen.getByRole("dialog"));
  fireEvent.click(form.getByRole("radio", { name: "Tidak boleh jajan" }));
  fireEvent.click(form.getByRole("button", { name: "Simpan batas" }));
  await waitFor(() =>
    expect(setChildLimit).toHaveBeenCalledWith(
      { dailyLimit: 0 },
      { cache: "no-store", headers: { "X-Child-ID": "c1" } },
    ),
  );
});

const size = (id: string, label: string, inStock: boolean) => ({
  id,
  label,
  price: 80_000,
  inStock,
});

it("orders a uniform at the cooperative and says that it may be bought anywhere", async () => {
  vi.mocked(getChildCoop).mockResolvedValue(
    ok({
      movements: [],
      orders: [
        {
          id: "o1",
          state: "ready",
          reason: "",
          orderedAt: "2027-01-10T02:00:00Z",
          lines: [{ name: "Topi", price: 20_000, quantity: 2 }],
        },
      ],
      products: [
        {
          id: "p1",
          name: "Batik",
          kind: "uniform",
          about: "",
          variants: [size("s", "S", true), size("m", "M", false)],
        },
      ],
    }),
  );
  vi.mocked(orderForChild).mockResolvedValue(ok({ id: "o2" }));
  open();
  await screen.findByRole("region", { name: "Koperasi" });
  const card = part("Koperasi");
  expect(card.getByRole("button", { name: /Topi × 2/ })).toHaveTextContent("Siap diambil");
  fireEvent.click(card.getByRole("button", { name: "Pesan barang" }));
  const form = within(screen.getByRole("dialog"));
  expect(form.getByText(/boleh dibeli di mana saja/)).toBeVisible();
  const wide = form.getByRole("textbox", { name: "Batik M" });
  fireEvent.change(wide, { target: { value: "2" } });
  fireEvent.click(form.getByRole("button", { name: "Pesan Rp 160.000" }));
  await waitFor(() =>
    expect(orderForChild).toHaveBeenCalledWith(
      { items: [{ variantId: "m", quantity: 2 }] },
      { headers: { "X-Child-ID": "c1", "Idempotency-Key": expect.any(String) } },
    ),
  );
});

it("shows the level a child reached per criterion of a published column", async () => {
  vi.mocked(listChildRubricResults).mockResolvedValue(
    ok({
      items: [
        {
          assessmentId: "c1",
          title: "Proyek taman",
          subject: "Matematika",
          schoolYear: "2026/2027",
          semester: 1,
          label: "",
          criteria: [
            { criterion: "Ketepatan", level: "Sangat baik", description: "", points: 50, most: 50 },
          ],
        },
      ],
    }),
  );
  open();
  const card = await screen.findByRole("region", { name: "Penilaian rubrik" });
  fireEvent.click(within(card).getByRole("button", { name: /Proyek taman/ }));
  const sheet = within(await screen.findByRole("dialog"));
  expect(sheet.getByText("Sangat baik")).toBeVisible();
  expect(sheet.getByText("50 dari 50")).toBeVisible();
});
