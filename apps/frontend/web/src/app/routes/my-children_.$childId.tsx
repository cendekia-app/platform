import { createFileRoute } from "@tanstack/react-router";

import { ChildrenPage } from "~/features/family-portal";
import { ChildBillsCard } from "~/features/fees";

function ChildRoute() {
  return <ChildrenPage bills={ChildBillsCard} childId={Route.useParams().childId} />;
}

export const Route = createFileRoute("/my-children_/$childId")({ component: ChildRoute });
