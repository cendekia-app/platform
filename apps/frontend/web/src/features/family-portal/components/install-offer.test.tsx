import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";

import { InstallOffer } from "./install-offer";

const ready = (outcome: "accepted" | "dismissed") => {
  const event = Object.assign(new Event("beforeinstallprompt", { cancelable: true }), {
    prompt: vi.fn<() => Promise<void>>(() => Promise.resolve()),
    userChoice: Promise.resolve({ outcome }),
  });
  act(() => void window.dispatchEvent(event));
  return event;
};

beforeEach(() => {
  localStorage.clear();
  vi.stubGlobal("matchMedia", () => ({ matches: false }));
});
afterEach(() => vi.unstubAllGlobals());

it("waits for the browser and asks it to install once", async () => {
  render(<InstallOffer show />);
  expect(screen.queryByRole("complementary")).toBeNull();
  const event = ready("accepted");
  expect(event.defaultPrevented).toBe(true);
  fireEvent.click(screen.getByRole("button", { name: "Pasang" }));
  await waitFor(() => expect(screen.queryByRole("complementary")).toBeNull());
  expect(event.prompt).toHaveBeenCalledOnce();
});

it("stays closed on this device after somebody closed it", () => {
  const { unmount } = render(<InstallOffer show />);
  ready("accepted");
  fireEvent.click(screen.getByRole("button", { name: "Tutup, jangan tampilkan lagi" }));
  expect(screen.queryByRole("complementary")).toBeNull();
  unmount();
  render(<InstallOffer show />);
  ready("accepted");
  expect(screen.queryByRole("complementary")).toBeNull();
});

it("links the manifest only while the portal is on screen", () => {
  const { unmount } = render(<InstallOffer show={false} />);
  expect(document.querySelector('link[rel="manifest"]')).not.toBeNull();
  unmount();
  expect(document.querySelector('link[rel="manifest"]')).toBeNull();
});
