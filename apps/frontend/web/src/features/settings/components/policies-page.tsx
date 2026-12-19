import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader, CardFooter } from "@cendekia/ui/components/card";
import { Tag } from "@cendekia/ui/components/tag";
import { ArrowRightIcon } from "@heroicons/react/20/solid";
import {
  AcademicCapIcon,
  AdjustmentsHorizontalIcon,
  BanknotesIcon,
  BookmarkSquareIcon,
  CheckIcon,
  ClockIcon,
  FingerPrintIcon,
  LockClosedIcon,
  TableCellsIcon,
  WalletIcon,
} from "@heroicons/react/24/outline";
import { useState, type ReactNode } from "react";

import { OptionRow, SettingsSplit, type SplitSection } from "~/components/common/settings-split";
import { Block, Page, PageHeader } from "~/components/page/page";

import { useSettings } from "../hooks/use-settings";
import type { Policy, SettingsSnapshot } from "../model/settings-repository";
import { simulatePolicy, type Action, type Mode } from "../model/simulate-policy";
import { ProposeSheet } from "./propose-sheet";
import { SettingsState } from "./settings-state";

const icons: Record<string, typeof WalletIcon> = {
  finance: WalletIcon,
  billing: BanknotesIcon,
  attendance: FingerPrintIcon,
  assessment: AcademicCapIcon,
  library: BookmarkSquareIcon,
  people: TableCellsIcon,
};
export interface PoliciesPageProps {
  canApprove?: boolean;
  canPropose?: boolean;
  canDemoWrite?: boolean;
}

export function PoliciesPage({
  canApprove = false,
  canPropose = false,
  canDemoWrite = false,
}: PoliciesPageProps = {}) {
  const { unit, query } = useSettings();
  // The demo shell grants a generic create permission for every writable resource.
  const mode: Mode = canApprove
    ? "principal"
    : canPropose || (import.meta.env.VITE_API_MOCK === "true" && canDemoWrite)
      ? "operator"
      : "reader";
  if (!query.data?.policies.length) return <SettingsState title={m.nav_rules()} query={query} />;
  return <PolicyList key={JSON.stringify([unit, mode])} settings={query.data} mode={mode} />;
}

export function PolicyList({ settings, mode }: { settings: SettingsSnapshot; mode: Mode }) {
  const [policies, setPolicies] = useState(settings.policies);
  const [selected, setSelected] = useState(policies[0]?.module ?? "");
  const [edit, setEdit] = useState<Policy | null>(null);
  const pending = policies.filter((p) => p.pending).length;
  const groups = [...new Set(policies.map((p) => p.module))].map((label) => {
    const rows = policies.filter((p) => p.module === label);
    const key = rows[0]?.key.split(".")[0] ?? "";
    const Icon = icons[key] ?? AdjustmentsHorizontalIcon;
    const waiting = rows.filter((p) => p.pending).length;
    return {
      key: label,
      label,
      icon: <Icon />,
      sub: m.settings_count({ count: rows.length }),
      flag: waiting > 0 ? <Badge tone="warning">{waiting}</Badge> : undefined,
      rows,
    };
  });
  const sections: SplitSection[] = groups.map(({ key, label, icon, sub, flag }) => ({
    key,
    label,
    icon,
    sub,
    flag,
  }));
  const section = groups.find((s) => s.key === selected);
  function apply(policy: Policy, action: Action) {
    setPolicies((previous) =>
      previous.map((p) => (p.key === policy.key ? simulatePolicy(p, mode, action) : p)),
    );
    setEdit(null);
  }
  return (
    <Page>
      <PageHeader
        title={m.nav_rules()}
        meta={
          pending
            ? [
                <span
                  key="waiting"
                  className="inline-flex min-h-6 items-center gap-1.5 rounded-full bg-warning-soft px-2 py-0.5 text-xs text-warning-ink [&_svg]:size-3.5 [&_svg]:shrink-0"
                >
                  <ClockIcon className="text-warning" aria-hidden />
                  <span>{m.settings_waiting({ count: pending })}</span>
                </span>,
              ]
            : []
        }
      />
      <Block>
        <SettingsSplit
          label={m.settings_module()}
          sections={sections}
          value={selected}
          onChange={setSelected}
        >
          {section && (
            <Card key={selected}>
              <CardHeader icon={section.icon} title={selected} />
              <ul className="flex flex-col divide-y divide-border px-5 pb-2">
                {section.rows.map((p) => (
                  <PolicyOptionRow
                    key={p.key}
                    policy={p}
                    mode={mode}
                    onEdit={() => setEdit(p)}
                    onApply={(action) => apply(p, action)}
                  />
                ))}
              </ul>
              {section.rows.some((p) => p.locked) && (
                <CardFooter className="mt-auto">
                  <LockClosedIcon className="size-4 shrink-0" />
                  {m.settings_locked()}
                </CardFooter>
              )}
            </Card>
          )}
        </SettingsSplit>
      </Block>
      {edit && (
        <ProposeSheet
          policy={edit}
          decide={mode === "principal"}
          today={settings.today}
          close={() => setEdit(null)}
          submit={(action) => apply(edit, action)}
        />
      )}
    </Page>
  );
}

function policySub(p: Policy): ReactNode {
  if (p.pending || p.scheduled) {
    return (
      <span className="inline-flex items-center gap-1.5">
        {p.value}
        <ArrowRightIcon className="size-3" aria-hidden />
        {p.pending ?? p.scheduled}
      </span>
    );
  }
  return m.settings_since({ date: p.effective });
}

function policyValue(p: Policy): ReactNode {
  return (
    <span className="flex items-center gap-2">
      {p.isDefault && <Tag>{m.settings_default()}</Tag>}
      {p.value}
    </span>
  );
}

function PolicyOptionRow({
  policy: p,
  mode,
  onEdit,
  onApply,
}: {
  policy: Policy;
  mode: Mode;
  onEdit: () => void;
  onApply: (action: Action) => void;
}) {
  let control: ReactNode;
  if (p.locked) {
    control = (
      <span className="flex w-24 items-center justify-end gap-1.5 text-xs text-muted-foreground">
        <LockClosedIcon className="size-3.5" aria-hidden />
        {m.settings_fixed()}
      </span>
    );
  } else if (p.scheduled) {
    control = (
      <span className="flex w-24 justify-end">
        <Badge>{m.settings_scheduled()}</Badge>
      </span>
    );
  } else if (p.pending) {
    control =
      mode === "principal" ? (
        <>
          <Button size="sm" onClick={() => onApply({ kind: "reject" })}>
            {m.settings_reject()}
          </Button>
          <Button size="sm" variant="primary" onClick={() => onApply({ kind: "approve" })}>
            <CheckIcon />
            {m.settings_approve()}
          </Button>
        </>
      ) : (
        <span className="flex w-24 justify-end">
          <Badge tone="warning">{m.settings_pending()}</Badge>
        </span>
      );
  } else if (mode !== "reader") {
    control = (
      <Button
        size="sm"
        variant="ghost"
        className="w-24"
        aria-label={[mode === "principal" ? m.settings_edit() : m.settings_propose(), p.label].join(
          " ",
        )}
        onClick={onEdit}
      >
        {mode === "principal" ? m.settings_edit() : m.settings_propose()}
      </Button>
    );
  }

  return (
    <OptionRow
      label={p.label}
      sub={policySub(p)}
      tone={p.pending ? "pending" : undefined}
      value={policyValue(p)}
      control={control}
    />
  );
}
