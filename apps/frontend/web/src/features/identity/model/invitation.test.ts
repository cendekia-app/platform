import { expect, it, vi } from "vitest";

import { takeInvitation } from "./invitation";
it("removes invitation credentials before navigation and keeps one retry key per attempt", () => {
  const replace = vi.fn<(path: string) => void>();
  const token = "a".repeat(43);
  const attempt = takeInvitation(
    new URL("https://example.invalid/undangan?token=" + token + "&__clerk_ticket=test"),
    replace,
  );
  expect(replace).toHaveBeenCalledWith("/invitations");
  expect(attempt).toMatchObject({ token, ticket: "test" });
  expect(attempt?.key).toBeTruthy();
  expect(
    takeInvitation(new URL("https://example.invalid/invitations?token=bad"), replace),
  ).toBeNull();
  expect(replace).toHaveBeenCalledTimes(2);
});
