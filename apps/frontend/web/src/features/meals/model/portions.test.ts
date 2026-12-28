import type { MealService } from "@cendekia/api-client/meals";
import { describe, expect, it } from "vitest";

import {
  actions,
  allowance,
  runningOrder,
  serviceStatus,
  statement,
  type Rights,
} from "./portions";

const today = "2026-12-27";
const can: Rights = {
  create: true,
  revise: true,
  cancel: true,
  receive: true,
  distribute: true,
  finish: true,
  allergies: true,
};
const service: MealService = {
  id: "batch",
  version: 1,
  duty: "officer",
  plan: {
    day: today,
    slot: "lunch",
    source: "mbg",
    supplier: "SPPG",
    menu: "Nasi",
    alternative: "Kentang",
    classes: [
      { group: "1", count: { regular: 4, special: 2 } },
      { group: "2", count: { regular: 2, special: 1 } },
    ],
  },
  groups: [
    { group: "1", name: "A", served: { regular: 3, special: 1 } },
    { group: "2", name: "B" },
  ],
  receipt: {
    time: "09:30",
    reference: "001",
    packaging: "Utuh",
    arrived: { regular: 6, special: 2 },
    rejected: { regular: 1, special: 1 },
    check: "pass",
    notes: "Makanan diperiksa",
  },
};
describe("meal service", () => {
  it("limits a class by both its order and each independent balance, crediting its previous handoff", () => {
    expect(statement(service)).toMatchObject({
      planned: { regular: 6, special: 3 },
      left: { regular: 2, special: 0 },
    });
    expect(allowance(service, service.groups[0]!).max).toEqual({ regular: 4, special: 1 });
    expect(allowance(service, service.groups[1]!).max).toEqual({ regular: 2, special: 0 });
  });
  it("counts an explicit zero as recorded and conceals closed class checks", () => {
    const complete = {
      ...service,
      groups: [
        ...service.groups.slice(0, 1),
        { ...service.groups[1]!, served: { regular: 0, special: 0 } },
      ],
    };
    expect(serviceStatus(complete)).toBe("complete");
    expect(actions(complete, today, "officer", can)).toMatchObject({
      finish: true,
      allergies: false,
    });
    expect(
      serviceStatus({ ...complete, closing: { returns: "Semua", followUp: "Tidak ada" } }),
    ).toBe("closed");
  });
  it("never offers handoff or allergy access after a stop or outside duty", () => {
    const stopped: MealService = { ...service, receipt: { ...service.receipt!, check: "stop" } };
    expect(actions(stopped, today, "officer", can)).toMatchObject({
      distribute: false,
      allergies: false,
      finish: true,
    });
    expect(actions(service, today, "other", can)).toMatchObject({
      distribute: false,
      allergies: false,
      finish: false,
    });
    expect(actions(service, "2026-12-28", "officer", can)).toMatchObject({
      distribute: false,
      allergies: false,
    });
    expect(actions(service, today, "officer", { ...can, allergies: false })).toMatchObject({
      distribute: true,
      allergies: false,
    });
  });
  it("orders the selected date only", () => {
    const morning: MealService = { ...service, plan: { ...service.plan, slot: "dawn" } };
    expect(runningOrder([service, morning], today)).toEqual([morning, service]);
    expect(runningOrder([service], "2026-12-26")).toEqual([]);
  });
});
