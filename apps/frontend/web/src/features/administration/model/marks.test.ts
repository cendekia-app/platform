import type { Graduate, Graduation } from "@cendekia/api-client/administration";
import { describe, expect, it } from "vitest";

import {
  averageOf,
  decide,
  draftCount,
  graduateRest,
  invalidMarks,
  parseMark,
  readDiplomas,
  readMarks,
  showMark,
  toForm,
  typeMark,
  withAverages,
  withSubjects,
} from "./marks";

const graduate = (id: string, marks: (number | undefined)[], graduated?: boolean): Graduate => ({
  pupil: {
    id,
    name: `Murid ${id}`,
    nis: `10${id}`,
    nisn: "0012345678",
    birthPlace: "Bandung",
    bornOn: "2014-01-02",
    className: "6A",
  },
  marks: marks.map((hundredths) => (hundredths === undefined ? {} : { hundredths })),
  missing: [],
  ...(graduated === undefined ? {} : { graduated }),
});
const a = graduate("a", [8000, undefined], true);
const b = graduate("b", [7250, 9000]);
const graduation = {
  decidedOn: "2027-06-07",
  classIds: ["6a"],
  subjects: ["Matematika", "IPAS"],
  pupils: [a, b],
} as unknown as Graduation;

describe("marks", () => {
  it("reads whole hundredths without floats", () => {
    expect(["80", "80,5", "80.05", "100", "0", " 7,25 "].map(parseMark)).toEqual([
      8000, 8050, 8005, 10000, 0, 725,
    ]);
    expect(parseMark("")).toBeUndefined();
    expect(["100,01", "80,555", "-1", "delapan", "1e2", ","].map(parseMark)).toEqual(
      Array(6).fill(null),
    );
  });

  it("shows every mark the way it is read", () => {
    for (let mark = 0; mark <= 10_000; mark++) expect(parseMark(showMark(mark))).toBe(mark);
  });

  it("rounds a mean half up, like the server", () => {
    expect(averageOf([7249, 7250])).toBe(7250);
    expect(averageOf([1, 1, 2])).toBe(1);
    expect(averageOf([8000, undefined])).toBeUndefined();
    expect(averageOf([])).toBeUndefined();
  });

  it("forgets a cell that is typed back", () => {
    const typed = typeMark({}, a, 0, "81");
    expect(draftCount(typed)).toBe(1);
    expect(typeMark(typed, a, 0, "80")).toEqual({});
    expect(decide(decide({}, a, false), a, true)).toEqual({});
  });

  it("counts what cannot be saved", () => {
    expect(invalidMarks(typeMark(typeMark({}, a, 0, "x"), b, 1, "99"))).toBe(1);
  });

  it("graduates only pupils without a decision", () => {
    const drafts = graduateRest(decide({}, b, false), [a, b, graduate("c", [])]);
    expect(drafts.b?.graduated).toBe(false);
    expect(drafts.c?.graduated).toBe(true);
    expect(drafts.a).toBeUndefined();
  });

  it("saves everybody with what was typed", () => {
    const form = toForm(graduation, decide(typeMark({}, a, 1, "77,7"), b, false));
    expect(form.pupils).toEqual([
      { studentId: "a", graduated: true, marks: [{ hundredths: 8000 }, { hundredths: 7770 }] },
      { studentId: "b", graduated: false, marks: [{ hundredths: 7250 }, { hundredths: 9000 }] },
    ]);
  });

  it("keeps marks with a subject that is renamed or moved", () => {
    const form = withSubjects(toForm(graduation, {}), [
      { key: "1", name: "IPA ", from: 1 },
      { key: "2", name: "Seni" },
      { key: "0", name: "Matematika", from: 0 },
    ]);
    expect(form.subjects).toEqual(["IPA", "Seni", "Matematika"]);
    expect(form.pupils[1]?.marks).toEqual([{ hundredths: 9000 }, {}, { hundredths: 7250 }]);
  });

  it("fills only empty marks from report cards unless told to replace", () => {
    const averages = {
      subjects: ["ipas", "Seni Rupa", "PJOK"],
      pupils: [{ studentId: "a", marks: [{ hundredths: 8123 }, { hundredths: 9000 }, {}] }],
    };
    const form = toForm(graduation, typeMark({}, a, 1, "70"));
    const kept = withAverages(form, averages, ["ipas", "Seni Rupa"], false);
    expect(kept.subjects).toEqual(["Matematika", "IPAS", "Seni Rupa"]);
    expect(kept.pupils[0]?.marks).toEqual([
      { hundredths: 8000 },
      { hundredths: 7000 },
      { hundredths: 9000 },
    ]);
    expect(kept.pupils[1]?.marks[2]).toEqual({});
    expect(withAverages(form, averages, ["ipas"], true).pupils[0]?.marks[1]).toEqual({
      hundredths: 8123,
    });
  });

  it("reads pasted marks by NIS and subject", () => {
    const found = readMarks("NIS\tipas\tLain\n10a\t88,5\t1\n10b\tx\t2\n999\t70\t3", graduation);
    expect(found).toMatchObject({ columns: 1, pupils: 2, unknown: ["999"], invalid: 1 });
    expect(found?.drafts).toEqual({ a: { marks: { 1: "88,5" } } });
    expect(readMarks("NIS\tLain\n10a\t1", graduation)).toBeUndefined();
    expect(readMarks("10a\t1", graduation)).toBeUndefined();
  });

  it("reads pasted diploma numbers", () => {
    expect(
      readDiplomas("Nama;NIS;Nomor ijazah\nMurid a;10a;D-1\nMurid b;10b;\nX;7;D-9", [a, b]),
    ).toEqual({ numbers: { a: "D-1" }, unknown: ["7"] });
  });
});
