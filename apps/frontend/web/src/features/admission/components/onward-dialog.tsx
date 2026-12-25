import type { OnwardWave } from "@cendekia/api-client/admission";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Tag } from "@cendekia/ui/components/tag";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { StepDialog } from "~/components/forms/step-dialog";

import { centralApi, centralKeys } from "../hooks/central-api";
import { type Candidate, departures, mostAtOnce } from "../model/central";
import { day } from "../model/intake";
import { OnwardPupils } from "./onward-pupils";

export type Sending = ReturnType<typeof departures> & { wave: OnwardWave };

type Choice = { going: readonly Candidate[]; consent: boolean };
const nobody: Choice = { going: [], consent: false };

/** Sends a class to a wave of the next school in three steps: the wave, the pupils, the check (spec 0057 UX-001). */
export function OnwardDialog({
  unit,
  onSent,
  onClose,
}: {
  unit: string;
  onSent: (sending: Sending) => void;
  onClose: () => void;
}) {
  const [wave, pickWave] = useState<OnwardWave>();
  const [{ going, consent }, choose] = useState(nobody);
  const missing = () => {
    if (!going.length) return m.onward_pick();
    if (going.length > mostAtOnce) return m.onward_too_many({ count: mostAtOnce });
    return consent ? undefined : m.onward_consent_needed();
  };
  return (
    <StepDialog
      title={m.onward_send()}
      description={m.onward_about()}
      submit={m.onward_submit({ count: formatNumber(going.length) })}
      steps={[
        {
          key: "wave",
          label: m.onward_step_wave(),
          missing: () => (wave ? undefined : m.onward_wave_pick()),
          fields: (_, changed) => (
            <WaveChoice
              unit={unit}
              value={wave}
              onChange={(next) => {
                changed();
                pickWave(next);
                choose(nobody);
              }}
            />
          ),
        },
        {
          key: "pupils",
          label: m.onward_step_pupils(),
          missing,
          fields: (_, changed) =>
            wave && (
              <OnwardPupils
                key={wave.id}
                unit={unit}
                wave={wave}
                {...{ going, consent }}
                onChange={(next) => {
                  changed();
                  choose(next);
                }}
              />
            ),
        },
      ]}
      review={() => [
        { label: m.onward_to(), value: wave?.schoolName },
        { label: m.adm_wave(), value: wave?.name },
        { label: m.adm_grade(), value: wave?.gradeLevel },
        { label: m.adm_year(), value: wave?.schoolYear },
        { label: m.onward_step_pupils(), value: going.map(({ name }) => name).join(", ") },
      ]}
      send={async (key) => {
        if (!wave) throw new Error("onward: no wave");
        const ids = going.map(({ id }) => id);
        return { ...departures(await centralApi.send(unit, key, wave, ids), going), wave };
      }}
      onSaved={onSent}
      onClose={onClose}
    />
  );
}

function WaveChoice({
  unit,
  value,
  onChange,
}: {
  unit: string;
  value: OnwardWave | undefined;
  onChange: (wave: OnwardWave | undefined) => void;
}) {
  const waves = useQuery({
    queryKey: centralKeys.waves(unit),
    queryFn: () => centralApi.waves(unit),
  });
  return (
    <ListState
      query={waves}
      explain={errorMessage}
      empty={
        waves.data?.length === 0 && (
          <EmptyState title={m.onward_no_wave()} description={m.onward_no_wave_hint()} />
        )
      }
    >
      {(rows) => (
        <Field label={m.onward_wave()}>
          <ChoiceGroup
            value={value?.id ?? ""}
            onValueChange={(id) => onChange(rows.find((row) => row.id === id))}
          >
            {rows.map((row) => (
              <ChoiceItem key={row.id} value={row.id}>
                <span className="flex flex-wrap items-center gap-2 font-medium">
                  {row.schoolName}
                  {row.ownPupils && <Tag>{m.onward_own()}</Tag>}
                </span>
                <span className="block text-muted-foreground">
                  {m.onward_wave_line({
                    wave: row.name,
                    grade: row.gradeLevel,
                    year: row.schoolYear,
                    date: day(row.endsOn),
                  })}
                </span>
              </ChoiceItem>
            ))}
          </ChoiceGroup>
        </Field>
      )}
    </ListState>
  );
}
