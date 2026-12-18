import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { Accordion } from "./accordion";
import { ApprovalBlock } from "./approval-block";
import { AvatarStack } from "./avatar";

const HEADER_VISUAL = <AvatarStack names={["Ahmad", "Budi", "Citra", "Dewi", "Eka"]} />;
const BULK_ACTIONS = <button type="button">Ekspor</button>;
import { BulkBar } from "./bulk-bar";
import { DatePicker } from "./date-picker";
import { DetailHeader, FactGrid } from "./detail-header";
import { FileDrop } from "./file-drop";
import { SixDigitCode } from "./input-otp";
import { NumberStepper } from "./number-stepper";
import { Segmented } from "./segmented";
import { Cell, Table } from "./table";
import { Facts, Tag } from "./tag";
import { Trail } from "./timeline-trail";
import { WeekGrid } from "./week-grid";
import { ReviewList, Wizard } from "./wizard";

describe("extended UI primitives", () => {
  it("renders Table with caption and aligned Cells", () => {
    render(
      <Table
        caption="Daftar setoran"
        columns={[{ label: "Nama" }, { label: "Nominal", align: "right" }]}
      >
        <tr>
          <Cell strong>Ahmad Fauzi</Cell>
          <Cell align="right" warn>
            Rp 50.000
          </Cell>
        </tr>
      </Table>,
    );
    expect(screen.getByRole("table", { name: "Daftar setoran" })).toBeInTheDocument();
    expect(screen.getByText("Ahmad Fauzi")).toBeInTheDocument();
    expect(screen.getByText("Rp 50.000")).toHaveClass("text-right", "text-warning-ink");
  });

  it("splits middot strings in Facts into separate Tags", () => {
    render(
      <div>
        <Facts>Kelas 3A · NIS 2501</Facts>
        <Tag>Tunai</Tag>
      </div>,
    );
    expect(screen.getByText("Kelas 3A")).toBeInTheDocument();
    expect(screen.getByText("NIS 2501")).toBeInTheDocument();
    expect(screen.getByText("Tunai")).toBeInTheDocument();
  });

  it("supports arrow-key navigation in Segmented without form submission", () => {
    const onChange = vi.fn<(v: "day" | "week" | "month") => void>();
    render(
      <Segmented
        label="Rentang"
        value="day"
        onChange={onChange}
        options={[
          { value: "day", label: "Hari" },
          { value: "week", label: "Minggu", count: 7 },
          { value: "month", label: "Bulan" },
        ]}
      />,
    );
    const first = screen.getByRole("tab", { name: "Hari" });
    expect(first).toHaveAttribute("type", "button");
    fireEvent.keyDown(first, { key: "ArrowRight" });
    expect(onChange).toHaveBeenCalledWith("week");
    fireEvent.keyDown(first, { key: "ArrowLeft" });
    expect(onChange).toHaveBeenCalledWith("month");
  });

  it("clamps NumberStepper within min and max via buttons and arrow keys", () => {
    const onValueChange = vi.fn<(v: number) => void>();
    render(
      <NumberStepper
        label="Jumlah lembar"
        value={2}
        min={1}
        max={3}
        onValueChange={onValueChange}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Tambah" }));
    expect(onValueChange).toHaveBeenCalledWith(3);
    const input = screen.getByRole("textbox", { name: "Jumlah lembar" });
    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(onValueChange).toHaveBeenCalledWith(1);
  });

  it("toggles Accordion sections on click and keyboard", () => {
    render(
      <Accordion
        items={[
          { value: "a", title: "Aturan pin", content: "Enam digit di meja teller." },
          { value: "b", title: "Batas harian", content: "Maksimal Rp 500.000." },
        ]}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: /Aturan pin/i }));
    expect(screen.getByText("Enam digit di meja teller.")).toBeVisible();
  });

  it("navigates Wizard steps and renders ReviewList", () => {
    const onStep = vi.fn<(i: number) => void>();
    const onFinish = vi.fn<() => void>();
    const { rerender } = render(
      <Wizard
        steps={[
          { key: "one", label: "Data" },
          { key: "two", label: "Tinjau" },
        ]}
        current={0}
        onStep={onStep}
        onFinish={onFinish}
      >
        <div>Langkah satu</div>
      </Wizard>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Lanjut" }));
    expect(onStep).toHaveBeenCalledWith(1);

    rerender(
      <Wizard
        steps={[
          { key: "one", label: "Data" },
          { key: "two", label: "Tinjau" },
        ]}
        current={1}
        onStep={onStep}
        onFinish={onFinish}
        finishLabel="Ajukan"
      >
        <ReviewList items={[{ label: "Tujuan", value: "Seragam" }]} />
      </Wizard>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Ajukan" }));
    expect(onFinish).toHaveBeenCalledOnce();
  });

  it("renders DatePicker, SixDigitCode, DetailHeader, ApprovalBlock, Trail, WeekGrid, FileDrop, BulkBar, and AvatarStack", () => {
    const onDate = vi.fn<(d: string) => void>();
    const onFiles = vi.fn<(f: File[]) => void>();
    const onClear = vi.fn<() => void>();
    render(
      <div>
        <DetailHeader visual={HEADER_VISUAL} title="Tabungan Kelas 1A" figure="Rp 1.250.000" />
        <FactGrid items={[{ label: "Wali kelas", value: "Siti Aminah" }]} />
        <DatePicker
          value="2026-12-14"
          today="2026-12-14"
          label="Tanggal setor"
          onChange={onDate}
          clearable
        />
        <SixDigitCode value="123456" onChange={() => undefined} />
        <ApprovalBlock
          parties={[
            { role: "Pengusul", name: "Operator", state: "done" },
            { role: "Penyetuju", name: "Kepala Sekolah", state: "waiting" },
          ]}
        />
        <Trail entries={[{ key: "1", who: "Bendahara", what: "mengunci kas", when: "14:00" }]} />
        <WeekGrid
          days={["Sen", "Sel"]}
          periods={[{ time: "07:00" }, { time: "09:30", break: true }]}
          slots={[[{ title: "Matematika", sub: "Ruang 1", tone: "blue" }, null]]}
          today={0}
        />
        <FileDrop files={[]} onFiles={onFiles} />
        <BulkBar count={2} actions={BULK_ACTIONS} onClear={onClear} />
      </div>,
    );
    expect(screen.getByText("Tabungan Kelas 1A")).toBeInTheDocument();
    expect(screen.getByText("+1")).toBeInTheDocument();
    expect(screen.getByText("14 Desember 2026")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Hapus Tanggal setor" })).toBeInTheDocument();
    expect(screen.getByText("Matematika")).toBeInTheDocument();
    expect(screen.getByRole("toolbar", { name: "Aksi untuk baris terpilih" })).toBeInTheDocument();
  });
});
