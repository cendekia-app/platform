import type { LeaveAllowance, StaffLeave } from "@cendekia/api-client/hr";
import { formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block } from "@cendekia/ui/components/page";
import { CalendarDotsIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";

import { hrApi, keys } from "../hooks/hr-api";
import { day } from "../model/period";
import { LeaveList } from "./leave-list";

const leaveIcon = <CalendarDotsIcon />;
const count = (days: number) => m.hr_left_days({ count: formatNumber(days) });

/** What somebody has left this year, and what they asked for. */
export function OwnLeave({ unit, onOpen }: { unit: string; onOpen: (leave: StaffLeave) => void }) {
  const query = useQuery({ queryKey: keys.mine(unit), queryFn: () => hrApi.mine(unit) });
  const { data } = query;
  return (
    <Block className="grid items-start gap-3 lg:grid-cols-[2fr_1fr]">
      <Card className="order-last lg:order-first">
        <ListState
          query={query}
          explain={errorMessage}
          empty={
            data?.items.length === 0 ? (
              <EmptyState title={m.hr_leave_empty()} description={m.hr_leave_empty_hint()} />
            ) : undefined
          }
        >
          {({ items }) => <LeaveList {...{ items, onOpen }} />}
        </ListState>
      </Card>
      {data && <Allowance {...data.allowance} />}
    </Block>
  );
}

function Allowance({ year, days, used, left, from }: LeaveAllowance) {
  const [today] = useState(() => formatIsoDate(new Date()));
  return (
    <Card>
      <CardHeader icon={leaveIcon} title={m.hr_allowance({ year: String(year) })} />
      <CardBody>
        <Facts
          items={[
            { label: m.hr_left(), value: count(left), strong: true },
            { label: m.hr_used(), value: `${count(used)} / ${count(days)}` },
            ...(from && from > today ? [{ label: m.hr_from(), value: day(from) }] : []),
          ]}
        />
      </CardBody>
    </Card>
  );
}
