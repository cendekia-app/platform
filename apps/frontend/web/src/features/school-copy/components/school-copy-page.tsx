import type { Export } from "@cendekia/api-client/importer";
import { formatDateTime, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import {
  BooksIcon,
  CalendarBlankIcon,
  ChartBarIcon,
  CaretDownIcon,
  CloudArrowDownIcon,
  DownloadSimpleIcon,
  FileZipIcon,
  MegaphoneIcon,
  StudentIcon,
  WalletIcon,
  type Icon,
} from "@phosphor-icons/react";
import { useQueryClient } from "@tanstack/react-query";
import { useId, useRef, useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { useCommand } from "~/components/forms/use-command";
import { PageMessage } from "~/components/states/page-message";
import { ProofCancelled, useWithProof } from "~/providers/identity-proof";

import { copiesKey, schoolCopyApi, useCopies } from "../hooks/school-copy-api";
import { copyState, isMaking } from "../model/school-copy";

const contents: { icon: Icon; title: () => string; detail: () => string }[] = [
  { icon: StudentIcon, title: m.copy_people, detail: m.copy_people_detail },
  { icon: CalendarBlankIcon, title: m.copy_classes, detail: m.copy_classes_detail },
  { icon: ChartBarIcon, title: m.copy_grades, detail: m.copy_grades_detail },
  { icon: WalletIcon, title: m.copy_money, detail: m.copy_money_detail },
  { icon: BooksIcon, title: m.copy_books, detail: m.copy_books_detail },
  { icon: MegaphoneIcon, title: m.copy_rules, detail: m.copy_rules_detail },
];

/** The school takes its own data with it: one archive, made on request and kept for a day (spec 0050). */
export function SchoolCopyPage({ unit }: { unit: string | null }) {
  if (unit) return <SchoolCopy unit={unit} />;
  return (
    <Page>
      <PageHeader title={m.nav_data_export()} />
      <Block>
        <PageMessage>{m.copy_pick_unit()}</PageMessage>
      </Block>
    </Page>
  );
}

const reasons = [
  [
    m.copy_restricted,
    [m.copy_aid_reason, m.copy_notes_reason, m.copy_messages_reason, m.copy_identity_reason],
  ],
  [m.copy_security, [m.copy_security_reason, m.copy_checks_reason]],
  [m.copy_derived, [m.copy_derived_reason]],
  [
    m.copy_system,
    [
      m.copy_counters_reason,
      m.copy_period_reason,
      m.copy_work_reason,
      m.copy_service_reason,
      m.copy_integrations_reason,
      m.copy_platform_reason,
    ],
  ],
] as const;

function Exclusions() {
  const [expanded, setExpanded] = useState(false);
  const id = useId();
  return (
    <div className="border-t px-5 pt-4 text-sm">
      <h3 className="font-medium">{m.copy_left_out()}</h3>
      <p className="mt-1">{m.copy_nik()}</p>
      <ul className="mt-2 list-disc space-y-1 pl-5">
        {[m.copy_no_secrets, m.copy_no_notes, m.copy_no_messages].map((line) => (
          <li key={line()}>{line()}</li>
        ))}
      </ul>
      <Button
        variant="link"
        className="my-2 min-h-11"
        aria-expanded={expanded}
        aria-controls={id}
        onClick={() => setExpanded(!expanded)}
      >
        {m.copy_reasons()}
        <CaretDownIcon aria-hidden className={expanded ? "rotate-180" : undefined} />
      </Button>
      <div id={id} hidden={!expanded} className="max-w-prose space-y-4 pb-4">
        {reasons.map(([title, lines]) => (
          <div key={title()}>
            <h4 className="font-medium">{title()}</h4>
            <ul className="mt-1 list-disc space-y-2 pl-5 text-muted-foreground">
              {lines.map((line) => (
                <li key={line()}>{line()}</li>
              ))}
            </ul>
          </div>
        ))}
      </div>
    </div>
  );
}

function SchoolCopy({ unit }: { unit: string }) {
  const disclosure = useRef<HTMLHeadingElement>(null);
  const [reviewing, setReviewing] = useState(false);
  const client = useQueryClient();
  const withProof = useWithProof();
  const copies = useCopies(unit);
  const busy = copies.data?.some(isMaking) ?? false;
  const making = useCommand({
    send: async (key) => proven(withProof(() => schoolCopyApi.make(unit, key).then(() => true))),
    done: (made) => {
      if (made) toast.success(m.copy_started());
      void client.invalidateQueries({ queryKey: copiesKey(unit) });
    },
  });
  const review = (
    <Button
      variant="primary"
      onClick={() => {
        setReviewing(true);
        disclosure.current?.focus({ preventScroll: true });
        disclosure.current?.scrollIntoView({ block: "start" });
      }}
    >
      {m.copy_review()}
    </Button>
  );
  const make = (
    <Button
      variant="primary"
      loading={making.busy}
      disabled={busy}
      onClick={() => making.run(undefined)}
    >
      <CloudArrowDownIcon aria-hidden />
      {m.copy_make()}
    </Button>
  );
  return (
    <Page>
      <PageHeader
        title={m.nav_data_export()}
        actions={<span className="contents max-sm:hidden">{review}</span>}
      />
      <Block>
        <Card>
          <CardHeader icon={<CloudArrowDownIcon />} title={m.copy_history()} />
          <ListState
            query={copies}
            explain={errorMessage}
            empty={
              copies.data?.length === 0 ? (
                <EmptyState
                  icon={<CloudArrowDownIcon />}
                  title={m.copy_none()}
                  description={m.copy_none_hint()}
                />
              ) : undefined
            }
          >
            {(list) => (
              <ul className="mt-2 divide-y border-t">
                {list.map((copy) => (
                  <CopyRow key={copy.id} unit={unit} copy={copy} />
                ))}
              </ul>
            )}
          </ListState>
        </Card>
      </Block>
      <Block>
        <Card>
          <CardHeader icon={<FileZipIcon />} title={m.copy_contents()} />
          <ul className="grid gap-x-8 gap-y-5 px-5 py-4 sm:grid-cols-2 xl:grid-cols-3">
            {contents.map(({ icon: Glyph, title, detail }) => (
              <li key={title()} className="flex gap-3">
                <Glyph aria-hidden className="mt-0.5 size-5 shrink-0 text-primary" />
                <span className="min-w-0 text-sm">
                  <span className="block font-medium">{title()}</span>
                  <span className="text-muted-foreground">{detail()}</span>
                </span>
              </li>
            ))}
          </ul>
          <div className="border-t px-5 py-4 text-sm">
            <h3 ref={disclosure} tabIndex={-1} className="font-medium">
              {m.copy_sensitive()}
            </h3>
            <p className="mt-1 max-w-prose">{m.copy_sensitive_detail()}</p>
          </div>
          <Exclusions />
          <div className="flex flex-col items-stretch gap-2 px-5 pt-1 pb-5 sm:items-end">
            {making.failure && (
              <p role="alert" className="text-sm text-destructive-ink">
                {making.failure}
              </p>
            )}
            {make}
          </div>
        </Card>
      </Block>
      {!reviewing && <ActionDock>{review}</ActionDock>}
    </Page>
  );
}

/** Closing the identity question is a change of mind, so nothing failed. */
const proven = (work: Promise<boolean>) =>
  work.catch((error: unknown) => {
    if (error instanceof ProofCancelled) return false;
    throw error;
  });

function CopyRow({ unit, copy }: { unit: string; copy: Export }) {
  const withProof = useWithProof();
  const state = copyState(copy);
  const download = useCommand({
    send: () =>
      proven(
        withProof(async () => {
          window.location.assign(await schoolCopyApi.link(unit, copy.id));
          return true;
        }),
      ),
    done: () => undefined,
  });
  return (
    <li className="flex flex-wrap items-center gap-x-4 gap-y-3 px-5 py-3.5">
      <div className="min-w-0 flex-1 basis-56 text-sm">
        <p className="flex flex-wrap items-center gap-2">
          <span className="font-medium tabular">{formatDateTime(new Date(copy.createdAt))}</span>
          <Badge tone={state.tone}>{state.label}</Badge>
        </p>
        <p className="mt-1 text-muted-foreground">
          {copy.rowCount !== undefined && (
            <span className="tabular">{m.copy_rows({ count: formatNumber(copy.rowCount) })} </span>
          )}
          {state.detail}
        </p>
        {download.failure && (
          <p role="alert" className="mt-1 text-destructive-ink">
            {download.failure}
          </p>
        )}
      </div>
      {copy.status === "succeeded" && (
        <Button loading={download.busy} onClick={() => download.run(undefined)}>
          <DownloadSimpleIcon aria-hidden />
          {m.copy_download()}
        </Button>
      )}
    </li>
  );
}
