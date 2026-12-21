import type { Guardian } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { editGuardian, guardian, unitTimeZone } from "../hooks/guardian-api";
import {
  checkContact,
  contact,
  contactChanges,
  guardianProblem,
  pinLabel,
  pinLockedText,
  type ContactProblems,
  type GuardianAccess,
} from "../model/guardian";
import { ContactFields, GuardianDialog, type Outcome } from "./guardian-form";
import { GuardianLinks } from "./guardian-links";
import { GuardianPinEntry } from "./guardian-pin-entry";
import { focus, Waiting } from "./waiting";

type Props = { unit: string; id: string; can: GuardianAccess; back: () => void };

/** One guardian: contact, PIN state and their children in this unit. Opening it is an audited read. */
export function GuardianDetail({ unit, id, can, back }: Props) {
  const [editing, edit] = useState(false);
  const [entering, enter] = useState(false);
  const [saved, setSaved] = useState<string>();
  const detail = useQuery({
    queryKey: ["guardian-detail", unit, id],
    queryFn: () => guardian(unit, id),
    gcTime: 0,
    staleTime: Infinity,
  });
  const person = detail.data;
  function close(outcome: Outcome) {
    edit(false);
    setSaved(outcome === "saved" ? m.family_saved() : undefined);
    if (outcome) void detail.refetch();
  }
  return (
    <>
      <Button ref={focus} className="justify-self-start" onClick={back}>
        {m.student_back()}
      </Button>
      {saved && <output>{saved}</output>}
      {!person ? (
        <Waiting query={detail} explain={guardianProblem} />
      ) : (
        <>
          <Identity
            unit={unit}
            person={person}
            can={can}
            edit={() => edit(true)}
            enter={() => enter(true)}
          />
          <Card>
            <CardBody>
              <h2 className="font-semibold">{m.family_children()}</h2>
              <GuardianLinks
                unit={unit}
                links={person.links}
                label={(row) => row.studentName ?? "—"}
                can={can}
                replaces={m.family_replaces_any()}
                done={(outcome, action) => {
                  // A guardian without a child in this unit can no longer be opened here.
                  if (outcome === "saved" && action === "end" && person.links.length === 1) back();
                  else close(outcome);
                }}
              />
            </CardBody>
          </Card>
          {entering && (
            <GuardianPinEntry
              unit={unit}
              guardian={person}
              reset={person.pinStatus !== "not_set"}
              close={(done) => {
                enter(false);
                setSaved(done ? m.family_pin_saved() : undefined);
                if (done) void detail.refetch();
              }}
            />
          )}
          {editing && <EditContact unit={unit} person={person} close={close} />}
        </>
      )}
    </>
  );
}

function Identity({
  unit,
  person,
  can,
  edit,
  enter,
}: {
  unit: string;
  person: Guardian;
  can: GuardianAccess;
  edit: () => void;
  enter: () => void;
}) {
  const until = person.pinStatus === "locked" ? person.pinLockedUntil : undefined;
  const zone = useQuery({
    queryKey: ["unit-time-zone", unit],
    queryFn: () => unitTimeZone(unit),
    enabled: !!until,
    staleTime: Infinity,
  });
  const pin =
    person.pinStatus === "not_set"
      ? can.setPin && m.family_pin_create()
      : can.resetPin && m.family_pin_reset();
  const facts = [
    [m.staff_nik(), person.nikMasked],
    [m.family_phone(), person.phone],
    [m.staff_email(), person.email],
  ];
  return (
    <Card>
      <CardBody className="grid gap-4">
        <div className="flex flex-wrap items-center gap-2 wrap-anywhere">
          <h2 className="text-lg font-semibold">{person.fullName}</h2>
          <Badge tone={person.pinStatus === "locked" ? "warning" : "neutral"}>
            {pinLabel[person.pinStatus]()}
          </Badge>
        </div>
        {until && !zone.isPending && <p>{pinLockedText(until, zone.data ?? "Asia/Jakarta")}</p>}
        <div className="flex flex-wrap gap-2 empty:hidden">
          {can.edit && <Button onClick={edit}>{m.pupil_edit_action()}</Button>}
          {pin && <Button onClick={enter}>{pin}</Button>}
        </div>
        <dl className="grid gap-x-8 gap-y-3 sm:grid-cols-3">
          {facts.map(([label, value]) => (
            <div key={label} className="min-w-0">
              <dt className="text-sm text-muted-foreground">{label}</dt>
              <dd className="wrap-anywhere tabular-nums">{value ?? "—"}</dd>
            </div>
          ))}
        </dl>
      </CardBody>
    </Card>
  );
}

function EditContact({
  unit,
  person,
  close,
}: {
  unit: string;
  person: Guardian;
  close: (outcome: Outcome) => void;
}) {
  const [value, setValue] = useState(() => contact(person));
  const [problems, setProblems] = useState<ContactProblems>({});
  const changes = contactChanges(value, person);
  const save = useMutation({
    gcTime: 0,
    mutationFn: () => editGuardian(unit, person, changes),
    onSuccess: () => close("saved"),
  });
  return (
    <GuardianDialog
      title={m.family_edit()}
      note={m.family_edit_note()}
      action={m.period_save()}
      disabled={!Object.keys(changes).length}
      busy={save.isPending}
      error={save.error}
      close={close}
      submit={() => {
        const wrong = checkContact(value);
        setProblems(wrong);
        if (!Object.keys(wrong).length) save.mutate();
      }}
    >
      <ContactFields
        editing
        value={value}
        problems={problems}
        change={(next) => {
          setValue(next);
          setProblems({});
          save.reset();
        }}
      />
    </GuardianDialog>
  );
}
