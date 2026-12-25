import type { Grant, GrantItem, GrantRecord, GrantReport } from "@cendekia/api-client/quality";
import { m } from "@cendekia/i18n/messages";

import { ReasonDialog } from "~/components/forms/reason-dialog";

import { grantApi } from "../hooks/quality-api";
import { IncomeDialog } from "./income-dialog";
import { RecordSheet } from "./record-sheet";
import { ReportDialog } from "./report-dialog";
import { SpendDialog } from "./spend-dialog";

/** What a person is recording or reading in the cash book. */
export type BookStep =
  | { kind: "income" }
  | { kind: "spend"; item: GrantItem }
  | { kind: "report"; report: GrantReport }
  | { kind: "read"; record: GrantRecord }
  | { kind: "cancel"; record: GrantRecord };

export function CashBookDialogs({
  unit,
  grant,
  asking,
  canRecord,
  onAsk,
  onSaved,
  onClose,
}: {
  unit: string;
  grant: Grant;
  asking: BookStep;
  canRecord: boolean;
  onAsk: (next: BookStep) => void;
  onSaved: (saved: Grant, message: string) => void;
  onClose: () => void;
}) {
  const shared = { unit, grant, onClose };
  const says = (message: string) => (saved: Grant) => onSaved(saved, message);
  switch (asking.kind) {
    case "income":
      return <IncomeDialog {...shared} onSaved={says(m.bos_income_saved())} />;
    case "spend":
      return <SpendDialog {...shared} item={asking.item} onSaved={says(m.bos_spend_saved())} />;
    case "report":
      return (
        <ReportDialog {...shared} report={asking.report} onSaved={says(m.bos_report_saved())} />
      );
    case "read": {
      const { record } = asking;
      const open = canRecord && !record.reverses && !record.reversedBy;
      return (
        <RecordSheet
          {...{ grant, record, onClose }}
          onCancel={open ? () => onAsk({ kind: "cancel", record }) : undefined}
        />
      );
    }
    default:
      return (
        <ReasonDialog
          title={m.acc_cancel_action()}
          about={m.acc_cancel_about()}
          action={m.acc_cancel_action()}
          example={m.acc_cancel_example()}
          send={(reason, key) => grantApi.cancel(unit, grant.id, asking.record.id, key, reason)}
          onDone={says(m.bos_record_cancelled())}
          onClose={onClose}
        />
      );
  }
}
