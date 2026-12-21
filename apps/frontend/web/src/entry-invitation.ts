import { takeInvitation } from "./features/identity/model/invitation";

export const invitation = takeInvitation(new URL(window.location.href), (path) =>
  window.history.replaceState(null, "", path),
);
