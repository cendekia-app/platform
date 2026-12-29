import { m } from "@cendekia/i18n/messages";
import { createFileRoute, useNavigate } from "@tanstack/react-router";

import { NotFoundScreen } from "~/components/states/not-found-screen";
import { PickUnit } from "~/components/states/pick-unit";
import { QuestionPage } from "~/features/help";

import { useHelpAccess } from "./-help-access";

function QuestionRoute() {
  const { questionId } = Route.useParams();
  const { unit, canRead, roles: _roles, ...access } = useHelpAccess();
  const navigate = useNavigate();
  if (!unit) return <PickUnit title={m.help_title()} />;
  if (!canRead) return <NotFoundScreen />;
  return (
    <QuestionPage
      key={`${unit} ${questionId}`}
      unit={unit}
      id={questionId}
      {...access}
      onList={() => void navigate({ to: "/help", search: true })}
    />
  );
}
export const Route = createFileRoute("/help_/questions/$questionId")({ component: QuestionRoute });
