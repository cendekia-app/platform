import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader, CardTitle } from "@cendekia/ui/components/card";
import { Select } from "@cendekia/ui/components/select";
import { Tag } from "@cendekia/ui/components/tag";
import { cn } from "@cendekia/ui/lib/utils";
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
import { useState } from "react";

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
  const sections = [...new Set(policies.map((p) => p.module))].map((label) => {
    const rows = policies.filter((p) => p.module === label);
    const key = rows[0]?.key.split(".")[0] ?? "";
    return {
      value: label,
      label,
      hint: m.settings_count({ count: rows.length }),
      waiting: rows.filter((p) => p.pending).length,
      Icon: icons[key] ?? AdjustmentsHorizontalIcon,
      rows,
    };
  });
  const section = sections.find((s) => s.value === selected);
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
                <span key="waiting" className="flex items-center gap-1 text-sm text-warning-ink">
                  <ClockIcon className="size-4 shrink-0" aria-hidden />
                  {m.settings_waiting({ count: pending })}
                </span>,
              ]
            : []
        }
      />
      <Block className="flex flex-col gap-4 @4xl:flex-row @4xl:items-start">
        <Select
          className="w-full @4xl:hidden"
          aria-label={m.settings_module()}
          options={sections}
          value={selected}
          onValueChange={setSelected}
        />
        <nav
          aria-label={m.settings_module()}
          className="hidden @4xl:sticky @4xl:top-4 @4xl:flex @4xl:w-72 @4xl:shrink-0 @4xl:flex-col"
        >
          {sections.map(({ label, hint, waiting, Icon }) => (
            <button
              key={label}
              type="button"
              aria-current={selected === label}
              onClick={() => setSelected(label)}
              className={cn(
                "flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-start focus-visible:ring-2 focus-visible:ring-ring",
                selected === label ? "bg-card shadow-raised" : "hover:bg-canvas-hover",
              )}
            >
              <span className="grid size-8 place-items-center rounded-md bg-card shadow-raised">
                <Icon className="size-4" aria-hidden />
              </span>
              <span className="flex-1 text-sm font-medium">
                {label}
                <span className="block text-xs text-muted-foreground">{hint}</span>
              </span>
              {waiting > 0 && <Badge tone="warning">{waiting}</Badge>}
            </button>
          ))}
        </nav>
        <div className="min-w-0 flex-1 wrap-anywhere" aria-live="polite">
          {section && (
            <Card>
              <CardHeader>
                <CardTitle>
                  <h2 className="flex items-center gap-2">
                    <section.Icon className="size-5" aria-hidden />
                    {selected}
                  </h2>
                </CardTitle>
              </CardHeader>
              <ul className="divide-y divide-border px-5 pb-2">
                {section.rows.map((p) => (
                  <PolicyRow
                    key={p.key}
                    policy={p}
                    mode={mode}
                    onEdit={() => setEdit(p)}
                    onApply={(action) => apply(p, action)}
                  />
                ))}
              </ul>
            </Card>
          )}
        </div>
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

function PolicyRow({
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
  return (
    <li className="flex min-h-16 flex-wrap items-center gap-x-4 gap-y-2 py-3 text-sm">
      <div className="min-w-0 flex-1 basis-48">
        <h3 className="font-medium">{p.label}</h3>
        <p className={p.pending ? "text-warning-ink" : "text-muted-foreground"}>
          {p.pending || p.scheduled ? (
            <>
              {p.value} → {p.pending ?? p.scheduled}
            </>
          ) : (
            m.settings_since({ date: p.effective })
          )}
        </p>
        {p.locked && <p className="text-muted-foreground">{m.settings_locked()}</p>}
      </div>
      <span className="flex flex-wrap items-center gap-2 font-semibold tabular">
        {p.isDefault && <Tag>{m.settings_default()}</Tag>}
        {p.value}
      </span>
      {p.locked ? (
        <span className="flex items-center gap-1 text-muted-foreground">
          <LockClosedIcon className="size-4" aria-hidden />
          {m.settings_fixed()}
        </span>
      ) : p.scheduled ? (
        <Badge>{m.settings_scheduled()}</Badge>
      ) : p.pending ? (
        mode === "principal" ? (
          <div className="flex flex-wrap gap-2">
            <Button onClick={() => onApply({ kind: "reject" })}>{m.settings_reject()}</Button>
            <Button variant="primary" onClick={() => onApply({ kind: "approve" })}>
              <CheckIcon />
              {m.settings_approve()}
            </Button>
          </div>
        ) : (
          <Badge tone="warning">{m.settings_pending()}</Badge>
        )
      ) : (
        mode !== "reader" && (
          <Button
            variant="ghost"
            aria-label={[
              mode === "principal" ? m.settings_edit() : m.settings_propose(),
              p.label,
            ].join(" ")}
            onClick={onEdit}
          >
            {mode === "principal" ? m.settings_edit() : m.settings_propose()}
          </Button>
        )
      )}
    </li>
  );
}
