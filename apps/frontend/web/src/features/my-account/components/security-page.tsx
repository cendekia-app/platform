import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogFooter,
  DialogClose,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogBody,
  DialogContent,
  DialogTrigger,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { SixDigitCode } from "@cendekia/ui/components/input-otp";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Progress } from "@cendekia/ui/components/progress";
import { Switch } from "@cendekia/ui/components/switch";
import { ComputerDesktopIcon, DevicePhoneMobileIcon } from "@heroicons/react/20/solid";
import { KeyIcon, ShieldCheckIcon } from "@heroicons/react/24/outline";
import { useState } from "react";
import { toast } from "sonner";

import type { AccountRepository } from "../model/account-repository";
import { SettingsCard, SettingsSplit, SettingRow } from "./settings";

function PinDialog({ save }: { save: () => void }) {
  const [pin, setPin] = useState("");
  const [repeat, setRepeat] = useState("");
  const mismatch = repeat.length === 6 && pin !== repeat;
  return (
    <Dialog
      onOpenChange={() => {
        setPin("");
        setRepeat("");
      }}
    >
      <DialogTrigger asChild>
        <Button size="xs">{m.account_change()}</Button>
      </DialogTrigger>
      <DialogContent size="sm">
        <DialogHeader>
          <div>
            <DialogTitle>{m.account_dialog()}</DialogTitle>
            <DialogDescription>{m.account_description()}</DialogDescription>
          </div>
        </DialogHeader>
        <DialogBody className="flex flex-col gap-4">
          <Field label={m.account_new_pin()} htmlFor="new-pin">
            <SixDigitCode id="new-pin" autoComplete="off" value={pin} onChange={setPin} />
          </Field>
          <Field
            label={m.account_repeat()}
            htmlFor="repeat-pin"
            error={mismatch ? m.account_mismatch() : undefined}
          >
            <SixDigitCode
              id="repeat-pin"
              autoComplete="off"
              invalid={mismatch}
              value={repeat}
              onChange={setRepeat}
            />
          </Field>
        </DialogBody>
        <DialogFooter>
          <DialogClose asChild>
            <Button variant="ghost">{m.account_cancel()}</Button>
          </DialogClose>
          <DialogClose asChild>
            <Button
              variant="primary"
              className="ms-auto"
              disabled={pin.length !== 6 || pin !== repeat}
              onClick={save}
            >
              {m.account_save_pin()}
            </Button>
          </DialogClose>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

export function SecurityPage({ repository }: { repository: AccountRepository }) {
  const [account, setAccount] = useState(repository.read);
  const { twoStep, otherSession, pinChanged } = account;
  const score = twoStep ? 100 : 50;
  const devices = [
    {
      icon: ComputerDesktopIcon,
      name: m.account_desktop(),
      place: m.account_office(),
      at: m.account_now(),
      current: true,
    },
    {
      icon: DevicePhoneMobileIcon,
      name: m.account_mobile(),
      place: "Bandung",
      at: m.account_yesterday(),
      current: false,
    },
  ].filter((d) => d.current || otherSession);
  return (
    <Page className="lg:-mt-2">
      <PageHeader title={m.nav_security()} />
      <SettingsSplit>
        <SettingsCard icon={KeyIcon} title={m.account_access()}>
          <div className="divide-y px-5">
            <SettingRow
              title={m.account_pin()}
              description={pinChanged ? m.account_today() : m.account_previous()}
            >
              <PinDialog
                save={() => {
                  setAccount(repository.save({ pinChanged: true }, "pin_changed"));
                  toast.success(m.account_pin_changed());
                }}
              />
            </SettingRow>
            <SettingRow title={m.account_factor()} description={m.account_code()}>
              <Switch
                checked={twoStep}
                onCheckedChange={(value) =>
                  setAccount(repository.save({ twoStep: value }, "verification"))
                }
                aria-label={m.account_factor()}
              />
            </SettingRow>
          </div>
        </SettingsCard>
        <SettingsCard fill icon={ShieldCheckIcon} title={m.account_protection()}>
          <div className="flex flex-col gap-2 px-5 pb-5">
            <span className="text-3xl font-semibold tracking-tight tabular">{score}%</span>
            <Progress
              aria-label={m.account_protection()}
              value={score}
              tone={twoStep ? "primary" : "warning"}
            />
            <span className="text-sm text-muted-foreground">
              {twoStep ? m.account_enabled() : m.account_enable()}
            </span>
          </div>
        </SettingsCard>
      </SettingsSplit>
      <Block>
        <SettingsCard
          icon={ComputerDesktopIcon}
          title={m.account_devices()}
          fact={m.account_count({ count: devices.length })}
        >
          <ul className="flex flex-col px-4 pb-3">
            {devices.map((d) => (
              <li
                key={d.name}
                className="flex items-center gap-3 border-b py-3 text-sm last:border-0"
              >
                <span className="grid size-9 shrink-0 place-items-center rounded-lg bg-subtle text-muted-foreground ring-hairline">
                  <d.icon className="size-4" />
                </span>
                <span className="min-w-0 flex-1 truncate font-medium text-foreground">
                  {d.name}
                </span>
                <span className="hidden w-32 text-muted-foreground @xl:block">{d.place}</span>
                <span className="hidden w-32 text-muted-foreground tabular @xl:block">{d.at}</span>
                {d.current ? (
                  <Badge tone="success">{m.account_current()}</Badge>
                ) : (
                  <Button
                    size="xs"
                    variant="danger"
                    onClick={() => {
                      setAccount(repository.save({ otherSession: false }, "ended"));
                      toast.success(m.account_ended());
                    }}
                  >
                    {m.account_end()}
                  </Button>
                )}
              </li>
            ))}
          </ul>
        </SettingsCard>
      </Block>
    </Page>
  );
}
