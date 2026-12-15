import { act, fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Tabs, TabsContent, TabsList, TabsTrigger } from "./tabs";

function StudentTabs({ activationMode }: { activationMode?: "automatic" | "manual" }) {
  return (
    <Tabs defaultValue="profil" activationMode={activationMode}>
      <TabsList aria-label="Bagian siswa">
        <TabsTrigger value="profil">Profil</TabsTrigger>
        <TabsTrigger value="tagihan" disabled>
          Tagihan
        </TabsTrigger>
        <TabsTrigger value="dokumen">Dokumen</TabsTrigger>
        <TabsTrigger value="catatan">Catatan</TabsTrigger>
      </TabsList>
      <TabsContent value="profil">Data diri</TabsContent>
      <TabsContent value="dokumen">Berkas</TabsContent>
      <TabsContent value="catatan">Catatan wali kelas</TabsContent>
    </Tabs>
  );
}

const tab = (name: string) => screen.getByRole("tab", { name });

/** Presses a key on the focused tab; Radix moves roving focus on the next task. */
async function press(key: string) {
  fireEvent.keyDown(document.activeElement as HTMLElement, { key });
  await act(() => new Promise((resolve) => setTimeout(resolve, 0)));
}

describe("Tabs", () => {
  it("names the list, marks the selected tab and labels its panel", () => {
    render(<StudentTabs />);
    expect(screen.getByRole("tablist", { name: "Bagian siswa" })).toBeInTheDocument();
    expect(tab("Profil")).toHaveAttribute("aria-selected", "true");
    expect(screen.getByRole("tabpanel", { name: "Profil" })).toHaveTextContent("Data diri");
  });

  it("sends Tab focus to the selected tab, not to every tab, and lets the panel take focus", () => {
    render(<StudentTabs />);
    act(() => screen.getByRole("tablist").focus());
    expect(tab("Profil")).toHaveFocus();
    expect(tab("Dokumen")).toHaveAttribute("tabindex", "-1");
    expect(screen.getByRole("tabpanel")).toHaveAttribute("tabindex", "0");
  });

  it("moves with the arrow keys, skips a disabled tab and selects on focus", async () => {
    render(<StudentTabs />);
    act(() => tab("Profil").focus());
    await press("ArrowRight");
    expect(tab("Dokumen")).toHaveFocus();
    expect(tab("Dokumen")).toHaveAttribute("aria-selected", "true");
    expect(screen.getByRole("tabpanel", { name: "Dokumen" })).toHaveTextContent("Berkas");
    await press("ArrowLeft");
    expect(tab("Profil")).toHaveFocus();
  });

  it("jumps to the first and last tab with Home and End, wrapping at the ends", async () => {
    render(<StudentTabs />);
    act(() => tab("Profil").focus());
    await press("End");
    expect(tab("Catatan")).toHaveFocus();
    await press("ArrowRight");
    expect(tab("Profil")).toHaveFocus();
    await press("Home");
    expect(tab("Profil")).toHaveFocus();
  });

  it("selects with Enter or Space in manual mode", async () => {
    render(<StudentTabs activationMode="manual" />);
    act(() => tab("Profil").focus());
    await press("ArrowRight");
    expect(tab("Dokumen")).toHaveFocus();
    expect(tab("Dokumen")).toHaveAttribute("aria-selected", "false");
    await press("Enter");
    expect(tab("Dokumen")).toHaveAttribute("aria-selected", "true");
    await press("ArrowRight");
    await press(" ");
    expect(tab("Catatan")).toHaveAttribute("aria-selected", "true");
  });

  it("exposes a disabled tab as disabled", () => {
    render(<StudentTabs />);
    expect(tab("Tagihan")).toBeDisabled();
  });

  it("lays out and moves vertically when the orientation is vertical", async () => {
    render(
      <Tabs defaultValue="umum" orientation="vertical">
        <TabsList aria-label="Pengaturan">
          <TabsTrigger value="umum">Umum</TabsTrigger>
          <TabsTrigger value="keuangan">Keuangan</TabsTrigger>
        </TabsList>
        <TabsContent value="umum">Nama sekolah</TabsContent>
        <TabsContent value="keuangan">Rekening</TabsContent>
      </Tabs>,
    );
    const list = screen.getByRole("tablist", { name: "Pengaturan" });
    expect(list).toHaveAttribute("aria-orientation", "vertical");
    expect(list).toHaveClass("data-[orientation=vertical]:flex-col");
    act(() => tab("Umum").focus());
    await press("ArrowDown");
    expect(tab("Keuangan")).toHaveFocus();
    expect(screen.getByRole("tabpanel", { name: "Keuangan" })).toHaveTextContent("Rekening");
  });
});
