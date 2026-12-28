import type { ApiKey, Webhook, WebhookDelivery } from "@cendekia/api-client/integration";
import { describe, expect, it } from "vitest";

import {
  dataNames,
  deliveryProblem,
  deliveryStanding,
  keyStanding,
  operationName,
  webhookStanding,
} from "./standing";

const key = (over: Partial<ApiKey>): ApiKey => ({
  id: "k",
  receiver: "Perpustakaan digital",
  purpose: "Daftar anggota",
  data: ["students", "classes"],
  test: false,
  expiresOn: "2027-06-30",
  tail: "ab12",
  state: "active",
  mine: false,
  askedBy: "Operator",
  askedAt: "2026-12-26T01:00:00Z",
  approvedBy: "",
  ...over,
});
const hook = (over: Partial<Webhook>): Webhook => ({
  id: "w",
  address: "https://perpus.example.sch.id/kabar",
  events: ["student.created"],
  on: true,
  failed: false,
  retrying: false,
  createdAt: "2026-12-26T01:00:00Z",
  ...over,
});
const delivery = (over: Partial<WebhookDelivery>): WebhookDelivery => ({
  id: "msg_1",
  event: "student.created",
  createdAt: "2026-12-26T01:00:00Z",
  outcome: "pending",
  attempts: 0,
  status: 0,
  ...over,
});

describe("standing of keys and addresses", () => {
  it("asks for attention only while a key waits for its approval", () => {
    expect(keyStanding(key({ state: "waiting" })).tone).toBe("warning");
    expect(keyStanding(key({})).tone).toBe("success");
    expect(keyStanding(key({ state: "expired" })).tone).toBe("neutral");
  });
  it("tells a key that was ended from a request that never worked", () => {
    const refused = keyStanding(key({ state: "ended" })).label;
    const ended = keyStanding(key({ state: "ended", approvedAt: "2026-12-26T02:00:00Z" })).label;
    const test = keyStanding(key({ state: "ended", test: true })).label;
    expect([refused, ended, test]).toEqual(["Batal", "Diakhiri", "Diakhiri"]);
  });
  it("names the data in the order of the form", () => {
    expect(dataNames(["students", "classes"])).toEqual(["Kelas", "Siswa"]);
  });
  it("tells a stopped address from one that failed, also when it was still trying", () => {
    expect(webhookStanding(hook({})).tone).toBe("success");
    expect(webhookStanding(hook({ retrying: true })).tone).toBe("warning");
    expect(webhookStanding(hook({ on: false, retrying: true })).tone).toBe("neutral");
    expect(webhookStanding(hook({ on: false, failed: true })).tone).toBe("danger");
  });
  it("says why a message did not arrive, and nothing before the first try", () => {
    expect(deliveryProblem(delivery({}))).toBeUndefined();
    expect(deliveryStanding(delivery({})).tone).toBe("info");
    expect(deliveryProblem(delivery({ attempts: 1, status: 503 }))).toContain("503");
    expect(deliveryProblem(delivery({ attempts: 1 }))).toBe("Tidak ada jawaban");
    expect(
      deliveryProblem(delivery({ outcome: "delivered", attempts: 1, status: 200 })),
    ).toBeUndefined();
  });
  it("keeps the name of an operation it does not know", () => {
    expect(operationName("listOpenClassGroups")).toBe("Daftar kelas");
    expect(operationName("listOpenLessons")).toBe("listOpenLessons");
  });
});
