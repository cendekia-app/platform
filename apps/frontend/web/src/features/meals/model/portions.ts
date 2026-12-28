import type { MealService, MealPlan, MealGroup, Portions } from "@cendekia/api-client/meals";

export const slots: MealPlan["slot"][] = ["dawn", "breakfast", "lunch", "snack", "iftar", "dinner"];
export type Rights = Record<
  "create" | "revise" | "cancel" | "receive" | "distribute" | "finish" | "allergies",
  boolean
>;
export const zero = { regular: 0, special: 0 };
export const total = (p: Portions) => p.regular + p.special;
export const sum = (a: Portions, b: Portions) => ({
  regular: a.regular + b.regular,
  special: a.special + b.special,
});
export const subtract = (a: Portions, b: Portions) => ({
  regular: a.regular - b.regular,
  special: a.special - b.special,
});

export function serviceStatus(s: MealService) {
  if (s.cancellation) return "cancelled";
  if (s.closing) return s.receipt?.check === "stop" ? "returned" : "closed";
  if (!s.receipt) return "planned";
  if (s.receipt.check === "stop") return "stopped";
  return s.groups.every((g) => g.served) ? "complete" : "serving";
}

export function statement(s: MealService) {
  const planned = s.plan.classes.map((x) => x.count).reduce(sum, zero);
  const arrived = s.receipt?.arrived ?? zero,
    rejected = s.receipt?.rejected ?? zero;
  const served = s.groups.map((x) => x.served ?? zero).reduce(sum, zero);
  return {
    planned,
    arrived,
    rejected,
    served,
    left: subtract(subtract(arrived, rejected), served),
  };
}
export function allowance(s: MealService, g: MealGroup) {
  const planned = s.plan.classes.find((c) => c.group === g.group)?.count ?? zero;
  const left = sum(statement(s).left, g.served ?? zero);
  return {
    planned,
    max: {
      regular: Math.min(left.regular, planned.regular),
      special: Math.min(left.special, planned.special),
    },
  };
}

export function runningOrder(services: MealService[], date: string) {
  return services
    .filter((s) => s.plan.day === date)
    .toSorted((a, b) => slots.indexOf(a.plan.slot) - slots.indexOf(b.plan.slot));
}
export function actions(s: MealService, today: string, me: string, can: Rights) {
  const status = serviceStatus(s);
  const duty = s.duty === me;
  const current = s.plan.day === today;
  const planned = status === "planned" && duty;
  const onDuty = duty && current;
  return {
    revise: planned && s.plan.day >= today && can.revise,
    cancel: planned && can.cancel,
    receive: planned && current && can.receive,
    distribute: onDuty && ["serving", "complete"].includes(status) && can.distribute,
    allergies: onDuty && ["planned", "serving"].includes(status) && can.allergies,
    finish: duty && can.finish && ["stopped", "complete"].includes(status),
  };
}
