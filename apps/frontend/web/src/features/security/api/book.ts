import * as api from "@cendekia/api-client/security";

import { json, ok, readGuardians } from "~/api/desk-requests";
import { formText } from "~/lib/form-text";

import { minute, type Action } from "../model/register";

const save = (result: Promise<{ status: number; data: unknown }>) => ok<api.GateSaved>(result);
export function gate(unit: string) {
  const read = { ...json(unit), cache: "no-store" as const };
  return {
    book: () => ok<api.GateBook>(api.readGateBook(read)),
    guardians: (child: string) => readGuardians(unit, child),
    send: (action: Action, key: string, form: FormData, entry?: api.GateEntry) => {
      const text = (field: string) => formText(form, field);
      const name = text("name");
      const options = {
        headers: {
          ...read.headers,
          "Idempotency-Key": key,
          ...(entry ? { "If-Match": '"' + entry.version + '"' } : {}),
        },
      };

      switch (action) {
        case "duty":
          return save(
            api.planGateDuty(
              {
                day: text("day"),
                officerId: text("officerId"),
                start: minute(text("start")),
                end: form.has("late") ? 1440 : minute(text("end")),
              },
              options,
            ),
          );
        case "visit":
          return save(
            api.admitVisitor(
              {
                name,
                hostId: text("hostId"),
                purpose: text("purpose") as api.GateVisit["purpose"],
                expected: form.has("confirm"),
              },
              options,
            ),
          );
        case "leave":
          return save(
            api.permitEarlyLeave(
              {
                name,
                studentId: text("studentId"),
                guardianId: text("guardianId"),
                authorised: form.has("confirm"),
              },
              options,
            ),
          );
        case "incident":
          return save(
            api.logGateIncident(
              {
                category: text("category") as api.GateIncident["category"],
                place: text("place"),
                action: text("action"),
              },
              options,
            ),
          );
        default:
          break;
      }
      if (!entry) throw new Error("Missing gate entry");
      const checked = { confirmed: true };
      switch (action) {
        case "finish":
          return save(api.signOutVisitor(entry.id, checked, options));
        case "cancel":
          return save(api.cancelGateDuty(entry.id, checked, options));
        case "revoke":
          return save(api.revokeEarlyLeave(entry.id, checked, options));
        case "resolve":
          return save(api.resolveGateIncident(entry.id, { followUp: text("followUp") }, options));
        case "collect":
          return save(
            api.confirmEarlyLeave(entry.id, { name, checked: form.has("confirm") }, options),
          );
        default:
          throw new Error("Unknown gate action");
      }
    },
  };
}
