import { createFileRoute } from "@tanstack/react-router";

import { CalendarRoute } from "../-calendar";

export const Route = createFileRoute("/institution/school-calendar")({ component: CalendarRoute });
