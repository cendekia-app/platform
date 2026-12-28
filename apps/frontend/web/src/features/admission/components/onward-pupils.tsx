import type { OnwardWave } from "@cendekia/api-client/admission";
import { formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { CheckList } from "~/components/forms/check-list";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { centralApi, centralKeys } from "../hooks/central-api";
import { type Candidate, gapText } from "../model/central";

type Choice = { going: readonly Candidate[]; consent: boolean };
type Props = Choice & {
  unit: string;
  wave: OnwardWave;
  onChange: (choice: Choice) => void;
};

/** One class: who can go, who cannot and why, and the word of the guardians. */
export function OnwardPupils({ unit, wave, going, consent, onChange }: Props) {
  const [group, pickGroup] = useState("");
  const [now] = useState(() => new Date());
  const timeZone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  const classes = useQuery({
    queryKey: centralKeys.classes(unit),
    queryFn: () => centralApi.classes(unit, formatIsoDate(now, { timeZone })),
  });
  const pupils = useQuery({
    queryKey: centralKeys.candidates(unit, wave.id, group),
    queryFn: () => centralApi.candidates(unit, wave, classes.data?.semesterId ?? "", group),
    enabled: !!group,
    gcTime: 0,
  });
  return (
    <ListState
      query={classes}
      explain={errorMessage}
      empty={classes.data?.items.length === 0 && <EmptyState title={m.gate_no_class_hint()} />}
    >
      {({ items }) => (
        <>
          <Field label={m.onward_class()}>
            <Select
              value={group}
              placeholder={m.onward_class_pick()}
              onValueChange={(id) => {
                // Other pupils have other guardians, so nobody is chosen and nobody has agreed yet.
                onChange({ going: [], consent: false });
                pickGroup(id);
              }}
              options={items.map(({ id, name }) => ({ value: id, label: name }))}
            />
          </Field>
          {group && (
            <ListState query={pupils} explain={errorMessage}>
              {(rows) => (
                <Candidates
                  rows={rows}
                  school={wave.schoolName}
                  {...{ going, consent, onChange }}
                />
              )}
            </ListState>
          )}
        </>
      )}
    </ListState>
  );
}

function Candidates({
  rows,
  school,
  going,
  consent,
  onChange,
}: Choice & {
  rows: readonly Candidate[];
  school: string;
  onChange: Props["onChange"];
}) {
  const ready = rows.filter(({ gap }) => !gap);
  const all = going.length === ready.length;
  return (
    <>
      {ready.length > 0 ? (
        <div className="flex flex-col gap-2">
          <CheckList
            label={m.onward_ready({
              count: formatNumber(going.length),
              total: formatNumber(ready.length),
            })}
            options={ready.map(({ id, name }) => ({ value: id, label: name }))}
            value={going.map(({ id }) => id)}
            onChange={(picked) =>
              onChange({ going: ready.filter(({ id }) => picked.includes(id)), consent })
            }
          />
          <label className="flex min-h-11 cursor-pointer items-center gap-2.5 text-sm">
            <Checkbox
              checked={all}
              onCheckedChange={(on) => onChange({ going: on === true ? ready : [], consent })}
            />
            {m.onward_everyone()}
          </label>
        </div>
      ) : (
        <p className="text-sm text-muted-foreground">{m.onward_nobody()}</p>
      )}
      <NotReady pupils={rows.filter(({ gap }) => gap)} />
      {ready.length > 0 && (
        <label className="flex min-h-11 cursor-pointer items-start gap-2.5 rounded-lg bg-subtle px-4 py-3 text-sm">
          <Checkbox
            className="mt-0.5"
            checked={consent}
            onCheckedChange={(on) => onChange({ going, consent: on === true })}
          />
          {m.onward_consent({ school })}
        </label>
      )}
    </>
  );
}

/** Pupils who stay behind, each with what the office can do about it. */
export function NotReady({ pupils }: { pupils: readonly Candidate[] }) {
  if (!pupils.length) return null;
  return (
    <section className="flex flex-col gap-1.5">
      <h3 className="text-sm font-medium">
        {m.onward_not_ready({ count: formatNumber(pupils.length) })}
      </h3>
      <ul className="divide-y rounded-lg bg-subtle px-4 text-sm">
        {pupils.map(({ id, name, gap }) => (
          <li key={id} className="flex flex-wrap items-baseline justify-between gap-x-4 py-2.5">
            <span className="font-medium wrap-anywhere">{name}</span>
            <span className="text-muted-foreground">{gap && gapText(gap)}</span>
          </li>
        ))}
      </ul>
    </section>
  );
}
