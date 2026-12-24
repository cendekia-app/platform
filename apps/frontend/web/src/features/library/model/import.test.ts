import type { NewLibraryBook } from "@cendekia/api-client/library";
import { expect, test } from "vitest";

import { lossText, readBooks, sendBooks } from "./import";

const header =
  "title,gmd_name,edition,isbn_issn,publisher_name,publish_year,collation,series_title,call_number,language_name,place_name,classification,notes,image,sor,authors,topics,item_code";
const line =
  '"Laskar ""Pelangi""",Text,,978-979-3062-79-1,Bentang Pustaka,2005,xii + 529 hlm,,813 HIR l,Indonesia,Yogyakarta,813,"Baris satu\\nBaris dua",,,<Hirata, Andrea><Editor Contoh>,<Novel><Persahabatan>,<B00001><B00002>';
const slims = line.replace("<Hirata, Andrea><Editor Contoh>", '"<Hirata, Andrea><Editor Contoh>"');

test("a SLiMS file reads with its header and without it", () => {
  const withHeader = readBooks(`${header}\r\n${slims}\r\n`);
  expect(withHeader).toEqual({
    rows: [
      {
        title: 'Laskar "Pelangi"',
        authors: "Hirata, Andrea; Editor Contoh",
        publisher: "Bentang Pustaka",
        isbn: "978-979-3062-79-1",
        callNumber: "813 HIR l",
        subject: "Novel, Persahabatan",
        lendable: true,
        year: 2005,
        copies: { codes: ["B00001", "B00002"] },
      },
    ],
    copies: 2,
    untitled: [],
    cut: 0,
    dropped: 0,
  });
  expect(readBooks(slims)).toEqual(withHeader);
});

test("a copied table reads with Indonesian titles in any order", () => {
  const found = readBooks(
    "Jumlah\tJudul Buku\tPengarang\tNo. Panggil\n3\tBumi, Bulan\tPenulis Contoh\t813 PEN b\n\n\t \tTanpa judul\t\n",
  );
  expect(found?.rows).toMatchObject([
    {
      title: "Bumi, Bulan",
      authors: "Penulis Contoh",
      callNumber: "813 PEN b",
      copies: { count: 3 },
    },
  ]);
  expect(found).toMatchObject({ copies: 3, untitled: [2] });
  expect(found && lossText(found)).toContain("2");
  expect(readBooks("Nama\tKelas\nBudi\t4A")).toBeUndefined();
  expect(readBooks("")).toBeUndefined();
});

test("texts and codes that are too long never reach the server", () => {
  const found = readBooks(`judul;kode;tahun\n${"a".repeat(301)};${"9".repeat(33)} B1;tt.`);
  expect(found?.rows[0]).toMatchObject({ title: "a".repeat(300), copies: { codes: ["B1"] } });
  expect(found?.rows[0]).not.toHaveProperty("year");
  expect(found).toMatchObject({ cut: 1, dropped: 1, copies: 1 });
});

test("many rows go in parts, and what was left out keeps its title", async () => {
  const rows = Array.from({ length: 501 }, (_, i) => ({ title: `Buku ${i}` }) as NewLibraryBook);
  const steps: number[] = [];
  const outcome = await sendBooks(
    rows,
    async (part) => ({ books: part.length - 1, copies: 1, skipped: [{ row: 0, reason: "known" }] }),
    (done) => steps.push(done),
  );
  expect(steps).toEqual([500, 501]);
  expect(outcome).toEqual({
    books: 499,
    copies: 2,
    leftOut: [
      { title: "Buku 0", reason: "known" },
      { title: "Buku 500", reason: "known" },
    ],
  });
});
