import type { SupportQuestions, SupportQuestionSummary } from "@cendekia/api-client/billing";
import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { ChatsCircleIcon, PencilSimpleIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient, type UseQueryResult } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { NotFoundScreen } from "~/components/states/not-found-screen";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { ask, questionKeys, questionsQuery } from "../hooks/questions-api";
import { useKeptSend } from "../hooks/use-kept-send";
import type { Origin } from "../model/origin";
import { isStarted, pageAbout, questionStates } from "../model/question";
import { AskDialog } from "./ask-dialog";
import { BackToWork } from "./back-to-work";
import { GuideLink } from "./guide-link";

const icon = <ChatsCircleIcon />;
const nothing = <NoQuestions />;

export type HelpPageProps = {
  unit: string;
  /** Whose drafts this device keeps. */
  account: string;
  origin: Origin | undefined;
  /** The guide to open first; none while guides are off for the school. */
  guide: { url: string; title: string } | undefined;
  /** The person may read their own questions. */
  canRead: boolean;
  /** The person may send questions, and the school has that switched on. */
  canAsk: boolean;
  nameOf: (route: string) => string | undefined;
  onOpen: (question: string) => void;
  onBack: (href: string) => void;
};

/** The question being written, which outlives the window it is written in. */
function useAsking({ unit, account, origin, onOpen }: HelpPageProps) {
  const client = useQueryClient();
  return useKeptSend({
    scope: JSON.stringify([account, unit, "question"]),
    empty: { subject: "", text: "", page: origin?.page?.route ?? "" },
    send: (key, fields) => ask(unit, key, fields),
    done: (question) => {
      client.setQueryData(questionKeys.one(unit, question.id), question);
      void client.invalidateQueries({ queryKey: questionKeys.list(unit) });
      onOpen(question.id);
    },
  });
}

/** The guide of the page a person came from, their questions to Cendekia, and the way back (spec 0030). */
export function HelpPage(props: HelpPageProps) {
  const { unit, origin, guide, canRead, canAsk, nameOf, onOpen, onBack } = props;
  const list = useQuery({ ...questionsQuery(unit), enabled: canRead });
  const [writing, setWriting] = useState(false);
  const asking = useAsking(props);
  // With everything off, the page is only there for somebody who still has questions to read.
  const none = !canRead || list.data?.items.length === 0;
  if (!guide && !canAsk && none) return <NotFoundScreen />;

  const write = canAsk && (
    <Button variant="primary" onClick={() => setWriting(true)}>
      <PencilSimpleIcon aria-hidden />
      {isStarted(asking.fields) ? m.help_ask_resume() : m.help_ask()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.help_title()}
        actions={
          <>
            <BackToWork origin={origin} onBack={onBack} />
            <span className="contents max-sm:hidden">{write}</span>
          </>
        }
      />
      {guide && (
        <Block>
          <GuideLink {...guide} />
        </Block>
      )}
      {canAsk && asking.unsure && (
        <Block>
          <Notice tone="warning" title={m.help_unsure()} />
        </Block>
      )}
      {canRead && (
        <Block>
          <Questions {...{ unit, list, canAsk, nameOf, onOpen }} />
        </Block>
      )}
      {write && <ActionDock>{write}</ActionDock>}
      {writing && (
        <AskDialog
          asking={asking}
          page={pageAbout(asking.fields, origin?.page, nameOf)}
          onClose={() => setWriting(false)}
        />
      )}
    </Page>
  );
}

function NoQuestions() {
  return <EmptyState icon={icon} title={m.help_none()} description={m.help_none_next()} />;
}

function Questions({
  list,
  canAsk,
  ...rows
}: Pick<HelpPageProps, "unit" | "canAsk" | "nameOf" | "onOpen"> & {
  list: UseQueryResult<SupportQuestions>;
}) {
  return (
    <Card>
      <CardHeader icon={icon} title={m.help_mine()} />
      {!canAsk && <p className="px-5 py-2 text-sm text-muted-foreground">{m.help_closed()}</p>}
      <ListState
        query={list}
        explain={errorMessage}
        empty={list.data?.items.length === 0 && nothing}
      >
        {({ items }) => <QuestionList items={items} {...rows} />}
      </ListState>
    </Card>
  );
}

function QuestionList({
  unit,
  items,
  nameOf,
  onOpen,
}: Pick<HelpPageProps, "unit" | "nameOf" | "onOpen"> & {
  items: readonly SupportQuestionSummary[];
}) {
  const timeZone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  return (
    <DataList
      columns={[
        { label: m.help_subject(), main: true },
        { label: m.help_page(), width: "w-40", hide: "@2xl" },
        { label: m.help_sent_at(), width: "w-40", hide: "@xl" },
        { label: m.help_status(), width: "w-36", strong: true },
      ]}
      rows={items.map(({ id, subject, page, askedAt, status }) => ({
        key: id,
        onClick: () => onOpen(id),
        cells: [
          subject,
          (page && nameOf(page)) ?? "",
          formatDateTime(new Date(askedAt), { timeZone }),
          <Badge key="status" tone={questionStates[status].tone}>
            {questionStates[status].label()}
          </Badge>,
        ],
      }))}
    />
  );
}
