import "@testing-library/jest-dom/vitest";
import { configureApi } from "@cendekia/api-client";
import { configure } from "@testing-library/react";
import { toast } from "sonner";
import { afterAll, afterEach, beforeAll } from "vitest";

import { server } from "./mocks/server";

// Every request a test makes is answered by the generated mocks; one nobody mocked fails the test.
configureApi({ baseUrl: "http://localhost" });

// Integration tests render the whole app with lazy routes; on a shared 2-vCPU CI runner the first screen can take
// longer than the 1 s default, so findBy*/waitFor get 5 s before they fail.
configure({ asyncUtilTimeout: 5000 });
beforeAll(() => server.listen({ onUnhandledFrame: "error" }));
afterEach(() => server.resetHandlers());
// Sonner replays live toasts to the next Toaster, so one case could pass or fail on another case's message.
afterEach(() => void toast.dismiss());
afterAll(() => server.close());

// jsdom lacks the layout APIs that Radix overlays and the command palette call.
class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}
globalThis.ResizeObserver ??= ResizeObserverStub;
Object.assign(Element.prototype, {
  scrollIntoView() {},
  hasPointerCapture: () => false,
  releasePointerCapture() {},
});

// Each case starts on a fresh device. Remounts within the same case retain workspace choices.
afterEach(() => {
  for (const key of Object.keys(localStorage)) {
    if (key.startsWith("workspace:")) localStorage.removeItem(key);
  }
});
