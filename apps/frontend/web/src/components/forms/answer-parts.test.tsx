import { Sheet, SheetContent, SheetTitle } from "@cendekia/ui/components/sheet";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { useState } from "react";
import { expect, it, vi } from "vitest";

import type { AnswerPart } from "~/lib/biodata";

import { AnswerParts } from "./answer-parts";

const part = (key: string, sensitive: boolean, value: string): AnswerPart => ({
  key,
  label: key,
  labelEn: key,
  sensitive,
  fields: [{ key: "a", kind: "line", label: "Isi", labelEn: "A", choices: [], min: 0, max: 9 }],
  answers: value ? [{ key: "a", value }] : [],
});

function Record({ open }: { open: (part: AnswerPart) => Promise<AnswerPart> }) {
  const [shown, show] = useState(true);
  return (
    <QueryClientProvider client={new QueryClient()}>
      <Sheet open={shown} onOpenChange={show}>
        <SheetContent aria-describedby={undefined}>
          <SheetTitle>Formulir</SheetTitle>
          <AnswerParts
            parts={[part("Kesehatan", true, ""), part("Anak", false, "Bim")]}
            writes={() => false}
            open={open}
            save={async () => undefined}
            onSaved={() => undefined}
            explain={String}
          />
        </SheetContent>
      </Sheet>
    </QueryClientProvider>
  );
}

// A layer of Radix takes the key once its effects have run, right after the paint.
const escape = async () => {
  await act(() => new Promise((done) => setTimeout(done)));
  fireEvent.keyDown(document.activeElement ?? document, { key: "Escape" });
};

it("closes one part at a time and leaves the record behind it open", async () => {
  const open = vi.fn<(part: AnswerPart) => Promise<AnswerPart>>();
  open.mockResolvedValue(part("Kesehatan", true, "Asma"));
  render(<Record open={open} />);
  expect(screen.queryByText("Asma")).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Buka Kesehatan" }));
  expect(await screen.findByText("Asma")).toBeVisible();
  expect(open).toHaveBeenCalledOnce();
  await escape();
  await waitFor(() => expect(screen.queryByText("Asma")).toBeNull());
  fireEvent.click(screen.getByRole("button", { name: "Lihat Anak" }));
  expect(await screen.findByText("Bim")).toBeVisible();
  await escape();
  await waitFor(() => expect(screen.queryByText("Bim")).toBeNull());
  expect(screen.getByText("Formulir")).toBeVisible();
});
