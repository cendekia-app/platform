import type { AccountRepository, Snapshot } from "~/features/my-account";

// Personal edits stay in this demo session, outside the tenant store. PIN digits never reach the adapter.
export function createDemoAccount(now: () => Date): AccountRepository {
  let state: Snapshot = {
    profile: { email: "demo@example.test", phone: "0800 0000 0000", photo: null },
    pinChanged: false,
    twoStep: true,
    otherSession: true,
    channel: "wa",
    muted: [],
    history: [],
  };
  return {
    read: () => state,
    save(patch, action) {
      state = {
        ...state,
        ...patch,
        history: [{ id: state.history.length, action, at: now() }, ...state.history],
      };
      return state;
    },
  };
}
