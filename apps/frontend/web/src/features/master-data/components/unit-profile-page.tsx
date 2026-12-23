import { UnitProfileTimeZone, type UnitProfile } from "@cendekia/api-client/org";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import {
  Dialog,
  DialogHeader,
  DialogBody,
  DialogContent,
  DialogFooter,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Input } from "@cendekia/ui/components/input";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";
import { PageMessage } from "~/components/states/page-message";

import { preview, readProfile, saveProfile, uploadLogo } from "../hooks/profile-api";
import { profileChange, profileError, type ProfileAccess } from "../model/profile-form";
import { Officials } from "./officials";

type Props = { unit: string; can: ProfileAccess };
const profileKey = (unit: string) => ["unit-profile", unit];

export function UnitProfilePage({ unit, can }: { unit: string | null; can: ProfileAccess }) {
  return (
    <Page>
      <PageHeader title={m.school_title()} />
      <Block className="flex flex-col gap-4">
        {!unit ? (
          <PageMessage>{m.school_choose()}</PageMessage>
        ) : can.read ? (
          <School unit={unit} can={can} />
        ) : (
          <PageMessage>{m.school_no_access()}</PageMessage>
        )}
      </Block>
    </Page>
  );
}

function School({ unit, can }: Props) {
  const profile = useQuery({
    queryKey: profileKey(unit),
    queryFn: () => readProfile(unit),
    refetchInterval: 12 * 60 * 1000,
  });
  const [editing, setEditing] = useState<UnitProfile>();
  const pdf = useMutation({ mutationFn: () => preview(unit) });
  const data = profile.data;
  if (!data)
    return profile.isError ? (
      <Button onClick={() => void profile.refetch()}>{m.period_retry()}</Button>
    ) : (
      <p>{m.school_loading()}</p>
    );
  const { address, foundationName, unit: school } = data;
  return (
    <>
      <Card>
        <CardHeader title={m.school_identity()} />
        <CardBody className="gap-3">
          <h2 className="text-xl font-semibold">{school.name}</h2>
          <p>{foundationName}</p>
          <p className="flex flex-wrap gap-4 text-muted-foreground">
            {school.npsn && <span>NPSN {school.npsn}</span>}
            {school.nsm && <span>NSM {school.nsm}</span>}
          </p>
        </CardBody>
      </Card>
      <div className="grid gap-4 lg:grid-cols-2">
        <Card>
          <CardHeader title={m.school_contact()} />
          <CardBody className="gap-3 wrap-anywhere">
            <p>
              {address
                ? [
                    address.street,
                    address.village,
                    address.district,
                    address.regency,
                    address.province,
                    address.postalCode,
                  ].join(", ")
                : "—"}
            </p>
            <dl className="grid gap-2">
              {[
                [m.school_phone(), data.phone],
                [m.school_email(), data.email],
                [m.school_website(), data.website],
                [m.school_zone(), data.timeZone],
              ].map(([label, value]) => (
                <div key={label} className="flex flex-wrap justify-between gap-2">
                  <dt className="text-muted-foreground">{label}</dt>
                  <dd>{value || "—"}</dd>
                </div>
              ))}
            </dl>
            {can.edit && (
              <Button className="mt-auto self-start" onClick={() => setEditing(data)}>
                {m.school_edit()}
              </Button>
            )}
          </CardBody>
        </Card>
        <div className="grid gap-4">
          <Card>
            <CardHeader title={m.school_letter()} />
            <CardBody className="gap-3">
              <p>{data.letterheadTagline || "—"}</p>
              <Button
                className="self-start"
                variant="secondary"
                onClick={() => pdf.mutate()}
                disabled={pdf.isPending}
              >
                {m.school_preview()}
              </Button>
              {pdf.error && <p role="alert">{profileError(pdf.error)}</p>}
            </CardBody>
          </Card>
          <Logo data={data} unit={unit} editable={can.edit && can.upload} />
        </div>
      </div>
      {can.officials && <Officials unit={unit} can={can} zone={data.timeZone} />}
      {editing && <EditProfile data={editing} unit={unit} close={() => setEditing(undefined)} />}
    </>
  );
}

function Logo({ data, unit, editable }: { data: UnitProfile; unit: string; editable: boolean }) {
  const client = useQueryClient();
  const upload = useMutation({
    mutationFn: (file: File) => uploadLogo(unit, data.version, file),
    onSuccess: (updated) => {
      client.setQueryData(profileKey(unit), updated);
    },
  });
  return (
    <Card>
      <CardHeader title={m.school_logo()} />
      <CardBody className="gap-2">
        {data.logoUrl ? (
          <img
            className="size-16 object-contain"
            src={data.logoUrl}
            alt={m.school_logo()}
            referrerPolicy="no-referrer"
          />
        ) : (
          <p>{m.school_no_logo()}</p>
        )}
        {editable && (
          <label>
            {m.school_replace()}
            <Input
              type="file"
              accept="image/png,image/jpeg"
              disabled={upload.isPending}
              onChange={(event) => {
                const file = event.target.files?.[0];
                event.target.value = "";
                if (file) upload.mutate(file);
              }}
            />
            <span className="text-sm text-muted-foreground">{m.school_logo_hint()}</span>
          </label>
        )}
        {upload.error && <p role="alert">{profileError(upload.error)}</p>}
      </CardBody>
    </Card>
  );
}

const addressFields = [
  ["street", m.school_street],
  ["village", m.school_village],
  ["district", m.school_district],
  ["regency", m.school_regency],
  ["province", m.school_province],
  ["postalCode", m.school_postal],
] as const;

function EditProfile({
  data,
  unit,
  close,
}: {
  data: UnitProfile;
  unit: string;
  close: () => void;
}) {
  const client = useQueryClient();
  const [hasAddress, setHasAddress] = useState(Boolean(data.address));
  const save = useMutation({
    mutationFn: (form: FormData) => saveProfile(unit, data.version, profileChange(form)),
    onSuccess: (updated) => {
      client.setQueryData(profileKey(unit), updated);
      close();
    },
  });
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open && !save.isPending) close();
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{m.school_edit()}</DialogTitle>
        </DialogHeader>
        <DialogBody>
          <form
            className="grid gap-3 sm:grid-cols-2"
            id="profile-editor"
            onSubmit={(e) => {
              e.preventDefault();
              save.mutate(new FormData(e.currentTarget));
            }}
            onChange={(e) => {
              const form = new FormData(e.currentTarget);
              setHasAddress(addressFields.some(([key]) => Boolean(form.get(key))));
            }}
          >
            {addressFields.map(([key, label]) => (
              <label key={key} className="min-w-0">
                {label()}
                <Input
                  name={key}
                  required={hasAddress}
                  defaultValue={data.address?.[key]}
                  maxLength={key === "street" ? 200 : 100}
                  pattern={key === "postalCode" ? "[0-9]{5}" : undefined}
                />
              </label>
            ))}
            <label>
              {m.school_phone()}
              <Input name="phone" type="tel" defaultValue={data.phone} />
            </label>
            <label>
              {m.school_email()}
              <Input name="email" type="email" defaultValue={data.email} />
            </label>
            <label>
              {m.school_website()}
              <Input name="website" type="url" defaultValue={data.website} />
            </label>
            <label>
              {m.school_zone()}
              <select
                className="block min-h-11 w-full rounded-md border px-3"
                name="zone"
                defaultValue={data.timeZone}
              >
                {Object.values(UnitProfileTimeZone).map((zone) => (
                  <option key={zone}>{zone}</option>
                ))}
              </select>
            </label>
            <label className="sm:col-span-2">
              {m.school_tagline()}
              <Input name="tagline" maxLength={200} defaultValue={data.letterheadTagline} />
            </label>
            {save.error && (
              <p className="sm:col-span-2" role="alert">
                {profileError(save.error)}
              </p>
            )}
          </form>
        </DialogBody>
        <DialogFooter>
          <Button variant="secondary" disabled={save.isPending} onClick={close}>
            {m.period_cancel()}
          </Button>
          <Button type="submit" form="profile-editor" disabled={save.isPending}>
            {m.period_save()}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
