import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DialogBody, DialogFooter } from "@cendekia/ui/components/dialog";
import { FormFrame } from "@cendekia/ui/components/form-frame";
import { ReviewList, StepTrail } from "@cendekia/ui/components/wizard";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { cn } from "@cendekia/ui/lib/utils";
import { type ComponentProps, type ReactNode, useEffect, useId, useRef, useState } from "react";

import { Failure, type FormErrors } from "./form-sheet";
import { useCommand } from "./use-command";

export type FormStep = {
  key: string;
  label: string;
  /** Call `changed` when a control that is not a native input takes a new value. */
  fields: (errors: FormErrors, changed: () => void) => ReactNode;
  /** What only the app can check, in words the person can act on. */
  missing?: () => string | undefined;
  /** What the step needs is still being fetched: going on waits, instead of calling it missing. */
  loading?: boolean;
};

/**
 * Makes something in two or three named steps and shows every answer once more before it is sent. All steps stay in one
 * form, so going back never loses an answer, and the window keeps the height of its tallest step.
 */
export function StepDialog<T>({
  title,
  description,
  submit,
  steps,
  review,
  send,
  onSaved,
  onClose,
}: {
  title: string;
  description?: string;
  submit: string;
  steps: readonly FormStep[];
  review: (form: FormData) => ComponentProps<typeof ReviewList>["items"];
  send: (key: string, form: FormData) => Promise<T>;
  onSaved: (saved: T) => void;
  onClose: () => void;
}) {
  const id = useId();
  const [at, setAt] = useState(0);
  const [answers, setAnswers] = useState<ComponentProps<typeof ReviewList>["items"]>([]);
  const [touched, touch] = useState(false);
  const [gap, setGap] = useState<string>();
  const parts = useStepParts(at);
  const { errors, check, clear } = useFormCheck();
  const command = useCommand<FormData, T>({ send, done: onSaved });
  const last = steps.length;
  const changed = () => {
    touch(true);
    setGap(undefined);
    clear();
    command.changed();
  };
  const open = (step: number) => {
    setGap(undefined);
    clear();
    setAt(step);
  };
  function forward(form: HTMLFormElement) {
    if (at === last) {
      command.run(new FormData(form));
      return;
    }
    const part = parts.current[at];
    if (part && !check(part)) return;
    const missing = steps[at]?.missing?.();
    if (missing) {
      setGap(missing);
      return;
    }
    if (at + 1 === last) setAnswers(review(new FormData(form)));
    open(at + 1);
  }
  const part = (index: number) => ({
    ref: (element: HTMLFieldSetElement | null) => {
      parts.current[index] = element;
    },
    tabIndex: -1,
    inert: index !== at,
    "aria-hidden": index !== at,
    className: cn(
      "col-start-1 row-start-1 flex min-w-0 flex-col gap-5 outline-none",
      index === at
        ? "animate-in duration-200 fade-in-0 motion-reduce:animate-none"
        : "invisible max-sm:hidden",
    ),
  });
  return (
    <FormFrame
      surface="dialog"
      wide
      className="max-sm:h-full"
      {...{ title, description, touched, onClose }}
      busy={command.busy}
    >
      <div className="@container border-b px-6 py-3">
        <StepTrail
          steps={[...steps, { key: "review", label: m.step_review() }]}
          current={at}
          onStep={(step) => !command.busy && open(step)}
        />
      </div>
      <DialogBody>
        <form
          id={id}
          autoComplete="off"
          noValidate
          onChange={changed}
          onSubmit={(event) => {
            event.preventDefault();
            forward(event.currentTarget);
          }}
        >
          {/* Not disabled while sending: a disabled fieldset would drop its answers from the form. */}
          <div className="grid" inert={command.busy}>
            {steps.map(({ key, label, fields }, index) => (
              <fieldset key={key} aria-label={label} {...part(index)}>
                {fields(errors, changed)}
              </fieldset>
            ))}
            <fieldset aria-label={m.step_review()} {...part(last)}>
              <ReviewList items={answers} />
            </fieldset>
          </div>
        </form>
        <Failure text={command.failure ?? gap} />
      </DialogBody>
      <StepFooter
        form={id}
        busy={command.busy}
        loading={command.busy || !!steps[at]?.loading}
        submit={at === last ? submit : m.wizard_next()}
        back={at ? m.wizard_back() : m.period_cancel()}
        onBack={() => (at ? open(at - 1) : onClose())}
      />
    </FormFrame>
  );
}

/** The parts of the form. The one that opens takes the focus and starts at its top. */
function useStepParts(at: number) {
  const parts = useRef<(HTMLFieldSetElement | null)[]>([]);
  const opened = useRef(at);
  useEffect(() => {
    if (opened.current === at) return;
    opened.current = at;
    const part = parts.current[at];
    part?.focus({ preventScroll: true });
    // Every step shares one scroll area as tall as the longest step.
    const body = part?.closest('[data-slot="dialog-body"]');
    if (body) body.scrollTop = 0;
  }, [at]);
  return parts;
}

function StepFooter({
  form,
  busy,
  loading,
  submit,
  back,
  onBack,
}: {
  form: string;
  busy: boolean;
  loading: boolean;
  submit: string;
  back: string;
  onBack: () => void;
}) {
  return (
    <DialogFooter>
      <Button variant="ghost" disabled={busy} onClick={onBack}>
        {back}
      </Button>
      <Button
        className="sm:ml-auto"
        variant="primary"
        type="submit"
        form={form}
        loading={loading}
        onClick={(event) => {
          // The second press of a double click must not run past the review.
          if (event.detail > 1) event.preventDefault();
        }}
      >
        {submit}
      </Button>
    </DialogFooter>
  );
}
