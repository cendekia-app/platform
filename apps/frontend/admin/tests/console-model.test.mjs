import assert from "node:assert/strict";
import test from "node:test";

import { createServer } from "vite";

async function load(t, path) {
  const vite = await createServer({
    server: { middlewareMode: true, hmr: false },
    appType: "custom",
  });
  t.after(() => vite.close());
  return vite.ssrLoadModule(path);
}

test("an agreement counts through its last day and warns 60 days before it", async (t) => {
  const { agreementState, currentAgreement } = await load(t, "/src/lib/agreement-state.ts");
  const agreement = { startsOn: "2026-01-01", endsOn: "2026-12-31" };
  assert.equal(agreementState(agreement, "2025-12-31"), "upcoming");
  assert.equal(agreementState(agreement, "2026-11-01"), "ending");
  assert.equal(agreementState(agreement, "2026-10-31"), "active");
  assert.equal(agreementState(agreement, "2026-12-31"), "ending");
  assert.equal(agreementState(agreement, "2027-01-01"), "ended");
  const next = { startsOn: "2027-01-01", endsOn: "2027-12-31" };
  assert.equal(currentAgreement([next, agreement], "2026-12-24"), agreement);
  assert.equal(currentAgreement([next, agreement], "2027-01-01"), next);
  assert.equal(currentAgreement([], "2027-01-01"), undefined);
});

test("only months of the agreement that have ended can be billed", async (t) => {
  const { billableMonths } = await load(t, "/src/lib/billable-months.ts");
  const agreement = { startsOn: "2026-10-15", endsOn: "2027-01-10" };
  assert.deepEqual(billableMonths(agreement, "2026-10-31"), []);
  assert.deepEqual(billableMonths(agreement, "2026-12-01"), ["2026-10-01", "2026-11-01"]);
  assert.deepEqual(billableMonths(agreement, "2027-06-01"), [
    "2026-10-01",
    "2026-11-01",
    "2026-12-01",
    "2027-01-01",
  ]);
});

const run = (id, unitId, startedAt, status) => ({ id, unitId, startedAt, status });

test("the worklist drops what is settled and keeps the most serious first", async (t) => {
  const { worklist } = await load(t, "/src/features/overview/model/worklist.ts");
  const tasks = worklist(
    {
      breaks: [{ id: "b", unitId: "u", detectedAt: "2026-12-20", resolved: true }],
      incidents: [
        {
          foundationId: "f",
          notices: [
            { id: "sent", status: "sent", dueAt: "2026-12-01" },
            { id: "due", status: "partial", dueAt: "2026-12-26" },
          ],
        },
      ],
      runs: [
        run("old", "cleared", "2026-12-22", "difference"),
        run("new", "cleared", "2026-12-23", "ok"),
        run("bad", "u", "2026-12-23", "failed"),
      ],
      topUps: [],
      signUps: [{ id: "joining", foundationName: "Yayasan Baru", submittedAt: "2026-12-24" }],
      tickets: [
        { id: "late", foundationId: "f", status: "open", receivedAt: "2026-12-23" },
        { id: "early", foundationId: "f", status: "open", receivedAt: "2026-12-21" },
      ],
      agreements: [
        { id: "renewed", foundationId: "f", startsOn: "2026-01-01", endsOn: "2026-12-31" },
        { id: "next", foundationId: "f", startsOn: "2027-01-01", endsOn: "2027-12-31" },
        { id: "alone", foundationId: "g", startsOn: "2026-01-01", endsOn: "2026-12-31" },
      ],
    },
    "2026-12-24",
  );
  assert.deepEqual(
    tasks.map((task) => task.id),
    ["due", "bad", "joining", "early", "late", "alone"],
  );
});

test("growth counts every record made by the end of each month, across a new year", async (t) => {
  const { monthlyTotals } = await load(t, "/src/features/overview/model/growth.ts");
  const points = monthlyTotals(
    ["2026-11-30T23:00:00Z", "2026-12-31T10:00:00Z", "2027-01-02T10:00:00Z"],
    "2027-01-15",
    3,
  );
  assert.deepEqual(
    points.map((point) => [point.month.toISOString().slice(0, 7), point.total]),
    [
      ["2026-11", 1],
      ["2026-12", 2],
      ["2027-01", 3],
    ],
  );
});

test("an added, changed or removed school number asks for a register check", async (t) => {
  const { needsCheck } = await load(t, "/src/features/foundations/model/identifiers.ts");
  const now = { npsn: "20100001", nsm: "121231740001" };
  assert.deepEqual(needsCheck(now, now), []);
  assert.deepEqual(needsCheck({ ...now, npsn: "20100002" }, now), ["npsn"]);
  assert.deepEqual(needsCheck({ npsn: "", nsm: now.nsm }, now), ["npsn"]);
  assert.deepEqual(needsCheck({ npsn: "20100001", nsm: "" }), ["npsn"]);
});

test("rupiah typed with thousand dots is read whole and a decimal is refused", async (t) => {
  const { integer } = await load(t, "/src/features/billing/common.tsx");
  const read = (value) => {
    const form = new FormData();
    form.set("amount", value);
    return integer(form, "amount");
  };
  assert.equal(read("2.000.000"), 2_000_000);
  assert.equal(read("-150.000"), -150_000);
  assert.equal(read("2500"), 2500);
  for (const wrong of ["2.5", "1234.567", "1.00", "1,5", ""]) assert.ok(Number.isNaN(read(wrong)));
});

const notice = (id, version, effectiveFrom) => ({ id, version, effectiveFrom });

test("one notice is in force today, later ones wait and the rest were replaced", async (t) => {
  const { noticeStates } = await load(t, "/src/features/privacy/model.ts");
  const states = noticeStates(
    [
      notice("next", 4, "2027-01-01"),
      notice("fixed", 3, "2026-12-01"),
      notice("typo", 2, "2026-12-01"),
      notice("first", 1, "2026-07-01"),
    ],
    "2026-12-24",
  );
  assert.deepEqual(Object.fromEntries(states), {
    next: "next",
    fixed: "current",
    typo: "past",
    first: "past",
  });
});

const revision = (status, number) => ({ status, revision: number });

test("a new fee rule waits beside the approved one, and a stopped one leaves nothing current", async (t) => {
  const { sortRules } = await load(t, "/src/features/fee-rules/model.ts");
  const rules = [revision("proposed", 3), revision("rejected", 2), revision("approved", 1)];
  const { waiting, current, past } = sortRules(rules);
  assert.deepEqual([waiting, current, past], [rules[0], rules[2], [rules[1]]]);
  assert.equal(sortRules([revision("revoked", 2), revision("approved", 1)]).current, undefined);
});

test("an approved fee rule allows nothing outside the dates of its decree", async (t) => {
  const { standing } = await load(t, "/src/features/fee-rules/model.ts");
  const rule = { status: "approved", validFrom: "2026-07-01", validThrough: "2027-06-30" };
  const words = ["2026-06-30", "2026-07-01", "2027-06-30", "2027-07-01"].map(
    (day) => standing(rule, day).label,
  );
  assert.deepEqual(words, ["Belum mulai", "Berlaku", "Berlaku", "Masa berlaku habis"]);
});

test("a requested school is found by either official number", async (t) => {
  const { sameSchool, studentsOf } = await load(t, "/src/features/sign-ups/model/preparation.ts");
  const units = [
    { id: "a", npsn: "20100001" },
    { id: "b", npsn: "20100002", nsm: "121231740001" },
  ];
  assert.equal(sameSchool({ npsn: "20100001" }, units)?.id, "a");
  assert.equal(sameSchool({ nsm: "121231740001" }, units)?.id, "b");
  assert.equal(sameSchool({ npsn: "20109999" }, units), undefined);
  // A school without an NSM never matches another one without it.
  assert.equal(sameSchool({ npsn: "20109999", nsm: undefined }, units), undefined);
  assert.equal(studentsOf([{ students: 40 }, { students: 60 }]), 100);
});
