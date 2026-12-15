import { createFileRoute, notFound } from "@tanstack/react-router";

import { isListedPath, UpcomingPage } from "~/features/shell";

// Every page the menu lists opens, built or not; an address it does not list is not found (spec 0031 FR-006).
export const Route = createFileRoute("/$")({
  beforeLoad: ({ location }) => {
    if (!isListedPath(location.pathname)) throw notFound();
  },
  component: UpcomingPage,
});
