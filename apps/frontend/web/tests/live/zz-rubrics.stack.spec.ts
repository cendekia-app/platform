import type { ConsentDecision, ConsentPurpose } from "@cendekia/api-client/privacy";
import { type Browser, expect, type Page, test as base } from "@playwright/test";

import { letStudentIn, nobodyElse, openMail, recordConsent, shot as shoot } from "./family";
import { call, openMaths } from "./lessons";
import { asRole, type Role, school } from "./stack";

// Score rubrics (spec 0096, AC-007): a teacher writes one rubric and judges a project, an essay and a grade book
// column with it; the student reads the levels once each score is published.

const journeys = [
  {
    width: 360,
    group: "4A",
    homeroom: "homeroom_teacher",
    student: "student",
    guardian: "guardian",
  },
  {
    width: 1280,
    group: "4B",
    homeroom: "homeroom_4b",
    student: "second_student",
    guardian: "second_guardian",
  },
] as const;

/** The office invites the child's guardian, who gets in with the PIN from the desk. */
async function letGuardianIn(
  browser: Browser,
  role: Role,
  pupil: { name: string; guardian: string },
  width: number,
) {
  const office = await asRole(browser, "operator", { width: 1280 });
  office.setDefaultTimeout(15_000);
  const card = office.locator('[data-slot="card"]').filter({ hasText: "Akses portal wali" });
  const open = async () => {
    await office.goto(`/people-data/guardians?unit=${school().units[0]}`);
    const search = office.getByRole("textbox", { name: "Cari nama wali" });
    await search.fill(pupil.guardian);
    await search.press("Enter");
    await office
      .getByRole("button", { name: new RegExp(pupil.guardian) })
      .first()
      .click();
    await expect(card).toBeVisible();
  };
  await open();
  await card.getByRole("link", { name: "Catat persetujuan" }).click();
  await recordConsent(office, pupil.name, "Melihat data anak di portal wali");
  await open();
  await card.getByRole("button", { name: "Undang wali" }).click();
  const email = `${role}@example.test`;
  await office.getByRole("dialog").getByLabel("Email wali").fill(email);
  await office.getByRole("dialog").getByRole("button", { name: "Kirim undangan" }).click();
  await expect(card).toContainText("Menunggu");
  await office.context().close();
  const { page, link } = await openMail(browser, role, email, width);
  await page.goto(link);
  await page.getByLabel("PIN 6 angka dari loket sekolah").fill(school().guardianPin);
  await page.getByRole("button", { name: "Buka data anak" }).click();
  await expect(page).toHaveURL(/\/my-children$/);
  return page;
}

/** Opens the page again and gives the levels of grade book columns the family gets. */
async function publishedTo(page: Page) {
  const [response] = await Promise.all([
    page.waitForResponse((r) => r.url().includes("/grading/family/rubric-results") && r.ok()),
    page.reload(),
  ]);
  return ((await response.json()) as { items: unknown[] }).items;
}

/** The level picked on each criterion: 50 and 30 of 50 each. */
async function judge(page: Page, submit: string) {
  const dialog = page.getByRole("dialog").filter({ has: page.getByRole("radiogroup") });
  await dialog.getByRole("button", { name: submit }).click();
  await expect(dialog.getByRole("alert")).toContainText("Pilih satu tingkat");
  await dialog
    .getByRole("radiogroup", { name: "Ketepatan" })
    .getByRole("radio", { name: /Baik/ })
    .click();
  await dialog
    .getByRole("radiogroup", { name: "Penjelasan" })
    .getByRole("radio", { name: /Cukup/ })
    .click();
  await expect(dialog.getByRole("status")).toHaveText("Skor 80 dari 100");
}

async function choose(page: Page, label: string, option: string) {
  await page.getByRole("dialog").getByRole("combobox", { name: label, exact: true }).press("Enter");
  await page.getByRole("option", { name: option, exact: true }).press("Enter");
}

const test = base.extend<{ trackFamily: (studentId: string) => Promise<void> }>({
  trackFamily: async ({ browser }, provide) => {
    const office = await asRole(browser, "operator", { width: 1280 });
    const cleanup: (() => Promise<void>)[] = [];
    await provide(async (studentId) => {
      const guardians = await call<{ items: { guardianId: string }[] }>(
        office,
        "GET",
        `/people/students/${studentId}/guardians`,
      );
      const guardianId = guardians.items[0]!.guardianId;
      const purposes = await call<{ items: ConsentPurpose[] }>(
        office,
        "GET",
        "/privacy/consent-purposes",
      );
      for (const [kind, id, code] of [
        ["student", studentId, "student_account"],
        ["guardian", guardianId, "mobile_view"],
      ] as const) {
        const purpose = purposes.items.find((item) => item.code === code);
        if (!purpose) throw new Error(`Missing ${code} purpose`);
        const access = () =>
          call<{ link?: { id: string }; invitation?: { id: string; status: string } }>(
            office,
            "GET",
            `/auth/${kind}-access/${id}`,
          );
        const decision = async () =>
          (
            await call<{ items: ConsentDecision[] }>(
              office,
              "GET",
              `/privacy/consent-decisions?studentId=${studentId}&guardianId=${guardianId}&purposeId=${purpose.id}&latestOnly=true`,
            )
          ).items[0];
        const before = await access();
        expect(Boolean(before.link)).toBe(false);
        expect(before.invitation?.status).not.toBe("pending");
        expect((await decision())?.decision).not.toBe("given");
        cleanup.push(
          async () => {
            const { link, invitation } = await access();
            if (link) await call(office, "POST", `/auth/${kind}-access/${link.id}/revoke`);
            if (invitation?.status === "pending")
              await call(office, "POST", `/auth/${kind}-invitations/${invitation.id}/revoke`);
          },
          async () => {
            const latest = await decision();
            if (latest?.decision !== "given") return;
            const { authorityId, noticeId, purposeId, decidedOn } = latest;
            await call(office, "POST", "/privacy/consent-decisions", {
              studentId,
              guardianId,
              authorityId,
              noticeId,
              purposeId,
              decidedOn,
              decision: "withdrawn",
              evidence: "witnessed_in_person",
            });
          },
        );
      }
    });
    const results = await Promise.allSettled(cleanup.map((run) => run()));
    await office.context().close();
    const failures = results.filter((result) => result.status === "rejected");
    if (failures.length)
      throw new AggregateError(
        failures.map((result) => result.reason),
        "Family teardown failed",
      );
  },
});

for (const { width, group, homeroom, student, guardian } of journeys) {
  test(`a teacher scores with a rubric and the family reads it at ${width} px`, async ({
    browser,
    trackFamily,
  }) => {
    test.setTimeout(300_000);
    const unit = school().units[0];
    const pupils = school().students[group]!;
    const child = pupils[0]!.name;
    const open = (who: Role) => asRole(browser, who, { width });
    const [operator, principal, own, teacher] = await Promise.all([
      open("operator"),
      open("principal"),
      open(homeroom),
      open("teacher"),
    ]);
    const {
      teachingId,
      subjectId,
      classGroupId,
      semester: semesterId,
      today,
    } = await openMaths({ operator, principal, homeroom: own }, group);
    teacher.setDefaultTimeout(15_000);
    const main = teacher.getByRole("main");
    const dialog = teacher.getByRole("dialog");
    const button = (name: string | RegExp, exact = false) =>
      teacher.getByRole("button", { name, exact }).filter({ visible: true }).first();
    const shot = async (name: string, of: Page = teacher) => {
      await shoot(of, "rubrik", width, name);
      expect(await of.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    };

    // The teacher writes the rubric once; the total is counted while it is typed.
    const title = `Proyek ${group}`;
    await teacher.goto(`/assessment/rubrics?unit=${unit}`);
    if (group === "4A") {
      await expect(main.getByText("Belum ada rubrik")).toBeVisible();
      await shot("01-kosong");
      // Only the first journey finds the page empty, so it takes the wide picture too.
      await teacher.setViewportSize({ width: 1280, height: 800 });
      await shoot(teacher, "rubrik", 1280, "01-kosong");
      await teacher.setViewportSize({ width, height: 780 });
    }
    await button("Tulis rubrik").click();
    const text = (name: string, at = 0) =>
      dialog.getByRole("textbox", { name, exact: true }).nth(at);
    await text("Nama rubrik").fill(title);
    for (const [n, [criterion, low]] of (
      [
        ["Ketepatan", 20],
        ["Penjelasan", 30],
      ] as const
    ).entries()) {
      if (n) await dialog.getByRole("button", { name: "Tambah kriteria" }).click();
      await text(`Kriteria ${n + 1}`).fill(criterion);
      for (const [at, [level, points]] of (
        [
          ["Cukup", low],
          ["Baik", 50],
        ] as const
      ).entries()) {
        await text(`Tingkat ${at + 1}`, n).fill(level);
        await text("Skor", n * 2 + at).fill(String(points));
      }
    }
    await expect(dialog.getByRole("status")).toHaveText("Skor tertinggi: 100");
    await shot("02-tulis");
    await dialog.getByRole("button", { name: "Simpan rubrik" }).click();
    await expect(dialog).toHaveCount(0);
    await button(new RegExp(title)).click();
    await expect(dialog.getByRole("button", { name: "Salin" })).toBeVisible();
    await shot("03-baca");
    await teacher.keyboard.press("Escape");
    await expect(dialog).toHaveCount(0);
    await shot("03-daftar");

    const rubricOn = async () => {
      await button("Rubrik", true).click();
      await choose(teacher, "Rubrik", `${title} (100)`);
      await dialog.getByRole("button", { name: "Simpan", exact: true }).click();
      await expect(dialog).toHaveCount(0);
    };

    // A project: the score is the levels, and it is never typed.
    const given = await call<{ items: { id: string }[] }>(
      teacher,
      "POST",
      "/learning/assignments",
      {
        teachingIds: [teachingId],
        semesterId,
        givenOn: today,
        dueOn: today,
        title: `Poster pecahan ${width}`,
        topic: "pecahan",
        instructions: "Buat poster tentang pecahan.",
        scored: true,
      },
    );
    await teacher.goto(`/lms/assignments?unit=${unit}&tugas=${given.items[0]!.id}`);
    await rubricOn();
    const scoreOf = (score: string) =>
      button(`Nilai dengan rubrik, Nilai ${child}: ${score}`, true);
    await scoreOf("belum ada skor").click();
    await judge(teacher, "Pakai skor ini");
    await shot("04-tingkat");
    await dialog.getByRole("button", { name: "Pakai skor ini" }).click();
    await expect(scoreOf("80")).toBeVisible();
    await button("Simpan catatan").click();
    await expect(main.getByText(/perubahan belum disimpan/)).toHaveCount(0);
    await shot("05-tugas");

    // The refusal: with a score given, the rubric stays.
    await button("Rubrik", true).click();
    await choose(teacher, "Rubrik", "Lepas rubrik");
    await dialog.getByRole("button", { name: "Simpan", exact: true }).click();
    await expect(dialog.getByRole("alert")).toContainText("Sudah ada skor");
    await shot("06-ditolak");
    await dialog.getByRole("button", { name: "Batal" }).click();

    // An essay worth 100 takes the same rubric.
    const essay = {
      subjectId,
      grade: "4",
      shared: false,
      kind: "essay",
      topic: "pecahan",
      indicator: "",
      guide: "",
      passage: "",
      options: [],
      text: `Jelaskan pecahan senilai (${width}).`,
    };
    const bank = await call<{ items: { id: string }[] }>(teacher, "POST", "/exam/questions", {
      items: [essay],
    });
    const head = {
      subjectId,
      grade: "4",
      shared: false,
      title: `Uraian ${width}`,
      minutes: 60,
      instructions: "",
    };
    type Versioned = { id: string; version: number };
    const paper = await call<Versioned>(teacher, "POST", "/exam/papers", head);
    const path = `/exam/papers/${paper.id}`;
    const filled = await call<Versioned>(
      teacher,
      "PUT",
      path,
      { ...head, items: [{ questionId: bank.items[0]!.id, points: 100 }] },
      paper.version,
    );
    await call(teacher, "POST", `${path}/finalize`, undefined, filled.version);
    const sitting = await call<Versioned>(teacher, "POST", `${path}/sittings`, {
      teachingId,
      semesterId,
      heldOn: today,
    });
    await teacher.goto(`/cbt/packages?unit=${unit}&ujian=${paper.id}&kelas=${sitting.id}`);
    await rubricOn();
    if (width < 768) {
      await button(new RegExp(child)).click();
      await button("Nilai dengan rubrik, Skor nomor 1: belum ada skor", true).click();
    } else
      await button(`Nilai dengan rubrik, Jawaban nomor 1, ${child}: belum ada skor`, true).click();
    await judge(teacher, "Pakai skor ini");
    await dialog
      .filter({ has: teacher.getByRole("radiogroup") })
      .getByRole("button", { name: "Pakai skor ini" })
      .click();
    if (width < 768) await dialog.getByRole("button", { name: "Selesai" }).click();
    await button("Simpan jawaban").click();
    await expect(main.getByText(/perubahan belum disimpan/)).toHaveCount(0);
    await shot("07-ujian");

    // A grade book column: judged on screen for one pupil, through the API for the others.
    const book = `/grading/gradebooks/${teachingId}/${semesterId}`;
    type Book = {
      version: number;
      status: string;
      plan: { id: string; title: string }[];
      items: { studentId: string; name: string }[];
    };
    const before = await call<Book>(teacher, "GET", book);
    await call<Book>(
      teacher,
      "PUT",
      `${book}/plan`,
      {
        method: "average",
        passing: 75,
        assessments: [{ title: "Proyek taman", topic: "pecahan", kind: "topic", weight: 1 }],
      },
      before.version,
    );
    await teacher.goto(
      `/assessment/gradebook?unit=${unit}&semester=${semesterId}&mapel=${teachingId}`,
    );
    await rubricOn();
    const cell = `Nilai dengan rubrik, Proyek taman, ${child}: belum ada skor`;
    await button(cell, true).click();
    await judge(teacher, "Simpan skor");
    await dialog.getByRole("button", { name: "Simpan skor" }).click();
    await expect(dialog).toHaveCount(0);
    await expect(button(`Nilai dengan rubrik, Proyek taman, ${child}: 80`, true)).toBeVisible();
    await shot("08-buku-nilai");

    // Before the report cards are out, the student sees the levels of the project and not of the column.
    await trackFamily(pupils[0]!.studentId);
    const reader = await letStudentIn(browser, student, child, width);
    const tasks = reader.getByRole("region", { name: "Tugas" });
    await tasks.getByRole("button", { name: /Poster pecahan/ }).click();
    const sheet = reader.getByRole("dialog");
    await expect(sheet.getByText("50 dari 50")).toBeVisible();
    await expect(sheet.getByText("30 dari 50")).toBeVisible();
    await nobodyElse(reader, child);
    await shot("09-murid-tugas", reader);
    await reader.keyboard.press("Escape");
    const results = reader.getByRole("region", { name: "Penilaian rubrik" });
    expect(await publishedTo(reader)).toEqual([]);
    await expect(tasks).toBeVisible();
    await expect(results).toHaveCount(0);
    const parent = await letGuardianIn(browser, guardian, pupils[0]!, width);
    const theirs = parent.getByRole("region", { name: "Penilaian rubrik" });
    expect(await publishedTo(parent)).toEqual([]);
    await expect(parent.getByRole("region", { name: "Tugas" })).toBeVisible();
    await expect(theirs).toHaveCount(0);

    const current = await call<Book>(teacher, "GET", book);
    const column = current.plan[0]!.id;
    const scored = await call<Book>(
      teacher,
      "PATCH",
      `${book}/scores`,
      {
        scores: current.items.flatMap(({ studentId, name }) =>
          name === child ? [] : [{ studentId, assessmentId: column, levels: [0, 0] }],
        ),
        descriptions: [],
      },
      current.version,
    );
    await call(teacher, "POST", `${book}/submit`, undefined, scored.version);
    const report = `/grading/class-reports/${classGroupId}/${semesterId}`;
    type Report = { version: number; items: { studentId: string }[] };
    const draft = await call<Report>(own, "GET", report);
    const filledReport = await call<Report>(
      own,
      "PATCH",
      report,
      {
        items: draft.items.map(({ studentId }) => ({
          studentId,
          sick: 0,
          excused: 0,
          unexcused: 0,
          note: "",
          cocurricular: "",
          activities: [],
        })),
      },
      draft.version,
    );
    const handedIn = await call<Report>(
      own,
      "POST",
      `${report}/submit`,
      undefined,
      filledReport.version,
    );
    await call(principal, "POST", `${report}/publish`, undefined, handedIn.version);

    await reader.reload();
    await results.scrollIntoViewIfNeeded();
    await shot("10-murid-kartu", reader);
    await results.getByRole("button", { name: /Proyek taman/ }).click();
    await expect(sheet.getByText("30 dari 50")).toBeVisible();
    await shot("10-murid-rapor", reader);
    await parent.reload();
    await theirs.scrollIntoViewIfNeeded();
    await shot("11-wali-kartu", parent);
    await theirs.getByRole("button", { name: /Proyek taman/ }).click();
    await expect(parent.getByRole("dialog").getByText("50 dari 50")).toBeVisible();
    await nobodyElse(parent, child);
    await shot("11-wali-rapor", parent);
    for (const page of [operator, principal, own, teacher, reader, parent])
      await page.context().close();
  });
}
