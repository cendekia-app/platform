import { configureApi } from "@cendekia/api-client";
import { afterEach, describe, expect, it } from "vitest";

import { createDemoRepositories } from "./repositories";
import { accountsOf, balanceOf } from "./savings";
import { scenario } from "./scenario";
import { createDemoStore } from "./store";

afterEach(() => configureApi({ getUnitId: () => null }));

describe("demo repositories", () => {
  it("records a deposit in the unit it was made for, whatever unit is active when it runs", async () => {
    const store = createDemoStore(scenario.tenants[0]!);
    const [tk, sd] = store.read().units;
    const account = accountsOf(store.read(), tk!.id)[0]!.id;
    const before = balanceOf(store.read(), account);
    configureApi({ getUnitId: () => sd!.id });

    await createDemoRepositories(store).savings.recordCollectiveDeposit(
      { lines: [{ accountId: account, amount: 5_000 }] },
      "key-1",
      tk!.id,
    );

    expect(balanceOf(store.read(), account)).toBe(before + 5_000);
  });
});
