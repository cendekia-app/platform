import { createFileRoute } from "@tanstack/react-router";

import { GoodsPage } from "~/features/procurement";
import { useCanAct, useScopeUnit, useIsReleased, useReadPermission } from "~/features/shell";

const path = "/procurement/goods";

function GoodsPageRoute() {
  const mayRead = useReadPermission("procurement.request.read");
  const can = {
    registerSchoolGoods: useCanAct(path, "procurement.goods.create"),
    moveSchoolGoods: useCanAct(path, "procurement.goods.update"),
    lendSchoolGoods: useCanAct(path, "procurement.loan.create"),
    returnSchoolGoods: useCanAct(path, "procurement.loan.return"),
    countSchoolGoods: useCanAct(path, "procurement.count.create"),
    adjustSchoolSupply: useCanAct(path, "procurement.supply.update"),
    retireSchoolGoods: useCanAct(path, "procurement.goods.retire"),
    purchasing: useIsReleased("procurement.purchasing") && mayRead,
  };
  return <GoodsPage unit={useScopeUnit()} can={can} />;
}

export const Route = createFileRoute("/procurement/goods")({ component: GoodsPageRoute });
