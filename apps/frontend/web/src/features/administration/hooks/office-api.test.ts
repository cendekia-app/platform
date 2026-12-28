import { QueryClient } from "@tanstack/react-query";
import { expect, it } from "vitest";

import { keys } from "./office-api";

it("does not reuse a pupil's full register after permission to read biodata lapses", () => {
  const cache = new QueryClient();
  const full = keys.register("unit", "pupil", true);
  const basic = keys.register("unit", "pupil", false);
  cache.setQueryData(full, { biodata: [{ key: "address" }] });
  expect(cache.getQueryData(basic)).toBeUndefined();
});
