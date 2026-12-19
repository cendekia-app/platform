import { getSavingsAccount } from "@cendekia/api-client/finance";
import { expect, it, vi } from "vitest";

import { liveSavingsAccountsApi } from "./savings-accounts-api";

vi.mock("@cendekia/api-client/finance", () => ({
  getSavingsAccount: vi.fn<typeof getSavingsAccount>(),
}));

it.each([undefined, "active", "frozen", "closed"] as const)(
  "preserves the server status %s",
  async (status) => {
    vi.mocked(getSavingsAccount).mockResolvedValueOnce({
      status: 200,
      headers: new Headers(),
      data: { id: "account", studentId: "student", balance: 5000, status },
    });
    const account = await liveSavingsAccountsApi.getAccount("account");
    expect(account).not.toBeNull();
    expect(account?.status).toBe(status);
  },
);
