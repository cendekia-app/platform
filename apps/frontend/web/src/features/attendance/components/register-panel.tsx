import type { RegisterPreview } from "@cendekia/api-client/attendance";
import { formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Notice } from "@cendekia/ui/components/notice";
import { ArrowLeftIcon } from "@heroicons/react/20/solid";
import { useQuery } from "@tanstack/react-query";
import { type ReactNode, useEffect, useEffectEvent, useRef } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { preview } from "../hooks/attendance-api";
import { useRegister } from "../hooks/use-register";
import { exceptionsFirst, fillPresent, openPupils, tally } from "../model/marks";
import { longDay, plainDay, shortDay } from "../model/school-day";
import { RegisterBar } from "./register-bar";
import { RegisterRows } from "./register-rows";

type PanelProps = {
  unit: string;
  classGroup: { id: string; name: string };
  day: string;
  can: { submit: boolean; correct: boolean };
  /** Told whether leaving now would lose marks. */
  onDirty: (dirty: boolean) => void;
  /** Back to the list of classes; absent when the person has only this one. */
  onBack?: () => void;
};

/** One class on one day: mark everyone, check the totals, send once. */
export function RegisterPanel(props: PanelProps) {
  const { unit, classGroup, day } = props;
  const query = useQuery({
    queryKey: ["attendance-register", unit, classGroup.id, day],
    queryFn: () => preview(unit, classGroup.id, day),
    // Pupils' marks leave memory with the screen, and never change under a teacher's thumb on a tab switch.
    gcTime: 0,
    refetchOnWindowFocus: false,
  });
  if (query.data) return <Register {...props} data={query.data} />;
  return (
    <Card>
      <CardHeader title={m.presence_class({ name: classGroup.name })} description={longDay(day)} />
      <ListState query={query} explain={errorMessage}>
        {() => null}
      </ListState>
    </Card>
  );
}

function Register({
  unit,
  classGroup,
  day,
  can,
  onDirty,
  onBack,
  data,
}: PanelProps & { data: RegisterPreview }) {
  const rows = useRef<HTMLDivElement>(null);
  const { name } = classGroup;
  const allowed = data.accepted ? can.correct : can.submit;
  const register = useRegister(
    { unit, classGroup: classGroup.id, day },
    { ...data, editable: data.editable && allowed },
    (corrected) =>
      toast.success(corrected ? m.presence_saved({ name }) : m.presence_sent({ name })),
  );
  const { pupils } = data;
  const dirty = register.dirty && register.editing;
  const report = useEffectEvent(onDirty);
  useEffect(() => {
    report(dirty);
    return () => report(false);
  }, [dirty]);
  const open = openPupils(pupils, register.shown).length;
  const firstEntry = register.editing && !data.accepted;

  function submit() {
    register.submit();
    // The first pupil still open takes focus, so the person sees who is missing.
    rows.current?.querySelector<HTMLInputElement>("[data-open] input")?.focus();
  }
  return (
    <>
      <Card>
        <CardHeader
          icon={
            onBack && (
              <button
                type="button"
                aria-label={m.presence_back()}
                onClick={onBack}
                className="grid size-full place-items-center rounded-lg outline-none focus-visible:shadow-focus"
              >
                <ArrowLeftIcon />
              </button>
            )
          }
          title={m.presence_class({ name })}
          description={shortDay(day)}
          actions={
            <Actions
              data={data}
              canCorrect={data.editable && allowed && !register.editing}
              onCorrect={register.correct}
              onFill={
                firstEntry && open > 0 && !register.locked
                  ? () => register.edit(fillPresent(pupils, register.shown))
                  : undefined
              }
            />
          }
        />
        <Standing data={data} />
        {pupils.length ? (
          <div ref={rows} className="@container">
            <RegisterRows
              pupils={register.editing ? pupils : exceptionsFirst(pupils, register.shown)}
              draft={register.shown}
              accepted={register.accepted}
              editing={register.editing}
              locked={register.locked}
              onPick={(pupil, choice) => register.edit({ ...register.shown, [pupil]: choice })}
            />
          </div>
        ) : (
          <EmptyState title={m.presence_nobody()} description={m.presence_nobody_hint()} />
        )}
      </Card>
      {register.editing && pupils.length > 0 && (
        <RegisterBar
          register={register}
          counts={tally(pupils, register.shown)}
          open={open}
          correction={!!data.accepted}
          onSubmit={submit}
        />
      )}
    </>
  );
}

function Actions({
  data,
  canCorrect,
  onCorrect,
  onFill,
}: {
  data: RegisterPreview;
  /** Read only once the class was sent. */
  canCorrect: boolean;
  onCorrect: () => void;
  onFill?: () => void;
}): ReactNode {
  if (onFill) return <Button onClick={onFill}>{m.presence_fill()}</Button>;
  const { accepted } = data;
  if (!accepted) return !data.stale && <Badge>{m.presence_not_sent()}</Badge>;
  const time = formatTime(new Date(accepted.submittedAt));
  return (
    <>
      <Badge tone="success">
        {accepted.version > 1 ? m.presence_corrected_at({ time }) : m.presence_sent_at({ time })}
      </Badge>
      {canCorrect && <Button onClick={onCorrect}>{m.presence_correct()}</Button>}
    </>
  );
}

/** Why the class cannot be entered as usual, or until when it can still be corrected. */
function Standing({ data }: { data: RegisterPreview }) {
  let notice: ReactNode;
  if (data.stale)
    notice = (
      <Notice tone="warning" title={m.presence_held()}>
        {m.presence_held_why()}
      </Notice>
    );
  else if (data.accepted && data.editable)
    notice = (
      <p className="text-sm text-muted-foreground">
        {m.presence_correction_until({ day: plainDay(data.accepted.correctThrough) })}
      </p>
    );
  else if (!data.accepted && !data.editable && data.pupils.length)
    notice = (
      <Notice
        tone="warning"
        title={m.presence_entry_closed({ day: plainDay(data.routineThrough) })}
      />
    );
  return notice && <div className="px-5 pt-3 pb-1">{notice}</div>;
}
