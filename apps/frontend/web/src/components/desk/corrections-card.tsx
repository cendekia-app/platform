import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { AskDialog } from "~/components/forms/ask-dialog";
import { momentText } from "~/lib/day-text";

/** A request to reverse a wrong record of money, in the words of its page. */
export type CorrectionRequest = {
  id: string;
  /** What happens when it is approved, such as "Batalkan Uang masuk Rp 10.000". */
  title: string;
  about: string;
  reason: string;
  requestedBy: string;
  requestedAt: string;
  state: "asked" | "approved" | "refused";
  decidedBy: string;
  mine: boolean;
  /** The person on this screen may decide it now. */
  decidable: boolean;
};

type Asked = { id: string; approve: boolean };

/** Requests to reverse a wrong record. Whoever asked does not decide (0070 BR-004, 0071 BR-007). */
export function CorrectionsCard({
  query,
  decide,
  onSaved,
}: {
  query: Parameters<typeof ListState<CorrectionRequest[]>>[0]["query"];
  decide: (id: string, approve: boolean) => Promise<unknown>;
  onSaved: (text: string) => void;
}) {
  const [asked, ask] = useState<Asked>();
  return (
    <Card>
      <ListState
        query={query}
        explain={errorMessage}
        empty={
          query.data?.length === 0 && (
            <EmptyState title={m.cnt_corrections_none()} description={m.cnt_corrections_hint()} />
          )
        }
      >
        {(items) => (
          <ul className="divide-y px-5">
            {items.map((request) => (
              <Correction
                key={request.id}
                request={request}
                onDecide={(approve) => ask({ id: request.id, approve })}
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
          send={() => decide(asked.id, asked.approve)}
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
  request: { title, about, reason, requestedBy, requestedAt, state, decidedBy, mine, decidable },
  onDecide,
}: {
  request: CorrectionRequest;
  onDecide: (approve: boolean) => void;
}) {
  const { name, tone } = states[state];
  return (
    <li className="flex flex-col gap-3 py-4 text-sm sm:flex-row sm:items-start sm:justify-between">
      <div className="flex min-w-0 flex-col gap-1">
        <span className="font-medium wrap-anywhere">{title}</span>
        <span className="wrap-anywhere text-muted-foreground">{about}</span>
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
      {decidable && (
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
