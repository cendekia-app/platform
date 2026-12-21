import { expect, it } from "vitest";

import { findFeature } from "./catalogue";
import { lensesFor, type Access } from "./lenses";

it("offers both settings to the board without a management lens", () => {
  const board: Access = {
    roles: ["foundation_board"],
    readOnly: false,
    permissions: [
      { key: "billing.plan.read", relation: "all" },
      { key: "billing.credit.read", relation: "all" },
    ],
  };
  for (const path of ["/configuration/subscription", "/configuration/credits"]) {
    const found = findFeature(path);
    expect(found?.section.id).toBe("configuration");
    expect(found && lensesFor(found.feature, board)).toEqual(["pantau"]);
  }
  const credits = findFeature("/configuration/credits");
  expect(
    credits &&
      lensesFor(credits.feature, {
        ...board,
        roles: ["operator"],
        permissions: [...board.permissions, { key: "billing.topup.create", relation: "all" }],
      }),
  ).toEqual(["kelola"]);
});
