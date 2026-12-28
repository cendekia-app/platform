import type { CourseMarkStatus, CourseSessionPage } from "@cendekia/api-client/course";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { ChecksIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { Failure } from "~/components/forms/form-sheet";
import { ReasonDialog } from "~/components/forms/reason-dialog";
import { TapChoice } from "~/components/forms/tap-choice";
import { useCommand } from "~/components/forms/use-command";
import { meetingModes, meetingTime, presences } from "~/lib/course";
import { shortDay } from "~/lib/day-text";

import { courseApi, keys } from "../hooks/course-api";
import { completeMarks, marksOf, restPresent } from "../model/forms";
import { sessionStanding } from "../model/standing";

export type SessionAccess = { attend: boolean; manage: boolean };
type Props = {
  unit: string;
  id: string;
  can: SessionAccess;
  onSaved: (text: string) => void;
  onClose: () => void;
};

/** One session: who came, recorded by its tutor or the office (0065 FR-009, UX-002). */
export function SessionSheet({ unit, id, can, onSaved, onClose }: Props) {
  const [cancelling, cancel] = useState(false);
  const query = useQuery({
    queryKey: keys.session(unit, id),
    queryFn: () => courseApi.session(unit, id),
    gcTime: 0,
  });
  const session = query.data;
  if (cancelling)
    return (
      <ReasonDialog
        title={m.crs_session_cancel()}
        about={m.crs_session_cancel_about()}
        action={m.crs_session_cancel()}
        example={m.crs_session_cancel_example()}
        send={(reason) => courseApi.cancelSession(unit, id, reason)}
        onDone={() => onSaved(m.crs_session_cancelled())}
        onClose={() => cancel(false)}
      />
    );
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle className="wrap-anywhere">{session?.cohortName ?? "…"}</SheetTitle>
          <SheetDescription>
            {session ? `${shortDay(session.day)}, ${meetingTime(session)}` : m.crs_session()}
          </SheetDescription>
        </SheetHeader>
        {session ? (
          <OpenSession
            key={session.version}
            {...{ unit, session, can, onSaved }}
            onCancel={() => cancel(true)}
          />
        ) : (
          <SheetBody>
            <ListState query={query} explain={errorMessage}>
              {() => null}
            </ListState>
          </SheetBody>
        )}
      </SheetContent>
    </Sheet>
  );
}

const options = (Object.keys(presences) as CourseMarkStatus[]).map((value) => ({
  value,
  label: presences[value].name(),
}));

function OpenSession({
  unit,
  session,
  can,
  onSaved,
  onCancel,
}: {
  unit: string;
  session: CourseSessionPage;
  can: SessionAccess;
  onSaved: (text: string) => void;
  onCancel: () => void;
}) {
  const [marks, mark] = useState(() => marksOf(session));
  const complete = completeMarks(session, marks);
  const command = useCommand<NonNullable<typeof complete>, unknown>({
    send: (_, items) => courseApi.attend(unit, session, items),
    done: () => onSaved(m.crs_attendance_saved()),
  });
  const { learners, begun, cancelReason } = session;
  const stands = cancelReason === undefined;
  const takes = can.attend && session.mine && begun && stands && learners.length > 0;
  const { name, tone } = sessionStanding(session);
  const set = (next: typeof marks) => {
    command.changed();
    mark(next);
  };
  return (
    <>
      <SheetBody>
        <Badge tone={tone}>{name()}</Badge>
        <Facts className="mt-3" items={factsOf(session)} />
        <section className="mt-6 flex flex-col gap-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <h3 className="font-medium">{m.crs_attendance()}</h3>
            {takes && !complete && (
              <Button
                className="pointer-coarse:min-h-11"
                onClick={() => set(restPresent(session, marks))}
              >
                <ChecksIcon aria-hidden />
                {m.crs_all_present()}
              </Button>
            )}
          </div>
          {learners.length === 0 && <Note>{m.crs_nobody_that_day()}</Note>}
          {learners.length > 0 && !begun && stands && <Note>{m.crs_not_begun()}</Note>}
          <Attendance {...{ takes, learners, marks }} busy={command.busy} onSet={set} />
          <Failure text={command.failure} />
        </section>
      </SheetBody>
      <SessionActions
        busy={command.busy}
        onCancel={can.manage && stands ? onCancel : undefined}
        onSave={takes ? () => complete && command.run(complete) : undefined}
        ready={!!complete}
      />
    </>
  );
}

type Marks = ReturnType<typeof marksOf>;

function Attendance({
  takes,
  busy,
  learners,
  marks,
  onSet,
}: Pick<CourseSessionPage, "learners"> & {
  takes: boolean;
  busy: boolean;
  marks: Marks;
  onSet: (marks: Marks) => void;
}) {
  if (!takes)
    return (
      <Facts
        items={learners.map(({ name, status }) => ({
          label: name,
          value: status ? presences[status].name() : "–",
        }))}
      />
    );
  return (
    <fieldset disabled={busy} className="flex min-w-0 flex-col gap-4">
      {learners.map(({ learnerId, name }) => (
        <TapChoice
          key={learnerId}
          label={name}
          options={options}
          value={marks[learnerId]}
          onChange={(status) => onSet({ ...marks, [learnerId]: status })}
        />
      ))}
    </fieldset>
  );
}

function SessionActions({
  busy,
  ready,
  onCancel,
  onSave,
}: {
  busy: boolean;
  ready: boolean;
  onCancel: (() => void) | undefined;
  onSave: (() => void) | undefined;
}) {
  if (!onCancel && !onSave) return null;
  return (
    <SheetFooter>
      {onCancel && (
        <Button
          variant="ghost"
          className="pointer-coarse:min-h-11"
          disabled={busy}
          onClick={onCancel}
        >
          {m.crs_session_cancel()}
        </Button>
      )}
      {onSave && (
        <Button
          variant="primary"
          className="sm:ml-auto pointer-coarse:min-h-11"
          disabled={!ready}
          loading={busy}
          onClick={onSave}
        >
          {m.crs_attendance_save()}
        </Button>
      )}
    </SheetFooter>
  );
}

const factsOf = ({
  programmeName,
  tutorName,
  mode,
  topic,
  place,
  cancelReason,
}: CourseSessionPage) =>
  [
    { label: m.crs_programme(), value: programmeName },
    { label: m.crs_tutor(), value: tutorName },
    { label: m.crs_mode(), value: meetingModes[mode]() },
    { label: m.crs_topic(), value: topic },
    { label: m.crs_place(), value: place },
    { label: m.grd_reason(), value: cancelReason ?? "" },
  ].filter(({ value }) => value !== "");

const Note = ({ children }: { children: string }) => (
  <p className="text-sm text-muted-foreground">{children}</p>
);
