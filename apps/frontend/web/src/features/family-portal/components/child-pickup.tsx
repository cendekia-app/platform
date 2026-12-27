import type {
  ChildCollector,
  ChildGateRecord,
  ChildPickup as Pickup,
} from "@cendekia/api-client/preschool";
import { formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { HandPalmIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { AskDialog } from "~/components/forms/ask-dialog";
import { CollectorFields } from "~/components/forms/collector-fields";
import { FormDialog } from "~/components/forms/form-sheet";
import { permitOf, relationName } from "~/lib/collector";
import { longDay } from "~/lib/day-text";
import { daySpan } from "~/lib/week";

import { allowCollector, childPickupQuery, stopCollector } from "../hooks/child-api";
import { PartCard, PartNote } from "./part-card";

const recentRecords = 4;

/** Who took the child home, and who may (0060 UX-003). */
export function ChildPickup({ child }: { child: string }) {
  const query = useQuery(childPickupQuery(child));
  return (
    <PartCard title={m.pick_title()} icon={<HandPalmIcon />} query={query} only>
      {(pickup) => <Parts child={child} pickup={pickup} />}
    </PartCard>
  );
}

type Asking = "allow" | ChildCollector;

function Parts({ child, pickup }: { child: string; pickup: Pickup }) {
  const client = useQueryClient();
  const [asking, ask] = useState<Asking>();
  const { records, permits, today } = pickup;
  const close = () => ask(undefined);
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: childPickupQuery(child).queryKey });
    toast.success(text);
    close();
  };
  return (
    <div className="flex flex-col gap-5">
      <Records records={records} />
      <section aria-label={m.pick_who()}>
        <h3 className="font-medium">{m.pick_who()}</h3>
        <PartNote>{m.pick_guardians()}</PartNote>
        {permits.length > 0 && (
          <ul className="mt-2 divide-y divide-border">
            {permits.map((permit) => (
              <Permit key={permit.id} permit={permit} onStop={() => ask(permit)} />
            ))}
          </ul>
        )}
        <Button className="mt-3 min-h-11" onClick={() => ask("allow")}>
          {m.pick_allow()}
        </Button>
      </section>
      {asking === "allow" && (
        <FormDialog
          title={m.pick_allow()}
          description={m.pick_allow_hint()}
          submit={m.pick_allow()}
          send={(key, form) => allowCollector(child, key, permitOf(form, today))}
          onSaved={({ name }) => settle(m.pick_allowed({ name }))}
          onClose={close}
        >
          {(errors, changed) => <CollectorFields today={today} errors={errors} changed={changed} />}
        </FormDialog>
      )}
      {typeof asking === "object" && (
        <AskDialog
          title={m.pick_stop_ask({ name: asking.name })}
          about={m.pick_stop_about({ name: asking.name })}
          action={m.pick_stop()}
          send={() => stopCollector(child, asking.id)}
          onDone={() => settle(m.pick_stopped({ name: asking.name }))}
          onClose={close}
        />
      )}
    </div>
  );
}

function Records({ records }: { records: readonly ChildGateRecord[] }) {
  const [all, showAll] = useState(false);
  if (records.length === 0) return <PartNote>{m.pick_none()}</PartNote>;
  return (
    <div>
      <ul className="divide-y divide-border">
        {(all ? records : records.slice(0, recentRecords)).map((record) => (
          <li
            key={record.recordedAt}
            className="flex min-h-11 items-center justify-between gap-3 py-2.5"
          >
            <span className="min-w-0">
              <span className="block font-medium wrap-anywhere">
                {record.kind === "pickup"
                  ? m.pick_by({ name: record.collectorName })
                  : m.pick_arrived()}
              </span>
              <span className="block text-sm text-muted-foreground">{longDay(record.day)}</span>
            </span>
            <span className="shrink-0 tabular">{formatTime(new Date(record.recordedAt))}</span>
          </li>
        ))}
      </ul>
      {!all && records.length > recentRecords && (
        <Button className="mt-3 min-h-11" onClick={() => showAll(true)}>
          {m.deposit_more()}
        </Button>
      )}
    </div>
  );
}

const givenBy: Partial<Record<ChildCollector["givenBy"], () => string>> = {
  guardian: m.pick_given_guardian,
  school: m.pick_given_school,
};

function Permit({ permit, onStop }: { permit: ChildCollector; onStop: () => void }) {
  const from = givenBy[permit.givenBy]?.();
  return (
    <li className="flex items-center justify-between gap-3 py-2.5">
      <span className="min-w-0">
        <span className="block font-medium wrap-anywhere">{permit.name}</span>
        <span className="block text-sm text-muted-foreground">
          {relationName(permit.relationship)}
        </span>
        <span className="block text-sm text-muted-foreground">
          {daySpan(permit.firstDay, permit.lastDay)}
        </span>
        {from && <span className="block text-sm text-muted-foreground">{from}</span>}
      </span>
      <Button className="min-h-11 shrink-0" onClick={onStop}>
        {m.pick_stop()}
      </Button>
    </li>
  );
}
