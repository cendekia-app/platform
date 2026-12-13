import { m } from "@cendekia/i18n/messages";
import { describe, expect, it } from "vitest";

import { roleLabel } from "./role-label";

describe("roleLabel", () => {
  it.each([
    ["no role yet", [], ""],
    ["one role", ["operator"] as const, m.role_operator()],
    ["the superadmin", ["superadmin"] as const, "Super admin"],
    [
      "several roles",
      ["treasurer", "homeroom_teacher"] as const,
      `${m.role_treasurer()} · ${m.shell_role_count({ count: 2 })}`,
    ],
  ])("%s", (_, roles, label) => {
    expect(roleLabel(roles)).toBe(label);
  });
});
