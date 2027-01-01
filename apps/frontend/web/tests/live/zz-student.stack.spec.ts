import { type Browser, expect, type Page, test } from "@playwright/test";

import { confirmCalendar } from "./attendance-calendar";
import {
  fillRegister,
  gallery,
  nobodyElse,
  openMail,
  recordConsent,
  shot as shoot,
} from "./family";
import { assignMaths, call } from "./lessons";
import { asRole, school } from "./stack";

/** Every pupil of the seeded school is born on this day. */
const born = "04032016";

const shot = (page: Page, width: number, name: string, fullPage = false) =>
  shoot(page, "siswa", width, name, fullPage);

async function openStudent(page: Page, unit: string, name: string) {
  await page.goto(`/people-data/students?unit=${unit}`);
  await page.getByRole("main").getByRole("textbox").first().fill(name);
  await page
    .getByRole("main")
    .getByRole("button", { name: new RegExp(name) })
    .click();
  await expect(page.getByRole("heading", { name, level: 1 })).toBeVisible();
}

const widths = [
  { width: 360, role: "student", index: 0 },
  { width: 1280, role: "second_student", index: 1 },
] as const;

type Version = { version: number };

type PortalRole = "operator" | "principal" | "homeroom_4b" | "teacher";

async function preparePortal(browser: Browser) {
  const pages: Page[] = [];
  const open = async (role: PortalRole) => {
    const page = await asRole(browser, role, { width: 1280 });
    pages.push(page);
    return page;
  };
  let failure;
  try {
    await preparePortalRecords(open);
  } finally {
    const closed = await Promise.allSettled(pages.map(async (page) => page.context().close()));
    failure = closed.find((result) => result.status === "rejected");
  }
  if (failure) throw failure.reason;
}

async function preparePortalRecords(open: (role: PortalRole) => Promise<Page>) {
  const office = await open("operator");
  const head = await open("principal");
  const home = await open("homeroom_4b");
  await confirmCalendar(office, head);
  const news = "/communication/announcements";
  const published = await call<{ items: unknown[] }>(head, "GET", `${news}?status=published`);
  if (!published.items.length) {
    const draft = await call<Version & { id: string }>(head, "POST", news, {
      title: "Jadwal belajar",
      body: "Bawa buku latihan.",
      audience: "school",
    });
    await call(head, "POST", `${news}/${draft.id}/publish`, undefined, draft.version);
  }
  const { classGroupId, semester, teachingId } = await assignMaths(office, "4B");
  const report = `/grading/class-reports/${classGroupId}/${semester}`;
  const draft = await call<Version & { status: string }>(home, "GET", report);
  if (draft.status !== "published") {
    const teacher = await open("teacher");
    const book = `/grading/gradebooks/${teachingId}/${semester}`;
    const before = await call<Version>(teacher, "GET", book);
    const plan = await call<Version & { plan: { id: string }[] }>(
      teacher,
      "PUT",
      `${book}/plan`,
      {
        method: "average",
        passing: 75,
        assessments: [{ title: "Latihan", topic: "pecahan", kind: "topic", weight: 1 }],
      },
      before.version,
    );
    const pupils = school().students["4B"]!;
    const scores = pupils.map(({ studentId }) => ({
      studentId,
      assessmentId: plan.plan[0]!.id,
      score: 85,
    }));
    const scored = await call<Version>(
      teacher,
      "PATCH",
      `${book}/scores`,
      { scores, descriptions: [] },
      plan.version,
    );
    await call(teacher, "POST", `${book}/submit`, undefined, scored.version);
    const items = pupils.map(({ studentId }) => ({
      studentId,
      sick: 0,
      excused: 0,
      unexcused: 0,
      note: "",
      cocurricular: "",
      activities: [],
    }));
    const filled = await call<Version>(home, "PATCH", report, { items }, draft.version);
    const submitted = await call<Version>(
      home,
      "POST",
      `${report}/submit`,
      undefined,
      filled.version,
    );
    await call(head, "POST", `${report}/publish`, undefined, submitted.version);
  }
}

test.beforeAll(async ({ browser }) => preparePortal(browser));

for (const { width, role, index } of widths) {
  test(`a student gets in, reads their own record and loses access at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(120_000);
    const unit = school().units[0];
    const child = school().students["4B"]![index]!;
    const classmate = school().students["4B"]![2]!;
    const email = `${role}@example.test`;
    await fillRegister(browser, unit);

    // The office may not invite the student before a parent agreed.
    const office = await asRole(browser, "operator", { width });
    office.setDefaultTimeout(15_000);
    await openStudent(office, unit, child.name);
    const card = office.locator('[data-slot="card"]').filter({ hasText: "Akun siswa" });
    await expect(card).toContainText("Butuh persetujuan wali");
    await expect(card.getByRole("button", { name: "Undang siswa" })).toHaveCount(0);
    const refused = await office.request.post("/api/v1/auth/student-invitations", {
      headers: { "X-Unit-ID": unit, "Idempotency-Key": crypto.randomUUID() },
      data: { studentId: child.studentId, email },
    });
    expect(refused.status()).toBe(422);
    expect((await refused.json()).type).toMatch(/student-account-not-ready$/);
    await card.scrollIntoViewIfNeeded();
    await shot(office, width, "1-butuh-persetujuan");
    await card.getByRole("link", { name: "Catat persetujuan" }).click();
    await recordConsent(office, child.name, "Akun siswa");
    await openStudent(office, unit, child.name);
    await card.scrollIntoViewIfNeeded();
    await gallery(office, width, "kartu-akun-siswa");
    await card.getByRole("button", { name: "Undang siswa" }).click();
    const dialog = office.getByRole("dialog");
    await dialog.getByLabel("Email siswa").fill(email);
    await shot(office, width, "2-undang");
    await dialog.getByRole("button", { name: "Kirim undangan" }).click();
    await expect(card).toContainText("Menunggu");
    await card.scrollIntoViewIfNeeded();
    await shot(office, width, "3-menunggu");

    // The student opens the link and proves who they are.
    const { page: student, link } = await openMail(browser, role, email, width);
    await student.goto(link);
    await expect(student.getByText("SD Contoh Harapan mengundang")).toBeVisible();
    expect(student.url()).not.toContain("token");
    await expect(student.getByText(child.name)).toHaveCount(0);
    const birth = student.getByLabel("Tanggal lahir");
    await birth.pressSequentially("05032016");
    await student.getByRole("button", { name: "Buka data saya" }).click();
    await expect(student.getByRole("alert")).toContainText("Sisa 4 percobaan.");
    await shot(student, width, "4-tanggal-salah");
    await gallery(student, width, "undangan-siswa");
    await birth.pressSequentially(born);
    await student.getByRole("button", { name: "Buka data saya" }).click();
    await expect(student).toHaveURL(/\/my-children$/);

    // Their own record, and nothing that belongs to the guardian or to a classmate.
    await expect(student.getByRole("heading", { name: child.name, level: 1 })).toBeVisible();
    await expect(student.getByRole("banner")).toContainText("Data saya");
    const part = (name: string) => student.getByRole("region", { name });
    await expect(part("Presensi").getByRole("listitem")).toHaveCount(1);
    await expect(part("Rapor").getByRole("button")).toHaveCount(1);
    await expect(part("Pengumuman").getByRole("button").first()).toBeVisible();
    for (const closed of ["Tabungan", "Pesan", "Surat izin"])
      await expect(part(closed)).toHaveCount(0);
    await nobodyElse(student, child.name);
    await shot(student, width, "5-data-saya", true);
    await gallery(student, width, "data-saya", true);
    const about = (id: string, path: string) =>
      student.request.get(`/api/v1${path}`, { headers: { "X-Child-ID": id } });
    expect((await about(classmate.studentId, "/attendance/family/attendance")).status()).toBe(404);
    expect((await about(child.studentId, "/finance/family/savings")).status()).toBe(403);
    await student.goto(`/people-data/students?unit=${unit}`);
    await nobodyElse(student, child.name);

    // The school ends the access and the next look shows nothing.
    await openStudent(office, unit, child.name);
    await expect(card).toContainText("Bisa masuk");
    await card.scrollIntoViewIfNeeded();
    await shot(office, width, "6-bisa-masuk");
    await card.getByRole("button", { name: "Akhiri akses" }).click();
    await shot(office, width, "7-akhiri");
    await dialog.getByRole("button", { name: "Akhiri akses" }).click();
    await expect(card).toContainText("Belum punya akses");
    await student.goto("/my-children");
    await expect(student.getByText("Belum ada data yang bisa ditampilkan")).toBeVisible();
    await shot(student, width, "8-kosong");
    await student.context().close();
    await office.context().close();
  });
}
