import type { Foundation } from "@cendekia/api-client/org";
import { levelInfo } from "@cendekia/core/organization";
import { formatDate, formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import { Notice } from "@cendekia/ui/components/notice";
import { Block } from "@cendekia/ui/components/page";
import { AcademicCapIcon, LifebuoyIcon } from "@heroicons/react/24/outline";
import { useState } from "react";

import { AgreementBadge } from "~/components/agreement-badge";
import { agreementState, currentAgreement, daysBetween } from "~/lib/agreement-state";
import { useDirectory } from "~/lib/directory";
import { useAgreements } from "~/lib/use-agreements";
import { usePlans } from "~/lib/use-plans";
import { useTickets } from "~/lib/use-tickets";

/** Where the foundation stands today, before anyone opens a tab. */
export function Summary({ foundation }: { foundation: Foundation }) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const { units } = useDirectory();
  const agreements = useAgreements();
  const { planName } = usePlans();
  const tickets = useTickets({ foundationId: foundation.id, status: "open" });
  const own = units.filter((unit) => unit.foundationId === foundation.id);
  const agreement = currentAgreement(
    (agreements.data ?? []).filter((item) => item.foundationId === foundation.id),
    today,
  );
  const state = agreement && agreementState(agreement, today);
  const left = agreement ? daysBetween(today, agreement.endsOn) : 0;
  const kinds = [...new Set(own.map((unit) => levelInfo(unit.level).label))].join(", ");
  return (
    <>
      {agreements.data && !agreement && (
        <Block>
          <Notice tone="warning" title={m.console_summary_no_agreement()} />
        </Block>
      )}
      <Block>
        <FigureStrip
          className="@4xl:grid-cols-4"
          items={[
            { label: m.console_unit(), value: formatNumber(own.length), icon: <AcademicCapIcon /> },
            {
              label: m.console_quota(),
              value: agreement ? formatNumber(agreement.studentQuota) : "–",
            },
            {
              label: m.console_days_left(),
              value: agreement && left >= 0 ? formatNumber(left) : "–",
              warn: state === "ending",
            },
            {
              label: m.console_tickets_open(),
              icon: <LifebuoyIcon />,
              value: tickets.error ? "–" : formatNumber(tickets.items.length),
              warn: tickets.items.length > 0,
            },
          ]}
        />
      </Block>
      <Block>
        <Card>
          <CardHeader title={m.console_profile()} />
          <CardBody>
            <FactGrid
              items={[
                { label: m.console_unit_level(), value: kinds || "–" },
                {
                  label: m.console_customer_since(),
                  value: formatDate(new Date(foundation.createdAt)),
                },
                { label: m.prepaid_plan(), value: agreement ? planName(agreement.planCode) : "–" },
                {
                  label: m.console_agreement_state(),
                  value: state ? <AgreementBadge state={state} /> : m.console_state_none(),
                },
                {
                  label: m.console_starts(),
                  value: agreement ? formatDate(new Date(agreement.startsOn)) : "–",
                },
                {
                  label: m.console_ends(),
                  value: agreement ? formatDate(new Date(agreement.endsOn)) : "–",
                },
              ]}
            />
          </CardBody>
        </Card>
      </Block>
    </>
  );
}
