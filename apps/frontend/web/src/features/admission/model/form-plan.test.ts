import type { FormSection } from "@cendekia/api-client/admission";
import { describe, expect, it } from "vitest";

import {
  asked,
  askedNames,
  draftOf,
  formGap,
  missingNames,
  planOf,
  wantedSections,
  whenAsked,
} from "./form-plan";

const plan = {
  form: {
    asks: [{ part: "child", field: "nickname", required: true }],
    questions: [{ kind: "choice" as const, label: "Jurusan", required: true }],
    ownPapers: ["Surat RT", "Surat RW"],
    statements: [{ title: "Tata tertib", text: "Kami mengikuti tata tertib." }],
  },
  documents: ["family_card" as const, "own_b" as const],
  laterDocuments: ["photo" as const, "own_a" as const],
  steps: ["quran" as const],
};
const child: FormSection = {
  key: "child",
  label: "Anak",
  labelEn: "Child",
  sensitive: false,
  needsAgreement: false,
  agreed: false,
  hidden: false,
  answers: [],
  fields: ["nickname", "tribe"].map((key) => ({
    key,
    kind: "line",
    label: key === "tribe" ? "Suku" : "Nama panggilan",
    labelEn: key,
    choices: [],
    min: 0,
    max: 120,
    later: false,
    required: false,
  })),
};

describe("the form of a wave", () => {
  it("comes back from the editor as it went in", () => {
    const draft = draftOf(plan);
    const [question] = draft.questions;
    const filled = { ...draft, questions: [{ ...question!, choices: [" TKJ ", "", "RPL"] }] };
    const saved = planOf(filled);
    expect(saved.form.asks).toEqual(plan.form.asks);
    expect(saved.form.questions).toEqual([
      { kind: "choice", label: "Jurusan", required: true, choices: ["TKJ", "RPL"] },
    ]);
    expect(saved.documents).toEqual(plan.documents);
    expect(saved.laterDocuments).toEqual(plan.laterDocuments);
    expect(saved.form.statements).toEqual(plan.form.statements);
    const [statement] = draft.statements;
    expect(formGap({ ...filled, statements: [{ ...statement!, text: " " }] })).toContain(
      "pernyataan",
    );
    expect(draft.steps).toEqual([{ kind: "quran" }]);
    expect(draftOf({ ...plan, steps: [{ kind: "quran", weight: 40 }] }).steps[0]?.weight).toBe(40);
  });

  it("prints only what the wave asks, with the questions of the school last", () => {
    const [part, own, ...rest] = wantedSections(plan, { parts: [child] });
    expect(part?.fields.map(({ key, required }) => [key, required])).toEqual([["nickname", true]]);
    expect(own?.fields.map(({ label }) => label)).toEqual(["Jurusan"]);
    expect(rest).toEqual([]);
    expect(wantedSections({}, { parts: [child] })).toEqual([]);
  });

  it("keeps the moment of a paper the school named when an earlier one goes", () => {
    const draft = draftOf(plan);
    const { form, documents, laterDocuments } = planOf({
      ...draft,
      ownPapers: draft.ownPapers.slice(1),
    });
    expect(form.ownPapers).toEqual(["Surat RW"]);
    expect(documents).toContain("own_a");
    expect(laterDocuments).toEqual(["photo"]);
  });

  it("moves a question between now, later and never", () => {
    const later = asked(draftOf(plan), "child", "nickname", { when: "later", required: false });
    expect(whenAsked(later, "child", "nickname")).toEqual({ when: "later", required: false });
    const never = asked(later, "child", "nickname", { when: "never", required: true });
    expect(never.asks).toEqual([]);
  });

  it("names what still has to be written", () => {
    const draft = draftOf(plan);
    expect(formGap(draft)).toContain("Jurusan");
    const choices = ["A", "B"];
    const whole = { ...draft, questions: Array.from(draft.questions, (q) => ({ ...q, choices })) };
    expect(formGap(whole)).toBeUndefined();
    expect(formGap({ ...whole, ownPapers: [{ id: "x", name: " ", when: "now" }] })).toBeDefined();
  });

  it("reads as names", () => {
    const form = {
      ...plan.form,
      asks: [...plan.form.asks, { part: "child", field: "tribe", later: true }],
    };
    expect(askedNames({ form }, { parts: [child] })).toEqual({
      now: ["Nama panggilan", "Jurusan"],
      later: ["Anak"],
    });
    expect(missingNames([child], ["child.tribe", "own.q1"])).toEqual(["Suku"]);
  });
});
