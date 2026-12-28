import { ApiError } from "@cendekia/api-client";
import type { Export } from "@cendekia/api-client/importer";
import { m } from "@cendekia/i18n/messages";
import { Toaster } from "@cendekia/ui/components/toaster";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { describe, expect, it, vi } from "vitest";

import { ProofCancelled, ProofProvider, type WithProof } from "~/providers/identity-proof";

import { server } from "../../../../mocks/server";
import { SchoolCopyPage } from "./school-copy-page";

const copy = (over: Partial<Export>): Export => ({
  id: "019b0000-0000-7000-8000-000000000001",
  source: "importer.school_copy",
  format: "zip",
  status: "succeeded",
  createdAt: "2026-12-24T03:00:00Z",
  ...over,
});

function open(items: Export[], proof?: WithProof) {
  const sent: unknown[] = [];
  server.use(
    http.get("*/api/v1/importer/exports", () => HttpResponse.json({ items })),
    http.post("*/api/v1/importer/exports", async ({ request }) => {
      sent.push(await request.json());
      return HttpResponse.json(copy({ status: "queued" }), { status: 202 });
    }),
  );
  const page = <SchoolCopyPage unit="unit-1" />;
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      {proof ? <ProofProvider value={proof}>{page}</ProofProvider> : page}
      <Toaster />
    </QueryClientProvider>,
  );
  return sent;
}
const make = () => screen.getAllByRole("button", { name: m.copy_make() })[0]!;

describe("SchoolCopyPage", () => {
  it("asks for an archive and says it is being made", async () => {
    const sent = open([]);
    expect(await screen.findByText(m.copy_none())).toBeVisible();
    fireEvent.click(make());
    expect(await screen.findByText(m.copy_started())).toBeVisible();
    expect(sent).toEqual([
      { source: "importer.school_copy", format: "zip", csvDelimiter: "semicolon" },
    ]);
  });

  it("shows only the school's own copies, each with what can be done", async () => {
    open([
      copy({ rowCount: 1250, expiresAt: "2026-12-25T03:00:00Z" }),
      copy({ id: "2", status: "failed", errorCode: "books-mismatch" }),
      copy({ id: "3", status: "expired" }),
      copy({ id: "4", source: "people.students", status: "running" }),
    ]);
    expect(await screen.findByText(m.copy_ready())).toBeVisible();
    expect(screen.getByText(m.copy_rows({ count: "1.250" }))).toBeVisible();
    expect(screen.getByText(m.copy_mismatch())).toBeVisible();
    expect(screen.getByText(m.copy_expired())).toBeVisible();
    expect(screen.getAllByRole("listitem").filter((row) => row.closest(".divide-y"))).toHaveLength(
      3,
    );
    expect(screen.getAllByRole("button", { name: m.copy_download() })).toHaveLength(1);
    expect(make()).toBeEnabled();
  });

  it("does not start a second copy while one is being made", async () => {
    open([copy({ status: "running" })]);
    expect(await screen.findByText(m.copy_making())).toBeVisible();
    expect(make()).toBeDisabled();
  });

  it("stays quiet when the person closes the identity question, and explains a refusal", async () => {
    const answer = vi.fn<() => Promise<never>>().mockRejectedValueOnce(new ProofCancelled());
    const sent = open([], () => answer());
    await screen.findByText(m.copy_none());
    fireEvent.click(make());
    await waitFor(() => expect(answer).toHaveBeenCalledOnce());
    await waitFor(() => expect(make()).toBeEnabled());
    expect(screen.queryByRole("alert")).toBeNull();
    expect(sent).toEqual([]);
    answer.mockRejectedValueOnce(new ApiError(403, "Pastikan dulu bahwa ini Anda"));
    fireEvent.click(make());
    expect(await screen.findByRole("alert")).toHaveTextContent("Pastikan dulu bahwa ini Anda");
  });
});
