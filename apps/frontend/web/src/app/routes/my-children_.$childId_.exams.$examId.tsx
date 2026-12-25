import { createFileRoute } from "@tanstack/react-router";

import { ExamRoomPage } from "~/features/exam-room";

function ExamRoute() {
  const { childId, examId } = Route.useParams();
  return <ExamRoomPage key={`${childId} ${examId}`} child={childId} id={examId} />;
}

export const Route = createFileRoute("/my-children_/$childId_/exams/$examId")({
  component: ExamRoute,
});
