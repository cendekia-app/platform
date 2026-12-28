import { expect, it } from "vitest";

import { sampleNumber, toFormat, toWords } from "./number-format";

it("shows a format in words and gives the same format back", () => {
  const format = "KWT/{ROM}/{YYYY}{YY}{MM}/{SEQ:5}";
  expect(toWords(format)).toBe("KWT/{romawi}/{tahun}{tahun:2}{bulan}/{urut:5}");
  expect(toFormat(toWords(format))).toBe(format);
  expect(toWords("format harus memuat tepat satu {SEQ:n}")).toBe(
    "format harus memuat tepat satu {urut:n}",
  );
});

it("writes capitals for the person and leaves an unknown part for the server to refuse", () => {
  expect(toFormat(" kw/{Tahun}/{urut:6} ")).toBe("KW/{YYYY}/{SEQ:6}");
  expect(toFormat("KW/{foo}/{urut:12}")).toBe("KW/{foo}/{SEQ:12}");
});

it("gives an example only for a format that is complete", () => {
  expect(sampleNumber("KWT/{ROM}/{YYYY}/{SEQ:5}", 1, "2027-01-11")).toBe("KWT/I/2027/00001");
  expect(sampleNumber("KW{YY}{MM}-{SEQ:4}", 12, "2027-03-31")).toBe("KW2703-0012");
  expect(sampleNumber("KW/{YYYY}/{SEQ:3}", 1532, "2027-06-01")).toBe("KW/2027/1532");
  expect(sampleNumber("KW/{YYYY}", 1, "2027-01-11")).toBeUndefined();
  expect(sampleNumber("KW/{SEQ:12}", 1, "2027-01-11")).toBeUndefined();
  expect(sampleNumber("KW/{YYYY/{SEQ:6}", 1, "2027-01-11")).toBeUndefined();
});
