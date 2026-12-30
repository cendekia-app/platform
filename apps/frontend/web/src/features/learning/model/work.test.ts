import type { AssignmentLine, AssignmentPupil } from "@cendekia/api-client/learning";
import { describe, expect, it } from "vitest";

import {
  allHandedIn,
  isOpen,
  readScores,
  setLevels,
  setNote,
  setScore,
  setState,
  shown,
  statusOf,
  toChanges,
  withoutLevels,
} from "./work";

const pupil = (nis: string, saved: Partial<AssignmentPupil> = {}): AssignmentPupil => ({
  studentId: `s${nis}`,
  name: `Murid ${nis}`,
  nis,
  done: false,
  ...saved,
});
const ani = pupil("1");
const budi = pupil("2", { state: "missing" });
const citra = pupil("3", { state: "handed_in", score: 80 });

describe("recording work", () => {
  it("takes a score as work that came in, and keeps a state the teacher chose", () => {
    expect(shown(ani, setScore({}, ani, "75"))).toEqual({ state: "handed_in", score: "75" });
    const late = setState({}, ani, "late");
    expect(shown(ani, setScore(late, ani, "75"))).toEqual({ state: "late", score: "75" });
  });

  it("drops the score of a pupil who is excused or not recorded", () => {
    expect(shown(citra, setState({}, citra, "excused"))).toEqual({ state: "excused", score: "" });
    expect(shown(citra, setState({}, citra, undefined))).toEqual({ score: "" });
  });

  it("fills in everybody but the exceptions", () => {
    const drafts = allHandedIn({}, [ani, budi, citra]);
    expect(Object.keys(drafts)).toEqual([ani.studentId]);
  });

  it("forgets a change that was put back", () => {
    const typed = setScore({}, citra, "90");
    expect(toChanges(typed).items).toEqual([{ studentId: "s3", state: "handed_in", score: 90 }]);
    expect(setScore(typed, citra, "80")).toEqual({});
  });

  it("keeps the note with every other change, and forgets it with the record", () => {
    const noted = pupil("4", { state: "late", score: 70, note: "Perbaiki nomor 3." });
    expect(toChanges(setScore({}, noted, "85")).items).toEqual([
      { studentId: "s4", state: "late", score: 85, note: "Perbaiki nomor 3." },
    ]);
    expect(shown(noted, setNote({}, noted, ""))).toEqual({ state: "late", score: "70" });
    expect(setNote(setNote({}, noted, "Bagus"), noted, "Perbaiki nomor 3.")).toEqual({});
    expect(shown(noted, setState({}, noted, undefined))).toEqual({ score: "" });
  });

  it("clears a record by sending the pupil alone", () =>
    expect(toChanges(setState({}, budi, undefined)).items).toEqual([{ studentId: "s2" }]));

  it.each([
    [{ score: "" }, true, true],
    [{ state: "handed_in", score: "" }, true, true],
    [{ state: "handed_in", score: "" }, false, false],
    [{ state: "late", score: "0" }, true, false],
    [{ state: "missing", score: "" }, true, false],
    [{ state: "excused", score: "" }, true, false],
  ] as const)("%o of scored work (%s) is open: %s", (draft, scored, open) =>
    expect(isOpen(draft, scored)).toBe(open),
  );
});

describe("scores from a spreadsheet", () => {
  it("finds the pupils by NIS and names what it left out", () => {
    const found = readScores("Nama\tNIS\tNilai\nAni\t1\t75\nX\t9\t80\nBudi\t2\t110", [ani, budi]);
    expect(found).toMatchObject({ pupils: 1, unknown: ["9"], invalid: 1 });
    expect(found?.drafts).toEqual({ s1: { state: "handed_in", score: "75" } });
  });

  it("asks for the header", () => expect(readScores("1\t75", [ani])).toBeUndefined());
});

describe("where an assignment stands", () => {
  const line: AssignmentLine = {
    id: "a",
    title: "Latihan",
    topic: "pecahan",
    instructions: "",
    givenOn: "2027-01-11",
    dueOn: "2027-01-18",
    scored: true,
    semesterId: "s",
    subjectId: "m",
    classGroupName: "4A",
    mine: true,
    handedIn: 0,
    missing: 0,
    unscored: 0,
    recorded: false,
    sentCurrent: false,
    version: 1,
  };
  it.each([
    [{}, "waiting"],
    [{ handedIn: 2, unscored: 1 }, "scoring"],
    [{ handedIn: 2 }, "recorded"],
    [{ handedIn: 2, sentAt: "2027-01-19T00:00:00Z" }, "changed"],
    [{ handedIn: 2, sentAt: "2027-01-19T00:00:00Z", sentCurrent: true }, "sent"],
  ] as const)("%o is %s", (counts, status) =>
    expect(statusOf({ ...line, ...counts })).toBe(status),
  );
});

const level = (points: number) => ({ name: String(points), description: "", points });
const criteria = [
  { name: "A", levels: [level(20), level(50)] },
  { name: "B", levels: [level(20), level(50)] },
];

it("levels picked on another rubric go, and the rest of the record stays", () => {
  const drafts = setNote(setLevels({}, ani, criteria, [1, 0]), ani, "Rapi");
  expect(withoutLevels(drafts, [ani])).toEqual({
    s1: { state: "handed_in", score: "", note: "Rapi" },
  });
  const typed = setNote({}, ani, "Rapi");
  expect(withoutLevels(typed, [ani])).toEqual(typed);
});

it("rubric levels give the score, and other levels with the same sum are still a change", () => {
  const judged = { studentId: "s1", state: "handed_in", score: 70, levels: [0, 1] } as never;
  expect(setLevels({}, judged, criteria, [0, 1])).toEqual({});
  const moved = setLevels({}, judged, criteria, [1, 0]);
  expect(moved.s1).toEqual({ state: "handed_in", score: "70", levels: [1, 0] });
  expect(toChanges(moved).items).toEqual([
    { studentId: "s1", state: "handed_in", score: 70, levels: [1, 0] },
  ]);
  expect(setState(moved, judged, "excused").s1).toEqual({ state: "excused", score: "" });
  expect(setLevels({}, judged, criteria, undefined).s1).toEqual({
    state: "handed_in",
    score: "",
  });
});
