import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { act, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { CHILD_CHARGES, CHILD_LEDGER, studentCardActions } from "../hooks/demo-family";
import { canPay, filterPassbook, openChargesTotal, qrCells } from "../model/family-repository";
import { FamilyInvoicesPage, FamilyInvoicesView } from "./family-invoices-page";
import {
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
  vi.unstubAllEnvs();
  act(() => {
    studentCardActions.reset();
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
    expect(screen.getByRole("table", { name: "Kehadiran Raka November" })).toBeVisible();

    rerender(<FamilyScheduleView />);
    expect(screen.getByText("Besok bawa baju olahraga.")).toBeVisible();

    rerender(<FamilyAnnouncementsView />);
    fireEvent.click(screen.getByRole("button", { name: m.family_rsvp_yes() }));
    expect(screen.getByText("Hadir")).toBeVisible();
  });
});
