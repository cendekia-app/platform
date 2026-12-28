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

it("accepts a private token fragment following a provider ticket and drops both", () => {
  const replace = vi.fn<(path: string) => void>();
  const token = "b".repeat(43);
  const url = new URL("https://example.invalid/undangan?__clerk_ticket=example#token=" + token);
  expect(takeInvitation(url, replace)).toMatchObject({ token, ticket: "example" });
  expect(replace).toHaveBeenCalledWith("/invitations");
});

it.each(["/undangan-wali", "/undangan-siswa"])(
  "keeps %s on its own page without the token",
  (path) => {
    const replace = vi.fn<(path: string) => void>();
    const token = "c".repeat(43);
    const url = new URL("https://example.invalid" + path + "#token=" + token);
    expect(takeInvitation(url, replace)).toMatchObject({ token, ticket: null });
    expect(replace).toHaveBeenCalledWith(path);
  },
);
