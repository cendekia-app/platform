import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";
import { PaperPlaneRightIcon } from "@phosphor-icons/react";

import { useCommand } from "~/components/forms/use-command";

/** The server's own limit (0037 BR-002). */
const longest = 2000;

/** Writes one message. The text belongs to whoever opened the conversation, so closing it by accident loses nothing. */
export function MessageForm<T>({
  text,
  onText,
  hint,
  send,
  onSent,
}: {
  text: string;
  onText: (text: string) => void;
  /** When the other side gets it, said before anything is typed. */
  hint: string;
  send: (key: string, body: string) => Promise<T>;
  onSent: () => void;
}) {
  const command = useCommand({
    send,
    done: () => {
      onText("");
      onSent();
    },
  });
  return (
    <form
      className="flex w-full flex-col gap-3"
      onSubmit={(event) => {
        event.preventDefault();
        if (text.trim()) command.run(text);
      }}
    >
      <Field label={m.msg_text()} hint={hint} error={command.failure}>
        <Textarea
          value={text}
          maxLength={longest}
          readOnly={command.busy}
          onChange={(event) => {
            command.changed();
            onText(event.target.value);
          }}
        />
      </Field>
      <Button
        type="submit"
        variant="primary"
        className="self-end pointer-coarse:min-h-11"
        loading={command.busy}
        disabled={!text.trim()}
      >
        <PaperPlaneRightIcon aria-hidden />
        {m.msg_send()}
      </Button>
    </form>
  );
}
