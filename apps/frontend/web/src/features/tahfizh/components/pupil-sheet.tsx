import type { StudentTahfizh } from "@cendekia/api-client/tahfizh";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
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
import { PrinterIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { JuzMap } from "~/components/display/juz-map";
import { ReasonDialog } from "~/components/forms/reason-dialog";
import { plainDay } from "~/lib/day-text";
import { goalFacts, readOnText, readsHere } from "~/lib/memorisation";

import { keys, tahfizhApi } from "../hooks/tahfizh-api";
import { ExamSheet } from "./exam-sheet";
import { GoalSheet } from "./goal-sheet";
import { DepositList, ExamList, type Voidable } from "./record-lists";
import { ReportSheet } from "./report-sheet";

type Asked = "exam" | "goal" | "paper" | Voidable;
type Props = { unit: string; student: { id: string; name: string }; onClose: () => void };

/** Everything about one pupil: how far, what was heard, which juz were examined (0061 FR-005). */
export function PupilSheet({ unit, student, onClose }: Props) {
  const client = useQueryClient();
  const [asked, ask] = useState<Asked>();
  const query = useQuery({
    queryKey: keys.student(unit, student.id),
    queryFn: () => tahfizhApi.student(unit, student.id),
    gcTime: 0,
  });
  const pupil = query.data;
  const close = () => ask(undefined);
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: keys.progress(unit) });
    toast.success(text);
    close();
  };
  if (pupil && asked) return <Asking {...{ unit, pupil, asked, settle, close }} />;
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle className="wrap-anywhere">{student.name}</SheetTitle>
          <SheetDescription>{pupil?.halaqah?.name ?? m.nav_memorisation()}</SheetDescription>
        </SheetHeader>
        <SheetBody>
          <ListState query={query} explain={errorMessage}>
            {(data) => <Record pupil={data} onAsk={ask} />}
          </ListState>
        </SheetBody>
        {pupil && (
          <SheetFooter>
            <Button className="sm:ml-auto" onClick={() => ask("paper")}>
              <PrinterIcon aria-hidden />
              {m.thf_print()}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}

function Record({ pupil, onAsk }: { pupil: StudentTahfizh; onAsk: (asked: Asked) => void }) {
  const { goal, canWrite, books, readOn } = pupil;
  const goals = goalFacts(goal, books, plainDay);
  return (
    <div className="flex flex-col gap-6">
      <Facts
        items={[
          {
            label: m.hafalan_juz(),
            value: m.hafalan_juz_count({ count: formatNumber(pupil.completeJuz) }),
            strong: true,
          },
          { label: m.hafalan_verses(), value: formatNumber(pupil.verses) },
          ...(readsHere(pupil)
            ? [{ label: m.hafalan_read_on(), value: readOnText(readOn, books) }]
            : []),
          ...(goals.length > 0
            ? goals
            : [{ label: m.hafalan_goal_learn(), value: m.thf_goal_none() }]),
        ]}
      />
      {!pupil.halaqah && <p className="text-sm text-muted-foreground">{m.thf_no_circle()}</p>}
      {canWrite && (
        <div className="flex flex-wrap gap-2">
          <Button className="pointer-coarse:min-h-11" onClick={() => onAsk("goal")}>
            {m.thf_goal_set()}
          </Button>
          <Button className="pointer-coarse:min-h-11" onClick={() => onAsk("exam")}>
            {m.thf_exam_record()}
          </Button>
        </div>
      )}
      {pupil.verses > 0 && (
        <Part title={m.hafalan_map()}>
          <JuzMap juz={pupil.juz} />
        </Part>
      )}
      <Part title={m.hafalan_exams()}>
        <ExamList items={pupil.exams} books={books} onVoid={canWrite ? onAsk : undefined} />
      </Part>
      <Part title={m.hafalan_deposits()}>
        <DepositList items={pupil.deposits} books={books} onVoid={canWrite ? onAsk : undefined} />
      </Part>
    </div>
  );
}

const Part = ({ title, children }: { title: string; children: ReactNode }) => (
  <section className="flex flex-col gap-3">
    <h3 className="font-medium">{title}</h3>
    {children}
  </section>
);

function Asking({
  unit,
  pupil,
  asked,
  settle,
  close,
}: {
  unit: string;
  pupil: StudentTahfizh;
  asked: Asked;
  settle: (text: string) => void;
  close: () => void;
}) {
  if (asked === "goal")
    return (
      <GoalSheet
        {...{ unit, goal: pupil.goal, books: pupil.books, today: pupil.today }}
        pupils={[{ id: pupil.studentId, name: pupil.studentName }]}
        onSaved={settle}
        onClose={close}
      />
    );
  if (asked === "paper") return <ReportSheet unit={unit} pupil={pupil} onClose={close} />;
  if (asked === "exam")
    return (
      <ExamSheet
        unit={unit}
        pupil={pupil}
        books={pupil.books}
        today={pupil.today}
        onSaved={() => settle(m.thf_exam_saved())}
        onClose={close}
      />
    );
  const { kind, id } = asked;
  const isExam = kind === "exam";
  return (
    <ReasonDialog
      title={isExam ? m.thf_void_exam() : m.thf_void_deposit()}
      about={m.thf_void_about()}
      action={isExam ? m.thf_void_exam() : m.thf_void_deposit()}
      example={m.thf_void_example()}
      send={(reason) =>
        isExam ? tahfizhApi.voidExam(unit, id, reason) : tahfizhApi.voidDeposit(unit, id, reason)
      }
      onDone={() => settle(m.thf_voided())}
      onClose={close}
    />
  );
}
