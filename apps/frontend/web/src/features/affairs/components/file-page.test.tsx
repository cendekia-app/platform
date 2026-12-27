import type { CounsellingFile } from "@cendekia/api-client/affairs";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { expect, it, vi } from "vitest";

import { server } from "../../../../mocks/server";
import { FilePage } from "./file-page";

const file: CounsellingFile = {
  pupil: { id: "019b0000-0000-7000-8000-000000000001", name: "Bima Contoh", nis: "1" },
  notes: [
    {
      id: "019b0000-0000-7000-8000-000000000002",
      heldOn: "2027-02-09",
      field: "personal",
      note: "Cerita pribadi",
      followUp: "",
      mine: true,
      version: 1,
    },
  ],
} as CounsellingFile;

it("takes the notes off the screen once the reader is refused", async () => {
  const url = "*/api/v1/affairs/counselling/notes/:note";
  server.use(http.get(url, () => HttpResponse.json(file)));
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <FilePage unit="unit-1" note={file.notes[0]!.id} canWrite onBack={vi.fn<() => void>()} />
    </QueryClientProvider>,
  );
  expect(await screen.findByText("Cerita pribadi")).toBeVisible();

  const title = "Hanya guru BK yang bisa membuka catatan konseling";
  server.use(
    http.get(url, () =>
      HttpResponse.json(
        { type: "https://cendekia.app/problems/affairs-counsellors-only", status: 403, title },
        { status: 403, headers: { "Content-Type": "application/problem+json" } },
      ),
    ),
  );
  void client.invalidateQueries();
  expect(await screen.findByText(title)).toBeVisible();
  await waitFor(() => expect(screen.queryByText("Cerita pribadi")).toBeNull());
  expect(screen.queryByText("Bima Contoh")).toBeNull();
});
