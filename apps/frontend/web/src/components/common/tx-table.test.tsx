import { render, screen } from "@testing-library/react";
import { domAnimation, LazyMotion } from "motion/react";
import { describe, expect, it } from "vitest";

import { TxTable, type TxItem } from "./tx-table";

const sampleRows: TxItem[] = [
  {
    id: "t1",
    at: "08:15",
    day: "Senin",
    title: "Setoran tabungan",
    detail: "Kelas 4A",
    kind: "deposit",
    amount: 50_000,
    by: "Wali Kelas",
  },
  {
    id: "t2",
    at: "09:30",
    day: "Senin",
    title: "Penarikan kas",
    detail: "Kegiatan pramuka",
    kind: "withdrawal",
    amount: -25_000,
    by: "Bendahara",
  },
];

describe("TxTable", () => {
  it("renders accessible table caption, column headers, and signed amounts", () => {
    render(
      <LazyMotion features={domAnimation} strict>
        <TxTable rows={sampleRows} showDay caption="Mutasi tabungan siswa" />
      </LazyMotion>,
    );

    expect(screen.getByRole("table", { name: "Mutasi tabungan siswa" })).toBeInTheDocument();
    expect(screen.getByText("Setoran tabungan")).toBeInTheDocument();
    expect(screen.getByText("Penarikan kas")).toBeInTheDocument();
    expect(screen.getAllByText("Senin")).toHaveLength(2);
    expect(screen.getByText("+Rp50.000")).toBeInTheDocument();
    expect(screen.getByText("-Rp25.000")).toBeInTheDocument();
  });
});
