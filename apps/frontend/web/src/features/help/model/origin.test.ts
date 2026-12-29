import { expect, it } from "vitest";

import { originOf } from "./origin";

const labels: Record<string, string> = { "/": "Beranda", "/people-data/students": "Murid" };
const labelOf = (route: string) => {
  const label = labels[route];
  return label === undefined ? undefined : () => label;
};

it("keeps the address for the way back and names only the page of the menu", () => {
  const from = "/people-data/students/0199-ab?unit=u1&tab=wali";
  expect(originOf(from, labelOf)).toEqual({
    href: from,
    page: { route: "/people-data/students", name: "Murid" },
  });
  expect(originOf("/?unit=u1", labelOf)?.page).toEqual({ route: "/", name: "Beranda" });
  expect(originOf("/unknown", labelOf)).toEqual({ href: "/unknown" });
});

it.each([null, "", "https://example.test", "//example.test", "/\\example.test", "javascript:0"])(
  "takes no way back from %s",
  (from) => expect(originOf(from, labelOf)).toBeUndefined(),
);
