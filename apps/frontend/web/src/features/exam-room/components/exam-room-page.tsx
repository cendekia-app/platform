import type { StudentExam, StudentExams } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { studentExamsQuery } from "~/api/student-exams";
import { filesOf, QuestionFiles } from "~/components/questions/files";
import { type ExamDraft, readExamDraft } from "~/lib/exam-drafts";

import { openFile, type OpenRoom } from "../hooks/room-api";
import { BackToPortal } from "./back-to-portal";
import { ExamDoor } from "./exam-door";
import { ExamFrame } from "./exam-frame";
import { ExamRoom } from "./exam-room";

/** One exam on screen for the student who takes it: the door, the room, and what is left afterwards. */
export function ExamRoomPage({ child, id }: { child: string; id: string }) {
  const client = useQueryClient();
  const { queryKey } = studentExamsQuery(child);
  const query = useQuery(studentExamsQuery(child));
  const [room, open] = useState<OpenRoom & { draft: ExamDraft }>();
  const exam = query.data?.items.find((one) => one.id === id);
  // Extra time opens a finished exam again, and then the server knows better what was answered.
  if (room && exam && exam.state !== "running") open(undefined);
  async function replace(next: StudentExam) {
    await client.cancelQueries({ queryKey });
    client.setQueryData<StudentExams>(queryKey, (now) => ({
      items: (now?.items ?? []).map((one) => (one.id === next.id ? next : one)),
    }));
  }
  if (exam && room && exam.state === "running")
    return (
      <QuestionFiles
        scope={id}
        load={(file) => openFile(child, id, file)}
        ahead={filesOf(room.questions)}
      >
        <ExamRoom
          child={child}
          exam={exam}
          questions={room.questions}
          trace={room.trace}
          draft={room.draft}
          deadline={query.dataUpdatedAt + exam.secondsLeft * 1000}
          onLook={() => void query.refetch()}
          onFinished={(next) => void replace(next)}
        />
      </QuestionFiles>
    );
  return (
    <ExamFrame>
      <BackToPortal child={child} />
      {exam ? (
        <ExamDoor
          child={child}
          exam={exam}
          onStarted={async (next) => {
            const draft = await readExamDraft(child, id);
            await replace(next.exam);
            open({ ...next, draft });
          }}
        />
      ) : query.isError ? (
        <ErrorState title={errorMessage(query.error)} onRetry={() => void query.refetch()} />
      ) : query.isPending ? (
        <Skeleton className="h-48 rounded-xl" />
      ) : (
        <Card>
          <EmptyState title={m.exr_gone()} />
        </Card>
      )}
    </ExamFrame>
  );
}
