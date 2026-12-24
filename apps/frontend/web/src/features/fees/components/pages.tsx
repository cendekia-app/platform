import { m } from "@cendekia/i18n/messages";

import type { Access } from "../model/access";
import { AgingPanel } from "./aging-panel";
import { ArrearsPanel } from "./arrears-panel";
import { CashPanel } from "./cash-panel";
import { ContributionsPanel } from "./contributions-panel";
import { CorrectionsPanel } from "./corrections-panel";
import { DepositsPanel } from "./deposits-panel";
import { DeskPanel } from "./desk-panel";
import { FeePage } from "./fee-page";
import { InvoicesPanel } from "./invoices-panel";
import { PlansPanel } from "./plans-panel";
import { ReceiptsPanel } from "./receipts-panel";
import { ReliefsPanel } from "./reliefs-panel";
import { SummaryPanel } from "./summary-panel";

type Props = { unit: string | null; can: Access };

export const PlansPage = ({ unit, can }: Props) => (
  <FeePage
    title={m.nav_fee_types()}
    unit={unit}
    views={[
      {
        value: "plans",
        label: m.nav_fee_types(),
        shown: true,
        panel: (id) => <PlansPanel unit={id} can={can} />,
      },
    ]}
  />
);
export const InvoicesPage = ({ unit, can }: Props) => (
  <FeePage
    title={m.nav_invoicing()}
    unit={unit}
    views={[
      {
        value: "invoices",
        label: m.nav_invoicing(),
        shown: true,
        panel: (id) => <InvoicesPanel unit={id} can={can} />,
      },
    ]}
  />
);
export const PaymentsPage = ({ unit, can }: Props) => (
  <FeePage
    title={m.nav_incoming_payments()}
    unit={unit}
    views={[
      {
        value: "desk",
        label: m.fee_desk(),
        shown: can.pay,
        panel: (id) => <DeskPanel unit={id} bank={can.bank} />,
      },
      {
        value: "receipts",
        label: m.fee_receipts(),
        shown: can.receipts,
        panel: (id) => <ReceiptsPanel unit={id} can={can} />,
      },
      {
        value: "corrections",
        label: m.fee_corrections(),
        shown: can.corrections,
        panel: (id) => <CorrectionsPanel unit={id} can={can} />,
      },
    ]}
  />
);
export const ReceivablesPage = ({ unit, can }: Props) => (
  <FeePage
    title={m.nav_receivables()}
    unit={unit}
    views={[
      {
        value: "aging",
        label: m.fee_aging(),
        shown: can.aging,
        panel: (id) => <AgingPanel unit={id} can={can} />,
      },
      {
        value: "summary",
        label: m.fee_summary(),
        shown: can.aging,
        panel: (id) => <SummaryPanel unit={id} />,
      },
      {
        value: "opening",
        label: m.fee_kind_opening_arrear(),
        shown: can.arrears,
        panel: (id) => <ArrearsPanel unit={id} can={can} />,
      },
    ]}
  />
);
export const ReliefPage = ({ unit, can }: Props) => (
  <FeePage
    title={m.nav_relief()}
    unit={unit}
    views={[
      {
        value: "reliefs",
        label: m.nav_relief(),
        shown: true,
        panel: (id) => <ReliefsPanel unit={id} can={can} />,
      },
    ]}
  />
);
export const ContributionsPage = ({ unit, can }: Props) => (
  <FeePage
    title={m.nav_fee_contributions()}
    unit={unit}
    views={[
      {
        value: "contributions",
        label: m.nav_fee_contributions(),
        shown: true,
        panel: (id) => <ContributionsPanel unit={id} can={can} />,
      },
    ]}
  />
);
export const CashPage = ({ unit, can }: Props) => (
  <FeePage
    title={m.nav_fee_cash()}
    unit={unit}
    views={[
      {
        value: "cash",
        label: m.fee_cash_where(),
        shown: can.cash,
        panel: (id) => <CashPanel unit={id} can={can} />,
      },
      {
        value: "deposits",
        label: m.fee_deposits(),
        shown: can.deposits,
        panel: (id) => <DepositsPanel unit={id} can={can} />,
      },
    ]}
  />
);
