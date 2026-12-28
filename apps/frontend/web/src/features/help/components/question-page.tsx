import type { SupportQuestion } from "@cendekia/api-client/billing";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { MessageThread } from "@cendekia/ui/components/message-thread";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Textarea } from "@cendekia/ui/components/textarea";
import { PaperPlaneRightIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage, refusalOf } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FlowTrail } from "~/components/flow/flow-trail";
import { BackTitle } from "~/components/page/back-title";
import { NotFoundScreen } from "~/components/states/not-found-screen";
import { messageTime } from "~/lib/conversation";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { addMessage, questionKeys, questionQuery } from "../hooks/questions-api";
import { useKeptSend } from "../hooks/use-kept-send";
import type { Origin } from "../model/origin";
import { questionStates } from "../model/question";
import { BackToWork } from "./back-to-work";

type QuestionPageProps = {
  unit: string;
  account: string;
  id: string;
  origin: Origin | undefined;
  canAsk: boolean;
  nameOf: (route: string) => string | undefined;
  onList: () => void;
  onBack: (href: string) => void;
};

/** One question as a conversation: who answers next, every message, and the field for the next one (spec 0030). */
export function QuestionPage(props: QuestionPageProps) {
  const { unit, id, nameOf, onList } = props;
  const query = useQuery(questionQuery(unit, id));
  if (query.error && refusalOf(query.error) !== "crash") return <NotFoundScreen />;
  const question = query.data;
  const about = question?.page && nameOf(question.page);
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.help_back()} onBack={onList}>
            {question?.subject ?? m.help_text()}
          </BackTitle>
        }
        meta={
          question && [
            <Badge key="state" tone={questionStates[question.status].tone}>
              {questionStates[question.status].label()}
            </Badge>,
            ...(about ? [about] : []),
          ]
        }
      />
      {/* Messages that were read stay on the screen when the connection drops. */}
      <ListState query={question ? { ...query, isError: false } : query} explain={errorMessage}>
        {(shown) => <Conversation {...props} question={shown} />}
      </ListState>
    </Page>
  );
}

function Conversation({
  unit,
  account,
  question,
  origin,
  canAsk,
  onBack,
}: QuestionPageProps & { question: SupportQuestion }) {
  const timeZone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  const state = questionStates[question.status];
  return (
    <>
      <Block>
        <FlowTrail
          done={state.done()}
          next={canAsk || question.status === "open" ? state.next() : m.help_closed()}
          action={origin && <BackToWork origin={origin} onBack={onBack} />}
        />
      </Block>
      <Block>
        <Card>
          <div className="p-4 sm:p-5">
            <MessageThread
              messages={question.messages.map(({ id, fromSchool, text, sentAt }) => ({
                id,
                own: fromSchool,
                from: fromSchool ? m.help_you() : "Cendekia",
                text,
                time: messageTime(sentAt, timeZone),
              }))}
            />
          </div>
          {canAsk && (
            <CardFooter>
              <NextMessage unit={unit} account={account} question={question.id} />
            </CardFooter>
          )}
        </Card>
      </Block>
    </>
  );
}

function NextMessage({
  unit,
  account,
  question,
}: {
  unit: string;
  account: string;
  question: string;
}) {
  const client = useQueryClient();
  const [empty, setEmpty] = useState(false);
  const { fields, busy, unsure, failure, change, send } = useKeptSend({
    scope: JSON.stringify([account, unit, question]),
    empty: { text: "" },
    send: (key, { text }) => addMessage(unit, question, key, text),
    done: (saved) => {
      client.setQueryData(questionKeys.one(unit, question), saved);
      void client.invalidateQueries({ queryKey: questionKeys.list(unit) });
    },
  });
  return (
    <form
      noValidate
      className="flex w-full flex-col gap-3"
      onSubmit={(event) => {
        event.preventDefault();
        const nothing = !fields.text.trim();
        setEmpty(nothing);
        if (!nothing) send();
      }}
    >
      <Field
        label={m.help_reply()}
        hint={m.help_warning()}
        error={empty ? m.help_message_empty() : failure}
      >
        <Textarea
          required
          maxLength={2000}
          readOnly={busy || unsure}
          value={fields.text}
          onChange={(event) => {
            setEmpty(false);
            change({ text: event.target.value });
          }}
        />
      </Field>
      {unsure && <Notice tone="warning" title={m.help_unsure()} />}
      <Button
        type="submit"
        variant="primary"
        className="self-end pointer-coarse:min-h-11"
        loading={busy}
      >
        <PaperPlaneRightIcon aria-hidden />
        {unsure ? m.help_check() : m.help_send_message()}
      </Button>
    </form>
  );
}
