import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { act, fireEvent, render, screen, within } from "@testing-library/react";
import { toast } from "sonner";
import { afterEach, describe, expect, it, vi } from "vitest";

import {
  CHILD_CHARGES,
  CHILD_LEDGER,
  familyRepository,
  resetFamilyDemo,
} from "../hooks/demo-family";
import {
  monthlyChange,
  canPay,
  filterPassbook,
  openChargesTotal,
  qrCells,
} from "../model/family-repository";
import { portalVisibility } from "./family-home-cards";
import { FamilyInvoicesPage, FamilyInvoicesView } from "./family-invoices-page";
import {
  reportTable,
  FamilyAnnouncementsView,
  FamilyAttendanceView,
  FamilyScheduleView,
} from "./family-school-pages";
import { GuardianChargesView } from "./guardian-charges-page";
import { GuardianHomePage } from "./guardian-home-page";
import { GuardianPassbookView } from "./guardian-passbook-page";
import { GuardianRulesView } from "./guardian-rules-page";
import { StudentCardDesk, StudentCardPage } from "./student-card-page";
import { StudentHistoryView } from "./student-history-page";
import {
  StudentExamsView,
  StudentGradesView,
  StudentTasksPage,
  StudentTasksView,
} from "./student-learning-pages";

afterEach(() => {
  scope.unit = "unit-a";
  vi.unstubAllEnvs();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  act(() => {
    resetFamilyDemo();
  });
});

describe("family & student domain rules", () => {
  it("evaluates card payment eligibility, passbook filters, charge totals, and QR matrix", () => {
    expect(canPay({ status: "Aktif", limit: 10_000 }, 6_000)).toBe(true);
    expect(canPay({ status: "Aktif", limit: 10_000 }, 10_000)).toBe(false);
    expect(canPay({ status: "Dibekukan", limit: 10_000 }, 0)).toBe(false);
    expect(canPay({ status: "Diblokir", limit: 10_000 }, 0)).toBe(false);

    const novIn = filterPassbook(CHILD_LEDGER, "nov", "in");
    expect(novIn.every((tx) => tx.day.includes("Nov") && tx.amount > 0)).toBe(true);
    const oktOut = filterPassbook(CHILD_LEDGER, "okt", "out");
    expect(oktOut.every((tx) => tx.day.includes("Okt") && tx.amount < 0)).toBe(true);

    expect(openChargesTotal(CHILD_CHARGES)).toBe(40_000);
    expect(qrCells(1)).toHaveLength(21 * 21);
    expect(qrCells(1)).not.toEqual(qrCells(2));
  });
});

describe("guardian and student live-mode gates", () => {
  it("renders truthful unavailable state when mock mode is off", () => {
    vi.stubEnv("VITE_API_MOCK", "false");
    const { rerender } = render(<GuardianHomePage unitName="SD Bina Bangsa" />);
    expect(screen.getByText(m.family_live())).toBeVisible();

    rerender(<StudentCardPage unitName="SD Bina Bangsa" />);
    expect(screen.getByText(m.family_live())).toBeVisible();

    rerender(<FamilyInvoicesPage />);
    expect(screen.getByText(m.family_live())).toBeVisible();

    rerender(<StudentTasksPage />);
    expect(screen.getByText(m.family_live())).toBeVisible();
  });
});

describe("guardian savings portals", () => {
  it("filters passbook movements by month and direction", () => {
    render(<GuardianPassbookView unitName="SD Bina Bangsa" />);
    expect(screen.getByText("Kantin, nasi goreng dan teh")).toBeVisible();

    fireEvent.click(screen.getByRole("tab", { name: "Oktober" }));
    expect(screen.getByText("Pameran buku sekolah")).toBeVisible();
    expect(screen.queryByText("Kantin, nasi goreng dan teh")).toBeNull();

    fireEvent.click(screen.getByRole("tab", { name: "Setoran" }));
    expect(screen.queryByText("Pameran buku sekolah")).toBeNull();
  });

  it("shows open deduction totals and remaining balance after deductions", () => {
    render(<GuardianChargesView unitName="SD Bina Bangsa" />);
    expect(screen.getByText("Lomba mewarnai antarkelas")).toBeVisible();
    expect(screen.getAllByText(formatRupiah(40_000)).length).toBeGreaterThan(0);
    expect(screen.getAllByText(formatRupiah(430_000)).length).toBeGreaterThan(0);
  });

  it("updates canteen limit and blocks the shared student card", () => {
    render(<GuardianRulesView unitName="SD Bina Bangsa" />);
    fireEvent.click(screen.getByRole("button", { name: formatRupiah(15_000) }));
    fireEvent.click(screen.getByRole("button", { name: m.family_card_save_limit() }));

    fireEvent.click(screen.getByRole("button", { name: m.family_card_block() }));
    const dialog = screen.getByRole("dialog");
    fireEvent.click(within(dialog).getByRole("button", { name: m.family_card_block() }));
    expect(screen.getByText(m.family_card_waiting_reprint())).toBeVisible();
  });
});

describe("student savings and learning portals", () => {
  it("flips, freezes, unfreezes, and reports the student savings card", () => {
    render(<StudentCardDesk unitName="SD Bina Bangsa" />);
    expect(screen.getAllByText("6011 0409 0001").length).toBeGreaterThan(0);

    fireEvent.click(screen.getByRole("tab", { name: m.family_card_back() }));
    expect(screen.getByLabelText("Kode bayar kartu")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: m.family_card_freeze() }));
    expect(screen.getByRole("button", { name: m.family_card_unfreeze() })).toBeVisible();

    fireEvent.click(screen.getByRole("button", { name: m.family_card_unfreeze() }));
    expect(screen.getByRole("button", { name: m.family_card_freeze() })).toBeVisible();
  });

  it("renders student history, schedule, exams, grades, and submits a task", () => {
    const { rerender } = render(<StudentHistoryView />);
    expect(screen.getByText("Uangku")).toBeVisible();

    rerender(<StudentTasksView />);
    fireEvent.click(screen.getAllByRole("button", { name: m.family_work_on() })[0]!);
    const sheet = screen.getByRole("dialog");
    fireEvent.change(within(sheet).getByLabelText("Jawaban"), {
      target: { value: "2/4 = 1/2" },
    });
    fireEvent.click(within(sheet).getByRole("button", { name: m.family_submit_answer() }));
    expect(screen.queryByRole("dialog")).toBeNull();

    rerender(<StudentExamsView />);
    expect(screen.getByText("STS Matematika")).toBeVisible();

    rerender(<StudentGradesView />);
    expect(screen.getByText("Nilaiku")).toBeVisible();
  });

  it("handles family invoices, attendance, schedule, and announcements RSVP", () => {
    const { rerender } = render(<FamilyInvoicesView />);
    fireEvent.click(screen.getByRole("button", { name: m.family_pay_qris() }));
    expect(screen.getAllByText("Lunas").length).toBeGreaterThan(0);

    rerender(<FamilyAttendanceView />);
    expect(screen.getByRole("table", { name: "Kehadiran Aisyah Putri November" })).toBeVisible();
    expect(screen.getByRole("cell", { name: /^9 Hadir/ })).toHaveAttribute("aria-current", "date");

    rerender(<FamilyScheduleView />);
    expect(screen.getByText("Tadarus pagi")).toBeVisible();
    expect(screen.getByText("Besok bawa baju olahraga.")).toBeVisible();

    rerender(<FamilyAnnouncementsView />);
    fireEvent.click(screen.getByRole("button", { name: m.family_rsvp_yes() }));
    expect(screen.getByText("Hadir")).toBeVisible();
  });
});
const scope = vi.hoisted(() => ({ unit: "unit-a" }));
vi.mock("~/hooks", () => ({ useActiveUnit: () => [scope.unit] }));

it("keeps card updates per unit and rejects stale freeze undo", () => {
  const a = familyRepository("unit-a"),
    b = familyRepository("unit-b");
  const freeze = a.update({ status: "Dibekukan" }, "freeze");
  a.update({ status: "Diblokir" }, "lost");
  a.undoFreeze(freeze);
  expect(a.read().card.status).toBe("Diblokir");
  expect(b.read().card.status).toBe("Aktif");
  const id = b.update({ status: "Dibekukan" }, "freeze");
  b.undoFreeze(id);
  expect(b.read().card.status).toBe("Aktif");
  expect(new Set(b.read().log.map((entry) => entry.id)).size).toBe(2);
});

it("keeps disabled canteen payments off across views and formats the full countdown", () => {
  const view = render(<StudentCardDesk />);
  expect(screen.getByText(/1:00/)).toBeInTheDocument();
  view.rerender(<GuardianRulesView />);
  fireEvent.click(screen.getByRole("switch", { name: "Kantin" }));
  fireEvent.click(screen.getByRole("button", { name: m.family_card_save_limit() }));
  view.rerender(<StudentCardDesk />);
  expect(screen.queryByLabelText("Kode bayar kartu")).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: m.family_card_freeze() }));
  view.rerender(<GuardianRulesView />);
  fireEvent.click(screen.getByRole("button", { name: m.family_card_block() }));
  fireEvent.click(
    within(screen.getByRole("dialog")).getByRole("button", { name: m.family_card_block() }),
  );
  scope.unit = "unit-b";
  view.rerender(<StudentCardDesk />);
  expect(screen.getByLabelText("Kode bayar kartu")).toBeInTheDocument();
  scope.unit = "unit-a";
  view.rerender(<GuardianRulesView />);
  expect(screen.getByRole("switch", { name: "Kantin" })).not.toBeChecked();
  expect(screen.getByText(m.family_card_waiting_reprint())).toBeVisible();
});

it("resets task drafts and retains completed submissions after navigation", () => {
  const view = render(<StudentTasksView />);
  const openTask = (index: number) =>
    fireEvent.click(view.getAllByRole("button", { name: m.family_work_on() })[index]!);
  openTask(0);
  fireEvent.change(screen.getByLabelText("Jawaban"), { target: { value: "Draft" } });
  fireEvent.click(screen.getByRole("button", { name: m.family_cancel() }));
  openTask(1);
  expect(screen.getByLabelText("Jawaban")).toHaveValue("");
  const input = document.querySelector('input[type="file"]')!;
  fireEvent.change(input, {
    target: {
      files: [new File([new Uint8Array(5_242_881)], "large.pdf", { type: "application/pdf" })],
    },
  });
  expect(screen.getByRole("button", { name: m.family_submit_answer() })).toBeDisabled();
  for (let i = 0; i < 2; i++) {
    if (i) openTask(0);
    fireEvent.change(screen.getByLabelText("Jawaban"), { target: { value: "Done" } });
    fireEvent.click(screen.getByRole("button", { name: m.family_submit_answer() }));
  }
  view.rerender(<FamilyInvoicesView />);
  fireEvent.click(screen.getByRole("button", { name: m.family_pay_qris() }));
  view.rerender(<StudentTasksView />);
  expect(screen.getByText("Semua tugas sudah dikumpulkan.")).toBeVisible();
  fireEvent.click(screen.getByRole("button", { name: m.portal_show_done() }));
  expect(screen.getByText("Laporan pengamatan daun")).toBeVisible();
  expect(screen.getAllByText(m.portal_submitted())).toHaveLength(2);
  view.rerender(<FamilyInvoicesView />);
  expect(screen.queryByRole("button", { name: m.family_pay_qris() })).toBeNull();
});

it("separates dashboard capabilities and exports the grades shown", () => {
  const feesOnly = portalVisibility(
    "guardian",
    (ref) => ref.module === "finance" && ref.part === "fees",
  );
  expect(feesOnly).toMatchObject({
    bills: true,
    upcoming: false,
    savings: false,
    attendance: false,
  });
  expect(portalVisibility("student", (ref) => ref.module === "learning")).toMatchObject({
    tasks: true,
    grades: true,
    savings: false,
    canteen: false,
  });
  expect(reportTable().rows).toContainEqual(["Matematika", 82]);
  expect(
    monthlyChange([
      { label: "Oct", value: 348000 },
      { label: "Nov", value: 470000 },
    ]),
  ).toBe(35.1);
});

it("shows the account number for manual copy when the clipboard rejects", async () => {
  const success = vi.spyOn(toast, "success");
  const error = vi.spyOn(toast, "error");
  vi.stubGlobal("navigator", {
    clipboard: {
      writeText: vi.fn<() => Promise<void>>().mockRejectedValue(new Error("Unavailable")),
    },
  });
  render(<FamilyInvoicesView />);
  await act(async () => {
    fireEvent.click(screen.getByRole("button", { name: m.family_copy_va() }));
  });
  expect(success).not.toHaveBeenCalled();
  expect(error).toHaveBeenCalledWith(m.portal_copy_error(), {
    description: "BNI 8808 0012 4021 0012",
  });
});
