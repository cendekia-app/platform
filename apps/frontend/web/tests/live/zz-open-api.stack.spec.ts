import { type Browser, expect, type Page, request, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

const main = (page: Page) => page.getByRole("main");

async function open(browser: Browser, role: Role, width: number, path = "/integration/api") {
  const page = await asRole(browser, role, { width });
  page.setDefaultTimeout(15_000);
  await page.goto(`${path}?unit=${school().units[0]}`);
  return page;
}

async function shot(page: Page, width: number, name: string) {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({ path: `${dir}/${width}-api-${name}.png`, animations: "disabled" });
}

// Spec 0058 AC-010: the operator asks, the principal approves and a program reads a class.
for (const width of [360, 1280]) {
  test(`a library reads a class after the principal agreed at ${width} px`, async ({ browser }) => {
    test.setTimeout(180_000);
    const receiver = `Perpustakaan digital ${width}`;
    const operator = await open(browser, "operator", width);
    const dialog = operator.getByRole("dialog");
    await expect(main(operator).getByText("Kunci API")).toBeVisible();
    await shot(operator, width, "1-awal");

    // Three steps: who, what, and the check.
    await operator.getByRole("button", { name: "Minta kunci" }).filter({ visible: true }).click();
    await dialog.getByRole("textbox", { name: "Penerima data" }).fill(receiver);
    await dialog.getByRole("textbox", { name: "Kegunaan" }).fill("Daftar anggota perpustakaan");
    await shot(operator, width, "2-penerima");
    await dialog.getByRole("button", { name: "Lanjut" }).click();
    await dialog.getByRole("checkbox", { name: /nama, NIS, dan status/ }).click();
    await dialog.getByRole("button", { name: "Lanjut" }).click();
    await expect(dialog.getByText("Wajib diisi.")).toBeVisible();
    await dialog.getByRole("button", { name: /Berlaku sampai/ }).click();
    await operator.getByRole("button", { name: "Bulan berikutnya" }).click();
    await operator.getByRole("button", { name: /^15 / }).click();
    await shot(operator, width, "3-data");
    await dialog.getByRole("button", { name: "Lanjut" }).click();
    await expect(dialog.getByText("Kelas, Siswa")).toBeVisible();
    await shot(operator, width, "4-periksa");
    await dialog.getByRole("button", { name: "Minta kunci" }).click();

    // The key is shown once.
    const once = operator.getByRole("alertdialog");
    const secret = await once.getByRole("status", { name: "Kunci" }).innerText();
    expect(secret).toMatch(/^cdk_live_[\w-]{43}$/);
    await shot(operator, width, "5-sekali");
    await once.getByRole("button", { name: "Sudah saya simpan" }).click();
    await expect(operator.getByText(secret)).toHaveCount(0);
    await expect(main(operator).getByRole("button", { name: new RegExp(receiver) })).toContainText(
      "Menunggu persetujuan",
    );

    // The program has no session, only the key.
    const program = await request.newContext({ extraHTTPHeaders: { "X-API-Key": secret } });
    const read = (path: string) =>
      program.get(new URL(`/api/v1/integration/open${path}`, operator.url()).href);
    expect((await read("/class-groups")).status()).toBe(401);

    // It waits on the principal's home page.
    const principal = await open(browser, "principal", width, "/");
    await expect(principal.getByText(/kunci API menunggu persetujuan/)).toBeVisible();
    await shot(principal, width, "6-menunggu");
    await principal.getByRole("link", { name: /Buka API/ }).click();
    await main(principal)
      .getByRole("button", { name: new RegExp(receiver) })
      .click();
    const sheet = principal.getByRole("dialog");
    await expect(sheet.getByText("Daftar anggota perpustakaan")).toBeVisible();
    await shot(principal, width, "7-permintaan");
    await sheet.getByRole("button", { name: "Setujui" }).click();
    await expect(sheet.getByText("Berlaku", { exact: true })).toBeVisible();

    const classes = (await (await read("/class-groups")).json()) as {
      items: { id: string; name: string }[];
    };
    const group = classes.items.find(({ name }) => name === "4A");
    const students = (await (await read(`/class-groups/${group!.id}/students`)).json()) as {
      items: { name: string }[];
    };
    expect(students.items.map(({ name }) => name)).toContain(school().students["4A"]![0]!.name);
    // The key was not given for attendance.
    const day = "2027-01-04";
    expect((await read(`/class-groups/${group!.id}/absences?from=${day}&to=${day}`)).status()).toBe(
      403,
    );

    // What the program asked is there to read, and the principal can stop it at once.
    await principal.reload();
    await main(principal)
      .getByRole("button", { name: new RegExp(receiver) })
      .click();
    await expect(sheet.getByText("Siswa satu kelas")).toBeVisible();
    await expect(sheet.getByText("Ditolak (403)")).toBeVisible();
    await shot(principal, width, "8-dipakai");
    await sheet.getByRole("button", { name: "Akhiri kunci" }).click();
    await principal.getByRole("alertdialog").getByRole("button", { name: "Akhiri kunci" }).click();
    await expect(principal.getByText("Kunci diakhiri")).toBeVisible();
    expect((await read("/class-groups")).status()).toBe(401);
    await program.dispose();
    await principal.context().close();

    // An address that does not exist: the operator sees that nothing arrives, and stops it.
    await operator.getByRole("button", { name: "Tambah alamat" }).click();
    const address = `https://perpustakaan-${width}.example/pesan`;
    await dialog.getByRole("textbox", { name: "Alamat" }).fill(address);
    await shot(operator, width, "9-alamat");
    await dialog.getByRole("button", { name: "Tambah alamat" }).click();
    await expect(once.getByRole("status", { name: "Kode tanda tangan" })).toHaveText(
      /^whsec_[\w+/=]{44}$/,
    );
    await once.getByRole("button", { name: "Sudah saya simpan" }).click();
    await main(operator)
      .getByRole("button", { name: new RegExp(address) })
      .click();
    await dialog.getByRole("button", { name: "Kirim pesan uji coba" }).click();
    await expect(dialog.getByText("Tidak ada jawaban")).toBeVisible({ timeout: 40_000 });
    await shot(operator, width, "10-pesan");
    await dialog.getByRole("switch", { name: "Kirim pesan ke alamat ini" }).click();
    await expect(dialog.getByText("Dimatikan", { exact: true })).toBeVisible();
    await operator.keyboard.press("Escape");
    await operator.getByRole("button", { name: "Panduan pengembang" }).click();
    await expect(dialog.getByText("/school-days?from=…&to=…")).toBeVisible();
    await shot(operator, width, "11-panduan");
    await operator.context().close();
  });
}
