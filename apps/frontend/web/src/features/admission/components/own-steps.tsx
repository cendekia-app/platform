import type { FormSection, OwnApplication } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { StepTrail } from "@cendekia/ui/components/wizard";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { type ReactNode, useEffect, useRef, useState } from "react";

import { AnswerFields } from "~/components/forms/answer-fields";
import { Failure, type FormErrors } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { formAgreed, formAnswers, labelOf } from "~/lib/biodata";

import { ownApplicationApi } from "../hooks/own-application-api";
import { familyForm } from "../model/form";
import { missingNames } from "../model/form-plan";
import { FamilyFields } from "./family-fields";
import { PhotoList } from "./photo-list";

type Props = {
  code: string;
  own: OwnApplication;
  onChanged: (next: OwnApplication) => void;
  onSent: (next: OwnApplication) => void;
};

/** The form one part at a time. Every step is saved before the next opens, so the family can stop at any point. */
export function OwnSteps({ code, own, onChanged, onSent }: Props) {
  const { sections, missing } = own;
  const last = sections.length + 1;
  // Comes back where the family stopped. A form the school sent back starts over.
  const [at, open] = useState(() => {
    if (own.state === "returned") return 0;
    const next = sections.findIndex((section) => !section.answers.length);
    return next < 0 ? last : next + 1;
  });
  const top = useRef<HTMLElement>(null);
  const opened = useRef(at);
  useEffect(() => {
    if (opened.current === at) return;
    opened.current = at;
    top.current?.focus();
  }, [at]);
  const send = useCommand<void, OwnApplication>({
    send: () => ownApplicationApi.send(code),
    done: onSent,
  });
  const saved = (next: OwnApplication) => {
    onChanged(next);
    open(at + 1);
  };
  const section = sections[at - 1];
  const steps = [
    { key: "family", label: m.apply_step_family() },
    ...sections.map((one) => ({ key: one.key, label: labelOf(one) })),
    { key: "send", label: m.apply_step_send() },
  ];
  const gaps = missingNames(sections, missing);
  return (
    <section
      ref={top}
      tabIndex={-1}
      aria-label={steps[at]?.label}
      className="@container flex min-w-0 flex-col gap-6 outline-none"
    >
      <div className="flex flex-col gap-2">
        <StepTrail steps={steps} current={at} onStep={open} />
        <p className="text-sm text-muted-foreground tabular">
          {m.wizard_step({ step: at + 1, total: steps.length })}
        </p>
      </div>
      {at === 0 && (
        <Step
          key="family"
          save={(form) => ownApplicationApi.correct(code, familyForm(form))}
          onSaved={saved}
        >
          {(errors, changed) => <FamilyFields family={own} errors={errors} changed={changed} />}
        </Step>
      )}
      {section && (
        <Step
          key={section.key}
          back={() => open(at - 1)}
          save={(form) =>
            ownApplicationApi.saveAnswers(code, section.key, answersOf(section, form))
          }
          onSaved={saved}
        >
          {(errors, changed) => <AnswerFields part={section} errors={errors} changed={changed} />}
        </Step>
      )}
      {at === last && (
        <>
          {own.wave.documents.length > 0 && (
            <PhotoList code={code} own={own} documents={own.wave.documents} onChanged={onChanged} />
          )}
          {gaps.length ? (
            <output className="block rounded-lg bg-warning-soft px-4 py-3 text-sm">
              <span className="block font-medium">{m.apply_missing()}</span>
              {gaps.join(", ")}
            </output>
          ) : (
            <p className="text-sm text-muted-foreground">{m.apply_ready_to_send()}</p>
          )}
          <Failure text={send.failure} />
          <Buttons back={() => open(at - 1)}>
            <Button
              variant="primary"
              disabled={gaps.length > 0}
              loading={send.busy}
              onClick={() => send.run()}
            >
              {own.state === "returned" ? m.apply_send_again() : m.apply_send()}
            </Button>
          </Buttons>
        </>
      )}
    </section>
  );
}

const answersOf = ({ fields }: FormSection, form: FormData) => ({
  answers: formAnswers(fields, form),
  agreed: formAgreed(form),
});

function Step({
  save,
  onSaved,
  back,
  children,
}: {
  save: (form: FormData) => Promise<OwnApplication>;
  onSaved: (next: OwnApplication) => void;
  back?: () => void;
  children: (errors: FormErrors, changed: () => void) => ReactNode;
}) {
  const { errors, check, clear } = useFormCheck();
  const command = useCommand<FormData, OwnApplication>({
    send: async (_, form) => save(form),
    done: onSaved,
  });
  const changed = () => {
    clear();
    command.changed();
  };
  return (
    <form
      autoComplete="off"
      noValidate
      className="flex min-w-0 flex-col gap-6"
      onChange={changed}
      onSubmit={(event) => {
        event.preventDefault();
        if (check(event.currentTarget)) command.run(new FormData(event.currentTarget));
      }}
    >
      <fieldset disabled={command.busy} className="flex min-w-0 flex-col gap-6">
        {children(errors, changed)}
      </fieldset>
      <Failure text={command.failure} />
      <Buttons back={back}>
        <Button type="submit" variant="primary" loading={command.busy}>
          {m.apply_save_next()}
        </Button>
      </Buttons>
    </form>
  );
}

function Buttons({ back, children }: { back?: (() => void) | undefined; children: ReactNode }) {
  return (
    <div className="flex flex-wrap justify-between gap-2 max-sm:flex-col-reverse">
      {back ? <Button onClick={back}>{m.wizard_back()}</Button> : <span />}
      {children}
    </div>
  );
}
