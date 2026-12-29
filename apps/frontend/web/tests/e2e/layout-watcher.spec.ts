import { expect, test } from "@playwright/test";

import { failOnDefects, watchLayout } from "../live/layout";

/** A card of 200 px with 16 px of padding. */
const card = (inside: string) =>
  `<div data-slot="card" style="width:200px;padding:16px;box-sizing:border-box">${inside}</div>`;
const example = (...cards: string[]) => ({
  contentType: "text/html",
  body: `<body style="margin:0;font:16px sans-serif"><main>${cards.join("")}</main></body>`,
});

for (const [kind, inside] of [
  ["edge", '<p style="margin:0 -16px">Akses sedang berlaku</p>'],
  ["cut", '<p style="width:40px;overflow:hidden;white-space:nowrap">Akses sedang berlaku</p>'],
  ["overlap", '<p style="margin:0">Nama</p><p style="margin:-18px 0 0">Kelas</p>'],
  ["outside", '<button style="width:260px">Simpan</button>'],
] as const) {
  test(`the layout watcher reports: ${kind}`, async ({ page }) => {
    const found: string[] = [];
    await watchLayout(page, async (defects) => {
      found.push(...defects.map((d) => d.kind));
    });
    await page.route("**/layout-example", (route) => route.fulfill(example(card(inside))));
    await page.goto("/layout-example");
    await expect.poll(() => found).toContain(kind);
  });
}

test("the layout watcher accepts a card that is in order", async ({ page }) => {
  const found: string[] = [];
  await watchLayout(page, async (defects) => {
    found.push(...defects.map((d) => `${d.kind} ${d.text}`));
  });
  // The broken second card shows that the look at both is over.
  const good = card(
    '<p>Akses sedang berlaku</p><p style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap">Nama murid yang sangat panjang sekali</p><p style="margin:0;display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:2;overflow:hidden">Murid dan warga membersihkan saluran air di depan sekolah pada hari Sabtu pagi</p><p style="margin:0">Seluruh sekolah</p><button>Simpan</button>',
  );
  const broken = card('<p style="margin:0 -16px">Rusak</p>');
  await page.route("**/layout-example", (route) => route.fulfill(example(good, broken)));
  await page.goto("/layout-example");
  await expect.poll(() => found).not.toEqual([]);
  expect(found).toEqual(["edge Rusak"]);
});

test("a defect fails the journey even when its picture never arrives", () => {
  test.fail(); // The test passes only when the defect is recorded as a failure.
  const defect = { kind: "edge", text: "Rusak", at: "card" } as const;
  void failOnDefects("guru")([defect], "/kelas", () => new Promise(() => {}));
});
