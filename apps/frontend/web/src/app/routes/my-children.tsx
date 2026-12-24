import { createFileRoute } from "@tanstack/react-router";

import { ChildrenPage } from "~/features/family-portal";

export const Route = createFileRoute("/my-children")({ component: () => <ChildrenPage /> });
