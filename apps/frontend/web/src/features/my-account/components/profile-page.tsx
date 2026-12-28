import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogHeader,
  DialogTitle,
  DialogBody,
  DialogContent,
  DialogTrigger,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { ImagePicker } from "@cendekia/ui/components/image-picker";
import { Input } from "@cendekia/ui/components/input";
import { Page, PageHeader } from "@cendekia/ui/components/page";
import { Tag } from "@cendekia/ui/components/tag";
import { BriefcaseIcon, UserCircleIcon, CheckIcon } from "@heroicons/react/24/outline";
import { useState } from "react";
import { toast } from "sonner";

import type { AccountRepository, Snapshot } from "../model/account-repository";
import { SettingsCard, SettingsSplit } from "./settings";

type Identity = { name: string; scope: string; roles: { key: string; label: string }[] };

const maxPhoto = 5 * 1024 * 1024;

function Photo({ photo, change }: { photo: File | null; change: (file: File | null) => void }) {
  const [error, setError] = useState<string>();
  const pick = (file: File) => {
    if (file.type !== "image/png" && file.type !== "image/jpeg")
      return setError(m.account_photo_type());
    if (file.size > maxPhoto) return setError(m.account_photo_size());
    setError(undefined);
    change(file);
    toast.success(m.account_changed());
  };
  return (
    <ImagePicker
      shape="round"
      value={photo ?? "/demo/profile.svg"}
      alt=""
      action={m.account_photo()}
      hint={m.account_photo_hint()}
      error={error}
      onPick={pick}
      onRemove={photo ? () => change(null) : undefined}
    />
  );
}

const activityLabels = {
  saved: m.account_saved,
  pin_changed: m.account_pin_changed,
  verification: m.account_verification,
  ended: m.account_ended,
  preferences: m.account_preferences,
};
function ActivityHistory({ history }: { history: Snapshot["history"] }) {
  const latest = history.some((item) => item.action === "saved")
    ? m.account_recent()
    : m.account_updated();
  return (
    <Dialog>
      <DialogTrigger asChild>
        <button
          type="button"
          className="hover:underline"
          aria-label={`${latest}: ${m.account_history()}`}
        >
          {latest}
        </button>
      </DialogTrigger>
      <DialogContent size="sm" aria-describedby={undefined}>
        <DialogHeader>
          <DialogTitle>{m.account_history()}</DialogTitle>
        </DialogHeader>
        <DialogBody>
          <ul className="divide-y text-sm">
            {history.map(({ id, action, at }) => (
              <li key={id} className="flex flex-wrap justify-between gap-2 py-3">
                {activityLabels[action]()}
                <time className="text-muted-foreground" dateTime={at.toISOString()}>
                  {formatDateTime(at)}
                </time>
              </li>
            ))}
            <li className="py-3">{m.account_updated()}</li>
          </ul>
        </DialogBody>
      </DialogContent>
    </Dialog>
  );
}

export function ProfilePage({
  identity,
  repository,
}: {
  identity: Identity;
  repository: AccountRepository;
}) {
  const [account, setAccount] = useState(repository.read);
  const [profile, setProfile] = useState(account.profile);
  return (
    <Page className="lg:-mt-2">
      <PageHeader title={m.nav_profile()} />
      <SettingsSplit>
        <SettingsCard icon={UserCircleIcon} title={m.account_personal()}>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              setAccount(repository.save({ profile }, "saved"));
              toast.success(m.account_saved());
            }}
          >
            <div className="flex flex-col gap-5 p-5">
              <Photo photo={profile.photo} change={(photo) => setProfile({ ...profile, photo })} />
              <div className="grid gap-4 @3xl:grid-cols-2">
                <Field label={m.account_name()}>
                  <Input
                    required
                    value={profile.name ?? identity.name}
                    onChange={(e) => setProfile({ ...profile, name: e.target.value })}
                  />
                </Field>
                <Field label={m.account_email()}>
                  <Input
                    type="email"
                    value={profile.email}
                    onChange={(e) => setProfile({ ...profile, email: e.target.value })}
                  />
                </Field>
                <Field label={m.account_phone()} hint={m.account_hint()}>
                  <Input
                    type="tel"
                    className="tabular"
                    value={profile.phone}
                    onChange={(e) => setProfile({ ...profile, phone: e.target.value })}
                  />
                </Field>
              </div>
            </div>
            <footer className="mt-auto flex flex-wrap items-center gap-3 border-t border-border px-5 py-3 text-sm text-muted-foreground">
              <ActivityHistory history={account.history} />
              <Button variant="primary" type="submit" className="ms-auto">
                <CheckIcon />
                {m.account_save()}
              </Button>
            </footer>
          </form>
        </SettingsCard>
        <SettingsCard
          fill
          icon={BriefcaseIcon}
          title={m.account_posts()}
          fact={m.account_roles({ count: identity.roles.length })}
        >
          <ul className="flex flex-col px-4 pb-3">
            {identity.roles.map((role) => (
              <li
                key={role.key}
                className="flex flex-wrap items-center justify-between gap-3 border-b py-2.5 text-sm last:border-0"
              >
                <span className="font-medium text-foreground">{role.label}</span>
                <Tag wrap>{identity.scope}</Tag>
              </li>
            ))}
          </ul>
        </SettingsCard>
      </SettingsSplit>
    </Page>
  );
}
