import type { StudentExam, StudentExams } from "@cendekia/api-client/exam";
import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { ExamIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";

import { studentExamsQuery } from "~/api/student-exams";
import { deviceZone } from "~/lib/zoned-time";

import type { Part } from "../model/part";
import { PartCard } from "./part-card";
import { RowText, rowClass } from "./reader-row";

const recentExams = 3;

const states: Record<StudentExam["state"], { tone: BadgeTone; label: () => string }> = {
  running: { tone: "warning", label: m.exm_state_working },
  open: { tone: "info", label: m.exr_state_open },
  upcoming: { tone: "neutral", label: m.exr_state_upcoming },
  finished: { tone: "success", label: m.exm_state_finished },
  closed: { tone: "neutral", label: m.exr_state_closed },
};
/** What a student can do now comes first; past exams end the list. */
const order = Object.keys(states);

/** The exams a student takes on screen (0047 UX-001). Without one there is no card. */
export function ChildExams({ child }: { child: string }) {
  const query = useQuery({
    ...studentExamsQuery(child),
    select: (exams): Part<StudentExams> => (exams.items.length ? exams : { absent: "" }),
  });
  const [all, showAll] = useState(false);
  return (
    <PartCard title={m.nav_exams()} icon={<ExamIcon />} query={query} only>
      {({ items }) => (
        <>
          <ul className="divide-y divide-border">
            {items
              .toSorted((a, b) => order.indexOf(a.state) - order.indexOf(b.state))
              .slice(0, all ? undefined : recentExams)
              .map((exam) => (
                <li key={exam.id}>
                  <ExamRow child={child} exam={exam} />
                </li>
              ))}
          </ul>
          {!all && items.length > recentExams && (
            <Button className="mt-3 min-h-11 self-start" onClick={() => showAll(true)}>
              {m.deposit_more()}
            </Button>
          )}
        </>
      )}
    </PartCard>
  );
}

function ExamRow({ child, exam }: { child: string; exam: StudentExam }) {
  const { id, title, subjectName, state, opensAt, closesAt, mark } = exam;
  const { tone, label } = states[state];
  const time = (moment: string) => formatDateTime(new Date(moment), { timeZone: deviceZone() });
  return (
    <Link
      to="/my-children/$childId/exams/$examId"
      params={{ childId: child, examId: id }}
      className={rowClass}
    >
      <RowText
        title={title}
        about={
          state === "upcoming"
            ? m.exr_opens_line({ subject: subjectName, time: time(opensAt) })
            : m.exr_closes_line({ subject: subjectName, time: time(closesAt) })
        }
        badge={<Badge tone={tone}>{mark === undefined ? label() : m.exm_mark_of({ mark })}</Badge>}
      />
    </Link>
  );
}
