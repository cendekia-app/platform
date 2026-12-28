import { DataList, NameCell } from "@cendekia/ui/components/data-list";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import { Cell } from "@cendekia/ui/components/table";
import { fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";

import { Board, type BoardCard } from "./board";
import {
  CrudPage,
  RULES,
  type CrudConfig,
  type CrudEntity,
  type CrudField,
  type CrudLogEntry,
  type CrudStore,
} from "./crud-page";
import { KpiStrip } from "./kpi-strip";
import { ListCard } from "./list-card";
import { RecordSheet } from "./record-sheet";
import { RowsCard } from "./rows-card";
import { OptionRow, SettingsSplit } from "./settings-split";
import { TxTable, type TxKind } from "./tx-table";

function SplitFixture() {
  const [section, setSection] = useState<"umum" | "aturan">("umum");
  return (
    <SettingsSplit
      label="Bagian pengaturan"
      value={section}
      onChange={setSection}
      sections={[
        { key: "umum", label: "Umum", icon: <span>U</span>, sub: "2 opsi", group: "Dasar" },
        { key: "aturan", label: "Aturan", icon: <span>A</span>, group: "Dasar" },
      ]}
    >
      <ul>
        <OptionRow label={section === "umum" ? "Nama sekolah" : "Batas serah"} value="14.00" />
      </ul>
    </SettingsSplit>
  );
}

describe("KpiStrip & FigureStrip", () => {
  it("renders KPI cards with aligned tick meters", () => {
    render(
      <KpiStrip
        items={[
          {
            label: "Saldo tabungan",
            value: "Rp 2.750.000",
            meter: 80,
            meterLabel: ["Tercapai", "80%"],
          },
          {
            label: "Murid aktif",
            value: "120",
            meter: 92,
            meterLabel: ["Aktif", "92%"],
          },
        ]}
      />,
    );
    expect(screen.getByText("Saldo tabungan")).toBeInTheDocument();
    expect(screen.getByText("Rp 2.750.000")).toBeInTheDocument();
    expect(screen.getByText("92%")).toBeInTheDocument();
  });

  it("renders FigureStrip cards with delta pills, progress, and footer band", () => {
    render(
      <FigureStrip
        items={[
          {
            label: "Setoran bulan ini",
            value: "Rp 18,4 jt",
            delta: 4.2,
            meter: 74,
          },
          {
            label: "Menunggu serah terima",
            value: "3",
            of: "kelas",
            warn: true,
            foot: "Batas 14.00",
          },
        ]}
      />,
    );
    expect(screen.getByText("Setoran bulan ini")).toBeInTheDocument();
    expect(screen.getByText("dibanding periode lalu")).toBeInTheDocument();
    expect(screen.getByText("Batas 14.00")).toBeInTheDocument();
  });
});

describe("ListCard, RowsCard, TxTable & DataList", () => {
  it("filters ListCard rows by search and tab", () => {
    const items = [
      { id: "1", name: "Kelas 4A", status: "selesai" },
      { id: "2", name: "Kelas 4B", status: "menunggu" },
    ];
    render(
      <ListCard
        title="Daftar kelas"
        rows={items}
        text={(r) => r.name}
        columns={[{ label: "Kelas" }, { label: "Status" }]}
        filters={[
          { label: "Semua", test: () => true },
          { label: "Menunggu", test: (r) => r.status === "menunggu" },
        ]}
        row={(r) => (
          <tr key={r.id}>
            <Cell>{r.name}</Cell>
            <Cell>{r.status}</Cell>
          </tr>
        )}
      />,
    );
    expect(screen.getByText("Kelas 4A")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("tab", { name: /Menunggu/ }));
    expect(screen.queryByText("Kelas 4A")).not.toBeInTheDocument();
    expect(screen.getByText("Kelas 4B")).toBeInTheDocument();
  });

  it("renders RowsCard items and triggers callbacks", () => {
    const onAll = vi.fn<() => void>();
    const onRow = vi.fn<() => void>();
    render(
      <RowsCard
        title="Serah terima"
        onAll={onAll}
        rows={[
          {
            lead: "4A",
            eyebrow: "10.15",
            title: "Setoran Kelas 4A",
            meta: "22 setoran",
            value: "Rp 1.200.000",
            onClick: onRow,
          },
        ]}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Semua" }));
    expect(onAll).toHaveBeenCalledOnce();
    fireEvent.click(screen.getByRole("button", { name: /Setoran Kelas 4A/ }));
    expect(onRow).toHaveBeenCalledOnce();
  });

  it("renders TxTable with signed rupiah and illustrated actor avatars", () => {
    const depositKind: TxKind = "deposit";
    const withdrawalKind: TxKind = "withdrawal";
    render(
      <TxTable
        showDay
        rows={[
          {
            id: "tx-1",
            day: "Senin",
            at: "10.15",
            title: "Setoran Kelas 4A",
            detail: "BK-0044 · 22 setoran",
            kind: depositKind,
            by: "Sri Rahayu",
            amount: 1_200_000,
          },
          {
            id: "tx-2",
            day: "Senin",
            at: "11.00",
            title: "Penarikan tabungan",
            detail: "ST-0191",
            kind: withdrawalKind,
            by: "Budi Santoso",
            amount: -250_000,
          },
        ]}
      />,
    );
    expect(screen.getByText("+Rp 1.200.000")).toBeInTheDocument();
    expect(screen.getByText("-Rp 250.000")).toBeInTheDocument();
    expect(screen.getByText("BK-0044")).toBeInTheDocument();
  });

  it("renders DataList with NameCell and selection toggles", () => {
    const onSelect = vi.fn<(next: Set<string>) => void>();
    render(
      <DataList
        columns={[
          { label: "Murid", main: true },
          { label: "Saldo", align: "right", strong: true },
        ]}
        rows={[
          {
            key: "s-1",
            cells: [<NameCell key="n" name="Aisyah Putri" tags={["4A"]} />, "Rp 450.000"],
          },
        ]}
        selected={new Set()}
        onSelect={onSelect}
      />,
    );
    expect(screen.getByText("Aisyah Putri", { selector: ".truncate" })).toBeInTheDocument();
    fireEvent.click(screen.getByRole("checkbox", { name: "Pilih baris" }));
    expect(onSelect).toHaveBeenCalledWith(new Set(["s-1"]));
  });
});

describe("Board, SettingsSplit, RecordSheet & CrudPage", () => {
  it("opens a Board card sheet and moves it to the next column", () => {
    const onMove = vi.fn<(id: string, from: number, to: number) => void>();
    const card: BoardCard = { id: "c-1", title: "Serah terima 4A", sub: "ST-001 · 10.15" };
    render(
      <Board
        onMove={onMove}
        columns={[
          { title: "Menunggu", cards: [card] },
          { title: "Selesai", cards: [] },
        ]}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: /Serah terima 4A/ }));
    fireEvent.click(screen.getByRole("button", { name: /Pindah ke Selesai/ }));
    expect(onMove).toHaveBeenCalledWith("c-1", 0, 1);
  });

  it("switches SettingsSplit sections and renders OptionRow", () => {
    render(<SplitFixture />);
    expect(screen.getByText("Nama sekolah")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Aturan" }));
    expect(screen.getByText("Batas serah")).toBeInTheDocument();
  });

  it("validates required fields in RecordSheet", () => {
    const onSave = vi.fn<(values: Record<string, string>) => void>();
    render(
      <RecordSheet
        open
        creating
        onOpenChange={() => {}}
        title="Murid baru"
        fields={[
          {
            id: "name",
            label: "Nama lengkap",
            value: "",
            group: "Identitas",
            edit: { kind: "text", required: true },
          },
        ]}
        onSave={onSave}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Simpan" }));
    expect(screen.getByText("Nama lengkap wajib diisi.")).toBeInTheDocument();
    expect(onSave).not.toHaveBeenCalled();
  });

  it("renders CrudPage and validates RULES helpers", () => {
    type Student = CrudEntity & { name: string; nisn: string };
    const logEntry: CrudLogEntry = { who: "Sri Rahayu", what: "Dibuat", at: "10.00" };
    const store: CrudStore<Student> = {
      key: "test-students",
      rows: [{ id: "1", name: "Raka Pratama", nisn: "0012345678" }],
      log: () => [logEntry],
    };
    const fields: CrudField<Student>[] = [
      { key: "name", label: "Nama", group: "Identitas", required: true },
      {
        key: "nisn",
        label: "NISN",
        group: "Identitas",
        column: { width: "w-32" },
        validate: RULES.digits(10, "NISN"),
      },
    ];
    const config: CrudConfig<Student> = {
      title: "Murid",
      noun: "murid",
      store,
      fields,
      blank: () => ({ name: "", nisn: "" }),
      name: (r) => r.name,
      consequence: "Data murid akan dihapus.",
    };
    render(<CrudPage config={config} />);
    expect(screen.getByRole("heading", { name: "Murid" })).toBeInTheDocument();
    expect(screen.getByText("Raka Pratama")).toBeInTheDocument();
    expect(RULES.digits(10, "NISN")("123")).toBe("NISN terdiri dari 10 angka.");
    expect(RULES.phone("12345")).toBe("Nomor HP diawali 08 atau +628.");
    expect(RULES.email("bukan-email")).toBe("Alamat email belum benar.");
    expect(RULES.positive("0")).toBe("Isi angka lebih dari 0.");
  });
});
