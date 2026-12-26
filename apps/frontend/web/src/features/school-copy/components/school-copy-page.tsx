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
  CloudArrowDownIcon,
  DownloadSimpleIcon,
  FileZipIcon,
  MegaphoneIcon,
  StudentIcon,
  WalletIcon,
  type Icon,
} from "@phosphor-icons/react";
import { useQueryClient } from "@tanstack/react-query";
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

function SchoolCopy({ unit }: { unit: string }) {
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
        actions={<span className="contents max-sm:hidden">{make}</span>}
      />
      {making.failure && (
        <Block>
          <p role="alert" className="text-sm text-destructive-ink">
            {making.failure}
          </p>
        </Block>
      )}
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
          <p className="border-t px-5 py-3 text-sm text-muted-foreground">{m.copy_left_out()}</p>
        </Card>
      </Block>
      <ActionDock>{make}</ActionDock>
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
