import { createFileRoute } from "@tanstack/react-router";

import { EvaluationPage } from "~/features/quality";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/quality/self-eval";
function SelfEvaluationRoute() {
  const can = {
    edit: useCanWrite(path, "quality.evaluation.update"),
    finish: useCanWrite(path, "quality.evaluation.finish"),
  };
  return <EvaluationPage unit={useScopeUnit()} can={can} />;
}
export const Route = createFileRoute("/quality/self-eval")({ component: SelfEvaluationRoute });
