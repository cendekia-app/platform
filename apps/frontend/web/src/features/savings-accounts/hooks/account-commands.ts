import {
  createSavingsAccount,
  getSavingsCardSheet,
  getSavingsPassbook,
  listSavingsMovements,
  blockSavingsCard,
  closeSavingsAccount,
  freezeSavingsAccount,
  getSavingsAccount,
  issueSavingsCard,
  unfreezeSavingsAccount,
} from "@cendekia/api-client/finance";
import { listStudents } from "@cendekia/api-client/people";

import { sameSnapshot, type AccountCommands } from "../model/live-actions";

const unitHeaders = (unit?: string): Record<string, string> => (unit ? { "X-Unit-ID": unit } : {});
// The server refuses a print request that does not ask for a PDF.
const pdfHeaders = (unit?: string) => ({ ...unitHeaders(unit), Accept: "application/pdf" });

export const accountCommands: AccountCommands = {
  async students(search, unit) {
    const r = await listStudents(
      { q: search, status: "active", limit: 8 },
      { headers: unitHeaders(unit) },
    );
    if (r.status !== 200) throw new Error("Student list unavailable");
    return r.data.items.map(({ id, fullName, nis }) => ({ id, name: fullName, nis }));
  },
  async create(studentId, unit, key) {
    const r = await createSavingsAccount(
      { studentId },
      { headers: { ...unitHeaders(unit), "Idempotency-Key": key } },
    );
    if (r.status !== 201) throw new Error("Account creation failed");
    return r.data.id;
  },
  async history(id, cursor, unit) {
    const r = await listSavingsMovements(id, { cursor, limit: 20 }, { headers: unitHeaders(unit) });
    if (r.status !== 200) throw new Error("Movement list unavailable");
    return r.data;
  },
  async sheet(classGroupId, unit) {
    const r = await getSavingsCardSheet({ classGroupId }, { headers: pdfHeaders(unit) });
    if (r.status !== 200) throw new Error("Sheet unavailable");
    return r.data;
  },
  async passbook(id, from, to, unit) {
    const r = await getSavingsPassbook(id, { from, to }, { headers: pdfHeaders(unit) });
    if (r.status !== 200) throw new Error("Passbook unavailable");
    return r.data;
  },
  async applyAction(account, unit, command) {
    const { id, card } = account;
    const headers = unitHeaders(unit);
    const latest = await getSavingsAccount(id, { headers, cache: "no-store" });
    if (latest.status !== 200 || !sameSnapshot(account, latest.data)) return false;
    const version = { headers: { ...headers, "If-Match": `"${account.version}"` } };
    switch (command.action) {
      case "close":
        await closeSavingsAccount(id, version);
        break;
      case "freeze":
        await freezeSavingsAccount(id, { reason: command.reason.trim() }, version);
        break;
      case "reopen":
        await unfreezeSavingsAccount(id, version);
        break;
      case "block":
        if (!card) return false;
        await blockSavingsCard(
          card.id,
          { reason: command.blockReason },
          { headers: { ...headers, "If-Match": `"${card.version}"` } },
        );
        break;
      case "issue":
      case "replace":
        await issueSavingsCard(id, { headers: { ...headers, "Idempotency-Key": command.key } });
        break;
    }
    return true;
  },
};
