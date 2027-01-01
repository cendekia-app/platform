import { expect, test, type Locator, type Page } from "@playwright/test";

import { asRole, school } from "./stack";

async function upload(page: Page, unit: string, kind: "Murid" | "Rombel", source: string) {
  await page.goto(`/data-quality/import?unit=${unit}`);
  await page.getByRole("button", { name: "Impor berkas" }).filter({ visible: true }).click();
  const form = page.getByRole("dialog");
  await form.getByRole("combobox").first().click();
  await page.getByRole("option", { name: kind, exact: true }).click();
  await form.locator("input[type=file]").setInputFiles({
    name: `${kind}.csv`,
    mimeType: "text/csv",
    buffer: Buffer.from(source),
  });
  await form.getByRole("button", { name: "Periksa berkas" }).click();
  return page.getByRole("button", { name: "Simpan data" }).filter({ visible: true });
}

async function commit(page: Page, save: Locator) {
  await save.click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Simpan data" }).click();
  await expect(page.getByText("Data sudah tersimpan.")).toBeVisible();
}

for (const width of [360, 1280] as const) {
  test(`MTs: corrected pupil import through cash close at ${width} px`, async ({ browser }) => {
    test.setTimeout(120_000);
    const { unit, semester, classId } = school().mts[width];
    const [operator, teacher, teller, treasurer, principal] = await Promise.all([
      asRole(browser, `mts_${width}_operator`, { width }),
      asRole(browser, `mts_${width}_teacher`, { width }),
      asRole(browser, `mts_${width}_teller`, { width }),
      asRole(browser, `mts_${width}_treasurer`, { width }),
      asRole(browser, `mts_${width}_principal`, { width }),
    ]);
    const today = new Date().toLocaleDateString("sv-SE", { timeZone: "Asia/Jakarta" });
    const savings = "/finance/savings/";
    const headers = { "X-Unit-ID": unit };
    const get = async (page: Page, path: string) => {
      const response = await page.request.get("/api/v1" + path, { headers });
      expect(response.ok(), `${path}: ${await response.text()}`).toBe(true);
      return response.json();
    };
    const send = async (
      page: Page,
      path: string,
      data: object,
      options: {
        version?: number;
        method?: string;
        refusal?: number;
      } = {},
    ) => {
      const response = await page.request.fetch("/api/v1" + path, {
        method: options.method ?? "POST",
        data,
        headers: {
          ...headers,
          "Idempotency-Key": crypto.randomUUID(),
          ...(options.version && { "If-Match": `"${options.version}"` }),
        },
      });
      expect(
        options.refusal ? [options.refusal] : [200, 201],
        `${path}: ${await response.text()}`,
      ).toContain(response.status());
      return response.json();
    };
    try {
      const name = "Murid Contoh";
      const nis = `81${width}`;
      const source = `Nama Lengkap,Jenis Kelamin,Tanggal Lahir,NIS\n${name},L,31/02/2014,${nis}\n`;
      const rejected = await upload(operator, unit, "Murid", source);
      await expect(operator.getByRole("button", { name: "Lewati baris" })).toHaveCount(1);
      await expect(rejected).toBeDisabled();
      const report = operator.waitForEvent("download");
      await operator.getByRole("button", { name: "Unduh laporan kesalahan" }).click();
      await operator.getByRole("menuitem", { name: "CSV" }).click();
      expect(await (await report).failure()).toBeNull();
      const pupils = async () => (await get(operator, "/people/students")).items;
      expect(await pupils()).toHaveLength(0);
      await commit(
        operator,
        await upload(operator, unit, "Murid", source.replace("31/02/2014", "2014-02-28")),
      );
      const students = await pupils();
      expect(students).toEqual([
        expect.objectContaining({ fullName: name, nis, status: "active" }),
      ]);
      const studentId = students[0].id;
      expect(await get(operator, `/people/students/${studentId}`)).toMatchObject({
        id: studentId,
        nis,
        birthDate: "2014-02-28",
      });
      const year = (await get(operator, "/roster/school-years")).items[0].name;
      await commit(
        operator,
        await upload(
          operator,
          unit,
          "Rombel",
          `Tahun Ajaran,Tingkat,Nama Rombel,Kapasitas\n${year},mts_1,VII Contoh ${width},30\n`,
        ),
      );
      const completeness = await get(operator, "/importer/completeness");
      for (const kind of ["students", "class_groups"]) {
        expect(completeness.kinds).toContainEqual(
          expect.objectContaining({ kind, submitted: 1, recorded: 1 }),
        );
      }
      const guardian = await send(operator, "/people/guardians", {
        fullName: "Wali Contoh",
        phone: "+6281298712345",
        link: { studentId, relationship: "mother", isPrimary: true },
      });
      const [link] = guardian.links;
      expect(link.studentId).toBe(studentId);
      await send(
        operator,
        `/people/guardian-links/${link.id}`,
        {
          authority: {
            basis: "parental_authority",
            document: "birth_certificate",
            seenOn: today,
            validFrom: today,
          },
        },
        { method: "PATCH", version: link.version },
      );
      const pin = school().guardianPin;
      await send(operator, `/people/guardians/${guardian.id}/pin`, { pin, pinConfirmation: pin });
      const placement = await send(operator, "/roster/enrolments", {
        studentId,
        semesterId: semester,
        classGroupId: classId,
        effectiveFrom: today,
      });
      expect(placement).toMatchObject({ studentId, classGroupId: classId });
      const accounts = async () => (await get(treasurer, savings + "accounts")).items;
      await expect.poll(accounts).toEqual([expect.objectContaining({ studentId, balance: 0 })]);
      const accountId = (await accounts())[0].id;
      const balance = async () => (await get(treasurer, savings + "accounts/" + accountId)).balance;
      const change = await send(operator, "/setting/policy-changes", {
        key: "finance.collection_channels",
        value: { choices: ["collective", "teller"] },
        effectiveFrom: today,
        reason: "Setoran langsung di loket",
      });
      await send(principal, `/setting/policy-changes/${change.id}/approve`, {});
      const desk = savings + "deposits/teller";
      const deposit = { accountId, amount: 10_000 };
      await send(operator, desk, deposit, { refusal: 403 });
      await send(teacher, desk, deposit, { refusal: 403 });
      expect(await balance()).toBe(0);
      const handOver = async (holder: Page, amount: number) => {
        const [drawer] = (await get(holder, savings + "custody-accounts?kind=staff")).items;
        const transfer = await send(holder, savings + "handovers", { custodyAccountId: drawer.id });
        const path = savings + "handovers/" + transfer.id;
        expect((await get(treasurer, path)).expectedAmount).toBeUndefined();
        const counted = await send(
          treasurer,
          path + "/count",
          { countedAmount: amount },
          { version: transfer.version },
        );
        expect(counted).toMatchObject({ id: transfer.id, differenceAmount: 0 });
      };
      await teacher.goto("/finance/savings?unit=" + unit);
      await teacher.getByRole("textbox", { name }).fill("5000");
      await teacher.getByRole("button", { name: "Simpan setoran" }).click();
      await teacher.getByRole("button", { name: "Konfirmasi setoran" }).click();
      await expect(teacher.getByRole("region", { name: "Struk setoran terakhir" })).toContainText(
        name,
      );
      expect(await balance()).toBe(0);
      await handOver(teacher, 5000);
      expect(await balance()).toBe(5000);
      await teller.goto("/teller-desk/deposit?unit=" + unit);
      const find = teller.getByLabel("Nama murid atau kode kartu");
      await find.fill(name);
      await expect(teller.locator("form").getByRole("button", { name })).toBeVisible();
      await find.press("Enter");
      const amount = teller.getByLabel("Jumlah setoran");
      await amount.fill(String(deposit.amount));
      let originalId: string | undefined;
      let originalKey: string | undefined;
      await teller.route(
        "**" + desk,
        async (route) => {
          originalKey = route.request().headers()["idempotency-key"];
          const committed = await route.fetch();
          originalId = (await committed.json()).id;
          await route.abort();
        },
        { times: 1 },
      );
      await amount.press("Enter");
      await expect(teller.getByRole("alert")).toBeVisible();
      expect(originalId).toBeTruthy();
      expect(originalKey).toBeTruthy();
      const retry = teller.waitForResponse(
        (r) => r.request().method() === "POST" && r.url().endsWith(desk),
      );
      await teller.getByRole("button", { name: "Catat setoran" }).click();
      const replay = await retry;
      expect(replay.request().headers()["idempotency-key"]).toBe(originalKey);
      expect(replay.headers()["idempotent-replayed"]).toBe("true");
      const receipt = await replay.json();
      expect(receipt).toMatchObject({
        id: originalId,
        classGroupId: classId,
        count: 1,
        lines: [{ ...deposit, status: "pending" }],
      });
      await expect(teller.locator("output").filter({ hasText: "Setoran tercatat" })).toContainText(
        receipt.lines[0].receiptNumber,
      );
      const pdf = await teller.request.get(`/api/v1${savings}deposits/${receipt.id}/receipts`, {
        headers: { ...headers, Accept: "application/pdf" },
      });
      const slip = (await pdf.body()).toString("latin1");
      expect(slip).toMatch(/^%PDF-/);
      expect(slip).toContain(name);
      expect(slip).toContain(receipt.lines[0].receiptNumber);
      expect(slip).toContain(`VII Contoh ${width}`);
      await handOver(teller, 10_000);
      const [safe] = (await get(treasurer, savings + "custody-accounts?kind=safe")).items;
      const pending = await send(treasurer, savings + "withdrawals", {
        accountId,
        amount: 5000,
        paidFromAccountId: safe.id,
      });
      expect(pending).toMatchObject({ studentId, accountId, status: "pending_approval" });
      const approve = `${savings}withdrawals/${pending.id}/approve`;
      const decision = { channel: "teller_pin", guardianId: guardian.id, pin };
      const version = pending.version;
      const denied = await send(treasurer, approve, decision, { version, refusal: 422 });
      expect(denied.type).toMatch(/\/same-person-refused$/);
      expect(await balance()).toBe(15_000);
      const paid = await send(teller, approve, decision, { version });
      expect(paid).toMatchObject({
        studentId,
        accountId,
        status: "approved",
        receiptNumber: expect.any(String),
      });
      const day = await send(treasurer, savings + "day-closes", {
        businessDate: today,
        denominations: [{ value: 10000, form: "note", quantity: 1 }],
      });
      expect(day).toMatchObject({ status: "counted", businessDate: today });
      expect(day.expectedAmount).toBeUndefined();
      expect(day.differenceAmount).toBeUndefined();
      const locked = await send(
        treasurer,
        `${savings}day-closes/${day.id}/lock`,
        { note: "Kas sudah dihitung" },
        { version: day.version },
      );
      expect(locked).toMatchObject({
        id: day.id,
        status: "locked",
        reportNumber: expect.any(String),
      });
      expect(await get(treasurer, `${savings}day-closes/${day.id}`)).toMatchObject({
        status: "locked",
        expectedAmount: 10000,
        countedAmount: 10000,
        differenceAmount: 0,
      });
      const reconciliation = await get(treasurer, savings + "reports/reconciliation?date=" + today);
      expect(reconciliation).toMatchObject({
        closeStatus: "locked",
        asOfDate: today,
        safeCountedAmount: 10000,
        physicalDifference: 0,
        safeBalance: 10000,
        studentSavingsTotal: 10000,
        staffCashTotal: 0,
        differenceAmount: 0,
      });
      const statement = await get(
        treasurer,
        `${savings}reports/accounts/${accountId}?from=${today}&to=${today}`,
      );
      expect(statement.totals).toMatchObject({
        depositAmount: 15000,
        withdrawalAmount: 5000,
        closingBalance: 10000,
      });
      expect(await accounts()).toEqual([
        expect.objectContaining({ id: accountId, studentId, balance: 10000 }),
      ]);
    } finally {
      await Promise.all(
        [operator, teacher, teller, treasurer, principal].map((page) => page.context().close()),
      );
    }
  });
}
