import type { IntakeSessions, SelectionSession, StepResult } from "@cendekia/api-client/admission";
import { describe, expect, it } from "vitest";

import { candidates, nextOpen, resultOf, scoredBySteps, sessionTime, stepsFor } from "./steps";

const by = { at: "2027-02-12T03:00:00Z", you: false };
const result = (more: Partial<StepResult>): StepResult => ({
  id: "r",
  outcome: "done",
  by,
  ...more,
});
const child = (applicationId: string, more: { result?: StepResult } = {}) => ({
  applicationId,
  number: 1,
  name: applicationId,
  ...more,
});
const session = (id: string, children: SelectionSession["children"]): SelectionSession => ({
  id,
  intakeId: "w",
  intakeName: "Gelombang 1",
  step: "quran",
  marked: true,
  day: "2027-02-15",
  startsAt: "08:00",
  endsAt: "09:30",
  place: "Ruang 1",
  room: 3,
  version: 1,
  children,
});

describe("the steps of a selection", () => {
  it("keeps tests and marks away from the youngest, and weights to waves ranked by score", () => {
    const steps = [
      { kind: "written_test" as const, weight: 60 },
      { kind: "observation" as const, weight: 40 },
    ];
    expect(stepsFor(steps, { untested: true, scored: true })).toEqual([{ kind: "observation" }]);
    expect(stepsFor(steps, { untested: false, scored: false })).toEqual([
      { kind: "written_test" },
      { kind: "observation" },
    ]);
    expect(stepsFor(steps, { untested: false, scored: true })).toEqual(steps);
    expect(scoredBySteps({ steps })).toBe(true);
    expect(scoredBySteps({ steps: [{ kind: "health" }] })).toBe(false);
  });

  it("reads a session and a result in plain words", () => {
    expect(sessionTime(session("a", []))).toBe("Senin, 15 Feb 2027, 08.00–09.30");
    expect(resultOf(result({ mark: 87.5 })).text).toBe("Nilai 87,5");
    expect(resultOf(result({ outcome: "absent" })).text).toBe("Tidak datang");
    expect(resultOf(result({ verdict: "talk" })).text).toBe("Perlu dibicarakan");
  });

  it("offers who sits here, who needs a day and who has another one, each once", () => {
    const here = session("a", [
      child("sits"),
      child("done", { result: result({ mark: 80 }) }),
      child("absent", { result: result({ outcome: "absent" }) }),
    ]);
    const other = session("b", [child("moves"), child("over", { result: result({ mark: 70 }) })]);
    const all: IntakeSessions = {
      items: [here, other],
      unplaced: [{ step: "quran", children: [child("absent"), child("waits")] }],
    };
    const rows = candidates(all, here);
    expect(rows.map(({ applicationId }) => applicationId)).toEqual([
      "sits",
      "done",
      "absent",
      "waits",
      "moves",
    ]);
    expect(rows.filter(({ fixed }) => fixed).map(({ name }) => name)).toEqual(["done"]);
    expect(rows.at(-1)?.elsewhere?.id).toBe("b");
  });

  it("goes on to the next child without a result and starts over at the top", () => {
    const rows = [child("a"), child("b", { result: result({ mark: 1 }) }), child("c")];
    expect(nextOpen(rows, "a")?.name).toBe("c");
    expect(nextOpen(rows, "c")?.name).toBe("a");
    expect(nextOpen([rows[0]!], "a")).toBeUndefined();
  });
});
