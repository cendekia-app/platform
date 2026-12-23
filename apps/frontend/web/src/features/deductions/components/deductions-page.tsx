import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { PlusIcon } from "@phosphor-icons/react";
import { useMemo, useState } from "react";

import { LiveDeskBoard } from "~/components/desk/live-desk-board";
import { Block, Page, PageHeader } from "~/components/page/page";
import { useRepositories } from "~/providers/repositories";

import { DeductionFormSheet } from "./deduction-form-sheet";

type Props = {
  unit: string | null;
  canCreate: boolean;
  canApprove: boolean;
  canCancel: boolean;
};

/** Deductions (spec 0013 FR-006 to FR-016): ask for a class or a few students, then each guardian answers by PIN. */
export function DeductionsPage({ unit, canCreate, canApprove, canCancel }: Props) {
  const { deductions } = useRepositories();
  const [formOpen, setFormOpen] = useState(false);
  const [openId, setOpenId] = useState<string | null>(null);
  const request = useMemo(
    () => (
      <Button variant="primary" onClick={() => setFormOpen(true)}>
        <PlusIcon aria-hidden />
        {m.deduction_request_action()}
      </Button>
    ),
    [],
  );
  const headerAction = useMemo(() => <span className="max-sm:hidden">{request}</span>, [request]);
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_deductions()}
        actions={unit && canCreate ? headerAction : undefined}
      />
      {unit ? (
        <LiveDeskBoard
          unit={unit}
          kind="deduction"
          port={deductions}
          openId={openId}
          onOpen={setOpenId}
          canApprove={canApprove}
          canCancel={canCancel}
        />
      ) : (
        <Block>
          <Card className="p-5 text-sm text-muted-foreground">{m.deduction_pick_unit()}</Card>
        </Block>
      )}
      {unit && canCreate && <ActionDock>{request}</ActionDock>}
      {unit && formOpen && <DeductionFormSheet unit={unit} onClose={() => setFormOpen(false)} />}
    </Page>
  );
}
