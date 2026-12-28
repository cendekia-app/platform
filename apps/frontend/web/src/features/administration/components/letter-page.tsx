import type { Letter } from "@cendekia/api-client/administration";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { PaperPreview, PrintJob } from "~/components/documents/paper";
import { BackTitle } from "~/components/page/back-title";
import { LoadingPage } from "~/components/page/loading-page";

import { keys, officeApi } from "../hooks/office-api";
import type { OfficeAccess } from "../model/access";
import { LetterActions } from "./letter-actions";
import { LetterDialogs, type LetterStep } from "./letter-dialogs";
import { LetterPaper } from "./letter-paper";
import { StateBadge } from "./state-badge";

type Props = { unit: string; can: OfficeAccess; onBack: () => void };

/** One outgoing letter as it prints, with the next step for the person who opened it. */
export function LetterPage({ id, ...props }: Props & { id: string }) {
  const { unit, onBack } = props;
  const query = useQuery({
    queryKey: keys.letter(unit, id),
    queryFn: () => officeApi.letter(unit, id),
    gcTime: 0,
  });
  if (query.data)
    return <Opened letter={query.data} {...props} onReload={() => void query.refetch()} />;
  return (
    <LoadingPage query={query} title={m.ofc_letter()} back={m.ofc_letters_back()} onBack={onBack} />
  );
}

function Opened({
  letter,
  unit,
  can,
  onBack,
  onReload,
}: Props & { letter: Letter; onReload: () => void }) {
  const client = useQueryClient();
  const [step, ask] = useState<LetterStep>();
  const [printing, print] = useState(false);
  const { state, reason } = letter;
  const open = state === "draft" || state === "submitted";
  const refreshLists = () => {
    void client.invalidateQueries({ queryKey: keys.letters(unit) });
    void client.invalidateQueries({ queryKey: keys.waiting(unit) });
  };
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.ofc_letters_back()} onBack={onBack}>
            {letter.subject}
          </BackTitle>
        }
        meta={[<StateBadge key="state" state={state} />]}
        actions={<LetterActions {...{ letter, can }} onAsk={ask} onPrint={() => print(true)} />}
      />
      {reason && (
        <Notice
          tone="warning"
          title={state === "void" ? m.ofc_voided_why({ reason }) : m.ofc_returned_why({ reason })}
        />
      )}
      <Block>
        <Card>
          <div className="bg-muted p-3 sm:p-6">
            <PaperPreview draft={open}>
              <LetterPaper letter={letter} />
            </PaperPreview>
          </div>
        </Card>
      </Block>
      {step && (
        <LetterDialogs
          {...{ unit, letter, step }}
          onDone={(message, next) => {
            client.setQueryData(keys.letter(unit, letter.id), next);
            refreshLists();
            ask(undefined);
            toast.success(message);
          }}
          onDiscarded={() => {
            refreshLists();
            toast.success(m.ofc_discarded());
            onBack();
          }}
          onClose={() => {
            ask(undefined);
            // A refused step may mean that somebody else changed the letter.
            onReload();
          }}
        />
      )}
      {printing && (
        <PrintJob draft={open} onDone={() => print(false)}>
          <LetterPaper letter={letter} />
        </PrintJob>
      )}
    </Page>
  );
}
