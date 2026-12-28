import type { PocketCorrection, PocketCorrections } from "@cendekia/api-client/canteen";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import type { UseQueryResult } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { AskDialog } from "~/components/forms/ask-dialog";
import { momentText } from "~/lib/day-text";
import { pocketKinds } from "~/lib/pocket-money";

import { canteenApi } from "../hooks/canteen-api";

type Asked = { correction: PocketCorrection; approve: boolean };

/** Requests to reverse a wrong record. Whoever asked does not decide (0070 BR-004). */
export function CorrectionsCard({
  unit,
  query,
  canDecide,
  onSaved,
}: {
  unit: string;
  query: UseQueryResult<PocketCorrections>;
  canDecide: boolean;
  onSaved: (text: string) => void;
}) {
  const [asked, ask] = useState<Asked>();
  return (
    <Card>
      <ListState
        query={query}
        explain={errorMessage}
        empty={
          query.data?.items.length === 0 && (
            <EmptyState title={m.cnt_corrections_none()} description={m.cnt_corrections_hint()} />
          )
        }
      >
        {({ items }) => (
          <ul className="divide-y px-5">
            {items.map((correction) => (
              <Correction
                key={correction.id}
                correction={correction}
                onDecide={
                  canDecide && correction.state === "asked" && !correction.mine
                    ? (approve) => ask({ correction, approve })
                    : undefined
                }
              />
            ))}
          </ul>
        )}
      </ListState>
      {asked && (
        <AskDialog
          title={asked.approve ? m.cnt_approve_ask() : m.cnt_refuse_ask()}
          about={asked.approve ? m.cnt_approve_about() : m.cnt_refuse_about()}
          action={asked.approve ? m.cnt_approve() : m.cnt_refuse()}
          send={() => canteenApi.decide(unit, asked.correction.id, asked.approve)}
          onDone={() => {
            onSaved(asked.approve ? m.cnt_approved() : m.cnt_refused());
            ask(undefined);
          }}
          onClose={() => ask(undefined)}
        />
      )}
    </Card>
  );
}

const states = {
  asked: { name: m.cnt_state_asked, tone: "warning" },
  approved: { name: m.cnt_state_approved, tone: "success" },
  refused: { name: m.cnt_state_refused, tone: "neutral" },
} as const;

function Correction({
  correction: { movement, studentName, reason, requestedBy, requestedAt, state, decidedBy, mine },
  onDecide,
}: {
  correction: PocketCorrection;
  onDecide?: (approve: boolean) => void;
}) {
  const { name, tone } = states[state];
  return (
    <li className="flex flex-col gap-3 py-4 text-sm sm:flex-row sm:items-start sm:justify-between">
      <div className="flex min-w-0 flex-col gap-1">
        <span className="font-medium wrap-anywhere">
          {m.cnt_correction_of({
            what: pocketKinds[movement.kind](),
            amount: formatRupiah(movement.amount),
          })}
        </span>
        <span className="wrap-anywhere text-muted-foreground">
          {[studentName, movement.fromStaff, momentText(movement.recordedAt)]
            .filter(Boolean)
            .join(". ")}
        </span>
        <span className="wrap-anywhere">{reason}</span>
        <span className="text-muted-foreground">
          {m.cnt_when_who({ when: momentText(requestedAt), name: requestedBy })}
        </span>
        <span className="mt-1 flex flex-wrap items-center gap-2">
          <Badge tone={tone}>{name()}</Badge>
          {decidedBy && <span className="text-muted-foreground">{decidedBy}</span>}
          {state === "asked" && mine && (
            <span className="text-muted-foreground">{m.cnt_correction_mine()}</span>
          )}
        </span>
      </div>
      {onDecide && (
        <div className="flex shrink-0 gap-2">
          <Button className="flex-1 pointer-coarse:min-h-11" onClick={() => onDecide(false)}>
            {m.cnt_refuse()}
          </Button>
          <Button
            variant="primary"
            className="flex-1 pointer-coarse:min-h-11"
            onClick={() => onDecide(true)}
          >
            {m.cnt_approve()}
          </Button>
        </div>
      )}
    </li>
  );
}
