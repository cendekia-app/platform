import { ApiError } from "@cendekia/api-client";
import {
  listAttendanceCorrectionRequests,
  type CorrectionRequest,
  type RegisterPreview,
} from "@cendekia/api-client/attendance";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";

import { preview } from "../hooks/attendance-api";
import { change } from "../hooks/review-api";
import { RegisterPanel } from "./register-panel";
import { ReviewPanel } from "./review-panel";
import { ReviewSheet } from "./review-sheet";

vi.mock("../hooks/attendance-api", () => ({ preview: vi.fn<typeof preview>() }));
vi.mock(import("../hooks/review-api"), async (load) => ({
  ...(await load()),
  change: vi.fn<typeof change>(),
}));
vi.mock("@cendekia/api-client/attendance", () => ({
  listAttendanceCorrectionRequests: vi.fn<typeof listAttendanceCorrectionRequests>(),
}));
vi.mock("~/api/school-years", () => ({ readSchoolYears: async () => [] }));
vi.mock("@tanstack/react-router", () => ({ useBlocker: () => ({ status: "idle" }) }));
afterEach(() => vi.resetAllMocks());

const request: CorrectionRequest = {
  id: "request",
  registerId: "register",
  classGroupId: "class",
  classGroupName: "7A",
  day: "2027-02-10",
  baseVersion: 1,
  kind: "amend",
  reason: "guardian_confirmation",
  status: "pending",
  version: 1,
  createdAt: "2027-02-20T00:00:00Z",
  mine: false,
  yearClosed: true,
};

function open(mine: boolean, decide: boolean) {
  const hold = vi.fn<(dirty: boolean) => void>();
  const close = vi.fn<() => void>();
  const { unmount } = render(
    <QueryClientProvider client={new QueryClient()}>
      <ReviewSheet
        unit="unit"
        classGroup={{ id: request.classGroupId, name: request.classGroupName }}
        day={request.day}
        queued={{ ...request, mine }}
        onDirty={hold}
        can={{ request: true, decide }}
        onClose={close}
      />
    </QueryClientProvider>,
  );
  return { hold, close, unmount };
}

it("guards a default-reason decision through pending, offline and same-key recovery", async () => {
  const { hold, close, unmount } = open(false, true);
  const pending = Promise.withResolvers<CorrectionRequest>();
  vi.mocked(change)
    .mockReturnValueOnce(pending.promise)
    .mockResolvedValue({ ...request, status: "rejected" });
  fireEvent.click(screen.getByRole("button", { name: "Tolak" }));
  await waitFor(() => expect(change).toHaveBeenCalledOnce());
  const sent = structuredClone(vi.mocked(change).mock.calls[0]);
  await waitFor(() => expect(hold).toHaveBeenLastCalledWith(true));
  fireEvent.keyDown(document, { key: "Escape" });
  fireEvent.click(await screen.findByRole("button", { name: "Tetap di sini" }));
  pending.reject(new TypeError("offline"));
  await screen.findByRole("button", { name: "Kirim ulang" });
  expect(hold).toHaveBeenLastCalledWith(true);
  fireEvent.keyDown(document, { key: "Escape" });
  fireEvent.click(await screen.findByRole("button", { name: "Tetap di sini" }));
  expect(close).not.toHaveBeenCalled();
  fireEvent.online(window);
  await waitFor(() => expect(close).toHaveBeenCalledOnce());
  expect(change).toHaveBeenCalledTimes(2);
  expect(vi.mocked(change).mock.calls[1]).toEqual(sent);
  unmount();
  expect(hold).toHaveBeenLastCalledWith(false);
});

it("only drops an unanswered default-reason decision on explicit Leave", async () => {
  const { hold, close, unmount } = open(false, true);
  vi.mocked(change).mockRejectedValueOnce(new TypeError("offline"));
  fireEvent.click(screen.getByRole("button", { name: "Tolak" }));
  await screen.findByRole("button", { name: "Kirim ulang" });
  fireEvent.keyDown(document, { key: "Escape" });
  expect(close).not.toHaveBeenCalled();
  fireEvent.click(await screen.findByRole("button", { name: "Tinggalkan" }));
  expect(close).toHaveBeenCalledOnce();
  unmount();
  expect(hold).toHaveBeenLastCalledWith(false);
  fireEvent.online(window);
  expect(change).toHaveBeenCalledOnce();
});

it("only rejects a closed-year request without opening the register", async () => {
  vi.mocked(change).mockResolvedValue({ ...request, status: "rejected" });
  open(false, true);
  expect(screen.getByText(/hanya bisa ditolak/)).toBeVisible();
  expect(screen.queryByRole("button", { name: "Setujui" })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Tolak" }));
  await waitFor(() =>
    expect(change).toHaveBeenCalledWith("unit", {
      kind: "decide",
      key: expect.any(String),
      request: { id: request.id, version: 1 },
      body: { decision: "reject", reason: request.reason },
    }),
  );
  expect(preview).not.toHaveBeenCalled();
});

const register = {
  id: "register",
  version: 1,
  correctThrough: request.day,
  submittedAt: request.createdAt,
  marks: [{ studentId: "a", status: "hadir" as const, late: false }],
};
const original: RegisterPreview = {
  semesterId: "semester",
  basis: "original",
  routineThrough: request.day,
  accepted: register,
  editable: false,
  eligible: true,
  voided: false,
  stale: false,
  departed: [],
  pupils: [{ id: "a", name: "Murid Satu" }],
};
async function edit(data = original) {
  vi.mocked(preview).mockResolvedValue(data);
  const close = vi.fn<() => void>();
  render(
    <QueryClientProvider client={new QueryClient()}>
      <ReviewSheet
        unit="unit"
        classGroup={{ id: "class", name: "7A" }}
        day={request.day}
        can={{ request: true, decide: false }}
        onClose={close}
        onDirty={vi.fn<(dirty: boolean) => void>()}
      />
    </QueryClientProvider>,
  );
  await screen.findByRole("button", { name: "Murid Satu: Hadir" });
  return close;
}
async function pick(field: string, choice: string) {
  fireEvent.keyDown(screen.getByRole("combobox", { name: field }), { key: "Enter" });
  fireEvent.click(await screen.findByRole("option", { name: choice }));
}

it("uses the replacement request's reason after a refused decision refreshes the sheet", async () => {
  const first = { ...request, yearClosed: false };
  const next = { ...first, id: "replacement", reason: "entry_error" as const };
  vi.mocked(preview)
    .mockResolvedValueOnce({ ...original, pending: first })
    .mockResolvedValue({ ...original, pending: next });
  vi.mocked(change)
    .mockRejectedValueOnce(new ApiError(409, "Sudah diputuskan"))
    .mockResolvedValueOnce({ ...next, status: "rejected" });
  render(
    <QueryClientProvider client={new QueryClient()}>
      <ReviewSheet
        unit="unit"
        classGroup={{ id: "class", name: "7A" }}
        day={request.day}
        can={{ request: true, decide: true }}
        onClose={vi.fn<() => void>()}
        onDirty={vi.fn<(dirty: boolean) => void>()}
      />
    </QueryClientProvider>,
  );
  fireEvent.click(await screen.findByRole("button", { name: "Tolak" }));
  await screen.findByText("Alasan: Salah isi.");
  expect(screen.getByRole("combobox", { name: "Alasan keputusan" })).toHaveTextContent("Salah isi");
  fireEvent.click(screen.getByRole("button", { name: "Tolak" }));
  await waitFor(() =>
    expect(change).toHaveBeenLastCalledWith("unit", {
      kind: "decide",
      key: expect.any(String),
      request: { id: next.id, version: next.version },
      body: { decision: "reject", reason: next.reason },
    }),
  );
});

it.each(["mark", "reason"])("keeps an unsent %s until dismissal is confirmed", async (field) => {
  const close = await edit();
  if (field === "mark") fireEvent.click(screen.getByRole("button", { name: "Murid Satu: Hadir" }));
  else await pick("Alasan koreksi", "Kabar dari wali");
  fireEvent.keyDown(document, { key: "Escape" });
  expect(close).not.toHaveBeenCalled();
  fireEvent.click(await screen.findByRole("button", { name: "Tetap di sini" }));
  const kept =
    field === "mark"
      ? screen.getByRole("button", { name: "Murid Satu: Sakit" })
      : screen.getByRole("combobox", { name: "Alasan koreksi" });
  expect(kept).toBeVisible();
  expect(kept).toHaveTextContent(field === "mark" ? "Sakit" : "Kabar dari wali");
  fireEvent.keyDown(document, { key: "Escape" });
  fireEvent.click(await screen.findByRole("button", { name: "Tinggalkan" }));
  expect(close).toHaveBeenCalledOnce();
});

const send = () => screen.getByRole("button", { name: "Ajukan" });

it("freezes an unanswered replacement and retries the same proposal on reconnect", async () => {
  await edit({ ...original, accepted: undefined, setAside: register, stale: true });
  await pick("Alasan koreksi", "Daftar murid berubah");
  vi.mocked(change).mockRejectedValueOnce(new TypeError("offline")).mockResolvedValue(request);
  fireEvent.click(send());
  await screen.findByRole("button", { name: "Kirim ulang" });
  expect(screen.getByRole("combobox", { name: "Yang diajukan" })).toBeDisabled();
  expect(screen.getByRole("combobox", { name: "Alasan koreksi" })).toBeDisabled();
  fireEvent.online(window);
  await waitFor(() => expect(change).toHaveBeenCalledTimes(2));
  expect(vi.mocked(change).mock.calls[1]).toEqual(vi.mocked(change).mock.calls[0]);
});

it("retries an unanswered decision once and never replays a refused command", async () => {
  open(false, true);
  vi.mocked(change)
    .mockRejectedValueOnce(new TypeError("offline"))
    .mockRejectedValueOnce(new ApiError(409, "Sudah diputuskan"));
  fireEvent.click(screen.getByRole("button", { name: "Tolak" }));
  await screen.findByRole("button", { name: "Kirim ulang" });
  expect(screen.getByRole("combobox", { name: "Alasan keputusan" })).toBeDisabled();
  fireEvent.online(window);
  await screen.findByText("Sudah diputuskan");
  expect(vi.mocked(change).mock.calls[1]).toEqual(vi.mocked(change).mock.calls[0]);
  fireEvent.online(window);
  expect(change).toHaveBeenCalledTimes(2);
});

it("requires a fresh choice and reason when an amendment conflicts with a closed day", async () => {
  await edit();
  fireEvent.click(screen.getByRole("button", { name: "Murid Satu: Hadir" }));
  await pick("Alasan koreksi", "Kabar dari wali");
  vi.mocked(preview).mockResolvedValue({
    ...original,
    basis: "closed",
    accepted: undefined,
    setAside: register,
    eligible: false,
    stale: true,
  });
  vi.mocked(change)
    .mockRejectedValueOnce(new ApiError(409, "Kalender berubah"))
    .mockResolvedValue(request);
  fireEvent.click(send());
  await screen.findByText("Presensi ini perlu ditinjau.");
  expect(send()).toBeDisabled();
  expect(change).toHaveBeenCalledTimes(1);
  await pick("Yang diajukan", "Batalkan presensi");
  expect(screen.getByRole("combobox", { name: "Alasan koreksi" })).not.toHaveTextContent(
    "Kabar dari wali",
  );
  await pick("Alasan koreksi", "Kalender berubah");
  fireEvent.click(send());
  await waitFor(() =>
    expect(change).toHaveBeenLastCalledWith(
      "unit",
      expect.objectContaining({
        body: expect.objectContaining({
          kind: "void",
          basis: "closed",
          reason: "calendar_change",
          marks: undefined,
        }),
      }),
    ),
  );
});

const page = (items: CorrectionRequest[], nextCursor?: string) => ({
  status: 200 as const,
  headers: new Headers(),
  data: { items, nextCursor },
});

function queue(items: CorrectionRequest[], decide = true) {
  vi.mocked(listAttendanceCorrectionRequests).mockResolvedValue(page(items));
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <ReviewPanel
        unit="unit"
        can={{ request: true, decide }}
        onDirty={vi.fn<(dirty: boolean) => void>()}
      />
    </QueryClientProvider>,
  );
  return client;
}

it("keeps an edited replacement sheet open when a departed decision succeeds", async () => {
  const first = Promise.withResolvers<CorrectionRequest>();
  vi.mocked(change).mockReturnValueOnce(first.promise);
  const client = queue([
    { ...request, makerName: "Guru A" },
    { ...request, id: "second", makerName: "Guru B", day: "2027-02-11" },
  ]);
  fireEvent.click(await screen.findByText("Diajukan oleh Guru A"));
  fireEvent.click(await screen.findByRole("button", { name: "Tolak" }));
  await waitFor(() => expect(change).toHaveBeenCalledOnce());
  fireEvent.keyDown(document, { key: "Escape" });
  fireEvent.click(await screen.findByRole("button", { name: "Tinggalkan" }));
  fireEvent.click(await screen.findByText("Diajukan oleh Guru B"));
  await pick("Alasan keputusan", "Salah isi");
  first.resolve({ ...request, status: "rejected" });
  await waitFor(() => expect(client.isMutating()).toBe(0));
  expect(listAttendanceCorrectionRequests).toHaveBeenCalledTimes(2);
  expect(screen.getByRole("combobox", { name: "Alasan keputusan" })).toHaveTextContent("Salah isi");
  fireEvent.keyDown(document, { key: "Escape" });
  fireEvent.click(await screen.findByRole("button", { name: "Tetap di sini" }));
  expect(screen.getByRole("combobox", { name: "Alasan keputusan" })).toHaveTextContent("Salah isi");
});

const withdrawn = new ApiError(
  409,
  "Kalender belum terkonfirmasi",
  undefined,
  "https://cendekia.app/problems/attendance-calendar-unconfirmed",
);

it.each([withdrawn, new ApiError(503, "Server")])(
  "protects an edited daily review during $status through Stay and recovery",
  async (error) => {
    const client = new QueryClient({
      defaultOptions: { queries: { retry: false, staleTime: Infinity } },
    });
    const hold = vi.fn<(dirty: boolean) => void>();
    vi.mocked(preview).mockResolvedValue(original);
    render(
      <QueryClientProvider client={client}>
        <RegisterPanel
          unit="unit"
          classGroup={{ id: "class", name: "7A" }}
          day={request.day}
          can={{ submit: true, correct: true, review: true, request: true, decide: false }}
          onDirty={hold}
        />
      </QueryClientProvider>,
    );
    fireEvent.click(await screen.findByRole("button", { name: "Ajukan koreksi" }));
    const dialog = await screen.findByRole("dialog");
    fireEvent.click(within(dialog).getByRole("button", { name: "Murid Satu: Hadir" }));
    await pick("Alasan koreksi", "Kabar dari wali");
    await waitFor(() => expect(hold).toHaveBeenLastCalledWith(true));
    vi.mocked(preview).mockRejectedValueOnce(error);
    await act(() => client.invalidateQueries({ queryKey: ["attendance-register"] }));
    await screen.findAllByText(error === withdrawn ? /Kalender belum/ : /Terjadi kendala/);
    expect(dialog).toBeVisible();
    expect(hold).toHaveBeenLastCalledWith(true);
    expect(within(dialog).queryByText("Murid Satu")).toBeNull();
    expect(within(dialog).queryByRole("button", { name: "Ajukan" })).toBeNull();
    fireEvent.keyDown(document, { key: "Escape" });
    fireEvent.click(await screen.findByRole("button", { name: "Tetap di sini" }));
    expect(change).not.toHaveBeenCalled();
    fireEvent.click(within(dialog).getByRole("button", { name: "Muat ulang" }));
    await within(dialog).findByRole("button", { name: "Murid Satu: Sakit" });
    expect(within(dialog).getByRole("combobox", { name: "Alasan koreksi" })).toHaveTextContent(
      "Kabar dari wali",
    );
    expect(send()).toBeEnabled();
    expect(hold).toHaveBeenLastCalledWith(true);
  },
);

it("restores a decision reason only after a successful server retry", async () => {
  const pending = { ...request, yearClosed: false, makerName: "Guru A" };
  vi.mocked(preview).mockResolvedValue({ ...original, pending });
  const client = queue([pending]);
  fireEvent.click(await screen.findByText("Diajukan oleh Guru A"));
  await screen.findByRole("button", { name: "Setujui" });
  await pick("Alasan keputusan", "Salah isi");
  vi.mocked(preview).mockRejectedValueOnce(new ApiError(503, "Server"));
  await act(() => client.invalidateQueries({ queryKey: ["attendance-register"] }));
  await screen.findByText(/Terjadi kendala/);
  expect(screen.queryByRole("button", { name: /Setujui|Tolak/ })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Muat ulang" }));
  await screen.findByRole("button", { name: "Setujui" });
  expect(screen.getByRole("combobox", { name: "Alasan keputusan" })).toHaveTextContent("Salah isi");
  expect(change).not.toHaveBeenCalled();
});

it.each([withdrawn, new ApiError(503, "Server")])(
  "does not replay an unanswered approval after a $status preview refusal",
  async (error) => {
    const pending = { ...request, yearClosed: false, makerName: "Guru A" };
    vi.mocked(preview).mockResolvedValue({ ...original, pending });
    vi.mocked(change).mockRejectedValueOnce(new TypeError("offline"));
    const client = queue([pending]);
    fireEvent.click(await screen.findByText("Diajukan oleh Guru A"));
    fireEvent.click(await screen.findByRole("button", { name: "Setujui" }));
    await screen.findByRole("button", { name: "Kirim ulang" });
    vi.mocked(preview).mockRejectedValue(error);
    await act(() => client.invalidateQueries({ queryKey: ["attendance-register"] }));
    await screen.findByText(error === withdrawn ? /Kalender belum/ : /Terjadi kendala/);
    fireEvent.online(window);
    await waitFor(() => expect(client.isMutating()).toBe(0));
    expect(change).toHaveBeenCalledOnce();
    expect(screen.queryByRole("button", { name: "Setujui" })).toBeNull();
    fireEvent.keyDown(document, { key: "Escape" });
    fireEvent.click(await screen.findByRole("button", { name: "Tinggalkan" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    fireEvent.online(window);
    expect(change).toHaveBeenCalledOnce();
  },
);

it.each([new ApiError(403, "Tidak diizinkan"), withdrawn])(
  "requires a fresh authorized preview after $status and a failed reconnect",
  async (denial) => {
    const pending: CorrectionRequest = {
      ...request,
      yearClosed: false,
      makerName: "Guru A",
      marks: [{ studentId: "a", status: "sakit", late: false }],
    };
    const allowed = { ...original, pending };
    const recovery = Promise.withResolvers<RegisterPreview>();
    vi.mocked(preview)
      .mockResolvedValueOnce(allowed)
      .mockRejectedValueOnce(denial)
      .mockRejectedValueOnce(new TypeError("offline"))
      .mockReturnValueOnce(recovery.promise);
    const client = queue([pending]);
    const refresh = () => client.invalidateQueries({ queryKey: ["attendance-register"] });
    const hidden = () => {
      expect(client.getQueryData(["attendance-register", "unit", "class", request.day])).toBeNull();
      expect(screen.queryByText("Murid Satu")).toBeNull();
      expect(screen.queryByRole("button", { name: "Setujui" })).toBeNull();
    };
    fireEvent.click(await screen.findByText("Diajukan oleh Guru A"));
    expect(await screen.findByText("Murid Satu")).toBeVisible();
    expect(screen.getByRole("button", { name: "Setujui" })).toBeVisible();
    await act(refresh);
    await screen.findByText(denial.title, { exact: false });
    hidden();
    expect(screen.queryAllByRole("button", { name: "Tolak" })).toHaveLength(
      denial === withdrawn ? 1 : 0,
    );
    await act(refresh);
    await waitFor(() => expect(screen.queryByText(denial.title, { exact: false })).toBeNull());
    hidden();
    const retried = refresh();
    await waitFor(() => expect(preview).toHaveBeenCalledTimes(4));
    hidden();
    recovery.resolve({ ...allowed, pupils: [{ id: "a", name: "Murid Terbaru" }] });
    await act(() => retried);
    expect(await screen.findByText("Murid Terbaru")).toBeVisible();
    expect(screen.getByRole("button", { name: "Setujui" })).toBeEnabled();
    expect(change).not.toHaveBeenCalled();
  },
);

it("keeps the draft through a lost refresh but hides cached details after withdrawal", async () => {
  const pending = { ...request, yearClosed: false, makerName: "Guru A" };
  vi.mocked(preview)
    .mockResolvedValueOnce({ ...original, pending })
    .mockRejectedValueOnce(new TypeError("offline"))
    .mockRejectedValue(withdrawn);
  const client = queue([pending]);
  fireEvent.click(await screen.findByText("Diajukan oleh Guru A"));
  await screen.findByRole("button", { name: "Setujui" });
  await pick("Alasan keputusan", "Salah isi");
  const refresh = () => client.invalidateQueries({ queryKey: ["attendance-register"] });
  await act(refresh);
  await waitFor(() =>
    expect(
      client.getQueryState(["attendance-register", "unit", "class", request.day])?.status,
    ).toBe("error"),
  );
  expect(screen.getByRole("combobox", { name: "Alasan keputusan" })).toHaveTextContent("Salah isi");
  await act(refresh);
  await screen.findByText(/Kalender belum terkonfirmasi/);
  expect(screen.queryByRole("button", { name: "Setujui" })).toBeNull();
  expect(screen.queryByText("Murid Satu")).toBeNull();
});

it("allows only rejection from the queue when the calendar was withdrawn", async () => {
  vi.mocked(preview).mockRejectedValue(withdrawn);
  vi.mocked(change).mockResolvedValue({ ...request, status: "rejected" });
  queue([{ ...request, makerName: "Guru A", yearClosed: false }]);
  fireEvent.click(await screen.findByText("Diajukan oleh Guru A"));
  const reject = await screen.findByRole("button", { name: "Tolak" });
  expect(screen.queryByRole("button", { name: /Setujui|Ajukan/ })).toBeNull();
  expect(screen.getByText(/Kalender belum terkonfirmasi/)).toBeVisible();
  fireEvent.click(reject);
  await waitFor(() =>
    expect(change).toHaveBeenCalledWith(
      "unit",
      expect.objectContaining({
        request: { id: request.id, version: request.version },
        body: { decision: "reject", reason: request.reason },
      }),
    ),
  );
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
});

it.each([
  [true, true, withdrawn],
  [false, false, withdrawn],
  [false, true, new ApiError(403, "Tidak diizinkan")],
  [false, true, new ApiError(409, "Versi berubah")],
] as const)(
  "does not offer decisions for mine=%s, decide=%s and %s",
  async (mine, decide, error) => {
    vi.mocked(preview).mockRejectedValue(error);
    queue([{ ...request, mine, makerName: "Guru A", yearClosed: false }], decide);
    fireEvent.click(await screen.findByText(mine ? "Diajukan oleh Anda" : "Diajukan oleh Guru A"));
    await screen.findByText(error.title, { exact: false });
    expect(screen.queryByRole("button", { name: /Setujui|Tolak/ })).toBeNull();
    expect(change).not.toHaveBeenCalled();
  },
);

it("pages past 200 requests by the maker to reject an older closed-year request", async () => {
  const recent = Array.from({ length: 200 }, (_, i) => ({
    ...request,
    id: `new-${i}`,
    mine: true,
    yearClosed: false,
  }));
  vi.mocked(listAttendanceCorrectionRequests)
    .mockResolvedValueOnce(page(recent, "cursor"))
    .mockResolvedValueOnce(page([{ ...request, makerName: "Guru Lama" }]))
    .mockResolvedValue(page([]));
  vi.mocked(change).mockResolvedValue({ ...request, status: "rejected" });
  render(
    <QueryClientProvider client={new QueryClient()}>
      <ReviewPanel
        unit="unit"
        can={{ request: true, decide: true }}
        onDirty={vi.fn<(dirty: boolean) => void>()}
      />
    </QueryClientProvider>,
  );
  expect(await screen.findAllByText("Diajukan oleh Anda")).toHaveLength(200);
  fireEvent.click(screen.getByRole("button", { name: "Berikutnya" }));
  fireEvent.click(await screen.findByText("Diajukan oleh Guru Lama"));
  expect(listAttendanceCorrectionRequests).toHaveBeenLastCalledWith(
    { status: "pending", limit: 200, cursor: "cursor" },
    expect.anything(),
  );
  expect(screen.queryByRole("button", { name: "Setujui" })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Tolak" }));
  await waitFor(() =>
    expect(change).toHaveBeenCalledWith(
      "unit",
      expect.objectContaining({
        request: { id: "request", version: 1 },
        body: { decision: "reject", reason: request.reason },
      }),
    ),
  );
  expect(preview).not.toHaveBeenCalled();
  expect(await screen.findByRole("button", { name: "Sebelumnya" })).toBeEnabled();
});

it.each([
  [true, true],
  [false, false],
])("withholds both decisions for mine=%s, decide=%s", (mine, decide) => {
  open(mine, decide);
  expect(screen.queryByRole("button", { name: /Setujui|Tolak/ })).toBeNull();
  expect(preview).not.toHaveBeenCalled();
});
