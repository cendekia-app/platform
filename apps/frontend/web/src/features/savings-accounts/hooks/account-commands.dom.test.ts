import { http, HttpResponse } from "msw";
import { expect, it } from "vitest";

import { server } from "../../../../mocks/server";
import { accountCommands } from "./account-commands";

it("asks for a PDF when it prints a passbook or a class's cards, as the server requires", async () => {
  const asked: (string | null)[] = [];
  const pdf = ({ request }: { request: Request }) => {
    asked.push(request.headers.get("Accept"));
    return new HttpResponse("%PDF-", { headers: { "Content-Type": "application/pdf" } });
  };
  server.use(
    http.get("*/savings/accounts/a/passbook", pdf),
    http.get("*/savings/card-sheets", pdf),
    http.get("*/savings/cards/sheet", pdf),
  );
  await accountCommands.passbook("a", "2026-12-01", "2026-12-24", "u");
  await accountCommands.sheet("4a", "u");
  expect(asked).toEqual(["application/pdf", "application/pdf"]);
});
