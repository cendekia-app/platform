import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { Switch } from "@cendekia/ui/components/switch";
import { BellIcon, PaperAirplaneIcon } from "@heroicons/react/24/outline";
import { useState } from "react";
import { toast } from "sonner";

import type { AccountRepository } from "../model/account-repository";
import { SettingsCard, SettingsSplit, SettingRow } from "./settings";

function categories(role: string | undefined) {
  switch (role) {
    case "treasurer":
      return [
        { id: "handover", title: m.account_handover(), description: m.account_handover_detail() },
        {
          id: "withdrawal",
          title: m.account_withdrawal(),
          description: m.account_withdrawal_detail(),
        },
        { id: "closing", title: m.account_closing(), description: m.account_closing_detail() },
      ];
    case "homeroom_teacher":
      return [
        { id: "counted", title: m.account_counted(), description: m.account_counted_detail() },
        { id: "status", title: m.account_status(), description: m.account_status_detail() },
        { id: "reminder", title: m.account_reminder(), description: m.account_reminder_detail() },
      ];
    case "principal":
      return [
        { id: "approval", title: m.account_approval(), description: m.account_approval_detail() },
        { id: "weekly", title: m.account_weekly(), description: m.account_weekly_detail() },
        {
          id: "difference",
          title: m.account_difference(),
          description: m.account_difference_detail(),
        },
      ];
    case "foundation_board":
      return [
        { id: "summary", title: m.account_summary(), description: m.account_summary_detail() },
        { id: "rules", title: m.account_rules(), description: m.account_rules_detail() },
        { id: "user", title: m.account_user(), description: m.account_user_detail() },
      ];
    default:
      return [
        { id: "tasks", title: m.account_tasks(), description: m.account_tasks_detail() },
        { id: "events", title: m.account_events(), description: m.account_events_detail() },
        { id: "school", title: m.account_school(), description: m.account_school_detail() },
      ];
  }
}

export function NotificationsPage({
  role,
  repository,
}: {
  role: string | undefined;
  repository: AccountRepository;
}) {
  const [{ channel, muted }, setAccount] = useState(repository.read);
  const list = categories(role);
  const count = list.filter((item) => !muted.includes(item.id)).length;
  const options = [
    { value: "wa", label: m.account_wa() },
    { value: "email", label: m.account_mail() },
    { value: "app", label: m.account_app() },
  ];
  return (
    <Page className="lg:-mt-2">
      <PageHeader title={m.nav_my_notifications()} />
      <SettingsSplit>
        <SettingsCard
          icon={BellIcon}
          title={m.account_news()}
          fact={m.account_active({ count, total: list.length })}
        >
          <div className="divide-y px-5">
            {list.map(({ id, title, description }) => (
              <SettingRow key={id} title={title} description={description}>
                <Switch
                  aria-label={title}
                  checked={!muted.includes(id)}
                  onCheckedChange={(on) =>
                    setAccount(
                      repository.save(
                        { muted: on ? muted.filter((key) => key !== id) : [...muted, id] },
                        "preferences",
                      ),
                    )
                  }
                />
              </SettingRow>
            ))}
          </div>
        </SettingsCard>
        <SettingsCard fill icon={PaperAirplaneIcon} title={m.account_channel()}>
          <div className="flex flex-col gap-3 px-5 pb-5">
            <Select
              value={channel}
              onValueChange={(value) =>
                setAccount(repository.save({ channel: value }, "preferences"))
              }
              aria-label={m.account_channel()}
              options={options}
            />
            <Button
              size="xs"
              className="self-start"
              onClick={() => toast.success(m.account_sent())}
            >
              {m.account_send()}
            </Button>
          </div>
        </SettingsCard>
      </SettingsSplit>
    </Page>
  );
}
