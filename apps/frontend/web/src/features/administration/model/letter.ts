import type { IncomingLetter, LetterLine } from "@cendekia/api-client/administration";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import type { ExportTable } from "~/lib/spreadsheet";

type State = LetterLine["state"];

export const stateLabel: Record<State, () => string> = {
  draft: m.ofc_state_draft,
  submitted: m.ofc_state_submitted,
  issued: m.ofc_state_issued,
  void: m.ofc_state_void,
};
export const stateTone: Record<State, BadgeTone> = {
  draft: "neutral",
  submitted: "warning",
  issued: "success",
  void: "danger",
};
export const kindLabel: Record<LetterLine["kind"], () => string> = {
  letter: m.ofc_kind_letter,
  certificate: m.ofc_kind_certificate,
};

export const day = (iso: string) => formatDate(new Date(iso));

/** Who a letter is for: the pupil it is about, else the first line of its address. */
export const toWhom = ({ studentName, addressee }: LetterLine) =>
  studentName || addressee.split("\n")[0] || "–";

export const letterTable = (items: readonly LetterLine[]): ExportTable => ({
  header: [
    m.ofc_number(),
    m.ofc_issued_on(),
    m.ofc_kind(),
    m.ofc_subject(),
    m.ofc_to(),
    m.ofc_state(),
  ],
  rows: items.map((one) => [
    one.number ?? "",
    one.issuedOn ? day(one.issuedOn) : "",
    kindLabel[one.kind](),
    one.subject,
    toWhom(one),
    stateLabel[one.state](),
  ]),
});

/** The incoming register with the columns schools keep. */
export const incomingTable = (items: readonly IncomingLetter[]): ExportTable => ({
  header: [
    m.ofc_agenda(),
    m.ofc_received_on(),
    m.ofc_written_on(),
    m.ofc_their_number(),
    m.ofc_sender(),
    m.ofc_summary(),
    m.ofc_handler(),
    m.ofc_note(),
  ],
  rows: items.map((one) => [
    one.number,
    day(one.receivedOn),
    day(one.writtenOn),
    one.letterNumber,
    one.sender,
    one.summary,
    one.addressee,
    one.note,
  ]),
});
