import { UnitProfileTimeZone, type UnitProfile } from "@cendekia/api-client/org";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { ImagePicker } from "@cendekia/ui/components/image-picker";
import { Input } from "@cendekia/ui/components/input";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { BuildingsIcon, FilePdfIcon, PencilSimpleIcon } from "@phosphor-icons/react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { ListState } from "~/components/directory/directory-card";
import { PageMessage } from "~/components/states/page-message";

import { preview, readProfile, saveProfile, uploadLogo } from "../hooks/profile-api";
import { profileChange, profileError, type ProfileAccess } from "../model/profile-form";
import { Officials } from "./officials";

type Props = { unit: string; can: ProfileAccess };
const profileKey = (unit: string) => ["unit-profile", unit];

export function UnitProfilePage({ unit, can }: { unit: string | null; can: ProfileAccess }) {
  if (unit && can.read) return <School key={unit} unit={unit} can={can} />;
  return (
    <Page>
      <PageHeader title={m.school_title()} />
      <Block>
        <PageMessage>{unit ? m.school_no_access() : m.school_choose()}</PageMessage>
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
  const edit = data && can.edit && (
    <Button variant="primary" onClick={() => setEditing(data)}>
      <PencilSimpleIcon aria-hidden />
      {m.school_edit()}
    </Button>
  );
  return (
    <Page>
      <PageHeader
        title={m.school_title()}
        actions={edit && <span className="contents max-sm:hidden">{edit}</span>}
      />
      {data ? (
        <>
          {pdf.error && <Notice tone="danger" title={profileError(pdf.error)} />}
          <Block className="grid gap-3 @4xl:grid-cols-3">
            <Card className="@4xl:col-span-2">
              <CardHeader
                icon={<BuildingsIcon />}
                title={data.unit.name}
                description={data.foundationName}
              />
              <CardBody>
                <FactGrid
                  items={[
                    { label: "NPSN", value: data.unit.npsn || "-" },
                    { label: "NSM", value: data.unit.nsm || "-" },
                    { label: m.school_phone(), value: data.phone || "-" },
                    { label: m.school_email(), value: data.email || "-" },
                    { label: m.school_website(), value: data.website || "-" },
                    { label: m.school_zone(), value: zoneLabel[data.timeZone] },
                    { label: m.school_address(), value: addressText(data) },
                  ]}
                />
              </CardBody>
            </Card>
            <Card>
              <CardHeader title={m.school_letter()} />
              <CardBody className="gap-4">
                <Logo data={data} unit={unit} editable={can.edit && can.upload} />
                {data.letterheadTagline && <p className="text-sm">{data.letterheadTagline}</p>}
                <Button
                  className="mt-auto self-start"
                  onClick={() => pdf.mutate()}
                  loading={pdf.isPending}
                >
                  <FilePdfIcon aria-hidden />
                  {m.school_preview()}
                </Button>
              </CardBody>
            </Card>
          </Block>
          {can.officials && (
            <Block>
              <Officials unit={unit} can={can} zone={data.timeZone} />
            </Block>
          )}
        </>
      ) : (
        <Block>
          <Card>
            <ListState query={profile} explain={profileError}>
              {() => null}
            </ListState>
          </Card>
        </Block>
      )}
      {edit && <ActionDock>{edit}</ActionDock>}
      {editing && <EditProfile data={editing} unit={unit} close={() => setEditing(undefined)} />}
    </Page>
  );
}

const zoneLabel: Record<UnitProfile["timeZone"], string> = {
  "Asia/Jakarta": "WIB",
  "Asia/Makassar": "WITA",
  "Asia/Jayapura": "WIT",
};

function addressText({ address }: UnitProfile) {
  if (!address) return "-";
  const { street, village, district, regency, province, postalCode } = address;
  return [street, village, district, regency, province, postalCode].join(", ");
}

function Logo({ data, unit, editable }: { data: UnitProfile; unit: string; editable: boolean }) {
  const client = useQueryClient();
  const upload = useMutation({
    mutationFn: (file: File) => uploadLogo(unit, data.version, file),
    onSuccess: (updated) => {
      client.setQueryData(profileKey(unit), updated);
    },
  });
  if (!editable)
    return data.logoUrl ? (
      <img
        className="size-20 rounded-xl border bg-card object-contain p-2"
        src={data.logoUrl}
        alt={m.school_logo()}
        referrerPolicy="no-referrer"
      />
    ) : (
      <p className="text-sm text-muted-foreground">{m.school_no_logo()}</p>
    );
  return (
    <ImagePicker
      value={data.logoUrl}
      alt={m.school_logo()}
      action={data.logoUrl ? m.school_change_logo() : m.school_replace()}
      hint={m.school_logo_hint()}
      error={upload.error && profileError(upload.error)}
      busy={upload.isPending}
      onPick={(file) => upload.mutate(file)}
    />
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
  const { errors, check, clear } = useFormCheck();
  const [hasAddress, setHasAddress] = useState(Boolean(data.address));
  const save = useMutation({
    mutationFn: (form: FormData) => saveProfile(unit, data.version, profileChange(form)),
    onSuccess: (updated) => {
      client.setQueryData(profileKey(unit), updated);
      close();
    },
  });
  const contact = (
    [
      ["phone", m.school_phone, "tel", data.phone],
      ["email", m.school_email, "email", data.email],
      ["website", m.school_website, "url", data.website],
    ] as const
  ).map(([key, label, type, value]) => (
    <Field key={key} label={label()} optional error={errors[key]}>
      <Input name={key} type={type} defaultValue={value} />
    </Field>
  ));
  return (
    <Dialog open onOpenChange={(open) => !open && !save.isPending && close()}>
      <DialogContent size="lg" aria-describedby={undefined}>
        <DialogHeader>
          <DialogTitle>{m.school_edit()}</DialogTitle>
        </DialogHeader>
        <DialogBody>
          <form
            className="flex flex-col gap-6"
            id="profile-editor"
            noValidate
            onSubmit={(e) => {
              e.preventDefault();
              if (check(e.currentTarget)) save.mutate(new FormData(e.currentTarget));
            }}
            onChange={(e) => {
              clear();
              const form = new FormData(e.currentTarget);
              setHasAddress(addressFields.some(([key]) => Boolean(form.get(key))));
            }}
          >
            <section className="flex flex-col gap-4">
              <h3 className="text-md font-semibold">{m.school_address()}</h3>
              <div className="grid gap-4 sm:grid-cols-2">
                {addressFields.map(([key, label]) => (
                  <Field
                    key={key}
                    label={label()}
                    error={errors[key]}
                    className={key === "street" ? "sm:col-span-2" : undefined}
                  >
                    <Input
                      name={key}
                      required={hasAddress}
                      defaultValue={data.address?.[key]}
                      maxLength={key === "street" ? 200 : 100}
                      pattern={key === "postalCode" ? "[0-9]{5}" : undefined}
                      title={key === "postalCode" ? m.staff_digits({ count: 5 }) : undefined}
                    />
                  </Field>
                ))}
              </div>
            </section>
            <section className="flex flex-col gap-4">
              <h3 className="text-md font-semibold">{m.family_contact()}</h3>
              <div className="grid gap-4 sm:grid-cols-2">
                {contact}
                <Field label={m.school_zone()}>
                  <Select
                    name="zone"
                    defaultValue={data.timeZone}
                    options={Object.values(UnitProfileTimeZone).map((zone) => ({
                      value: zone,
                      label: zoneLabel[zone],
                    }))}
                  />
                </Field>
              </div>
            </section>
            <Field label={m.school_tagline()} optional>
              <Input name="tagline" maxLength={200} defaultValue={data.letterheadTagline} />
            </Field>
            {save.error && <Notice tone="danger" title={profileError(save.error)} />}
          </form>
        </DialogBody>
        <DialogFooter>
          <Button variant="ghost" disabled={save.isPending} onClick={close}>
            {m.period_cancel()}
          </Button>
          <Button
            variant="primary"
            className="sm:ml-auto"
            type="submit"
            form="profile-editor"
            loading={save.isPending}
          >
            {m.period_save()}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
