import {
  archiveFeePlan,
  confirmFeeStatementLine,
  importFeeStatement,
  listFeeStatementLines,
  listGatewayPayments,
  listGatewayReconciliations,
  listCollectionRefunds,
  listGatewaySettlements,
  createCollectionRefund,
  decideCollectionRefund,
  retryGatewayReconciliation,
  type CollectionRefundCreate,
  type FeeStatementImport,
  type FeeStatementConfirmation,
  type ListFeeStatementLinesStatus,
  countFeeHandover,
  createFeePlan,
  decideFeeCorrection,
  decideFeeRelief,
  decideFeeReliefRevocation,
  decideOpeningArrears,
  listOpeningArrearBatches,
  previewOpeningArrears,
  proposeOpeningArrears,
  getFeeAging,
  getFeeInvoice,
  getFeeMonthlySummary,
  getFeeReceipt,
  issueEarlyFeeInvoices,
  issueFeeBillRun,
  listCustodyAccounts,
  listFeeCash,
  listFeeCorrections,
  listFeeDeposits,
  listFeeHandovers,
  listFeeInvoices,
  listFeePayments,
  listFeePlans,
  listFeeReceipts,
  listFeeReliefs,
  previewFeeBillRun,
  proposeFeeCorrection,
  proposeFeeRelief,
  proposeFeeReliefRevocation,
  publishFeePlan,
  recordFeeContribution,
  recordFeeDeposit,
  recordFeePayment,
  recordFeePaymentSession,
  resolveFeeHandover,
  resumeFeeBillRun,
  submitFeeHandover,
  updateFeePlan,
  type FeeContributionCreate,
  type FeeCorrection,
  type FeeCorrectionCreate,
  type FeeDecision,
  type FeeDepositCreate,
  type FeeEarlyIssueCreate,
  type FeeHandover,
  type FeeHandoverCreate,
  type FeeHandoverResolve,
  type FeeBillIssue,
  type FeeBillPreview,
  type FeeBillRun,
  type FeeBillRunResume,
  type FeeBillSelection,
  type FeePayment,
  type FeePaymentSessionCreate,
  type FeePaymentSessionPupil,
  type FeePlan,
  type FeePlanCreate,
  type FeePlanPatch,
  type FeeOpeningArrearRowInput,
  type FeeOpeningBatch,
  type FeeReceipt,
  type FeeRelief,
  type FeeReliefCreate,
  type FeeReliefRevokeCreate,
  type ListFeeInvoicesParams,
} from "@cendekia/api-client/finance";
import { getStudent, listStudents } from "@cendekia/api-client/people";
import {
  listClassGroups,
  listEnrolments,
  listGradeLevels,
  listSchoolYears,
} from "@cendekia/api-client/roster";

import { allPages } from "~/api/all-pages";
import { problemCode } from "~/api/errors";
import type { Found } from "~/components/directory/person-picker";
import { openPdf } from "~/lib/open-pdf";

const scope = (unit: string) => ({ cache: "no-store" as const, headers: { "X-Unit-ID": unit } });
const keyed = (unit: string, key: string, version?: number) => ({
  headers: {
    "X-Unit-ID": unit,
    "Idempotency-Key": key,
    ...(version === undefined ? {} : { "If-Match": `"${version}"` }),
  },
});
const pageSize = 50;

/** The body of a read, or an error when the server answered with anything else. */
function read(result: { status: number; data: unknown }, name: string) {
  if (result.status !== 200) throw new Error(name);
  return result.data;
}

export const schoolYears = (unit: string) =>
  allPages(async (cursor) => {
    const result = await listSchoolYears({ cursor, limit: 100 }, scope(unit));
    if (result.status !== 200) throw new Error("listSchoolYears");
    return result.data;
  });
export const gradeLevels = (unit: string) =>
  allPages(async (cursor) => {
    const result = await listGradeLevels({ cursor, limit: 100 }, scope(unit));
    if (result.status !== 200) throw new Error("listGradeLevels");
    return result.data;
  });
export const classGroups = (unit: string, schoolYearId: string) =>
  allPages(async (cursor) => {
    const result = await listClassGroups({ cursor, limit: 100, schoolYearId }, scope(unit));
    if (result.status !== 200) throw new Error("listClassGroups");
    return result.data;
  });
export async function findStudents(unit: string, q: string): Promise<Found[]> {
  const result = await listStudents({ q, limit: 8 }, scope(unit));
  if (result.status !== 200) throw new Error("listStudents");
  return result.data.items.map(({ id, fullName, nis }) => ({ id, name: fullName, note: nis }));
}
/** Finds active pupils by their exact NIS, a few at a time. The page never asks for the whole school to match a short list. */
export async function studentsByNis(unit: string, wanted: string[]): Promise<Map<string, Found>> {
  const found = new Map<string, Found>();
  const waiting = [...new Set(wanted)].filter((nis) => nis.length >= 2);
  const next = async (): Promise<void> => {
    const nis = waiting.pop();
    if (!nis) return;
    const result = await listStudents({ q: nis, status: "active", limit: 50 }, scope(unit));
    if (result.status !== 200) throw new Error("listStudents");
    const match = result.data.items.find((row) => row.nis === nis);
    if (match) found.set(nis, { id: match.id, name: match.fullName, note: match.nis });
    await next();
  };
  await Promise.all(Array.from({ length: 5 }, next));
  return found;
}
export async function student(unit: string, id: string): Promise<Found> {
  const result = await getStudent(id, scope(unit));
  if (result.status !== 200) throw new Error("getStudent");
  return { id, name: result.data.fullName };
}

export async function plans(unit: string, status: FeePlan["status"], cursor?: string) {
  const result = await listFeePlans({ status, cursor, limit: pageSize }, scope(unit));
  if (result.status !== 200) throw new Error("listFeePlans");
  return result.data;
}
export const activePlans = (unit: string) => allPages((cursor) => plans(unit, "published", cursor));
export const createPlan = (unit: string, key: string, body: FeePlanCreate) =>
  createFeePlan(body, keyed(unit, key));
export const changePlan = (unit: string, key: string, plan: FeePlan, body: FeePlanPatch) =>
  updateFeePlan(plan.id, body, keyed(unit, key, plan.version));
export const movePlan = (unit: string, key: string, plan: FeePlan, to: "publish" | "archive") =>
  (to === "publish" ? publishFeePlan : archiveFeePlan)(
    plan.id,
    undefined,
    keyed(unit, key, plan.version),
  );

export async function invoices(unit: string, params: ListFeeInvoicesParams) {
  const result = await listFeeInvoices({ limit: pageSize, ...params }, scope(unit));
  if (result.status !== 200) throw new Error("listFeeInvoices");
  return result.data;
}
/** What a pupil still owes, the oldest due date first. */
export async function owedBy(unit: string, studentId: string) {
  let countPending = false;
  const rows = await allPages(async (cursor) => {
    const page = await invoices(unit, { studentId, owing: "any", cursor, limit: 100 });
    countPending ||= !!page.countPending;
    return page;
  });
  return { items: rows.toSorted((a, b) => a.dueOn.localeCompare(b.dueOn)), countPending };
}
export async function invoice(unit: string, id: string) {
  const [bill, payments] = await Promise.all([
    getFeeInvoice(id, scope(unit)),
    listFeePayments({ feeInvoiceId: id, limit: 100 }, scope(unit)),
  ]);
  if (bill.status !== 200 || payments.status !== 200) throw new Error("getFeeInvoice");
  return { bill: bill.data, payments: payments.data.items };
}
export async function previewRun(unit: string, key: string, body: FeeBillSelection) {
  const result = await previewFeeBillRun(body, keyed(unit, key));
  if (result.status !== 200) throw new Error("previewFeeBillRun");
  return result.data;
}
/**
 * Issues what a preview showed to the end, up to 200 pupils per request, and reports each step. Every step has its own key
 * made from the first one, so a retry after a lost answer carries on where the run stopped and never bills a pupil twice.
 */
export async function issueRun(
  unit: string,
  key: string,
  body: FeeBillIssue,
  { previewId, previewDigest, openRun }: FeeBillPreview,
  onStep: (run: FeeBillRun) => void,
) {
  const resume = async (from: FeeBillRun, reviewed: FeeBillRunResume) =>
    (await resumeFeeBillRun(from.id, reviewed, keyed(unit, `${key}-${from.version}`, from.version)))
      .data as FeeBillRun;
  const finish = async (run: FeeBillRun): Promise<FeeBillRun> => {
    if (run.status === "completed") return run;
    onStep(run);
    return finish(await resume(run, {}));
  };
  return finish(
    openRun
      ? await resume(openRun, { previewId, previewDigest })
      : ((await issueFeeBillRun(body, keyed(unit, key))).data as FeeBillRun),
  );
}
export const issueEarly = (unit: string, key: string, body: FeeEarlyIssueCreate) =>
  issueEarlyFeeInvoices(body, keyed(unit, key));

export const activeClasses = (unit: string) =>
  allPages(async (cursor) => {
    const response = await listClassGroups({ cursor, limit: 100 }, scope(unit));
    if (response.status !== 200) throw new Error("listClassGroups");
    return response.data;
  });

export async function pupilsInClass(
  unit: string,
  classGroupId: string,
  q: string,
): Promise<Found[]> {
  const response = await listEnrolments({ classGroupId, q, limit: 10 }, scope(unit));
  if (response.status !== 200) throw new Error("listEnrolments");
  return response.data.items.map(({ studentId, studentName, studentNis }) => ({
    id: studentId,
    name: studentName,
    note: studentNis,
  }));
}

export async function gatewayChecks(unit: string, history: boolean, cursor?: string) {
  const response = await listGatewayReconciliations(
    { cursor, limit: pageSize, history },
    scope(unit),
  );
  if (response.status !== 200) throw new Error("listGatewayReconciliations");
  return response.data;
}

export async function gatewayPayments(unit: string, held: boolean, cursor?: string) {
  const response = await listGatewayPayments({ cursor, limit: pageSize, held }, scope(unit));
  if (response.status !== 200) throw new Error("listGatewayPayments");
  return response.data;
}

export async function refundRequests(unit: string, cursor?: string, pending = false) {
  const response = await listCollectionRefunds({ cursor, limit: pageSize, pending }, scope(unit));
  if (response.status !== 200) throw new Error("listCollectionRefunds");
  return response.data;
}

export async function settlements(unit: string, cursor?: string) {
  const response = await listGatewaySettlements({ cursor, limit: pageSize }, scope(unit));
  if (response.status !== 200) throw new Error("listGatewaySettlements");
  return response.data;
}

export async function requestRefund(body: CollectionRefundCreate, headers: Record<string, string>) {
  const res = await createCollectionRefund(body, { headers });
  if (res.status !== 201) throw new Error("createCollectionRefund");
  return res.data;
}

export async function decideRefund(id: string, body: FeeDecision, headers: Record<string, string>) {
  const res = await decideCollectionRefund(id, body, { headers });
  if (res.status !== 200) throw new Error("decideCollectionRefund");
  return res.data;
}

export async function checkReport(day: string, headers: Record<string, string>) {
  const res = await retryGatewayReconciliation({ day }, { headers });
  if (res.status !== 200) throw new Error("retryGatewayReconciliation");
  return res.data;
}

export async function statementLines(
  unit: string,
  status: ListFeeStatementLinesStatus,
  suffix: string,
  cursor?: string,
) {
  const response = await listFeeStatementLines(
    { cursor, limit: pageSize, status, suffix: suffix || undefined },
    scope(unit),
  );
  if (response.status !== 200) throw new Error("listFeeStatementLines");
  return response.data;
}

export async function uploadStatement(unit: string, key: string, body: FeeStatementImport) {
  const response = await importFeeStatement(body, keyed(unit, key));
  if (response.status !== 201) throw new Error("importFeeStatement");
  return response.data;
}

export async function confirmStatement(
  line: string,
  body: FeeStatementConfirmation,
  headers: Record<string, string>,
) {
  try {
    const response = await confirmFeeStatementLine(line, body, { headers });
    if (response.status !== 201) throw new Error("confirmFeeStatementLine");
    return response.data;
  } catch (error) {
    // This refusal belongs on the reference field. An uncertain request must keep its retry key.
    if (problemCode(error) === "bank-credit-unverified") return "wrong-reference" as const;
    throw error;
  }
}

export async function bankAccounts(unit: string) {
  const result = await listCustodyAccounts(
    { kind: "bank", status: "active", limit: 100 },
    scope(unit),
  );
  if (result.status !== 200) throw new Error("listCustodyAccounts");
  return result.data.items;
}
/** Records what a family paid: one payment for a single pupil, one session for several. */
export async function recordPayment(unit: string, key: string, body: FeePaymentSessionCreate) {
  const [only, ...others] = body.pupils;
  if (!only) throw new Error("recordPayment");
  if (others.length)
    return (
      (await recordFeePaymentSession(body, keyed(unit, key))).data as { payments: FeePayment[] }
    ).payments;
  const { pupils: _pupils, totalAmount: _total, ...money } = body;
  const result = await recordFeePayment(
    { ...money, amount: only.amount, allocations: only.allocations },
    keyed(unit, key),
  );
  return [result.data as FeePayment];
}
/** Records the money of a corrected payment on other bills. It keeps the day, place and bank credit it came with. */
export async function recordAgain(
  unit: string,
  key: string,
  held: FeeReceipt,
  { amount, allocations }: FeePaymentSessionPupil,
) {
  if (!held.receivedOn || !held.channel || held.channel === "online")
    throw new Error("recordAgain");
  const { channel, receivedOn, paymentId } = held;
  const result = await recordFeePayment(
    { channel, receivedOn, amount, allocations, replacesPaymentId: paymentId },
    keyed(unit, key),
  );
  return result.data as FeePayment;
}
export const recordContribution = async (unit: string, key: string, body: FeeContributionCreate) =>
  (await recordFeeContribution(body, keyed(unit, key))).data as FeeReceipt;

export async function receipts(unit: string, kind: FeeReceipt["kind"], cursor?: string) {
  const result = await listFeeReceipts({ kind, cursor, limit: pageSize }, scope(unit));
  if (result.status !== 200) throw new Error("listFeeReceipts");
  return result.data;
}
export async function receipt(unit: string, id: string) {
  const result = await getFeeReceipt(id, {
    cache: "no-store",
    headers: { "X-Unit-ID": unit, Accept: "application/json" },
  });
  return read(result, "getFeeReceipt") as FeeReceipt;
}
export async function printReceipt(unit: string, id: string, number?: string) {
  const result = await getFeeReceipt(id, {
    headers: { "X-Unit-ID": unit, Accept: "application/pdf" },
  });
  openPdf(read(result, "getFeeReceipt"), `kuitansi-${(number ?? id).replaceAll("/", "-")}.pdf`);
}

export async function corrections(
  unit: string,
  status: FeeCorrection["status"] | "awaiting_replacement",
  cursor?: string,
) {
  const result = await listFeeCorrections({ status, cursor, limit: pageSize }, scope(unit));
  if (result.status !== 200) throw new Error("listFeeCorrections");
  return result.data;
}
export const proposeCorrection = (unit: string, key: string, body: FeeCorrectionCreate) =>
  proposeFeeCorrection(body, keyed(unit, key));
export const decideCorrection = (
  unit: string,
  key: string,
  row: FeeCorrection,
  body: FeeDecision,
) => decideFeeCorrection(row.id, body, keyed(unit, key, row.version));

export async function reliefs(unit: string, status: FeeRelief["status"], cursor?: string) {
  const result = await listFeeReliefs({ status, cursor, limit: pageSize }, scope(unit));
  if (result.status !== 200) throw new Error("listFeeReliefs");
  return result.data;
}
export const proposeRelief = (unit: string, key: string, body: FeeReliefCreate) =>
  proposeFeeRelief(body, keyed(unit, key));
export const askToStop = (unit: string, key: string, row: FeeRelief, body: FeeReliefRevokeCreate) =>
  proposeFeeReliefRevocation(row.id, body, keyed(unit, key, row.version));
/** Decides the relief itself, or the request to stop one that is already running. */
export const decideRelief = (unit: string, key: string, row: FeeRelief, body: FeeDecision) =>
  (row.status === "proposed" ? decideFeeRelief : decideFeeReliefRevocation)(
    row.id,
    body,
    keyed(unit, key, row.version),
  );

export async function arrearBatches(
  unit: string,
  status: FeeOpeningBatch["status"],
  cursor?: string,
) {
  const result = await listOpeningArrearBatches({ status, cursor, limit: 20 }, scope(unit));
  if (result.status !== 200) throw new Error("listOpeningArrearBatches");
  return result.data;
}
/** Checks every debt, then proposes them together. Returns the state of each row when one of them cannot be carried over. */
export async function proposeArrears(
  unit: string,
  key: string,
  { evidence, ...body }: { cutoffOn: string; evidence: string; rows: FeeOpeningArrearRowInput[] },
) {
  const checked = await previewOpeningArrears(body, keyed(unit, `${key}-check`));
  if (checked.status !== 200) throw new Error("previewOpeningArrears");
  if (!checked.data.ready) return checked.data.rows.map(({ rowStatus }) => rowStatus);
  const { previewId, previewDigest } = checked.data;
  await proposeOpeningArrears(
    { ...body, evidenceReference: evidence, previewId, previewDigest },
    keyed(unit, key),
  );
  return undefined;
}
export const decideArrears = (unit: string, key: string, row: FeeOpeningBatch, body: FeeDecision) =>
  decideOpeningArrears(row.id, body, keyed(unit, key, row.version));

export async function aging(unit: string) {
  const result = await getFeeAging(undefined, scope(unit));
  if (result.status !== 200) throw new Error("getFeeAging");
  return result.data;
}
export async function monthly(unit: string, month: string) {
  const result = await getFeeMonthlySummary({ month }, scope(unit));
  if (result.status !== 200) throw new Error("getFeeMonthlySummary");
  return result.data;
}

export async function cash(unit: string) {
  const result = await listFeeCash(scope(unit));
  if (result.status !== 200) throw new Error("listFeeCash");
  return result.data.items;
}
export async function handovers(unit: string, status?: FeeHandover["status"], cursor?: string) {
  const result = await listFeeHandovers({ status, cursor, limit: pageSize }, scope(unit));
  if (result.status !== 200) throw new Error("listFeeHandovers");
  return result.data;
}
export const submitCash = (unit: string, key: string, body: FeeHandoverCreate) =>
  submitFeeHandover(body, keyed(unit, key));
export const countCash = async (
  unit: string,
  key: string,
  row: FeeHandover,
  countedAmount: number,
) =>
  (await countFeeHandover(row.id, { countedAmount }, keyed(unit, key, row.version)))
    .data as FeeHandover;
export const resolveCash = (
  unit: string,
  key: string,
  row: FeeHandover,
  body: FeeHandoverResolve,
) => resolveFeeHandover(row.id, body, keyed(unit, key, row.version));
export async function deposits(unit: string, cursor?: string) {
  const result = await listFeeDeposits({ cursor, limit: pageSize }, scope(unit));
  if (result.status !== 200) throw new Error("listFeeDeposits");
  return result.data;
}
export const recordDeposit = (unit: string, key: string, body: FeeDepositCreate) =>
  recordFeeDeposit(body, keyed(unit, key));
