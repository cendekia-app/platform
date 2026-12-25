import type {
  AuditFinding,
  FoundationAudit,
  FoundationMember,
  FoundationPolicy,
} from "@cendekia/api-client/consolidation";
import { expect, test } from "vitest";

import { auditMark, findingMark, waitingFindings } from "./audit";
import { policyMark, toConfirm } from "./policy";
import { termMark, withMember } from "./profile";

const today = "2027-02-12";
const school = (name: string, confirmedOn?: string) => ({
  school: { id: name, name },
  ...(confirmedOn && { confirmedOn }),
});
const policy = (state: FoundationPolicy["state"], ...receipts: FoundationPolicy["receipts"]) => ({
  state,
  receipts,
});
const finding = (rest: Partial<AuditFinding>) =>
  ({ id: "f", state: "sent", late: false, dueOn: "2027-02-20", ...rest }) as AuditFinding;
const audit = (rest: Partial<FoundationAudit>) =>
  ({
    id: "a",
    startsOn: "2027-02-01",
    endsOn: "2027-02-05",
    findings: [],
    ...rest,
  }) as unknown as FoundationAudit;

test("a school is asked to read an issued policy once, and a withdrawn one never", () => {
  expect(toConfirm(policy("issued", school("a")))).toBe(true);
  expect(toConfirm(policy("issued", school("a", today)))).toBe(false);
  expect(toConfirm(policy("withdrawn", school("a")))).toBe(false);
  expect(policyMark(policy("issued", school("a")), "school")).toEqual({
    text: "Perlu dibaca",
    tone: "warning",
  });
});

test("the office and the board count the schools that read a policy", () => {
  const half = policy("issued", school("a", today), school("b"));
  expect(policyMark(half, "office").text).toBe("Dibaca 1 dari 2 sekolah");
  expect(policyMark(half, "board").tone).toBe("info");
  expect(policyMark(policy("issued", school("a", today)), "board").tone).toBe("success");
});

test("a finding says whose turn it is, and red only after its day", () => {
  const sent = finding({});
  expect(findingMark(sent, "school")).toEqual({ text: "Perlu dijawab", tone: "warning" });
  expect(findingMark(sent, "office").tone).toBe("info");
  expect(findingMark(finding({ late: true }), "board").tone).toBe("danger");
  const answered = finding({ state: "answered", late: true });
  expect(findingMark(answered, "office").text).toBe("Periksa jawaban");
  expect(findingMark(answered, "school").tone).toBe("info");
});

test("the reader's own turn comes before what is late, the oldest day first", () => {
  const items = [
    audit({
      findings: [
        finding({ id: "late", late: true, dueOn: "2027-01-01" }),
        finding({ id: "check-2", state: "answered", dueOn: "2027-02-09" }),
        finding({ id: "check-1", state: "answered", dueOn: "2027-02-08" }),
        finding({ id: "waits" }),
        finding({ id: "done", state: "accepted" }),
      ],
    }),
  ];
  const ids = (viewer: "office" | "school" | "board") =>
    waitingFindings(items, viewer).map((row) => row.finding.id);
  expect(ids("office")).toEqual(["check-1", "check-2", "late"]);
  expect(ids("school")).toEqual(["late", "waits"]);
  expect(ids("board")).toEqual(["late"]);
});

test("an audit is ready to close when its days are over and nothing is open", () => {
  expect(auditMark(audit({ startsOn: "2027-03-01", endsOn: "2027-03-02" }), today).text).toBe(
    "Direncanakan",
  );
  expect(auditMark(audit({ endsOn: today }), today).text).toBe("Berjalan");
  expect(auditMark(audit({ findings: [finding({})] }), today).text).toBe("Tindak lanjut");
  expect(auditMark(audit({ findings: [finding({ state: "withdrawn" })] }), today).text).toBe(
    "Siap ditutup",
  );
  expect(auditMark(audit({ closedOn: today }), today).text).toBe("Selesai");
});

test("a term is marked from 90 days before it ends", () => {
  expect(termMark({}, today)).toBeUndefined();
  expect(termMark({ until: "2027-05-14" }, today)).toBeUndefined();
  expect(termMark({ until: "2027-05-13" }, today)?.tone).toBe("warning");
  expect(termMark({ until: today }, today)?.tone).toBe("warning");
  expect(termMark({ until: "2027-02-11" }, today)?.tone).toBe("danger");
});

test("a member is added, replaced or removed without touching the others", () => {
  const [a, b, c] = ["a", "b", "c"].map((name): FoundationMember => ({
    organ: "management",
    name,
    position: "Ketua",
  })) as [FoundationMember, FoundationMember, FoundationMember];
  expect(withMember([a, b], undefined, c)).toEqual([a, b, c]);
  expect(withMember([a, b], 0, c)).toEqual([c, b]);
  expect(withMember([a, b], 1)).toEqual([a]);
});
