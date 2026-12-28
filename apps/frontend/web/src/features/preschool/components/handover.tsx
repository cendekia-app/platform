import type { CollectorPermit, GatePupil, StudentCollectors } from "@cendekia/api-client/preschool";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Notice } from "@cendekia/ui/components/notice";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { AskDialog } from "~/components/forms/ask-dialog";
import { Check } from "~/components/forms/check";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { relationName } from "~/lib/collector";
import { daySpan } from "~/lib/week";

import { keys, preschoolApi } from "../hooks/preschool-api";
import { collectorKey, pickupBy } from "../model/gate";
import { AllowSheet } from "./allow-sheet";
import type { GateAccess } from "./gate-page";

type Props = {
  unit: string;
  pupil: GatePupil;
  can: GateAccess;
  onHanded: (collector: string) => void;
};

/** Who may take the child home, read again each time it opens. Nobody else can be chosen (0060 BR-001). */
export function Handover(props: Props) {
  const { unit, pupil } = props;
  const query = useQuery({
    queryKey: keys.collectors(unit, pupil.studentId),
    queryFn: () => preschoolApi.collectors(unit, pupil.studentId),
    gcTime: 0,
  });
  return (
    <ListState query={query} explain={errorMessage}>
      {(collectors) => <Choosing {...props} collectors={collectors} />}
    </ListState>
  );
}

const stranger = "stranger";

function Choosing({
  unit,
  pupil,
  can,
  onHanded,
  collectors,
}: Props & { collectors: StudentCollectors }) {
  const { allowed, guardians, permits } = collectors;
  const client = useQueryClient();
  const [picked, pick] = useState("");
  const [checked, check] = useState(false);
  const [allowing, allow] = useState(false);
  const collector = allowed.find((one) => collectorKey(one) === picked);
  const command = useCommand({
    send: (key, input: ReturnType<typeof pickupBy>) => preschoolApi.handOver(unit, key, input),
    done: (record) => onHanded(record.collectorName),
  });
  const reload = () =>
    void client.invalidateQueries({ queryKey: keys.collectors(unit, pupil.studentId) });
  const verified = guardians.filter((guardian) => guardian.verified);
  return (
    <>
      <Field label={m.gate_who()}>
        <ChoiceGroup
          value={picked}
          onValueChange={(next) => {
            pick(next);
            check(false);
            command.changed();
          }}
        >
          {allowed.map((one) => (
            <ChoiceItem key={collectorKey(one)} value={collectorKey(one)}>
              <span className="block font-medium wrap-anywhere">{one.name}</span>
              <span className="block text-sm text-muted-foreground">
                {relationName(one.relationship)}
              </span>
            </ChoiceItem>
          ))}
          <ChoiceItem value={stranger}>{m.gate_other()}</ChoiceItem>
        </ChoiceGroup>
      </Field>
      {guardians
        .filter((guardian) => !guardian.verified)
        .map(({ id, name }) => (
          <p key={id} className="text-sm text-muted-foreground">
            {m.gate_unverified({ name })}
          </p>
        ))}
      {picked === stranger && (
        <Notice tone="danger" title={`${m.gate_stop()}.`}>
          {verified.length > 0 ? m.gate_stop_why() : m.gate_stop_nobody()}
        </Notice>
      )}
      {picked === stranger && can.allow && verified.length > 0 && (
        <Button className="pointer-coarse:min-h-11" onClick={() => allow(true)}>
          {m.gate_allow()}
        </Button>
      )}
      {collector?.permitId && (
        <Check label={m.gate_identity()} checked={checked} onChange={check} />
      )}
      <Failure text={command.failure} />
      {collector && (
        <Button
          variant="primary"
          className="pointer-coarse:min-h-11"
          loading={command.busy}
          disabled={!!collector.permitId && !checked}
          onClick={() => command.run(pickupBy(pupil.studentId, collector, checked))}
        >
          {m.gate_hand_over()}
        </Button>
      )}
      <Permits unit={unit} permits={permits} canStop={can.stop} onStopped={reload} />
      {allowing && (
        <AllowSheet
          unit={unit}
          child={pupil.studentId}
          guardians={verified}
          today={collectors.today}
          onSaved={({ name }) => {
            allow(false);
            pick("");
            reload();
            toast.success(m.pick_allowed({ name }));
          }}
          onClose={() => allow(false)}
        />
      )}
    </>
  );
}

function Permits({
  unit,
  permits,
  canStop,
  onStopped,
}: {
  unit: string;
  permits: readonly CollectorPermit[];
  canStop: boolean;
  onStopped: () => void;
}) {
  const [stopping, stop] = useState<CollectorPermit>();
  if (permits.length === 0) return null;
  return (
    <section aria-label={m.gate_permits()}>
      <h3 className="text-sm font-medium">{m.gate_permits()}</h3>
      <ul className="divide-y divide-border">
        {permits.map((permit) => (
          <li key={permit.id} className="flex items-center justify-between gap-3 py-2.5 text-sm">
            <span className="min-w-0">
              <span className="block wrap-anywhere">{permit.name}</span>
              <span className="block text-muted-foreground">
                {daySpan(permit.firstDay, permit.lastDay)}
              </span>
            </span>
            {canStop && (
              <Button className="pointer-coarse:min-h-11" onClick={() => stop(permit)}>
                {m.pick_stop()}
              </Button>
            )}
          </li>
        ))}
      </ul>
      {stopping && (
        <AskDialog
          title={m.pick_stop_ask({ name: stopping.name })}
          about={m.pick_stop_about({ name: stopping.name })}
          action={m.pick_stop()}
          send={() => preschoolApi.stop(unit, stopping.id)}
          onDone={() => {
            toast.success(m.pick_stopped({ name: stopping.name }));
            stop(undefined);
            onStopped();
          }}
          onClose={() => stop(undefined)}
        />
      )}
    </section>
  );
}
