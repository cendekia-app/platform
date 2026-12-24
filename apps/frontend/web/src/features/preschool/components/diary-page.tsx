import type { ClassDiary, DiaryNote } from "@cendekia/api-client/preschool";
import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Notice } from "@cendekia/ui/components/notice";
import { Textarea } from "@cendekia/ui/components/textarea";
import { PaperPlaneTiltIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useEffect, useEffectEvent, useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { AskDialog, MissingDialog } from "~/components/forms/ask-dialog";
import { SaveBar } from "~/components/forms/save-bar";
import { mealName, moodName } from "~/lib/daily-note";
import { longDay } from "~/lib/day-text";

import { keys, preschoolApi } from "../hooks/preschool-api";
import { useDiary } from "../hooks/use-diary";
import { activityOf, noteOf } from "../model/diary";
import { ClassPage } from "./class-page";
import { TapChoice } from "./tap-choice";

/** What the guardians of a class read about one day (0060 UX-004). */
export function DiaryPage({ unit }: { unit: string | null }) {
  return (
    <ClassPage unit={unit} title={m.day_title()} dated>
      {(opened) => <Diary key={`${opened.group.id}:${opened.day}`} {...opened} />}
    </ClassPage>
  );
}

type Props = {
  unit: string;
  group: { id: string; name: string };
  day: string;
  onDirty: (dirty: boolean) => void;
};

function Diary({ unit, group, day, onDirty }: Props) {
  const query = useQuery({
    queryKey: keys.diary(unit, group.id, day),
    queryFn: () => preschoolApi.diary(unit, group.id, day),
    // Notes about children leave memory with the screen, and never change under a teacher's hands on a tab switch.
    gcTime: 0,
    refetchOnWindowFocus: false,
  });
  if (query.data) return <DiaryDay unit={unit} diary={query.data} onDirty={onDirty} />;
  return (
    <Card>
      <CardHeader title={group.name} description={longDay(day)} />
      <ListState query={query} explain={errorMessage}>
        {() => null}
      </ListState>
    </Card>
  );
}

function DiaryDay({
  unit,
  diary,
  onDirty,
}: {
  unit: string;
  diary: ClassDiary;
  onDirty: (dirty: boolean) => void;
}) {
  const typed = useDiary(unit, diary);
  const { edits, work } = typed;
  const [sending, send] = useState(false);
  const dirty = work.changes > 0;
  const report = useEffectEvent(onDirty);
  useEffect(() => {
    report(dirty);
    return () => report(false);
  }, [dirty]);
  const editable = diary.canWrite;
  const close = () => send(false);
  const sendable = editable && !diary.sentAt && diary.pupils.length > 0 && (
    <Button variant="primary" className="pointer-coarse:min-h-11" onClick={() => send(true)}>
      <PaperPlaneTiltIcon aria-hidden />
      {m.note_send()}
    </Button>
  );
  return (
    <>
      <Card>
        <CardHeader
          title={diary.classGroupName}
          description={longDay(diary.day)}
          actions={
            <>
              <Badge tone={diary.sentAt ? "success" : "neutral"}>
                {diary.sentAt
                  ? m.note_sent_at({ time: formatDateTime(new Date(diary.sentAt)) })
                  : m.note_draft()}
              </Badge>
              {sendable && <span className="contents max-sm:hidden">{sendable}</span>}
            </>
          }
        />
        <CardBody>
          {editable ? (
            <Field label={m.note_activity()} hint={m.note_activity_hint()}>
              <Textarea
                className="min-h-28"
                maxLength={2000}
                value={activityOf(diary, edits)}
                onChange={(event) => typed.writeActivity(event.target.value)}
              />
            </Field>
          ) : (
            <p className="max-w-prose whitespace-pre-line">{diary.activity || m.note_none()}</p>
          )}
        </CardBody>
      </Card>
      {diary.day <= diary.today && !editable && !diary.activity && (
        <Notice title={m.note_closed()} />
      )}
      <Card>
        <CardHeader title={m.note_children()} description={m.note_children_hint()} />
        {diary.pupils.length === 0 ? (
          <EmptyState title={m.gate_nobody()} />
        ) : (
          <ul className="@container flex flex-col divide-y">
            {diary.pupils.map(({ id, name }) => (
              <ChildNote
                key={id}
                name={name}
                note={noteOf(diary, edits, id)}
                editable={editable}
                onChange={typed.writeNote}
              />
            ))}
          </ul>
        )}
      </Card>
      {editable && dirty && <SaveBar work={work} action={m.note_save()} />}
      {sendable && !dirty && <ActionDock>{sendable}</ActionDock>}
      {sending && typed.empty && (
        <MissingDialog
          title={m.note_send_needs()}
          lines={[m.note_activity_hint()]}
          onClose={close}
        />
      )}
      {sending && !typed.empty && (
        <AskDialog
          title={m.note_send_ask()}
          about={m.note_send_about()}
          action={m.note_send()}
          send={typed.send}
          onDone={(next) => {
            typed.saved(next);
            close();
            toast.success(m.note_sent());
          }}
          onClose={close}
        />
      )}
    </>
  );
}

const optionsOf = <T extends string>(names: Record<T, () => string>) =>
  (Object.keys(names) as T[]).map((value) => ({ value, label: names[value]() }));

function ChildNote({
  name,
  note,
  editable,
  onChange,
}: {
  name: string;
  note: DiaryNote;
  editable: boolean;
  onChange: (note: DiaryNote) => void;
}) {
  if (!editable)
    return (
      <li className="grid gap-1 px-5 py-4 text-sm @2xl:grid-cols-[13rem_minmax(0,1fr)] @2xl:gap-5">
        <span className="font-medium">{name}</span>
        <div className="flex flex-col gap-1">
          <p className="max-w-prose whitespace-pre-line">
            {note.note || <span className="text-muted-foreground">{m.note_none()}</span>}
          </p>
          {note.meal && <Line label={m.meal_label()} value={mealName[note.meal]()} />}
          {note.mood && <Line label={m.mood_label()} value={moodName[note.mood]()} />}
        </div>
      </li>
    );
  return (
    <li className="grid gap-3 px-5 py-4 text-sm @2xl:grid-cols-[13rem_minmax(0,1fr)] @2xl:gap-5">
      <span className="font-medium @2xl:pt-2">{name}</span>
      <div className="flex flex-col gap-3">
        <div className="grid gap-3 @xl:grid-cols-2">
          <TapChoice
            label={m.meal_label()}
            of={name}
            options={optionsOf(mealName)}
            value={note.meal}
            onChange={(meal) => onChange({ ...note, meal })}
          />
          <TapChoice
            label={m.mood_label()}
            of={name}
            options={optionsOf(moodName)}
            value={note.mood}
            onChange={(mood) => onChange({ ...note, mood })}
          />
        </div>
        <Textarea
          aria-label={m.note_of({ name })}
          maxLength={1000}
          placeholder={m.note_example()}
          value={note.note}
          onChange={(event) => onChange({ ...note, note: event.target.value })}
        />
      </div>
    </li>
  );
}

const Line = ({ label, value }: { label: string; value: string }) => (
  <p className="text-muted-foreground">
    {label}: <span className="text-foreground">{value}</span>
  </p>
);
