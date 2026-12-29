import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";

import type { Repositories } from "~/api/repositories";
import { RepositoriesProvider } from "~/providers/repositories";

import { TimelinePage } from "./timeline-page";

const classes = () =>
  Promise.reject(
    new ApiError(403, "Refused", undefined, "https://cendekia.app/problems/history-denied"),
  );

it("tells a teacher without a class whom the page is for", async () => {
  render(
    <RepositoriesProvider repositories={{ search: { classes } } as unknown as Repositories}>
      <QueryClientProvider client={new QueryClient()}>
        <TimelinePage unit="unit" />
      </QueryClientProvider>
    </RepositoriesProvider>,
  );
  expect(await screen.findByText(m.search_timeline_closed())).toBeVisible();
  expect(screen.getByRole("heading", { level: 1, name: m.search_timeline() })).toBeVisible();
});
