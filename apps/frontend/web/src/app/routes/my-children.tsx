import { createFileRoute } from "@tanstack/react-router";

import { ChildrenPage } from "~/features/family-portal";
import { ChildBillsCard } from "~/features/fees";

export const Route = createFileRoute("/my-children")({
  component: () => <ChildrenPage bills={ChildBillsCard} />,
});
