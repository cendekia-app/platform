import { ApiError } from "@cendekia/api-client";
import {
  answerSupportTicket,
  listTicketMessages,
  type SupportTicket,
} from "@cendekia/api-client/billing";
import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { ListError } from "@cendekia/ui/components/list-state";
import { MessageThread } from "@cendekia/ui/components/message-thread";
import { Notice } from "@cendekia/ui/components/notice";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { Section } from "~/components/detail-sheet";
import { changeError, consoleError, ok, readOptions, writeOptions } from "~/lib/console-api";

import { isUnsure } from "../model/outcome";

export const messagesQuery = (ticket: string) => ({
  queryKey: ["ticket-messages", ticket],
  queryFn: () => ok(listTicketMessages(ticket, readOptions)),
  // A new message of the school appears while the ticket is open.
  refetchInterval: 30_000,
});

/** The conversation of a question from the app, with the reply under it until it is solved. */
export function QuestionTalk({ ticket }: { ticket: SupportTicket }) {
  const messages = useQuery(messagesQuery(ticket.id));
  return (
    <Section title={m.console_question_talk()}>
      {messages.data ? (
        <MessageThread
          messages={messages.data.items.map(({ id, fromSchool, text, sentAt }) => ({
            id,
            own: !fromSchool,
            from: fromSchool ? m.console_question_school() : "Cendekia",
            text,
            time: formatDateTime(new Date(sentAt)),
          }))}
        />
      ) : messages.isError ? (
        <ListError message={consoleError(messages.error)} onRetry={() => void messages.refetch()} />
      ) : (
        <Skeleton className="h-24" />
      )}
      {ticket.status !== "resolved" && messages.data && <Reply ticket={ticket.id} />}
    </Section>
  );
}

function Reply({ ticket }: { ticket: string }) {
  const client = useQueryClient();
  const [text, setText] = useState("");
  const [key, setKey] = useState(() => crypto.randomUUID());
  const [empty, setEmpty] = useState(false);
  // The same text and key ask what happened to a lost reply; a changed text would be a second one.
  const [unsure, setUnsure] = useState(false);
  const reply = useMutation({
    mutationFn: () => answerSupportTicket(ticket, { text: text.trim() }, writeOptions(key)),
    onError: (error) => setUnsure((before) => isUnsure(error, before)),
    onSuccess: async () => {
      setUnsure(false);
      setText("");
      setKey(crypto.randomUUID());
      toast.success(m.prepaid_saved());
      await client.invalidateQueries();
    },
  });
  return (
    <form
      noValidate
      className="flex flex-col gap-3"
      onSubmit={(event) => {
        event.preventDefault();
        setEmpty(!text.trim());
        if (text.trim() && !reply.isPending) reply.mutate();
      }}
    >
      <Field
        label={m.console_question_reply()}
        hint={m.console_question_reply_hint()}
        error={
          empty
            ? m.console_question_empty()
            : reply.error instanceof ApiError
              ? changeError(reply.error)
              : undefined
        }
      >
        <Textarea
          required
          maxLength={2000}
          readOnly={reply.isPending || unsure}
          value={text}
          onChange={(event) => {
            setText(event.target.value);
            setEmpty(false);
            if (!reply.isError) return;
            reply.reset();
            setKey(crypto.randomUUID());
          }}
        />
      </Field>
      {unsure && !reply.isPending && <Notice tone="warning" title={m.console_question_unsure()} />}
      <Button type="submit" className="self-end" loading={reply.isPending}>
        {unsure ? m.console_question_check() : m.console_question_send()}
      </Button>
    </form>
  );
}
