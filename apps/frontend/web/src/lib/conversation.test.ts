import type { GuardianMessage } from "@cendekia/api-client/communication";
import { expect, it } from "vitest";

import { isHeld, messageTime, newestFromOther } from "./conversation";

const message = (author: GuardianMessage["author"], reachesAt: string): GuardianMessage => ({
  id: reachesAt,
  author,
  body: "Halo",
  sentAt: "2027-01-08T12:30:00Z",
  reachesAt,
});

it("finds the newest message of the other side, exactly as the server wrote its time", () => {
  const messages = [
    message("guardian", "2027-01-11T00:00:00.123456Z"),
    message("teacher", "2027-01-08T01:00:00.654321Z"),
    message("teacher", "2027-01-07T01:00:00Z"),
  ];
  expect(newestFromOther(messages, "guardian")).toBe("2027-01-08T01:00:00.654321Z");
  expect(newestFromOther(messages, "teacher")).toBe("2027-01-11T00:00:00.123456Z");
  expect(newestFromOther([], "teacher")).toBeUndefined();
});

it("holds a message until the moment the school opens", () => {
  const evening = message("guardian", "2027-01-11T00:00:00Z");
  expect(isHeld(evening, Date.parse("2027-01-10T23:59:59Z"))).toBe(true);
  expect(isHeld(evening, Date.parse("2027-01-11T00:00:00Z"))).toBe(false);
});

it("names the moment in the school's own time zone", () => {
  expect(messageTime("2027-01-11T00:00:00Z", "Asia/Jakarta")).toBe("Senin, 11 Jan, 07.00");
  expect(messageTime("2027-01-11T00:00:00Z", "Asia/Jayapura")).toBe("Senin, 11 Jan, 09.00");
});
