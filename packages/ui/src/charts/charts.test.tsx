import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { CompletionRows } from "./completion-rows";
import { DotColumns } from "./dot-columns";
import {
  CrossTab,
  HeroFigure,
  MeterList,
  RankTable,
  SparkTiles,
  StackRows,
  StageStrip,
  TopList,
} from "./figure-lists";
import { FunnelShape } from "./funnel-shape";
import { HighlightBars } from "./highlight-bars";
import { MiniBars } from "./mini-bars";
import { PocketPills } from "./pocket-pills";
import { SegmentBar } from "./segment-bar";
import { SegmentRows } from "./segment-rows";
import { Sparkline } from "./sparkline";
import { SplitMeter } from "./split-meter";
import { TickMeter } from "./tick-meter";

describe("extended chart primitives", () => {
  it("guards Sparkline against empty and single-point arrays", () => {
    const { container, rerender } = render(<Sparkline values={[]} />);
    expect(container.querySelector("svg")).toBeInTheDocument();
    expect(container.querySelector("path")).toBeNull();

    rerender(<Sparkline values={[42]} />);
    const paths = container.querySelectorAll("path");
    expect(paths.length).toBe(2);
    expect(paths[1]?.getAttribute("d")).not.toContain("NaN");
  });

  it("renders interactive FunnelShape, DotColumns, and HighlightBars", () => {
    render(
      <div>
        <FunnelShape
          stages={[
            { label: "Daftar", value: 100 },
            { label: "Verifikasi", value: 80 },
          ]}
        />
        <DotColumns
          data={[
            { label: "Sen", value: 50 },
            { label: "Sel", value: 80 },
          ]}
          unit={10}
          format={(v) => `${String(v)}rb`}
        />
        <HighlightBars
          data={[
            { label: "Jan", value: 20 },
            { label: "Feb", value: 40 },
          ]}
          active={1}
          format={(v) => String(v)}
          axis={{ ticks: [0, 25, 50], format: String }}
        />
      </div>,
    );
    fireEvent.focus(screen.getByRole("button", { name: /Daftar: 100/i }));
    expect(screen.getByText("100%")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Sen: 50rb" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Feb: 40" })).toBeInTheDocument();
  });

  it("renders meter, completion, segment, and figure-list components without NaN", () => {
    const { container } = render(
      <div>
        <CompletionRows rows={[{ label: "1A", done: 18, late: 2, total: 20 }]} />
        <SegmentBar segments={[{ key: "a", value: 3, className: "bg-primary" }]} />
        <SegmentRows
          rows={[{ label: "Kelas 1", parts: [{ name: "A", value: 24 }] }]}
          unit="murid"
        />
        <PocketPills
          items={[{ key: "wajib", value: 10, soft: "bg-primary-soft", solid: "bg-primary" }]}
        />
        <SplitMeter parts={[{ value: 0, className: "bg-primary" }]} max={0} />
        <TickMeter value={75} />
        <MiniBars values={[10, 20]} labels={["Sen", "Sel"]} placeholder="Rab" />
        <HeroFigure value="94%" unit="hadir" spark={[90, 94]} />
        <MeterList rows={[{ label: "Kas", value: 50, max: 100, target: 80 }]} format={String} />
        <RankTable rows={[{ label: "1A", value: 100, previous: 80 }]} format={String} />
        <StackRows
          rows={[{ label: "Matematika", parts: [10, 5] }]}
          series={[
            { name: "Tuntas", tone: "blue" },
            { name: "Belum", tone: "pale" },
          ]}
        />
        <StageStrip stages={[{ label: "Antrean", value: 4, warn: true }]} />
        <TopList items={[{ label: "Buku A", value: 12 }]} format={String} />
        <SparkTiles items={[{ label: "1A", value: 92, series: [88, 92] }]} format={String} />
        <CrossTab
          rows={["A", "B"]}
          cols={["Ya", "Tidak"]}
          cells={[
            [1, 2],
            [3, 4],
          ]}
          warn={[1, 0]}
        />
      </div>,
    );
    expect(container.innerHTML).not.toContain("NaN");
    expect(screen.getByText("100%")).toBeInTheDocument();
  });
});
