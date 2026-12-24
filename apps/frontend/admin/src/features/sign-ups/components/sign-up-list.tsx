import type { Signup } from "@cendekia/api-client/billing";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { useState } from "react";

import { RecordList } from "~/components/record-list";
import { TwoLine } from "~/components/two-line";
import { usePlans } from "~/lib/use-plans";
import { useSignUps } from "~/lib/use-sign-ups";

import { studentsOf } from "../model/preparation";
import { signUpStates, type SignUpState } from "../model/states";

type Filter = "all" | SignUpState;
const filters: Filter[] = ["submitted", "accepted", "declined", "cancelled", "all"];
const day = (at: string) => formatDate(new Date(at), { month: "short" });

/** The requests to join; it opens on those that wait for an answer, the longest waiting on top. */
export function SignUpList({ onOpen }: { onOpen: (id: string) => void }) {
  const [filter, setFilter] = useState<Filter>("submitted");
  const pages = useSignUps(filter === "all" ? undefined : filter);
  const { planName } = usePlans();
  return (
    <RecordList<Signup>
      toolbar={
        <Toolbar
          inset
          status={{
            label: m.console_status(),
            value: filter,
            onChange: setFilter,
            options: filters.map((value) => ({
              value,
              label: value === "all" ? m.console_all() : signUpStates[value].label(),
            })),
          }}
        />
      }
      pages={pages}
      columns={[
        { label: m.console_foundation(), main: true },
        { label: m.prepaid_plan(), width: "w-32", hide: "@3xl" },
        { label: m.console_signup_students_column(), width: "w-28", align: "right", hide: "@2xl" },
        { label: m.console_status(), width: "w-40", hide: "@xl" },
        { label: m.console_signup_sent(), width: "w-28", align: "right", strong: true },
      ]}
      row={(request) => {
        const state = signUpStates[request.state];
        return {
          key: request.id,
          onClick: () => onOpen(request.id),
          cells: [
            <TwoLine
              key="name"
              title={request.foundationName}
              note={m.console_schools({ count: formatNumber(request.units.length) })}
            />,
            planName(request.planCode),
            formatNumber(studentsOf(request.units)),
            <Badge key="state" tone={state.tone}>
              {state.label()}
            </Badge>,
            day(request.submittedAt),
          ],
        };
      }}
      empty={
        filter === "submitted"
          ? { title: m.console_signups_none(), description: m.console_signups_none_next() }
          : { title: m.console_no_match(), description: m.console_no_match_next() }
      }
    />
  );
}
