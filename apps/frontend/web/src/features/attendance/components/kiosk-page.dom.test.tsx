import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";

import type { gateApi } from "../hooks/gate-api";
import { gateSecret } from "../model/scans";
import { KioskPage } from "./kiosk-page";

const tap = vi.hoisted(() => vi.fn<typeof gateApi.tap>().mockResolvedValue({}));
vi.mock("~/providers/repositories", () => ({ useRepositories: () => ({ gate: { tap } }) }));

afterEach(() => {
  cleanup();
  localStorage.clear();
});

it("asks for the chosen input and returns to the scanner after a typed code", async () => {
  localStorage.setItem(
    "cendekia.gate.reader",
    JSON.stringify({ token: gateSecret(32), pending: [] }),
  );
  render(<KioskPage />);
  fireEvent.click(screen.getByRole("button", { name: "Ketik kode" }));
  expect(screen.getByRole("heading").textContent).toBe("Ketik kode");
  const field = screen.getByRole("textbox");
  expect(document.activeElement).toBe(field);
  fireEvent.change(field, { target: { value: "0000000001" } });
  fireEvent.click(screen.getByRole("button", { name: "Catat kedatangan" }));
  await screen.findByText(/Temui guru piket/);
  expect(tap).toHaveBeenCalledTimes(1);
  expect(screen.getByRole("textbox").getAttribute("inputmode")).toBe("none");
  expect(document.activeElement).toBe(screen.getByRole("textbox"));
});
