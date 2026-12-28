import type { ApiCall, ApiKey } from "@cendekia/api-client/integration";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { type Fact, Facts } from "~/components/display/fact-list";
import { AskDialog } from "~/components/forms/ask-dialog";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { momentText, plainDay } from "~/lib/day-text";

import { integrationApi, integrationKeys } from "../hooks/integration-api";
import type { Access } from "../model/access";
import { dataNames, isLive, lastUse, operationName } from "../model/standing";
import { KeyBadge } from "./standing-badge";

/** One key in full: who reads what, who agreed, what was asked with it, and the step this person may take. */
export function KeySheet({
  unit,
  apiKey: key,
  can,
  onClose,
}: {
  unit: string;
  apiKey: ApiKey;
  can: Access;
  onClose: () => void;
}) {
  const client = useQueryClient();
  const [ending, end] = useState(false);
  const settle = (text: string) => {
    toast.success(text);
    void client.invalidateQueries({ queryKey: ["integration", unit] });
  };
  const approving = useCommand({
    send: () => integrationApi.approveKey(unit, key.id),
    done: () => settle(m.api_approved({ receiver: key.receiver })),
  });
  const waiting = key.state === "waiting";
  const decides = waiting && can.approveKey && !key.mine;
  const words = endWords(key, decides);
  return (
    <Sheet open onOpenChange={(visible) => !visible && !approving.busy && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle className="wrap-anywhere">{key.receiver}</SheetTitle>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-6">
          <Facts items={factsOf(key)} />
          {waiting && (
            <p className="text-sm">
              {key.mine
                ? m.api_waits_other()
                : m.api_waits({ receiver: key.receiver, day: plainDay(key.expiresOn) })}
            </p>
          )}
          {!key.test && key.approvedAt && <Calls unit={unit} id={key.id} />}
          <Failure text={approving.failure} />
        </SheetBody>
        {(decides || can.endKey) && isLive(key) && (
          <SheetFooter>
            {can.endKey && (
              <Button
                variant={decides ? "ghost" : "secondary"}
                disabled={approving.busy}
                onClick={() => end(true)}
              >
                {words.action}
              </Button>
            )}
            {decides && (
              <Button
                className="sm:ml-auto"
                variant="primary"
                loading={approving.busy}
                onClick={() => approving.run(undefined)}
              >
                {m.api_approve()}
              </Button>
            )}
          </SheetFooter>
        )}
        {ending && (
          <AskDialog
            title={words.title}
            about={words.about}
            action={words.action}
            send={() => integrationApi.endKey(unit, key.id)}
            onDone={() => {
              end(false);
              settle(words.done);
            }}
            onClose={() => end(false)}
          />
        )}
      </SheetContent>
    </Sheet>
  );
}

/** Ending a key, refusing a request and taking it back are one step on the server, but not to a person. */
function endWords(key: ApiKey, decides: boolean) {
  const { receiver } = key;
  if (decides)
    return {
      title: m.api_refuse_ask({ receiver }),
      about: m.api_refuse_about(),
      action: m.api_refuse(),
      done: m.api_refused(),
    };
  if (key.state === "waiting")
    return {
      title: m.api_cancel_ask({ receiver }),
      about: m.api_refuse_about(),
      action: m.api_cancel(),
      done: m.api_cancelled(),
    };
  return {
    title: m.api_end_ask({ receiver }),
    about: m.api_end_about({ receiver }),
    action: m.api_end(),
    done: m.api_ended(),
  };
}

function factsOf(key: ApiKey): Fact[] {
  const facts: (Fact | false)[] = [
    { label: m.api_state(), value: <KeyBadge of={key} /> },
    { label: m.api_purpose(), value: key.purpose },
    key.test && { label: m.api_kind(), value: m.api_kind_test() },
    { label: m.api_data(), value: dataNames(key.data).join(", ") },
    { label: m.api_until(), value: plainDay(key.expiresOn) },
    !key.test && { label: m.api_used(), value: lastUse(key) },
    { label: m.api_tail(), value: <span className="font-mono">…{key.tail}</span> },
    { label: m.api_asked(), value: <Done by={key.askedBy} at={key.askedAt} /> },
    !!key.approvedAt && {
      label: m.api_agreed(),
      value: <Done by={key.approvedBy} at={key.approvedAt} />,
    },
    !!key.endedAt && { label: m.api_ended_at(), value: momentText(key.endedAt) },
  ];
  return facts.filter((fact) => fact !== false);
}

function Done({ by, at }: { by: string; at: string }) {
  return (
    <>
      {by && <span className="block">{by}</span>}
      <span className="block font-normal text-muted-foreground">{momentText(at)}</span>
    </>
  );
}

function Calls({ unit, id }: { unit: string; id: string }) {
  const query = useQuery({
    queryKey: integrationKeys.calls(unit, id),
    queryFn: () => integrationApi.calls(unit, id),
    gcTime: 0,
  });
  return (
    <section>
      <h3 className="mb-1 text-sm font-semibold">{m.api_calls()}</h3>
      <ListState
        query={query}
        explain={errorMessage}
        empty={
          query.data?.length === 0 && (
            <p className="text-sm text-muted-foreground">{m.api_calls_none()}</p>
          )
        }
      >
        {(calls) => (
          <ul className="divide-y text-sm">
            {calls.map((call, index) => (
              // Two requests can fall in the same moment, and the list is only ever replaced as a whole.
              <CallRow key={`${call.at}-${String(index)}`} call={call} />
            ))}
          </ul>
        )}
      </ListState>
    </section>
  );
}

function CallRow({ call }: { call: ApiCall }) {
  const refused = call.status >= 400;
  return (
    <li className="flex items-center justify-between gap-4 py-2.5">
      <span className="min-w-0">
        <span className="block font-medium">{operationName(call.operation)}</span>
        <span className="block text-muted-foreground tabular">{momentText(call.at)}</span>
      </span>
      <Badge tone={refused ? "danger" : "success"}>
        {refused ? m.api_call_refused({ code: call.status }) : m.api_call_answered()}
      </Badge>
    </li>
  );
}
