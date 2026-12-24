import { expect, test } from "vitest";

import { installOf } from "./install";

const iphone = "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) Version/18.0 Safari/604.1";
const android = "Mozilla/5.0 (Linux; Android 14) Chrome/140.0 Mobile Safari/537.36";
const device = { installed: false, closed: false, ready: false, userAgent: android };

test("the portal offers the installation this device has", () => {
  expect(installOf(device)).toBeUndefined();
  expect(installOf({ ...device, ready: true })).toBe("button");
  expect(installOf({ ...device, userAgent: iphone })).toBe("iphone");
});

test("a closed offer and an installed portal stay quiet", () => {
  for (const quiet of [{ closed: true }, { installed: true }])
    for (const userAgent of [android, iphone])
      expect(installOf({ ...device, ready: true, userAgent, ...quiet })).toBeUndefined();
});
