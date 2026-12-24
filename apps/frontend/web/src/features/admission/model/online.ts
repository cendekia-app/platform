import type { OnlineForm, OnlineFormRow } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import type { Access } from "./intake";

export const formStates: Record<OnlineFormRow["state"], { label: () => string; tone: BadgeTone }> =
  {
    waiting: { label: m.online_waiting, tone: "warning" },
    returned: { label: m.online_returned, tone: "info" },
    taken: { label: m.online_taken, tone: "success" },
    refused: { label: m.online_refused, tone: "neutral" },
    withdrawn: { label: m.online_withdrawn, tone: "neutral" },
  };

export type View = "open" | "all";

/** Forms the office still has to answer, or all of them. */
export const inView = (rows: readonly OnlineFormRow[], view: View) =>
  view === "all"
    ? [...rows]
    : rows.filter(({ state }) => state === "waiting" || state === "returned");

export const waitingCount = (rows: readonly OnlineFormRow[]) =>
  rows.filter(({ state }) => state === "waiting").length;

/** What the office may do with a form now. The server checks each step again. */
export function formMoves(form: Pick<OnlineForm, "state" | "erased">, can: Access) {
  const active = can.register && !form.erased;
  const undecided = active && (form.state === "waiting" || form.state === "returned");
  return {
    take: undecided,
    sendBack: active && form.state === "waiting",
    refuse: undecided,
    renewCode: active,
  };
}
