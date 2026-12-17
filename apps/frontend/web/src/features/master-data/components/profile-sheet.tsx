import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Input } from "@cendekia/ui/components/input";
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetBody,
  SheetDescription,
  SheetFooter,
} from "@cendekia/ui/components/sheet";
import { useState } from "react";

import { validProfile, type Profile } from "../model/unit-repository";

type Key = Exclude<keyof Profile, "archived" | "id" | "version">;
export const labels = {
  name: m.institution_units_name,
  npsn: () => "NPSN",
  nsm: () => "NSM",
  status: m.institution_units_status,
  source: m.institution_units_source,
  principal: m.institution_units_principal,
  accreditation: m.institution_units_accreditation,
  until: m.institution_units_until,
  permit: m.institution_units_permit,
  founded: m.institution_units_founded,
  address: m.institution_units_address,
  village: m.institution_units_village,
  district: m.institution_units_district,
  lat: m.institution_units_lat,
  lng: m.institution_units_lng,
  schedule: m.institution_units_schedule,
  curriculum: m.institution_units_curriculum,
  electricity: m.institution_units_electricity,
  internet: m.institution_units_internet,
  water: m.institution_units_water,
};
const groups: [() => string, Key[]][] = [
  [m.institution_units_identity, ["name", "npsn", "nsm", "status", "source", "principal"]],
  [m.institution_units_legal, ["accreditation", "until", "permit", "founded"]],
  [m.institution_units_location, ["address", "village", "district", "lat", "lng"]],
  [m.institution_units_period, ["schedule", "curriculum", "electricity", "internet", "water"]],
];
export function ProfileSheet({
  row,
  save,
  close,
}: {
  row: Profile;
  save?: (p: Profile) => void;
  close: () => void;
}) {
  const [draft, setDraft] = useState(row);
  const options: Partial<Record<Key, string[]>> = {
    status: [m.institution_units_private(), m.institution_units_public()],
    source: ["Dapodik", "EMIS"],
    accreditation: ["A", "B", "C", m.institution_units_none()],
    schedule: [
      m.institution_units_morning(),
      m.institution_units_afternoon(),
      m.institution_units_both(),
      m.institution_units_full(),
    ],
    water: [m.institution_units_enough(), m.institution_units_low(), m.institution_units_absent()],
  };
  return (
    <Sheet
      open
      onOpenChange={(open) => {
        if (!open) close();
      }}
    >
      <SheetContent className="wrap-anywhere">
        <SheetHeader>
          <SheetTitle>{row.name || m.institution_units_add()}</SheetTitle>
          <SheetDescription>{m.institution_units_demo()}</SheetDescription>
        </SheetHeader>
        <SheetBody>
          {groups.map(([title, keys]) => (
            <fieldset key={title()} className="mb-5 grid min-w-0 gap-3">
              <legend className="mb-2 font-semibold">{title()}</legend>
              {keys.map((key) => (
                <label key={key} className="grid min-w-0 gap-1 text-sm">
                  {labels[key]()}
                  {options[key] ? (
                    <select
                      disabled={!save}
                      className="min-h-11 rounded-lg border bg-background px-2"
                      value={draft[key]}
                      onChange={(e) => setDraft({ ...draft, [key]: e.target.value })}
                    >
                      {options[key].map((v) => (
                        <option key={v}>{v}</option>
                      ))}
                    </select>
                  ) : (
                    <Input
                      readOnly={!save}
                      required={key === "name"}
                      type={key === "until" ? "date" : "text"}
                      value={draft[key] ?? ""}
                      onChange={(e) => setDraft({ ...draft, [key]: e.target.value })}
                    />
                  )}
                </label>
              ))}
            </fieldset>
          ))}
          {!validProfile(draft) && (
            <p role="alert" className="text-danger-ink">
              {m.institution_units_invalid()}
            </p>
          )}
        </SheetBody>
        {save && (
          <SheetFooter className="flex-wrap">
            {row.id && (
              <Button onClick={() => save({ ...row, archived: !row.archived })}>
                {row.archived ? m.institution_units_restore() : m.institution_units_hide()}
              </Button>
            )}
            <Button variant="primary" disabled={!validProfile(draft)} onClick={() => save(draft)}>
              {m.institution_units_save()}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}
