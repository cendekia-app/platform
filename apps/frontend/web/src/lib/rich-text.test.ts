import { describe, expect, it } from "vitest";

import { readFormula } from "./formula";
import { isRich, plainWords, readBlocks, readPieces } from "./rich-text";

const line = (text: string) => ({ is: "words", text });

describe("words", () => {
  it.each([
    "2**3 dan 4**5",
    "nama_file_soal",
    "Ibu kota ____ adalah ____.",
    "3 * 4 * 5",
    "Rp5.000 dan 50%",
    "**",
    String.raw`\(\tidakada{2}\)`,
    String.raw`\(\frac{1}\)`,
  ])("leaves %s as it was typed", (text) => {
    expect(isRich(text)).toBe(false);
    expect(readPieces(text)).toEqual([line(text)]);
  });

  it("reads marks, also inside each other", () => {
    expect(readPieces("Kata **bukan _pokok_** dan __garis__.")).toEqual([
      line("Kata "),
      { is: "bold", pieces: [line("bukan "), { is: "italic", pieces: [line("pokok")] }] },
      line(" dan "),
      { is: "underline", pieces: [line("garis")] },
      line("."),
    ]);
  });

  it("tells the scripts apart inside a sentence", () => {
    expect(readPieces("Arti kata السَّلَامُ عَلَيْكُمْ adalah …")).toEqual([
      line("Arti kata "),
      { is: "words", text: "السَّلَامُ عَلَيْكُمْ", lang: "ar" },
      line(" adalah …"),
    ]);
    const langs = ["ꦲꦏ꧀ꦱꦫꦗꦮ", "ᮃᮊ᮪ᮞᮛ", "ᬅᬓ᭄ᬱᬭ", "ᨕᨀᨛᨔᨑ", "中文", "これは日本", "한국어"].map((text) => {
      const [piece] = readPieces(text);
      return piece?.is === "words" && piece.text === text ? piece.lang : undefined;
    });
    expect(langs).toEqual(["jv", "su", "ban", "bug", "zh", "ja", "ko"]);
  });
});

describe("lines and tables", () => {
  it("lets each line start on the side of its script", () => {
    expect(readBlocks("اقرأ النص\n1. Bacalah النص")).toMatchObject([
      { rtl: true, lang: "ar" },
      { rtl: false },
    ]);
  });
  it("makes a table of lines with as many tabs, and of no single line", () => {
    expect(readBlocks("Data:\nNama\tUmur\nAni\t7\nselesai")).toMatchObject([
      { text: "Data:" },
      {
        is: "table",
        rows: [
          ["Nama", "Umur"],
          ["Ani", "7"],
        ],
      },
      { text: "selesai" },
    ]);
    expect(isRich("satu\tdua")).toBe(false);
  });
  it("gives a list plain words", () => {
    expect(plainWords(String.raw`Hitung **luas**: \(\frac{1}{2}a^{2}\)`)).toBe(
      "Hitung luas: 1/2 a^2",
    );
  });
});

describe("formulas", () => {
  it("reads fractions, roots, powers and words", () => {
    expect(readFormula(String.raw`x_{1}=\frac{-b+\sqrt[3]{b^2}}{2a}`)).toMatchObject({
      parts: [
        { is: "raised", base: { text: "x" }, down: { text: "1" } },
        { is: "sign", text: "=" },
        {
          is: "fraction",
          top: { parts: [{ text: "−" }, { text: "b" }, { text: "+" }, { is: "root" }] },
          bottom: { parts: [{ text: "2" }, { text: "a" }] },
        },
      ],
    });
    expect(readFormula(String.raw`\text{luas alas} \times 3,5`)).toMatchObject({
      parts: [{ text: "luas alas" }, { text: "×" }, { is: "number", text: "3,5" }],
    });
  });
  it.each([String.raw`\sqrt{`, "x^", "x^1^2", "}", "", "{".repeat(200)])("refuses %s", (text) => {
    expect(readFormula(text)).toBeUndefined();
  });
});
