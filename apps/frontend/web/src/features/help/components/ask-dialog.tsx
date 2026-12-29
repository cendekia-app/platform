import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { DialogBody, DialogFooter } from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { FormFrame } from "@cendekia/ui/components/form-frame";
import { Input } from "@cendekia/ui/components/input";
import { Notice } from "@cendekia/ui/components/notice";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useId, useRef, useState } from "react";

import type { useKeptSend } from "../hooks/use-kept-send";
import { type QuestionFields, questionErrors } from "../model/question";

type Asking = ReturnType<typeof useKeptSend<QuestionFields, unknown>>;

/** A new question. The page keeps what is typed, so closing this window loses nothing and asks nothing. */
export function AskDialog({
  asking,
  page,
  onClose,
}: {
  asking: Asking;
  /** The page it can be about. */
  page: { route: string; name: string } | undefined;
  onClose: () => void;
}) {
  const id = useId();
  const { fields, busy, unsure, failure, change, send } = asking;
  const [errors, setErrors] = useState<ReturnType<typeof questionErrors>>({});
  const subject = useRef<HTMLInputElement>(null);
  const text = useRef<HTMLTextAreaElement>(null);
  const fixed = busy || unsure;
  // The page on the screen goes along, also when an emptied draft was once about another.
  const type = (typed: Partial<QuestionFields>) =>
    change({ ...typed, page: fields.page && (page?.route ?? "") });
  return (
    <FormFrame surface="dialog" title={m.help_ask()} busy={busy} touched={false} onClose={onClose}>
      <DialogBody>
        <form
          id={id}
          noValidate
          autoComplete="off"
          className="flex min-w-0 flex-col gap-5"
          onSubmit={(event) => {
            event.preventDefault();
            const wrong = unsure ? {} : questionErrors(fields);
            setErrors(wrong);
            if (wrong.subject) subject.current?.focus();
            else if (wrong.text) text.current?.focus();
            else send();
          }}
        >
          <Field label={m.help_subject()} error={errors.subject}>
            <Input
              ref={subject}
              required
              maxLength={150}
              readOnly={fixed}
              value={fields.subject}
              onChange={(event) => type({ subject: event.target.value })}
            />
          </Field>
          <Field label={m.help_text()} hint={m.help_warning()} error={errors.text ?? failure}>
            <Textarea
              ref={text}
              required
              maxLength={2000}
              readOnly={fixed}
              value={fields.text}
              onChange={(event) => type({ text: event.target.value })}
            />
          </Field>
          {page && (
            <label className="flex items-start gap-3 text-sm pointer-coarse:py-2.5">
              <Checkbox
                className="mt-0.5"
                disabled={fixed}
                checked={fields.page !== ""}
                onCheckedChange={(checked) => change({ page: checked === true ? page.route : "" })}
              />
              {m.help_about({ page: page.name })}
            </label>
          )}
          {unsure && <Notice tone="warning" title={m.help_unsure()} />}
        </form>
      </DialogBody>
      <DialogFooter>
        <Button variant="ghost" disabled={busy} onClick={onClose}>
          {m.dialog_close()}
        </Button>
        <Button className="sm:ml-auto" variant="primary" type="submit" form={id} loading={busy}>
          {unsure ? m.help_check() : m.help_send()}
        </Button>
      </DialogFooter>
    </FormFrame>
  );
}
