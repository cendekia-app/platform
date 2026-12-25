import type { FormCatalogue, Intake } from "@cendekia/api-client/admission";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import { admissionApi } from "../hooks/admission-api";
import { PrintEmptyForm } from "./print-form";

vi.mock("../hooks/admission-api");
vi.mock("~/hooks/use-letterhead", () => ({
  useLetterhead: () => ({ data: { name: "Contoh School", number: "", address: "" } }),
}));

const wave: Intake = {
  id: "w",
  name: "Intake 1",
  schoolYearId: "y",
  schoolYearName: "2027/2028",
  gradeLevelId: "g",
  gradeLevelName: "Year 7",
  opensOn: "2027-01-10",
  endsOn: "2027-02-10",
  seats: 10,
  freeSeats: 10,
  ownPupils: false,
  order: "registered",
  documents: ["passport"],
  language: "en",
  form: {
    asks: [{ part: "health", field: "allergy", later: true }],
    questions: [{ kind: "choice", label: "Programme", choices: ["Cambridge", "IB"] }],
    ownPapers: [],
    statements: [{ title: "School rules", text: "We follow the rules." }],
  },
  status: "open",
  takesApplicants: true,
  waitingSelection: false,
  counts: {
    registered: 0,
    ready: 0,
    offered: 0,
    reserve: 0,
    accepted: 0,
    enrolled: 0,
    expired: 0,
    withdrawn: 0,
    declined: 0,
  },
  made: { you: false, at: "2027-01-01T00:00:00Z" },
  version: 1,
};
const catalogue = {
  parts: [
    {
      key: "health",
      label: "Kesehatan",
      labelEn: "Health",
      sensitive: true,
      needsAgreement: true,
      agreed: false,
      hidden: false,
      answers: [],
      fields: ["allergy", "needs"].map((key) => ({
        key,
        kind: "text" as const,
        label: key,
        labelEn: key === "allergy" ? "Allergies" : "Special needs",
        choices: [],
        min: 0,
        max: 500,
        later: false,
        required: false,
      })),
    },
  ],
} as unknown as FormCatalogue;

it("prints the empty form in the language of the wave, and leaves the screen in Indonesian", async () => {
  vi.mocked(admissionApi.catalogue).mockResolvedValue(catalogue);
  vi.stubGlobal("print", vi.fn<() => void>());
  render(
    <QueryClientProvider client={new QueryClient()}>
      <PrintEmptyForm unit="u" wave={wave} />
    </QueryClientProvider>,
  );
  const button = screen.getByRole("button", { name: "Cetak formulir kosong" });
  await vi.waitFor(() => expect(button).toBeEnabled());
  fireEvent.click(button);
  const sheet = document.querySelector(".doc-print")!;
  for (const words of [
    "Application form",
    "10 February 2027",
    "Cambridge",
    "Passport",
    "Allergies",
  ])
    expect(sheet.textContent).toContain(words);
  expect(sheet.textContent).toContain("I agree that the school keeps this health information");
  expect(sheet.textContent).toContain("We follow the rules.");
  expect(sheet.textContent).not.toContain("Special needs");
  expect(button).toHaveTextContent("Cetak formulir kosong");
});
