import { m } from "@cendekia/i18n/messages";
import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Person } from "./person";
import { StatusWord, toneOf } from "./status-word";
import { Steps } from "./steps";

describe("StatusWord", () => {
  it("takes its tone from the word, whatever its case, and keeps unknown words neutral", () => {
    expect(toneOf("Menunggu")).toBe("warning");
    expect(toneOf("LUNAS")).toBe("success");
    expect(toneOf("alpa")).toBe("danger");
    expect(toneOf("Dijadwalkan")).toBe("info");
    expect(toneOf("sesuatu")).toBe("neutral");
  });

  it("shows the word itself", () => {
    render(<StatusWord>Perlu cek</StatusWord>);
    expect(screen.getByText("Perlu cek")).toBeInTheDocument();
  });
});

describe("Person", () => {
  it("shows the name and the line under it", () => {
    render(<Person name="Siti Aminah" sub="Kelas 7A" />);
    expect(screen.getByText("Siti Aminah", { selector: ".font-medium" })).toBeInTheDocument();
    expect(screen.getByText("Kelas 7A")).toBeInTheDocument();
  });
});

describe("Steps", () => {
  const items = [
    { label: "Unggah", state: "done" as const },
    { label: "Periksa", state: "now" as const },
    { label: "Simpan", state: "next" as const },
  ];

  it.each(["auto", "vertical"] as const)(
    "marks the current step and names done ones (%s)",
    (orientation) => {
      render(<Steps items={items} orientation={orientation} />);
      const current = screen.getByRole("listitem", { current: "step" });
      expect(current).toHaveTextContent("Periksa");
      expect(screen.getByText(m.steps_done({ n: 1 }))).toBeInTheDocument();
      expect(screen.getByText("3")).toBeInTheDocument();
    },
  );
});
