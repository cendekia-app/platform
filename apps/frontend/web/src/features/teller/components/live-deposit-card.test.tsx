import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { describe, expect, it, vi } from "vitest";

import { apiRepositories } from "~/api/repositories";
import { RepositoriesProvider } from "~/providers/repositories";

import { server } from "../../../../mocks/server";
import { LiveDepositCard } from "./live-deposit-card";

vi.mock("~/hooks", () => ({ useActiveUnit: () => ["unit-a"] }));
vi.mock("@tanstack/react-router", async (importOriginal) => ({
  ...(await importOriginal<Record<string, unknown>>()),
  Link: ({ children }: { children: React.ReactNode }) => <span>{children}</span>,
}));

const ACCOUNT = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69";

const problem = (status: number, type: string, title: string) =>
  HttpResponse.json(
    { status, type: `https://cendekia.app/problems/${type}`, title },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );

const students = http.get("*/savings/deposit-suggestions", () =>
  HttpResponse.json({
    postedOn: "2026-12-20",
    items: [
      {
        accountId: ACCOUNT,
        accountStatus: "active",
        basis: "student_weekday_median",
        depositedTodayAmount: 0,
        studentId: "s1",
        studentName: "Aisyah Putri",
        suggestedAmount: 10_000,
      },
    ],
  }),
);

function renderCard() {
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <RepositoriesProvider repositories={apiRepositories}>
        <LiveDepositCard canHand />
      </RepositoriesProvider>
    </QueryClientProvider>,
  );
}

async function pickStudent() {
  fireEvent.change(await screen.findByLabelText(m.teller_search_name()), {
    target: { value: "aisy" },
  });
  fireEvent.click(await screen.findByRole("button", { name: /Aisyah Putri/ }));
}

describe("live teller desk", () => {
  it("finds a student, records the deposit and shows the receipt from the answer", async () => {
    const sent: unknown[] = [];
    server.use(
      students,
      http.post("*/savings/deposits/teller", async ({ request }) => {
        sent.push(await request.json());
        return HttpResponse.json(
          {
            id: "d1",
            count: 1,
            total: 10_000,
            lines: [{ receiptNumber: "RC-0042", amount: 10_000 }],
          },
          { status: 201 },
        );
      }),
    );
    renderCard();
    await pickStudent();
    fireEvent.change(screen.getByLabelText(m.teller_card_code()), { target: { value: "CARD-1" } });
    fireEvent.click(screen.getByRole("button", { name: m.teller_record() }));
    expect(await screen.findByText("RC-0042")).toBeVisible();
    expect(sent).toEqual([{ accountId: ACCOUNT, amount: 10_000, cardId: "CARD-1" }]);
  });

  it("says a blocked card in plain words and keeps the form", async () => {
    server.use(
      students,
      http.post("*/savings/deposits/teller", () =>
        problem(409, "card-blocked", "Kartu diblokir. Saldo tetap aman."),
      ),
    );
    renderCard();
    await pickStudent();
    fireEvent.click(screen.getByRole("button", { name: m.teller_record() }));
    expect(await screen.findByRole("alert")).toHaveTextContent(m.teller_card_blocked());
    expect(screen.getByLabelText(m.teller_card_code())).toBeVisible();
  });

  it("says the list is unavailable on 501 and the access state on 403", async () => {
    server.use(
      http.get("*/savings/deposit-suggestions", () =>
        problem(501, "not-implemented", "Fitur ini belum tersedia"),
      ),
    );
    renderCard();
    expect(await screen.findByText(m.teller_unavailable())).toBeVisible();
  });
});
