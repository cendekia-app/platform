import type { ChildAttendance } from "@cendekia/api-client/attendance";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import type { ReactNode } from "react";
import { expect, it, vi } from "vitest";

import { myChildrenQuery } from "~/api/my-children";

import { childAttendanceQuery } from "../hooks/child-api";
import { ChildrenPage } from "./children-page";

vi.mock("./child-page", () => ({
  ChildPage: ({ child }: { child: { fullName: string } }) => <h1>{child.fullName}</h1>,
}));
vi.mock("@tanstack/react-router", () => ({
  Link: ({
    to,
    params,
    children,
  }: {
    to: string;
    params?: { childId: string };
    children: ReactNode;
  }) => <a href={to.replace("$childId", params?.childId ?? "")}>{children}</a>,
}));

const named = (id: string, fullName: string) => ({
  id,
  fullName,
  unitId: "u1",
  className: "4A",
  unitName: "SD Contoh",
  self: false,
});
const elder = named("c1", "Kakak Contoh");
const younger = named("c2", "Adik Contoh");

const open = (children: (typeof elder)[], childId?: string) => {
  const client = new QueryClient({ defaultOptions: { queries: { staleTime: Infinity } } });
  client.setQueryData(myChildrenQuery.queryKey, children);
  for (const item of children) {
    const absent = item.id === elder.id;
    const roll: ChildAttendance = {
      hadir: 0,
      sakit: 0,
      izin: 0,
      alpa: absent ? 1 : 0,
      late: 0,
      days: absent ? [{ day: "2027-01-04", status: "alpa", late: false }] : [],
      unexplained: absent ? ["2027-01-04"] : [],
    };
    client.setQueryData(childAttendanceQuery(item.id).queryKey, roll);
  }
  render(
    <QueryClientProvider client={client}>
      <ChildrenPage childId={childId} />
    </QueryClientProvider>,
  );
};

it("opens an only child without asking", () => {
  open([elder]);
  expect(screen.getByRole("heading", { name: "Kakak Contoh" })).toBeVisible();
  expect(screen.queryByRole("link")).toBeNull();
});

it("lets a guardian of two choose and come back", () => {
  open([elder, younger]);
  expect(screen.getByRole("link", { name: /Kakak Contoh/ })).toHaveTextContent("Tanpa keterangan");
  expect(screen.getByRole("link", { name: /Adik Contoh/ })).not.toHaveTextContent(
    "Tanpa keterangan",
  );
  expect(screen.getByRole("link", { name: /Adik Contoh/ })).toHaveAttribute(
    "href",
    "/my-children/c2",
  );
});

it("shows the chosen child with the way back", () => {
  open([elder, younger], "c2");
  expect(screen.getByRole("heading", { name: "Adik Contoh" })).toBeVisible();
  expect(screen.getByRole("link", { name: "Semua anak" })).toHaveAttribute("href", "/my-children");
});

it("gives no reason for a child who is not theirs to see", () => {
  open([elder], "somebody");
  expect(screen.getByText("Belum ada data yang bisa ditampilkan")).toBeVisible();
  expect(screen.queryByText("Kakak Contoh")).toBeNull();
});
