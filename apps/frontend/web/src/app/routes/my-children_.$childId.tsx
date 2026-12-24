import { createFileRoute } from "@tanstack/react-router";

import { ChildrenPage } from "~/features/family-portal";

function ChildRoute() {
  return <ChildrenPage childId={Route.useParams().childId} />;
}

export const Route = createFileRoute("/my-children_/$childId")({ component: ChildRoute });
