import type { PocketCorrection, PocketCorrections } from "@cendekia/api-client/canteen";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { UseQueryResult } from "@tanstack/react-query";

import {
  type CorrectionRequest,
  CorrectionsCard as Card,
} from "~/components/desk/corrections-card";
import { momentText } from "~/lib/day-text";
import { pocketKinds } from "~/lib/pocket-money";

import { canteenApi } from "../hooks/canteen-api";

const requestOf = (
  { movement, studentName, mine, state, ...request }: PocketCorrection,
  canDecide: boolean,
): CorrectionRequest => ({
  ...request,
  mine,
  state,
  title: m.cnt_correction_of({
    what: pocketKinds[movement.kind](),
    amount: formatRupiah(movement.amount),
  }),
  about: [studentName, movement.fromStaff, momentText(movement.recordedAt)]
    .filter(Boolean)
    .join(". "),
  decidable: canDecide && state === "asked" && !mine,
});

/** Requests to reverse a wrong record. Whoever asked does not decide (0070 BR-004). */
export const CorrectionsCard = ({
  unit,
  query: { data, isError, error, refetch },
  canDecide,
  onSaved,
}: {
  unit: string;
  query: UseQueryResult<PocketCorrections>;
  canDecide: boolean;
  onSaved: (text: string) => void;
}) => (
  <Card
    query={{ data: data?.items.map((one) => requestOf(one, canDecide)), isError, error, refetch }}
    decide={(id, approve) => canteenApi.decide(unit, id, approve)}
    onSaved={onSaved}
  />
);
