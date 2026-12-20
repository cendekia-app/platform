import { createFileRoute } from "@tanstack/react-router";

import { InboxPage } from "~/features/shell";

export const Route = createFileRoute("/notifications")({ component: InboxPage });
