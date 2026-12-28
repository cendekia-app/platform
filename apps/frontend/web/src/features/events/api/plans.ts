import * as api from "@cendekia/api-client/events";
import { listSchoolEvents, type SchoolEvent } from "@cendekia/api-client/roster";

import { json, ok, readGuardians } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";
import { formText } from "~/lib/form-text";

import type { Action } from "../model/actions";

const saved = (result: Promise<{ status: number; data: unknown }>) =>
  ok<api.ProgrammeSaved>(result);
export function events(unit: string) {
  const read = { ...json(unit), cache: "no-store" as const };
  const write = (key: string, head?: api.ProgrammeHead) => ({
    headers: {
      ...read.headers,
      "Idempotency-Key": key,
      ...(head ? { "If-Match": '"' + head.version + '"' } : {}),
    },
  });
  return {
    list: () => ok<api.ProgrammeList>(api.listEventPlans(read)),
    detail: (id: string) => ok<api.ProgrammeDesk>(api.readProgramme(id, read)),
    guardians: (child: string) => readGuardians(unit, child),
    schedule: async (day: string) =>
      (
        await readAll<SchoolEvent>((page) =>
          listSchoolEvents({ from: day, to: day, limit: 200, ...page }, read),
        )
      ).filter((e) => e.kind !== "exam"),
    draft: (key: string, body: api.ProgrammeDraft, head?: api.ProgrammeHead) =>
      saved(
        head
          ? api.changeProgramme(head.id, body, write(key, head))
          : api.planProgramme(body, write(key)),
      ),
    save: (head: api.ProgrammeHead, key: string, action: Action) => {
      const opt = write(key, head),
        id = head.id;
      switch (action.kind) {
        case "task":
          return saved(api.setProgrammeTask(id, action.value, opt));
        case "mark":
          return saved(api.markProgramme(id, action.value, opt));
        case "withdraw":
          return saved(api.withdrawProgramme(id, { seatId: action.seat.id }, opt));
        default:
          break;
      }
      const text = (name: string) => formText(action.form, name);
      switch (action.kind) {
        case "approve":
          return saved(api.openProgramme(id, { confirmed: action.form.has("confirm") }, opt));
        case "cancel":
          return saved(api.cancelProgramme(id, { reason: text("reason") }, opt));
        case "guest":
          return saved(api.bookProgramme(id, { ticket: text("ticket"), signed: false }, opt));
        case "pupil":
          return saved(
            api.bookProgramme(
              id,
              {
                studentId: text("studentId"),
                guardianId: text("guardianId"),
                slip: text("slip"),
                signed: action.form.has("confirm"),
              },
              opt,
            ),
          );
        case "report":
          return saved(
            api.reportProgramme(
              id,
              {
                spent: Number(text("spent").replaceAll(".", "")),
                results: text("results"),
                evidence: text("evidence"),
                obstacles: text("obstacles"),
                next: text("next"),
              },
              opt,
            ),
          );
      }
      throw new Error("Unknown event action");
    },
  };
}
