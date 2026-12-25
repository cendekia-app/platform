import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { useInfiniteQuery, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { keys } from "../hooks/books-api";
import { transferKeys, transfersApi } from "../hooks/transfers-api";
import type { TransferAccess } from "../model/access";
import { AskedCard } from "./asked-card";
import { OwedCard } from "./owed-card";
import { TransferDialogs, type TransferStep } from "./transfer-dialogs";
import { TransferHistory } from "./transfer-history";
import { WaitingTransfers } from "./waiting-transfers";
import { WithBooks, type OpenBooks } from "./with-books";

/** Money between units of a foundation: what waits, what is due every month, and what moved (spec 0054, UX-004). */
export function TransfersPage({ unit, can }: { unit: string | null; can: TransferAccess }) {
  return (
    <WithBooks unit={unit} title={m.acc_move_title()} canSetUp={can.ask}>
      {(books) => unit && <Transfers {...{ unit, can, books }} />}
    </WithBooks>
  );
}

function Transfers({ unit, can, books }: { unit: string; can: TransferAccess; books: OpenBooks }) {
  const client = useQueryClient();
  const [step, go] = useState<TransferStep>();
  const waiting = useQuery({
    queryKey: transferKeys.waiting(unit),
    queryFn: () => transfersApi.waiting(unit),
  });
  const asked = useQuery({
    queryKey: transferKeys.contributions(unit),
    queryFn: () => transfersApi.contributions(unit),
  });
  const history = useInfiniteQuery({
    queryKey: transferKeys.all(unit),
    queryFn: ({ pageParam }) => transfersApi.list(unit, pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: ({ nextCursor }) => nextCursor,
  });
  // One step can change the waiting list, a month and the history, so the page is read as one.
  const query = {
    data:
      waiting.data && asked.data && history.data
        ? { waiting: waiting.data, asked: asked.data, pages: history.data.pages }
        : undefined,
    isError: waiting.isError || asked.isError || history.isError,
    error: waiting.error ?? asked.error ?? history.error,
    refetch: () => client.invalidateQueries({ queryKey: keys.all(unit) }),
  };
  const office = (asked.data?.schools.length ?? 0) > 0;
  const close = () => go(undefined);
  const done = (message: string) => {
    close();
    toast.success(message);
    void client.invalidateQueries({ queryKey: keys.all(unit) });
  };
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.acc_move_title()}
        actions={
          query.data && (
            <>
              {office && can.ask && (
                <Button onClick={() => go({ kind: "ask" })}>{m.acc_due_ask()}</Button>
              )}
              {can.record && (
                <Button variant="primary" onClick={() => go({ kind: "send" })}>
                  {m.acc_move_send()}
                </Button>
              )}
            </>
          )
        }
      />
      {!query.data && (
        <Block>
          <Card>
            <ListState query={query} explain={errorMessage}>
              {() => null}
            </ListState>
          </Card>
        </Block>
      )}
      {query.data && (
        <>
          {query.data.waiting.items.length > 0 && (
            <Block>
              <WaitingTransfers
                items={query.data.waiting.items}
                {...(can.record && {
                  onReceive: (transfer) => go({ kind: "receive", transfer }),
                  onRefuse: (transfer) => go({ kind: "refuse", transfer }),
                  onUndo: (transfer) => go({ kind: "undo", transfer }),
                })}
              />
            </Block>
          )}
          {(office || query.data.asked.items.length > 0) && (
            <Block>
              {office ? (
                <AskedCard
                  items={query.data.asked.items}
                  today={query.data.asked.today}
                  onOpen={(one) => go({ kind: "contribution", one })}
                  onAsk={can.ask ? () => go({ kind: "ask" }) : undefined}
                />
              ) : (
                <OwedCard
                  items={query.data.asked.items}
                  today={query.data.asked.today}
                  onSend={can.record ? (owed) => go({ kind: "send", owed }) : undefined}
                />
              )}
            </Block>
          )}
          <Block>
            <TransferHistory
              items={query.data.pages.flatMap(({ items }) => items)}
              onOpen={(transfer) => go({ kind: "read", transfer })}
              onMore={history.hasNextPage ? () => void history.fetchNextPage() : undefined}
              loading={history.isFetchingNextPage}
            />
          </Block>
          {step && (
            <TransferDialogs
              {...{ unit, books, can, step }}
              units={query.data.waiting.units}
              asked={query.data.asked}
              onAsk={go}
              onDone={done}
              onClose={close}
            />
          )}
        </>
      )}
    </Page>
  );
}
