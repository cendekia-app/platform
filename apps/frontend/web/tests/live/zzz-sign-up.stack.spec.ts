import { expect, type Page, test } from "@playwright/test";

import { gallery, openMail, shot as shoot } from "./family";
import { asRole } from "./stack";

const shot = (page: Page, width: number, name: string, fullPage = false) =>
  shoot(page, "daftar", width, name, fullPage);

const widths = [
  { width: 360, role: "applicant", npsn: "20990001" },
  { width: 1280, role: "second_applicant", npsn: "20990002" },
] as const;

// Spec 0052 AC-007: a school that nobody knows yet becomes a customer with a first operator, without anyone writing to the
// database. Each width has a person of its own.
for (const { width, role, npsn } of widths) {
  test(`a new school asks to join and its operator gets in at ${width} px`, async ({ browser }) => {
    test.setTimeout(180_000);
    const foundation = `Yayasan Cahaya ${String(width)}`;
    const school = `SD Cahaya ${String(width)}`;
    const email = `${role}@example.test`;

    const person = await asRole(browser, role, { width });
    person.setDefaultTimeout(15_000);
    await person.goto("/sign-up");
    await person.getByLabel("Jumlah murid").fill("60");
    // 60 students at Rp 2.500 and the factor 1,3 of this plan.
    await expect(person.getByText(/195\.000/).first()).toBeVisible();
    await shot(person, width, "1-perkiraan", true);
    await gallery(person, width, "perkiraan", true);
    await person.getByRole("button", { name: "Ajukan sekolah" }).click();
    await person.getByLabel("Nama yayasan atau penyelenggara").fill(foundation);
    await person.getByLabel("Nama sekolah").fill(school);
    await person.getByLabel("NPSN").fill(npsn);
    await person.getByRole("checkbox", { name: "Tabungan dan SPP" }).click();
    await person.getByLabel("Nama Anda").fill("Rahmat Hidayat");
    await person.getByLabel("Jabatan").fill("Kepala sekolah");
    await person.getByLabel("Nomor ponsel").fill("0812 0000 0001");
    await shot(person, width, "2-formulir", true);
    await gallery(person, width, "formulir", true);
    await person.getByRole("button", { name: "Kirim permohonan" }).click();
    await expect(
      person.getByRole("heading", { name: "Permohonan Anda sudah kami terima" }),
    ).toBeVisible();
    await shot(person, width, "3-terkirim", true);

    const office = await asRole(browser, "console", { width });
    office.setDefaultTimeout(15_000);
    await office.goto("/sign-ups");
    await office.getByRole("button", { name: new RegExp(foundation) }).click();
    const sheet = office.getByRole("dialog");
    await expect(sheet.getByText(`SD, NPSN ${npsn}`)).toBeVisible();
    await shot(office, width, "4-konsol-permohonan");
    await sheet.getByRole("button", { name: "Terima" }).click();
    const form = sheet.last();
    await expect(form.getByText(`Buat baru: ${foundation}`)).toBeVisible();
    await form.getByRole("button", { name: "Terima" }).click();
    await expect(sheet.getByText("Belum ada langganan")).toBeVisible();

    await sheet.getByRole("button", { name: "Catat langganan" }).click();
    await expect(form.getByLabel("Kuota murid")).toHaveValue("60");
    await form.getByLabel("Nomor perjanjian").fill(`PKS/LIVE/${String(width)}`);
    await form.locator('input[name="startsOn"]').fill("2026-12-01");
    await form.locator('input[name="endsOn"]').fill("2027-11-30");
    await form.getByRole("button", { name: "Simpan" }).click();
    await expect(sheet.getByText(`PKS/LIVE/${String(width)}`)).toBeVisible();

    await sheet.getByRole("button", { name: "Tambah sekolah" }).click();
    await expect(form.locator('input[name="npsn"]')).toHaveValue(npsn);
    await form.getByRole("combobox", { name: "Bentuk satuan" }).click();
    await office.getByRole("option", { name: "SD", exact: true }).click();
    await form.getByRole("checkbox", { name: "Bukti sudah disimpan dengan nomor ini" }).click();
    await form.getByRole("button", { name: "Simpan" }).click();

    await sheet.getByRole("button", { name: "Nyalakan data dasar" }).click();
    await office
      .getByRole("alertdialog")
      .getByRole("button", { name: "Nyalakan", exact: true })
      .click();
    await sheet.getByRole("button", { name: "Undang operator" }).click();
    await expect(form.getByLabel("Alamat email")).toHaveValue(email);
    await form.getByRole("combobox", { name: "Jenis kelamin" }).click();
    await office.getByRole("option", { name: "Laki-laki" }).click();
    await form.getByRole("button", { name: "Kirim undangan" }).click();
    await expect(sheet.getByText(/Undangan terkirim ke/)).toBeVisible();
    await shot(office, width, "5-konsol-siap");

    await person.reload();
    await expect(person.getByRole("heading", { name: "Permohonan Anda diterima" })).toBeVisible();
    await shot(person, width, "6-diterima", true);

    // The page that reads the email's link belongs to Clerk; the stack accepts the same token without it.
    const { page: phone, link } = await openMail(browser, role, email, width);
    const token = new URLSearchParams(link.split("#")[1]).get("token");
    const accepted = await phone.request.post("/api/v1/auth/invitations/accept", {
      data: { token },
      headers: { "Idempotency-Key": crypto.randomUUID() },
    });
    expect(accepted.ok(), await accepted.text()).toBe(true);
    await phone.goto("/");
    await expect(phone.getByText(school).first()).toBeVisible();
    await shot(phone, width, "7-operator");

    await office.reload();
    await office.getByRole("tab", { name: "Diterima" }).click();
    await office.getByRole("button", { name: new RegExp(foundation) }).click();
    await expect(sheet.getByText("Operator sudah masuk")).toBeVisible();
    for (const page of [person, office, phone]) await page.context().close();
  });
}
