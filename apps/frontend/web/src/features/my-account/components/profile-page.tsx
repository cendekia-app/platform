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
import { Input } from "@cendekia/ui/components/input";
import { Tag } from "@cendekia/ui/components/tag";
import { BriefcaseIcon, UserCircleIcon, CheckIcon } from "@heroicons/react/24/outline";
import { useRef, useEffect, useState } from "react";
import { toast } from "sonner";

import { Page, PageHeader } from "~/components/page/page";

import type { AccountRepository, Snapshot } from "../model/account-repository";
import { SettingsCard, SettingsSplit } from "./settings";

type Identity = { name: string; scope: string; roles: { key: string; label: string }[] };

function Photo({ photo, change }: { photo: File | null; change: (file: File | null) => void }) {
  const avatar = useRef<HTMLImageElement>(null);
  useEffect(() => {
    const image = avatar.current;
    if (!image || !photo) return undefined;
    const url = URL.createObjectURL(photo);
    image.src = url;
    return () => {
      image.src = "/demo/profile.svg";
      URL.revokeObjectURL(url);
    };
  }, [photo]);
  return (
    <div className="flex items-center gap-4">
      <img
        ref={avatar}
        src="/demo/profile.svg"
        alt=""
        className="size-12 shrink-0 rounded-full object-cover ring-hairline"
      />
      <div className="flex flex-wrap gap-2">
        <Button size="xs" asChild>
          <label className="cursor-pointer has-focus-visible:shadow-focus">
            {m.account_photo()}
            <input
              type="file"
              accept="image/*"
              className="sr-only"
              onChange={(e) => {
                const file = e.target.files?.[0];
                e.target.value = "";
                if (file?.type.startsWith("image/")) {
                  change(file);
                  toast.success(m.account_changed());
                }
              }}
            />
          </label>
        </Button>
        {photo && (
          <Button size="xs" variant="ghost" onClick={() => change(null)}>
            {m.account_remove()}
          </Button>
        )}
      </div>
    </div>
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
  return (
    <Dialog>
      <DialogTrigger className="hover:underline" aria-label={m.account_history()}>
        {history.some((item) => item.action === "saved") ? m.account_recent() : m.account_updated()}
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
                <Tag className="h-auto max-w-full rounded-md py-0.5 whitespace-normal">
                  {identity.scope}
                </Tag>
              </li>
            ))}
          </ul>
        </SettingsCard>
      </SettingsSplit>
    </Page>
  );
}
