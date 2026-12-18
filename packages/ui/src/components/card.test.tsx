import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import {
  Card,
  CardBody,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
  Tray,
} from "./card";

const exportAction = <button type="button">Ekspor</button>;
const todayAside = <span>Hari ini</span>;

describe("Card", () => {
  it("orders CardHeader on top, CardBody in the sheet, and CardFooter at the bottom", () => {
    const { container } = render(
      <Card>
        <CardFooter actions>
          <button type="button">Simpan</button>
        </CardFooter>
        <CardBody>Isi utama</CardBody>
        <CardHeader
          title="Setoran tabungan"
          description="BK-0044 · 22 setoran"
          actions={exportAction}
        />
      </Card>,
    );

    const card = container.querySelector('[data-slot="card"]');
    expect(card?.children[0]).toHaveAttribute("data-slot", "card-header");
    expect(card?.children[1]).toHaveAttribute("data-slot", "card-sheet");
    expect(card?.children[2]).toHaveAttribute("data-slot", "card-footer");
    expect(screen.getByRole("heading", { name: "Setoran tabungan" })).toBeInTheDocument();
    expect(screen.getByText("BK-0044")).toBeInTheDocument();
    expect(screen.getByText("22 setoran")).toBeInTheDocument();
    expect(card?.querySelector('[data-slot="card-header"] svg')).toBeInTheDocument();
  });

  it("omits the icon tile when icon={false}", () => {
    const { container } = render(
      <Card>
        <CardHeader icon={false} title="Catatan" />
      </Card>,
    );
    expect(container.querySelector('[data-slot="card-header"] svg')).toBeNull();
  });

  it("keeps backwards compatibility with CardHeader children, CardTitle, CardDescription, and CardContent", () => {
    render(
      <Card>
        <CardHeader>
          <CardTitle>Judul lama</CardTitle>
          <CardDescription>Penjelasan singkat</CardDescription>
        </CardHeader>
        <CardContent>Konten lama</CardContent>
      </Card>,
    );

    expect(screen.getByText("Judul lama")).toBeInTheDocument();
    expect(screen.getByText("Penjelasan singkat")).toBeInTheDocument();
    expect(screen.getByText("Konten lama")).toBeInTheDocument();
  });

  it("renders Tray as a Card with a titled header", () => {
    render(
      <Tray label="Ringkasan kas" aside={todayAside}>
        <CardBody>Detail kas</CardBody>
      </Tray>,
    );
    expect(screen.getByRole("heading", { name: "Ringkasan kas" })).toBeInTheDocument();
    expect(screen.getByText("Hari ini")).toBeInTheDocument();
    expect(screen.getByText("Detail kas")).toBeInTheDocument();
  });
});
