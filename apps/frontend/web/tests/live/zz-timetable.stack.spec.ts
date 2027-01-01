import { expect, test } from "@playwright/test";

import { assignMaths } from "./lessons";
import { asRole, type Role, school } from "./stack";

const days = ["Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"];
const today = days[new Date(Date.now() + 7 * 3_600_000).getUTCDay()] ?? "";

for (const { width, group, hour } of [
  { width: 360, group: "4A", hour: 1 },
  { width: 1280, group: "4B", hour: 2 },
]) {
  test(`the timetable of ${group} becomes a journal at ${width} px`, async ({ browser }) => {
    test.setTimeout(120_000);
    const unit = school().units[0];
    const open = async (role: Role, path: string) => {
      const page = await asRole(browser, role, { width });
      await page.goto(`${path}?unit=${unit}`);
      return { page, main: page.getByRole("main"), dialog: page.getByRole("dialog") };
    };
    const shot = async (page: Awaited<ReturnType<typeof open>>["page"], name: string) => {
      if (process.env.CDK_LIVE_SHOTS)
        await page.screenshot({
          path: `${process.env.CDK_LIVE_SHOTS}/${width}-jadwal-${name}.png`,
          animations: "disabled",
        });
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    };

    // The office sets the bells once, for every day so that the journey runs on any of them.
    const hours = await open("operator", "/institution/hours");
    if (group === "4A") {
      await hours.main.getByRole("button", { name: "Atur jam pelajaran" }).click();
      for (const day of ["Jumat", "Sabtu", "Minggu"])
        await hours.dialog.getByRole("button", { name: day, exact: true }).click();
      await hours.dialog.getByRole("button", { name: "Simpan" }).click();
      await expect(hours.dialog).toHaveCount(0);
    }
    await expect(hours.main.getByRole("heading", { name: "Senin–Minggu" })).toBeVisible();
    await shot(hours.page, "1-jam");

    const { page, main } = hours;
    await assignMaths(page, group);
    await page.goto(`/curriculum/schedule?unit=${unit}`);
    await main.getByRole("combobox", { name: "Rombel" }).press("Enter");
    await page.getByRole("option", { name: group, exact: true }).press("Enter");
    await main.getByRole("button", { name: "Ubah jadwal" }).click();
    await main.getByRole("radio", { name: /^Matematika/ }).press("Space");
    if (group === "4B")
      await expect(
        main.getByRole("button", { name: new RegExp(`^${today} jam ke-1,.*Mengajar di 4A`) }),
      ).toBeDisabled();
    await main.getByRole("button", { name: `${today} jam ke-${hour}, Kosong` }).click();
    await shot(page, "2-susun");
    await main.getByRole("button", { name: "Simpan jadwal" }).click();
    await expect(page.getByText(`Jadwal ${group} disimpan`)).toBeVisible();

    // Tari lands on her own week and writes about today.
    const teacher = await open("teacher", "/curriculum/schedule");
    await expect(teacher.main.getByRole("tab", { name: "Guru" })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    await expect(teacher.main.getByRole("button", { name: "Ubah jadwal" })).toHaveCount(0);
    await expect(teacher.main.getByText(group, { exact: true })).toBeVisible();
    await shot(teacher.page, "3-guru");
    await teacher.page.goto(`/curriculum/journal?unit=${unit}`);
    await teacher.main
      .getByRole("button", { name: `Isi jurnal ${group}, Matematika, Jam ke-${hour}` })
      .click();
    await teacher.dialog.getByRole("textbox", { name: "Materi" }).fill(`Pecahan di ${group}`);
    await teacher.dialog.getByRole("button", { name: "Simpan jurnal" }).click();
    await expect(teacher.main.getByText(`Pecahan di ${group}`)).toBeVisible();
    await teacher.page.reload();
    await expect(teacher.main.getByText(`Pecahan di ${group}`)).toBeVisible();
    await shot(teacher.page, "4-jurnal");

    // Her home page lists the lessons of today and no longer asks for this journal.
    await teacher.page.goto(`/?unit=${unit}`);
    const lesson = teacher.main.getByRole("listitem").filter({ hasText: `${group} · Matematika` });
    await expect(teacher.main.getByText("Mengajar hari ini")).toBeVisible();
    await expect(lesson.getByText("Terisi", { exact: true })).toBeVisible();
    await expect(lesson.getByRole("button")).toHaveCount(0);
    await shot(teacher.page, "4b-beranda");

    // The principal sees who has written and reads it, without writing.
    const head = await open("principal", "/curriculum/journal");
    await head.main.getByRole("button", { name: /Tari Guru Mapel/ }).click();
    await expect(head.main.getByText(`Pecahan di ${group}`)).toBeVisible();
    await expect(head.main.getByRole("button", { name: /^(Isi|Ubah) jurnal/ })).toHaveCount(0);
    await shot(head.page, "5-kepala");
    for (const one of [page, teacher.page, head.page]) await one.context().close();
  });
}
