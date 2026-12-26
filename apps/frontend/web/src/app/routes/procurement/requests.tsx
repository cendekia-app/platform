import { createFileRoute } from "@tanstack/react-router";

import { PurchasesPage } from "~/features/procurement";
import { useCanAct, useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/procurement/requests";

function PurchasesPageRoute() {
  const can = {
    managesRules: useCanWrite(path, "procurement.rules.update"),
    setPurchaseRules: useCanAct(path, "procurement.rules.update"),
    requestPurchase: useCanAct(path, "procurement.request.create"),
    decidePurchase: useCanAct(path, "procurement.request.approve"),
    recordFoundationDecision: useCanAct(path, "procurement.foundation.record"),
    orderPurchase: useCanAct(path, "procurement.order.create"),
    receivePurchase: useCanAct(path, "procurement.delivery.create"),
    invoicePurchase: useCanAct(path, "procurement.invoice.create"),
    recordPurchasePayment: useCanAct(path, "procurement.payment.create"),
    correctPurchasePayment: useCanAct(path, "procurement.payment.correct"),
    reviewPurchaseCorrection: useCanAct(path, "procurement.payment.approve"),
  };
  return <PurchasesPage unit={useScopeUnit()} can={can} />;
}

export const Route = createFileRoute("/procurement/requests")({ component: PurchasesPageRoute });
