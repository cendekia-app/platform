import { m } from "@cendekia/i18n/messages";
import { Notice } from "@cendekia/ui/components/notice";
import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { AiSuggestion } from "./ai-suggestion";

describe("Notice", () => {
  it("shows a warning's sentence and announces it", () => {
    render(
      <Notice tone="warning" title="Data belum lengkap">
        Dua murid tanpa NISN.
      </Notice>,
    );
    expect(screen.getByRole("alert")).toHaveTextContent("Data belum lengkap Dua murid tanpa NISN.");
  });

  it("keeps an info notice to one line and moves its explanation behind a button", () => {
    render(<Notice title="Data contoh">Angka ini bukan data sekolah Anda.</Notice>);
    expect(screen.getByRole("status")).toHaveTextContent("Data contoh");
    expect(screen.queryByText("Angka ini bukan data sekolah Anda.")).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: m.notice_explain() })).toBeInTheDocument();
  });
});

describe("AiSuggestion", () => {
  const props = {
    title: "Kelompokkan kelas",
    basis: "Membaca 120 nilai",
    body: "Bagi menjadi tiga kelompok.",
  };

  it("applies only when a person chooses to, then stays as a one-line record", () => {
    const onAccept = vi.fn<() => void>();
    render(
      <AiSuggestion
        {...props}
        acceptLabel="Terapkan"
        onAccept={onAccept}
        onDismiss={vi.fn<() => void>()}
      />,
    );
    expect(screen.getByText(m.ai_suggestion_note())).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Terapkan" }));
    expect(onAccept).toHaveBeenCalledOnce();
    expect(screen.getByText(m.ai_suggestion_applied())).toBeInTheDocument();
    expect(screen.queryByText(props.body)).not.toBeInTheDocument();
  });

  it("disappears when dismissed", () => {
    const onDismiss = vi.fn<() => void>();
    const { container } = render(
      <AiSuggestion
        {...props}
        acceptLabel="Terapkan"
        onAccept={vi.fn<() => void>()}
        onDismiss={onDismiss}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: m.ai_suggestion_dismiss() }));
    expect(onDismiss).toHaveBeenCalledOnce();
    expect(container).toBeEmptyDOMElement();
  });
});
