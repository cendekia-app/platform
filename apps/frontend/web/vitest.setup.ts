import "@testing-library/jest-dom/vitest";
import { configureApi } from "@cendekia/api-client";
import { afterAll, afterEach, beforeAll } from "vitest";

import { server } from "./mocks/server";

// Every request a test makes is answered by the generated mocks; one nobody mocked fails the test.
configureApi({ baseUrl: "http://localhost" });
beforeAll(() => server.listen({ onUnhandledFrame: "error" }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());
