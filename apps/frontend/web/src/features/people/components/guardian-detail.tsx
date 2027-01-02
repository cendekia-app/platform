import type { Guardian } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { DetailHeader, FactGrid } from "@cendekia/ui/components/detail-header";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page } from "@cendekia/ui/components/page";
import { ArrowLeftIcon, KeyIcon, PencilSimpleIcon, PhoneIcon } from "@phosphor-icons/react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { CustomFieldsCard } from "~/components/forms/custom-fields-card";
import { hasValue } from "~/lib/has-value";
import { pinLockedText, unitZoneQuery } from "~/lib/pin-lock";

import { editGuardian, guardian } from "../hooks/guardian-api";
import {
  checkContact,
  contact,
  contactChanges,
  guardianProblem,
  pinLabel,
  pinTone,
  type ContactProblems,
  type GuardianAccess,
} from "../model/guardian";
import { ContactFields, GuardianDialog, type Outcome } from "./guardian-form";
import { GuardianLinks } from "./guardian-links";
import { GuardianPinEntry } from "./guardian-pin-entry";
import { PortalAccessCard } from "./portal-access-card";
import { focus, RecordWaiting } from "./waiting";

type Props = { unit: string; id: string; can: GuardianAccess; back: () => void };

/** One guardian: contact, PIN state and their children in this unit. Opening it is an audited read. */
export function GuardianDetail({ unit, id, can, back }: Props) {
  const [editing, edit] = useState(false);
  const [entering, enter] = useState(false);
  const detail = useQuery({
    queryKey: ["guardian-detail", unit, id],
    queryFn: () => guardian(unit, id),
    gcTime: 0,
    staleTime: Infinity,
  });
  const person = detail.data;
  const until = person?.pinStatus === "locked" ? person.pinLockedUntil : undefined;
  const zone = useQuery({ ...unitZoneQuery(unit), enabled: !!until });
  function close(outcome: Outcome) {
    edit(false);
    if (outcome === "saved") toast.success(m.family_saved());
    if (outcome) void detail.refetch();
  }
  return (
    <Page className="wrap-anywhere">
      <Block data-slot="page-header" className="flex flex-col items-start gap-3">
        <Button ref={focus} variant="ghost" onClick={back}>
          <ArrowLeftIcon aria-hidden />
          {m.student_back()}
        </Button>
        {person && (
          <DetailHeader
            className="w-full"
            visual={<Avatar name={person.fullName} size="xl" aria-hidden />}
            title={person.fullName}
            status={<Badge tone={pinTone[person.pinStatus]}>{pinLabel[person.pinStatus]()}</Badge>}
            actions={
              <Actions
                person={person}
                can={can}
                edit={() => edit(true)}
                enter={() => enter(true)}
              />
            }
          />
        )}
      </Block>
      {until && !zone.isPending && (
        <Notice tone="warning" title={pinLockedText(until, zone.data ?? "Asia/Jakarta")} />
      )}
      {!person ? (
        <RecordWaiting query={detail} explain={guardianProblem} />
      ) : (
        <>
          <Block>
            <Card>
              <CardHeader icon={<PhoneIcon />} title={m.family_contact()} />
              <CardBody>
                <FactGrid
                  items={[
                    { label: m.family_phone(), value: person.phone ?? "-" },
                    { label: m.staff_email(), value: person.email ?? "-" },
                    { label: m.staff_nik(), value: person.nikMasked ?? "-" },
                  ]}
                />
              </CardBody>
            </Card>
          </Block>
          <Block>
            <Card>
              <CardHeader title={m.family_children()} />
              <GuardianLinks
                unit={unit}
                links={person.links}
                label={(row) => row.studentName ?? "-"}
                can={can}
                replaces={m.family_replaces_any()}
                done={(outcome, action) => {
                  // A guardian without a child in this unit can no longer be opened here.
                  if (outcome === "saved" && action === "end" && person.links.length === 1) back();
                  else close(outcome);
                }}
              />
            </Card>
          </Block>
          <Block className="empty:hidden">
            <CustomFieldsCard unit={unit} entity="guardian" id={id} canEdit={can.edit} />
          </Block>
          {can.portal && (
            <Block>
              {/* Every change to the person or a link may change who is visible, so the card starts again. */}
              <PortalAccessCard key={detail.dataUpdatedAt} unit={unit} person={person} can={can} />
            </Block>
          )}
          {entering && (
            <GuardianPinEntry
              unit={unit}
              guardian={person}
              reset={person.pinStatus !== "not_set"}
              close={(done) => {
                enter(false);
                if (!done) return;
                toast.success(m.family_pin_saved());
                void detail.refetch();
              }}
            />
          )}
          {editing && <EditContact unit={unit} person={person} close={close} />}
        </>
      )}
    </Page>
  );
}

function Actions({
  person,
  can,
  edit,
  enter,
}: {
  person: Guardian;
  can: GuardianAccess;
  edit: () => void;
  enter: () => void;
}) {
  const pin =
    person.pinStatus === "not_set"
      ? can.setPin && m.family_pin_create()
      : can.resetPin && m.family_pin_reset();
  return (
    <>
      {pin && (
        <Button onClick={enter}>
          <KeyIcon aria-hidden />
          {pin}
        </Button>
      )}
      {can.edit && (
        <Button variant="primary" onClick={edit}>
          <PencilSimpleIcon aria-hidden />
          {m.pupil_edit_action()}
        </Button>
      )}
    </>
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
    mutationFn: async () => {
      if (hasValue(changes)) await editGuardian(unit, person, changes);
    },
    onSuccess: () => close("saved"),
  });
  return (
    <GuardianDialog
      title={m.family_edit()}
      note={m.family_edit_note()}
      action={m.period_save()}
      disabled={!hasValue(changes)}
      busy={save.isPending}
      error={save.error}
      close={close}
      submit={() => {
        const wrong = checkContact(value);
        setProblems(wrong);
        if (!Object.keys(wrong).length && hasValue(changes)) save.mutate();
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
