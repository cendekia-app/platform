import type { RegisterPreview } from "@cendekia/api-client/attendance";
import { formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Notice } from "@cendekia/ui/components/notice";
import { ArrowLeftIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { type ReactNode, useEffect, useEffectEvent, useMemo, useRef, useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { preview } from "../hooks/attendance-api";
import { useRegister } from "../hooks/use-register";
import { exceptionsFirst, openPupils } from "../model/marks";
import { plainDay } from "../model/school-day";
import { RegisterBar } from "./register-bar";
import { RegisterTiles } from "./register-tiles";
import { type ReviewCan, ReviewSheet } from "./review-sheet";

type PanelProps = {
  unit: string;
  classGroup: { id: string; name: string };
  day: string;
  can: { submit: boolean; correct: boolean } & ReviewCan & { review: boolean };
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
      <CardHeader title={m.presence_class({ name: classGroup.name })} icon={false} />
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
  const [reviewDirty, setReviewDirty] = useState(false);
  const dirty = reviewDirty || (register.dirty && register.editing);
  const report = useEffectEvent(onDirty);
  useEffect(() => {
    report(dirty);
    return () => report(false);
  }, [dirty]);
  const open = openPupils(pupils, register.shown).length;
  const review = useReview({ unit, classGroup, day, can, onDirty: setReviewDirty }, data);

  function submit() {
    register.submit();
    const first = open ? rows.current?.querySelector<HTMLElement>("[data-open]") : null;
    first?.focus({ preventScroll: true });
    first?.scrollIntoView({ block: "center" });
  }
  return (
    <>
      <Card>
        <RollHeading name={name} data={data} onBack={onBack} settling={register.locked} />
        <Standing
          data={data}
          onCorrect={data.editable && allowed && !register.editing ? register.correct : undefined}
          onReview={review.open}
        />
        {/* The marks of a set-aside register count nowhere, so they show only inside the review. */}
        {data.setAside ? null : pupils.length ? (
          <div ref={rows} className="@container">
            <RegisterTiles
              pupils={register.editing ? pupils : exceptionsFirst(pupils, register.shown)}
              draft={register.shown}
              accepted={register.accepted}
              editing={register.editing}
              locked={register.locked}
              onPick={register.pick}
            />
          </div>
        ) : (
          <EmptyState title={m.presence_nobody()} description={m.presence_nobody_hint()} />
        )}
      </Card>
      {register.editing && pupils.length > 0 && (
        <RegisterBar
          register={register}
          pupils={pupils}
          open={open}
          correction={!!data.accepted}
          onSubmit={submit}
        />
      )}
      {review.sheet}
    </>
  );
}

/** The review of this class day: how to open it, when there is something to review or ask, and the sheet itself. */
function useReview(
  {
    unit,
    classGroup,
    day,
    can,
    onDirty,
  }: Pick<PanelProps, "unit" | "classGroup" | "day" | "can" | "onDirty">,
  data: RegisterPreview,
) {
  const [reviewing, setReviewing] = useState(false);
  const late = !!data.accepted && !data.editable && can.request;
  const offered = can.review && (!!data.pending || !!data.setAside || late);
  return {
    open: offered ? () => setReviewing(true) : undefined,
    sheet: reviewing && (
      <ReviewSheet
        unit={unit}
        classGroup={classGroup}
        day={day}
        can={can}
        onDirty={onDirty}
        onClose={() => setReviewing(false)}
      />
    ),
  };
}

function RollHeading({
  name,
  data,
  onBack,
  settling,
}: {
  name: string;
  data: RegisterPreview;
  onBack: PanelProps["onBack"];
  settling: boolean;
}) {
  const icon = useMemo(
    () =>
      onBack ? (
        <button
          type="button"
          aria-label={m.presence_back()}
          onClick={onBack}
          className="grid size-full place-items-center rounded-lg outline-none focus-visible:shadow-focus"
        >
          <ArrowLeftIcon />
        </button>
      ) : (
        false
      ),
    [onBack],
  );
  const actions = useMemo(
    // While an answer is outstanding the class may already be recorded.
    () => !settling && <Status data={data} />,
    [settling, data],
  );
  return (
    <CardHeader
      title={m.presence_class({ name })}
      icon={icon}
      actions={actions}
      // A phone shows ten pupils above the send button, also with finger-sized fields above the class.
      className="max-sm:-mt-3 max-sm:-mb-1 max-sm:min-h-0"
    />
  );
}

function Status({ data }: { data: RegisterPreview }): ReactNode {
  const { accepted } = data;
  if (!accepted) return null;
  const time = formatTime(new Date(accepted.submittedAt));
  return (
    <Badge tone="success">
      {accepted.version > 1 ? m.presence_corrected_at({ time }) : m.presence_sent_at({ time })}
    </Badge>
  );
}

/** Why the class cannot be entered as usual, or until when it can still be corrected. */
function Standing({
  data,
  onCorrect,
  onReview,
}: {
  data: RegisterPreview;
  onCorrect?: () => void;
  onReview?: () => void;
}) {
  const action = (label: string) =>
    onReview && (
      <Button className="min-h-11" onClick={onReview}>
        {label}
      </Button>
    );
  let notice: ReactNode;
  if (data.pending)
    notice = (
      <Notice tone="warning" title={m.review_pending_here()} action={action(m.review_open())} />
    );
  else if (data.stale)
    notice = (
      <Notice tone="warning" title={m.presence_held()} action={action(m.review_open())}>
        {m.presence_held_why()}
      </Notice>
    );
  else if (data.voided)
    notice = (
      <Notice tone="warning" title={m.review_voided()} action={action(m.review_open())}>
        {m.review_voided_why()}
      </Notice>
    );
  else if (data.accepted && data.editable)
    notice = (
      <div className="flex items-center justify-between gap-3">
        <p className="text-sm text-muted-foreground">
          {m.presence_correction_until({ day: plainDay(data.accepted.correctThrough) })}
        </p>
        {onCorrect && (
          <Button className="min-h-11" onClick={onCorrect}>
            {m.presence_correct()}
          </Button>
        )}
      </div>
    );
  else if (data.accepted && onReview)
    notice = (
      <Notice
        tone="info"
        title={m.review_window_passed({ day: plainDay(data.accepted.correctThrough) })}
        action={action(m.review_ask_late())}
      />
    );
  else if (!data.accepted && !data.editable && data.pupils.length)
    notice = (
      <Notice
        tone="warning"
        title={m.presence_entry_closed({ day: plainDay(data.routineThrough) })}
      />
    );
  return notice && <div className="px-3 pb-2 sm:px-5">{notice}</div>;
}
