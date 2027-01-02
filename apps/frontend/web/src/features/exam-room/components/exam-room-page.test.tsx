import {
  type finishStudentExam,
  listStudentExams,
  openStudentExamFile,
  reportStudentPresence,
  saveStudentAnswer,
  startStudentExam,
  type StudentExam,
  type StudentExamPresence,
  type StudentExamQuestion,
} from "@cendekia/api-client/exam";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import type { ReactNode } from "react";
import { beforeEach, expect, it, vi } from "vitest";

import { toBase64 } from "~/lib/bytes";
import { readExamDraft } from "~/lib/exam-drafts";

import { ExamRoomPage } from "./exam-room-page";

vi.mock("@tanstack/react-router", () => ({
  Link: ({ children }: { children: ReactNode }) => <a href="/my-children">{children}</a>,
}));
vi.mock("@cendekia/api-client/access", () => ({
  listMyChildren: () =>
    Promise.resolve({
      status: 200,
      data: { items: [{ id: "c1", fullName: "Alya Putri", className: "4B", self: true }] },
    }),
}));
vi.mock("@cendekia/api-client/exam", () => ({
  finishStudentExam: vi.fn<typeof finishStudentExam>(),
  openStudentExamFile: vi.fn<typeof openStudentExamFile>(),
  listStudentExams: vi.fn<typeof listStudentExams>(),
  reportStudentPresence: vi.fn<typeof reportStudentPresence>(),
  saveStudentAnswer: vi.fn<typeof saveStudentAnswer>(),
  startStudentExam: vi.fn<typeof startStudentExam>(),
}));

const first = "0198c5f0-0000-7000-8000-000000000001";
const second = "0198c5f0-0000-7000-8000-000000000002";
const exam: StudentExam = {
  id: "e1",
  title: "Ulangan pecahan",
  subjectName: "Matematika",
  instructions: "",
  state: "open",
  minutes: 60,
  questions: 2,
  secondsLeft: 3600,
  opensAt: "2027-01-11T00:30:00Z",
  closesAt: "2027-01-11T01:45:00Z",
  guard: "focus",
  held: false,
};
const base = { points: 1, matches: [], answer: "", passage: "" };
const questions: StudentExamQuestion[] = [
  {
    ...base,
    id: first,
    kind: "choice",
    passage: "Ani punya dua kue. Budi punya satu.",
    text: "Berapa kue Ani?",
    options: [
      { letter: "C", text: "Dua" },
      { letter: "A", text: "Satu" },
    ],
  },
  { ...base, id: second, kind: "essay", text: "Jelaskan.", options: [] },
];
const ok = <T,>(data: T) => ({ status: 200 as const, data, headers: new Headers() });
const says = (standing: StudentExamPresence["standing"], leaves = 0) =>
  vi.mocked(reportStudentPresence).mockResolvedValue(ok({ standing, leaves, secondsLeft: 3600 }));
const kinds = () =>
  vi
    .mocked(reportStudentPresence)
    .mock.calls.flatMap(([, { events }]) => events.map((e) => e.kind));

/** Seals the questions as the server does (exam/internal/domain/device.go). */
async function sealFor(page: string, content: string) {
  const agree = { name: "ECDH", namedCurve: "P-256" };
  const raw = Uint8Array.from(atob(page), (sign) => sign.charCodeAt(0));
  const mine = await crypto.subtle.generateKey(agree, true, ["deriveBits"]);
  const theirs = await crypto.subtle.importKey("raw", raw, agree, false, []);
  const shared = await crypto.subtle.deriveBits(
    { name: "ECDH", public: theirs },
    mine.privateKey,
    256,
  );
  const text = new TextEncoder();
  const key = await crypto.subtle.deriveKey(
    {
      name: "HKDF",
      hash: "SHA-256",
      salt: new Uint8Array(32),
      info: text.encode("cendekia-exam-seal-1"),
    },
    await crypto.subtle.importKey("raw", shared, "HKDF", false, ["deriveKey"]),
    { name: "AES-GCM", length: 256 },
    false,
    ["encrypt"],
  );
  const iv = crypto.getRandomValues(new Uint8Array(12));
  const data = await crypto.subtle.encrypt(
    { name: "AES-GCM", iv, additionalData: text.encode("e1") },
    key,
    text.encode(content),
  );
  return {
    key: toBase64(await crypto.subtle.exportKey("raw", mine.publicKey)),
    data: toBase64(iv) + toBase64(data),
  };
}

async function enter(guard: StudentExam["guard"] = "focus", asked = questions) {
  const running = { ...exam, guard, state: "running" as const };
  vi.mocked(listStudentExams).mockResolvedValue(ok({ items: [{ ...exam, guard }] }));
  vi.mocked(startStudentExam).mockImplementation(async (_, { seal }) =>
    ok({
      exam: running,
      sealed: await sealFor(seal, JSON.stringify({ questions: asked, trace: 7 })),
    }),
  );
  render(
    <QueryClientProvider client={new QueryClient()}>
      <ExamRoomPage child="c1" id="e1" />
    </QueryClientProvider>,
  );
  fireEvent.change(await screen.findByLabelText("Kode ujian"), { target: { value: "abc 234" } });
  vi.mocked(listStudentExams).mockResolvedValue(ok({ items: [running] }));
  fireEvent.click(screen.getByRole("button", { name: "Mulai ujian" }));
  await screen.findByText("Soal 1 dari 2");
}
const press = (name: string | RegExp) => fireEvent.click(screen.getByRole("button", { name }));

const hasFocus = vi.spyOn(document, "hasFocus");

beforeEach(() => {
  localStorage.clear();
  sessionStorage.clear();
  vi.clearAllMocks();
  hasFocus.mockReturnValue(true);
  vi.mocked(saveStudentAnswer).mockResolvedValue({
    status: 204,
    data: undefined,
    headers: new Headers(),
  });
  says("working");
});

const bytes = (text: string) => Uint8Array.from(atob(text), (sign) => sign.charCodeAt(0));
const openRoom = () =>
  render(
    <QueryClientProvider client={new QueryClient()}>
      <ExamRoomPage child="c1" id="e1" />
    </QueryClientProvider>,
  );

it("picks by the letter on the screen, and sends the letter of the paper, signed by this tab", async () => {
  await enter();
  fireEvent.keyDown(screen.getByRole("radio", { name: /Dua/ }), { key: "a" });
  await waitFor(() => expect(saveStudentAnswer).toHaveBeenCalled());
  const [sent] = vi.mocked(saveStudentAnswer).mock.calls;
  if (!sent) throw new Error("nothing sent");
  const [, question, { answer, key, signature }] = sent;
  expect([question, answer]).toEqual([first, "C"]);
  expect(key).toBe(vi.mocked(startStudentExam).mock.calls[0]?.[1].key);
  const tab = await crypto.subtle.importKey(
    "raw",
    bytes(key),
    { name: "ECDSA", namedCurve: "P-256" },
    false,
    ["verify"],
  );
  const signed = new TextEncoder().encode(`cendekia-exam-1\nanswer\ne1\n${first}\nC`);
  expect(
    await crypto.subtle.verify({ name: "ECDSA", hash: "SHA-256" }, tab, bytes(signature), signed),
  ).toBe(true);
});

it("crosses out an option and marks a sentence without answering", async () => {
  await enter();
  press("Coret pilihan");
  press("Coret pilihan B");
  expect(screen.getByRole("button", { name: "Batalkan coretan B" })).toBeVisible();
  press("Tandai");
  press("Budi punya satu.");
  expect(screen.getByRole("button", { name: "Budi punya satu." })).toHaveAttribute(
    "aria-pressed",
    "true",
  );
  expect(saveStudentAnswer).not.toHaveBeenCalled();
  expect(await readExamDraft("c1", "e1")).toMatchObject({ struck: { [first]: "A" } });
});

it("looks back at every number before handing in", async () => {
  await enter();
  fireEvent.click(screen.getByRole("radio", { name: /Dua/ }));
  press("Berikutnya");
  expect(screen.queryByRole("button", { name: "Kumpulkan" })).toBeNull();
  press("Periksa jawaban");
  expect(screen.getByText(/1 soal belum lengkap/)).toBeVisible();
  press("Kumpulkan");
  expect(await screen.findByRole("alertdialog")).toHaveTextContent("nomor 2");
});

it("covers a guarded exam while another window is in front, and tells the server", async () => {
  await enter();
  hasFocus.mockReturnValue(false);
  fireEvent.blur(window);
  expect(screen.getByText("Soal ditutup sementara")).toBeVisible();
  expect(screen.queryByText("Berapa kue Ani?")).toBeNull();
  await waitFor(() => expect(kinds()).toContain("windowed"), { timeout: 2000 });
  hasFocus.mockReturnValue(true);
  fireEvent.focus(window);
  expect(screen.getByText("Berapa kue Ani?")).toBeVisible();
});

it("shows a locked exam instead of its questions", async () => {
  says("held", 3);
  await enter();
  expect(await screen.findByText("Ujian terkunci.")).toBeVisible();
  expect(screen.queryByText("Berapa kue Ani?")).toBeNull();
});

it("refuses text from elsewhere, but lets a student move their own", async () => {
  await enter();
  press("Berikutnya");
  const field = screen.getByRole("textbox", { name: "Jawaban" });
  const paste = (text: string) =>
    fireEvent.paste(field, { clipboardData: { getData: () => text } });
  expect(paste("Dari tempat lain")).toBe(false);
  await waitFor(() => expect(kinds()).toContain("pasted"));
  vi.spyOn(window, "getSelection").mockReturnValue({ toString: () => "Milikku" } as Selection);
  fireEvent.copy(field);
  expect(paste("Milikku")).toBe(true);
});

it("only counts departures where the exam is not guarded", async () => {
  await enter("none");
  hasFocus.mockReturnValue(false);
  fireEvent.blur(window);
  expect(screen.getByText("Berapa kue Ani?")).toBeVisible();
  expect(kinds()).toEqual([]);
});

it("starts a locked exam only in the locked browser, with its proof", async () => {
  const locked = { ...exam, guard: "locked" as const };
  vi.mocked(listStudentExams).mockResolvedValue(ok({ items: [locked] }));
  const elsewhere = openRoom();
  expect(await screen.findByText("Buka ujian ini di Safe Exam Browser.")).toBeVisible();
  expect(screen.queryByLabelText("Kode ujian")).toBeNull();
  elsewhere.unmount();

  vi.stubGlobal("SafeExamBrowser", { security: { configKey: "abc123" } });
  openRoom();
  fireEvent.change(await screen.findByLabelText("Kode ujian"), { target: { value: "ABC234" } });
  press("Mulai ujian");
  await waitFor(() =>
    expect(startStudentExam).toHaveBeenCalledWith(
      "e1",
      expect.objectContaining({ proof: "abc123", code: "ABC234" }),
      expect.anything(),
    ),
  );
  vi.unstubAllGlobals();
});

it("shows Arabic, a formula and a picture as a pupil reads them", async ({ onTestFinished }) => {
  const create = vi.spyOn(URL, "createObjectURL").mockReturnValue("blob:exam-picture");
  onTestFinished(() => create.mockRestore());
  vi.mocked(openStudentExamFile).mockImplementation(async (_exam, _file, { seal }) =>
    ok({ mediaType: "image/png", sealed: await sealFor(seal, "a picture") }),
  );
  const [reading, essay] = questions;
  if (!reading || !essay) throw new Error("two questions");
  await enter("focus", [
    {
      ...reading,
      passage: "",
      passagePicture: { fileId: "f1", alt: "Peta kebun" },
      text: "**أين** الكتاب؟",
      options: [
        { letter: "A", text: String.raw`\(\frac{1}{2}\)` },
        { letter: "B", text: "", picture: { fileId: "f2", alt: "Kue dibagi dua" } },
      ],
    },
    essay,
  ]);
  expect(await screen.findByRole("button", { name: "Perbesar gambar: Peta kebun" })).toBeVisible();
  expect(screen.getByText("أين").closest('[lang="ar"]')).not.toBeNull();
  const [half, cake] = screen.getAllByRole("radio");
  expect(half?.querySelector("mfrac")).not.toBeNull();
  if (!cake) throw new Error("two options");
  expect(await within(cake).findByAltText("Kue dibagi dua")).toBeVisible();
  // Read ahead together, once each.
  expect(openStudentExamFile).toHaveBeenCalledTimes(2);
  expect(create).toHaveBeenCalledWith(expect.objectContaining({ type: "image/png" }));
});
