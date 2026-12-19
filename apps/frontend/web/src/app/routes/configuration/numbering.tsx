import { createFileRoute } from "@tanstack/react-router";

import { NumberingPage } from "~/features/settings";

export const Route = createFileRoute("/configuration/numbering")({ component: NumberingPage });
