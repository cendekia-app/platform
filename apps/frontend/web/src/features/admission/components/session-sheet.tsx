import type {
  Intake,
  IntakeSessions,
  SelectionSession,
  SessionChild,
} from "@cendekia/api-client/admission";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { DataList, NameCell, type DataColumn } from "@cendekia/ui/components/data-list";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useState } from "react";
import { toast } from "sonner";

import { Facts } from "~/components/display/fact-list";

import { stepsApi } from "../hooks/steps-api";
import { doneIn, nextOpen, resultOf, sessionTime, stepName } from "../model/steps";
import { AskDialog } from "./ask-dialog";
import { PlaceDialog } from "./place-dialog";
import { ResultDialog } from "./result-dialog";
import { SessionDialog } from "./session-dialog";

/** What the office needs to plan; an examiner only records. */
type Planning = {
  wave: Pick<Intake, "id" | "opensOn" | "steps">;
  all: IntakeSessions;
  online: boolean;
};

const columns: DataColumn[] = [
  { label: m.adm_child(), main: true },
  { label: m.adm_result(), width: "w-40", strong: true },
];

/** One session: when and where, who comes, and what was recorded about each child. */
export function SessionSheet({
  unit,
  session,
  planning,
  record,
  onChanged,
  onClose,
}: {
  unit: string;
  session: SelectionSession;
  planning?: Planning | undefined;
  /** This person may write results. */
  record: boolean;
  onChanged: () => void;
  onClose: () => void;
}) {
  const [asking, ask] = useState<"edit" | "place" | "delete" | { child: SessionChild }>();
  const back = () => {
    ask(undefined);
    onChanged();
  };
  const saved = (message: string) => () => {
    toast.success(message);
    back();
  };
  const { children } = session;
  if (typeof asking === "object") {
    const { child } = asking;
    const next = child.result ? undefined : nextOpen(children, child.applicationId);
    return (
      <ResultDialog
        key={child.applicationId}
        unit={unit}
        child={{ id: child.applicationId, name: child.name }}
        step={session.step}
        marked={session.marked}
        result={child.result}
        submit={next ? m.adm_result_save_next() : m.adm_save()}
        onSaved={() => {
          toast.success(m.adm_result_saved({ name: child.name }));
          onChanged();
          ask(next && { child: next });
        }}
        onClose={back}
      />
    );
  }
  if (planning && asking === "edit")
    return (
      <SessionDialog
        unit={unit}
        wave={planning.wave}
        session={session}
        online={planning.online}
        onSaved={saved(m.adm_session_saved())}
        onClose={back}
      />
    );
  if (planning && asking === "place")
    return (
      <PlaceDialog
        unit={unit}
        all={planning.all}
        session={session}
        onSaved={saved(m.adm_session_saved())}
        onClose={back}
      />
    );
  if (asking === "delete")
    return (
      <AskDialog
        danger
        title={m.adm_session_delete_ask()}
        about={m.adm_session_delete_about({
          step: stepName(session.step),
          time: sessionTime(session),
        })}
        submit={m.adm_session_delete()}
        send={() => stepsApi.remove(unit, session)}
        onSaved={() => {
          toast.success(m.adm_session_deleted());
          onChanged();
          onClose();
        }}
        onClose={back}
      />
    );
  return (
    <Sheet open onOpenChange={(visible) => !visible && onClose()}>
      <SheetContent width="lg" aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{stepName(session.step)}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <SessionDetails
            session={session}
            onResult={record ? (child) => ask({ child }) : undefined}
          />
        </SheetBody>
        {planning && (
          <SheetFooter>
            {!children.length && (
              <Button variant="danger" onClick={() => ask("delete")}>
                {m.adm_session_delete()}
              </Button>
            )}
            <Button className="sm:ml-auto" onClick={() => ask("edit")}>
              {m.adm_session_edit()}
            </Button>
            <Button variant="primary" onClick={() => ask("place")}>
              {m.adm_session_place_children()}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}

function SessionDetails({
  session,
  onResult,
}: {
  session: SelectionSession;
  onResult: ((child: SessionChild) => void) | undefined;
}) {
  const { children } = session;
  return (
    <div className="flex flex-col gap-6">
      <Facts
        items={[
          { label: m.adm_session_when(), value: sessionTime(session) },
          { label: m.adm_session_place(), value: session.place },
          { label: m.adm_wave(), value: session.intakeName },
          {
            label: m.adm_session_examiner(),
            value: session.examinerName ?? m.adm_session_examiner_none(),
          },
          ...(session.familyPicks
            ? [{ label: m.adm_session(), value: m.adm_session_family_yes() }]
            : []),
        ]}
      />
      <section>
        <div className="mb-2 flex flex-wrap items-baseline justify-between gap-x-4 text-sm">
          <h3 className="font-medium">{m.adm_session_children()}</h3>
          <span className="text-muted-foreground tabular">
            {children.length
              ? m.adm_result_count({
                  done: formatNumber(doneIn(session)),
                  all: formatNumber(children.length),
                })
              : m.adm_session_filled({ taken: 0, room: formatNumber(session.room) })}
          </span>
        </div>
        <div className="rounded-lg border">
          <DataList
            header={false}
            columns={columns}
            empty={m.adm_session_nobody()}
            rows={children.map((child) => ({
              key: child.applicationId,
              cells: [
                <NameCell
                  key="name"
                  name={child.name}
                  tags={[m.adm_number({ number: child.number })]}
                />,
                <ResultBadge key="result" child={child} />,
              ],
              // A step that was waived is changed on the application, with a reason.
              onClick:
                onResult && child.result?.outcome !== "waived" ? () => onResult(child) : undefined,
            }))}
          />
        </div>
      </section>
    </div>
  );
}

function ResultBadge({ child }: { child: SessionChild }) {
  if (!child.result) return <span className="text-muted-foreground">{m.adm_result_none()}</span>;
  const { text, tone } = resultOf(child.result);
  return <Badge tone={tone}>{text}</Badge>;
}
