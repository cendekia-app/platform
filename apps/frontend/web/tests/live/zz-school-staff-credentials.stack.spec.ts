import { expect, test, type Page } from "@playwright/test";

import { pickDate } from "../pick-date";
import { asRole, school } from "./stack";

const today = new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Jakarta" }).format(new Date());
const desk = (page: Page, width: number) => {
  const main = page.getByRole("main");
  const sheet = page.getByRole("dialog").last();
  const button = (name: string | RegExp) =>
    main.getByRole("button", { name }).filter({ visible: true }).first();
  return {
    main,
    sheet,
    button,
    open: (route: string) => page.goto(`/hris/${route}?unit=${school().units[0]}`),
    choose: async (name: string, label: string) => {
      await sheet.getByRole("combobox", { name }).press("Enter");
      await page.getByRole("option", { name: label }).first().press("Enter");
    },
    save: async () => {
      await sheet.getByRole("button", { name: "Simpan", exact: true }).click();
      await expect(page.getByRole("dialog")).toHaveCount(0);
    },
    shot: async (name: string) => {
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
      if (process.env.CDK_LIVE_SHOTS) {
        // The selected tab slides into place with a spring.
        await page.waitForTimeout(350);
        await page.screenshot({
          path: `${process.env.CDK_LIVE_SHOTS}/${width}-${name}.png`,
          animations: "disabled",
          fullPage: true,
        });
      }
    },
  };
};

for (const width of [360, 1280]) {
  test(`staff records and self-service at ${width} px`, async ({ browser }) => {
    test.setTimeout(180000);
    const operator = await asRole(browser, "operator", { width });
    const office = desk(operator, width);
    const teacher = "Tari Guru Mapel";
    const head = "Sri Kepala Sekolah";
    const counselor = "Kemal Guru BK";
    const librarian = "Lina Pustakawan";
    const start =
      width === 360 ? today : new Date(Date.parse(today) + 86400000).toISOString().slice(0, 10);
    const file = async (name: string) => {
      await office.open("employees");
      await office.main.getByRole("tab", { name: /Semua/ }).click();
      await office.button(new RegExp(name)).click();
      await expect(office.button("Tambah catatan")).toBeVisible();
    };
    await file(teacher);
    await office.button("Ubah data").click();
    await office.choose("Status kepegawaian", "Tetap");
    await office.choose("Pendidikan terakhir", "Diploma");
    await office.save();
    await office.button("Tambah catatan").scrollIntoViewIfNeeded();
    await office.shot("staff-file");

    async function line(name: string) {
      await office.button("Tambah catatan").click();
      await office.sheet.getByRole("button", { name: "Atasan", exact: true }).click();
      await operator.getByRole("option", { name }).click();
      await pickDate(office.sheet, "Hari pertama", start);
      await pickDate(office.sheet, "Hari terakhir", start);
    }
    await line(head);
    await office.shot("superior");
    await office.save();
    await expect(office.main.getByText(head, { exact: true }).first()).toBeVisible();
    for (const scheme of ["Kesehatan", "Ketenagakerjaan"]) {
      await office.button("Tambah catatan").click();
      await office.choose("Jenis catatan", "BPJS " + scheme);
      await pickDate(office.sheet, "Hari pertama", start);
      await pickDate(office.sheet, "Hari terakhir", start);
      await office.shot("bpjs-" + scheme);
      await office.sheet
        .getByRole("textbox", { name: "Nomor peserta" })
        .fill("DEMO" + width + "1234");
      await office.save();
    }
    await file(counselor);
    await line(teacher);
    await office.save();
    await file(librarian);
    await line(counselor);
    await office.save();
    await file(head);
    await line(teacher);
    await office.sheet.getByRole("button", { name: "Simpan", exact: true }).click();
    await expect(office.sheet.getByText(/membentuk lingkaran/)).toBeVisible();
    await office.shot("circle-refused");
    await operator.context().close();

    const principal = await asRole(browser, "principal", { width });
    const view = desk(principal, width);
    await view.open("employees");
    await expect(view.main.getByRole("tab", { name: /Perlu dicek/ })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    await view.shot("employees");
    await view.main.getByRole("tab", { name: "Struktur organisasi" }).click();
    if (start !== today) await pickDate(view.main, view.button(/^Jabatan pada tanggal/), start);
    const team = view.main.getByRole("list", { name: "Bawahan langsung " + head });
    await expect(team.getByRole("button", { name: new RegExp(teacher) })).toBeVisible();
    const reports = team.getByRole("list", { name: "Bawahan langsung " + teacher });
    await expect(reports.getByRole("button", { name: new RegExp(counselor) })).toBeVisible();
    const last = reports.getByRole("list", { name: "Bawahan langsung " + counselor });
    await expect(last.getByRole("button", { name: new RegExp(librarian) })).toBeVisible();
    await expect(view.main.getByRole("heading", { name: "Belum punya atasan" })).toHaveCount(1);
    await expect(view.main.getByText(/Periksa ijazah/)).toHaveCount(0);
    await expect(view.main.getByRole("tab", { name: "Struktur organisasi" })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    await view.button(new RegExp(head)).focus();
    await view.shot("chart");
    await principal.keyboard.press("Tab");
    await expect(view.button(new RegExp(teacher))).toBeFocused();
    await view.main.getByRole("tab", { name: /Sertifikasi \d+/ }).click();
    const gap = view.button(/Tari Guru Mapel.*Periksa ijazah S1 atau D4/);
    await expect(gap).toBeVisible();
    await expect(view.main.getByRole("link", { name: /Permendikbudristek/ })).toBeVisible();
    await expect(view.main.getByRole("button", { name: /Jabatan pada tanggal/ })).toHaveCount(0);
    await view.shot("teacher-qualifications");
    await gap.press("Enter");
    await view.button("Kembali ke pegawai").click();
    await expect(view.main.getByRole("tab", { name: /Sertifikasi/ })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    await principal.context().close();

    const staff = await asRole(browser, "teacher", { width });
    const own = desk(staff, width);
    await own.open("credentials");
    await expect(own.main.getByText("****1234").first()).toBeVisible();
    await expect(own.main.getByText(/DEMO/)).toHaveCount(0);
    await expect(own.button("Tambah catatan")).toHaveCount(0);
    await own.shot("own-records");
    await own.button("Lihat nomor").click();
    await expect(own.main.getByText(/^DEMO/)).toBeVisible();
    await own.button("Sembunyikan nomor").click();
    await expect(own.main.getByText(/^DEMO/)).toHaveCount(0);
    await own.open("employees");
    await expect(own.main.getByText("Tidak ditemukan").first()).toBeVisible();
    await own.shot("staff-refused");
    await staff.context().close();
  });
}
