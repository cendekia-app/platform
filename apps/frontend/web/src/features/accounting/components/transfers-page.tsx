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

/** One step can change the waiting list, a month and the history, so the page is read as one. */
function useTransfers(unit: string) {
  const client = useQueryClient();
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
  const query = {
    data:
      waiting.data && asked.data && history.data
        ? { waiting: waiting.data, asked: asked.data, pages: history.data.pages }
        : undefined,
    isError: waiting.isError || asked.isError || history.isError,
    error: waiting.error ?? asked.error ?? history.error,
    refetch: () => client.invalidateQueries({ queryKey: keys.all(unit) }),
  };
  return { query, history };
}

type Transferred = ReturnType<typeof useTransfers>;

function Transfers({ unit, can, books }: { unit: string; can: TransferAccess; books: OpenBooks }) {
  const client = useQueryClient();
  const [step, go] = useState<TransferStep>();
  const { query, history } = useTransfers(unit);
  const office = !!query.data?.asked.schools.length;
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
          <TransferCards {...{ can, office, history }} {...query.data} onStep={go} />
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

function TransferCards({
  can,
  office,
  history,
  waiting,
  asked,
  pages,
  onStep,
}: NonNullable<Transferred["query"]["data"]> & {
  can: TransferAccess;
  office: boolean;
  history: Transferred["history"];
  onStep: (step: TransferStep) => void;
}) {
  return (
    <>
      {waiting.items.length > 0 && (
        <Block>
          <WaitingTransfers
            items={waiting.items}
            {...(can.record && {
              onReceive: (transfer) => onStep({ kind: "receive", transfer }),
              onRefuse: (transfer) => onStep({ kind: "refuse", transfer }),
              onUndo: (transfer) => onStep({ kind: "undo", transfer }),
            })}
          />
        </Block>
      )}
      {(office || asked.items.length > 0) && (
        <Block>
          {office ? (
            <AskedCard
              items={asked.items}
              today={asked.today}
              onOpen={(one) => onStep({ kind: "contribution", one })}
              onAsk={can.ask ? () => onStep({ kind: "ask" }) : undefined}
            />
          ) : (
            <OwedCard
              items={asked.items}
              today={asked.today}
              onSend={can.record ? (owed) => onStep({ kind: "send", owed }) : undefined}
            />
          )}
        </Block>
      )}
      <Block>
        <TransferHistory
          items={pages.flatMap(({ items }) => items)}
          onOpen={(transfer) => onStep({ kind: "read", transfer })}
          onMore={history.hasNextPage ? () => void history.fetchNextPage() : undefined}
          loading={history.isFetchingNextPage}
        />
      </Block>
    </>
  );
}
