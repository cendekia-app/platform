import { m } from "@cendekia/i18n/messages";

/** Where an order in the shop of the cooperative stands, for the shop and for the guardian (0071 UX-005). */
export const orderStates = {
  placed: { name: m.cop_order_placed, tone: "info" },
  ready: { name: m.cop_order_ready, tone: "success" },
  collected: { name: m.cop_order_collected, tone: "neutral" },
  cancelled: { name: m.cop_order_cancelled, tone: "warning" },
} as const;
