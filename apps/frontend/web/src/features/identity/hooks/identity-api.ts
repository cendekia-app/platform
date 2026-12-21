import { acceptInvitation, inspectInvitation, getMyAccount } from "@cendekia/api-client/auth";

import { staffApi } from "./staff-api";

export const identityApi = {
  ...staffApi,
  async me() {
    const result = await getMyAccount();
    if (result.status !== 200) throw new Error("Account unavailable");
    return result.data;
  },
  async inspect(token: string) {
    const result = await inspectInvitation({
      headers: { "X-Invitation-Token": token },
      cache: "no-store",
    });
    if (result.status !== 200) throw new Error("Invitation unavailable");
    return result.data;
  },
  async accept({ token, key }: { token: string; key: string }) {
    const result = await acceptInvitation(
      { token },
      { headers: { "Idempotency-Key": key }, cache: "no-store" },
    );
    if (result.status !== 200) throw new Error("Acceptance unavailable");
    return result.data.unitId;
  },
};
