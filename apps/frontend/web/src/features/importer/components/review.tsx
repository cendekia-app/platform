import type { Import } from "@cendekia/api-client/importer";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Progress } from "@cendekia/ui/components/progress";
import {
  ArrowsClockwiseIcon,
  EqualsIcon,
  HourglassIcon,
  PlusCircleIcon,
  StackIcon,
  WarningCircleIcon,
} from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { AskDialog } from "~/components/forms/ask-dialog";
import { BackTitle } from "~/components/page/back-title";
import { useRepositories } from "~/providers/repositories";

import { importTotals, isOpen, isRunning, sheetText } from "../model/import-text";
import { ErrorDownload } from "./error-download";
import { ReviewRows } from "./review-rows";

type Props = { unit: string; id: string; write: boolean; back: () => void };

/** One file: what it would change, the rows that need attention, and the step that saves it. */
export function Review({ unit, id, write, back }: Props) {
  const { importer } = useRepositories();
  const query = useQuery({
    queryKey: ["import", unit, id],
    queryFn: () => importer.record(unit, id),
    refetchInterval: ({ state }) => (isRunning(state.data) ? 1200 : false),
    gcTime: 0,
  });
  const record = query.data;
  const [step, go] = useState<"save" | "cancel" | null>(null);
  const actions = record && write && isOpen(record) && (
    <>
      <Button onClick={() => go("cancel")}>{m.imp_cancel()}</Button>
      <Button variant="primary" disabled={record.status !== "ready"} onClick={() => go("save")}>
        {m.imp_approve()}
      </Button>
    </>
  );
  return (
    <Page>
      <PageHeader
        title={
          <BackTitle back={m.imp_back()} onBack={back}>
            {record?.fileName ?? m.imp_title()}
          </BackTitle>
        }
        actions={actions && <span className="contents max-sm:hidden">{actions}</span>}
      />
      {!record ? (
        <Block>
          <Card>
            <ListState query={query} explain={errorMessage}>
              {() => null}
            </ListState>
          </Card>
        </Block>
      ) : isRunning(record) ? (
        <Block>
          <Working unit={unit} record={record} />
        </Block>
      ) : (
        <Result unit={unit} record={record} write={write} />
      )}
      {actions && <ActionDock>{actions}</ActionDock>}
      {step && record && (
        <Decide unit={unit} record={record} step={step} back={back} onClose={() => go(null)} />
      )}
    </Page>
  );
}

function Working({ unit, record }: { unit: string; record: Import }) {
  const { importer } = useRepositories();
  const job = useQuery({
    queryKey: ["import-job", unit, record.jobId],
    queryFn: () => importer.progress(unit, record.jobId ?? ""),
    enabled: !!record.jobId,
    refetchInterval: 1200,
  });
  const text = record.status === "committing" ? m.imp_saving() : m.imp_busy();
  return (
    <Card>
      <CardHeader icon={<HourglassIcon />} title={text} description={m.imp_busy_hint()} />
      <CardBody>
        <Progress aria-label={text} value={job.data} />
      </CardBody>
    </Card>
  );
}

function Result({ unit, record, write }: { unit: string; record: Import; write: boolean }) {
  const totals = importTotals(record);
  return (
    <>
      <Outcome unit={unit} record={record} />
      {record.counts.length > 0 && (
        <Block>
          <FigureStrip
            items={[
              {
                label: m.imp_new_rows(),
                value: formatNumber(totals.created),
                icon: <PlusCircleIcon />,
              },
              {
                label: m.imp_updated(),
                value: formatNumber(totals.updated),
                icon: <ArrowsClockwiseIcon />,
              },
              { label: m.imp_same(), value: formatNumber(totals.same), icon: <EqualsIcon /> },
              {
                label: m.imp_error(),
                value: formatNumber(totals.errors),
                icon: <WarningCircleIcon />,
                warn: totals.errors > 0,
              },
            ]}
          />
        </Block>
      )}
      {record.counts.length > 1 && (
        <Block>
          <Sheets record={record} />
        </Block>
      )}
      {isOpen(record) && (
        <Block>
          <ReviewRows key={record.version} unit={unit} record={record} write={write} />
        </Block>
      )}
    </>
  );
}

/** What happened to the file and what to do next. */
function Outcome({ unit, record }: { unit: string; record: Import }) {
  const issues = record.issues.map((issue) => <p key={issue.message}>{issue.message}</p>);
  const report = <ErrorDownload unit={unit} id={record.id} />;
  const notice = {
    ready: record.warningsCount > 0 && (
      <Notice tone="warning" title={m.imp_has_warnings()} action={report}>
        {issues}
      </Notice>
    ),
    has_errors: (
      <Notice tone="warning" title={m.imp_has_errors()} action={report}>
        {issues}
      </Notice>
    ),
    committed: <Notice tone="success" title={m.imp_committed()} />,
    cancelled: <Notice title={m.imp_was_cancelled()} />,
    expired: <Notice title={m.imp_was_expired()} />,
    failed: (
      <Notice tone="danger" title={m.imp_invalid()}>
        {issues}
      </Notice>
    ),
    validating: null,
    committing: null,
  }[record.status];
  return notice && <Block>{notice}</Block>;
}

function Sheets({ record }: { record: Import }) {
  return (
    <Card>
      <CardHeader icon={<StackIcon />} title={m.imp_per_kind()} />
      <DataList
        columns={[
          { label: m.imp_kind(), main: true },
          { label: m.imp_new_rows(), width: "w-20", align: "right", strong: true },
          { label: m.imp_updated(), width: "w-24", align: "right", hide: "@xl" },
          { label: m.imp_same(), width: "w-28", align: "right", hide: "@2xl" },
          { label: m.imp_error(), width: "w-28", align: "right", hide: "@xl" },
          { label: m.imp_skip(), width: "w-24", align: "right", hide: "@2xl" },
        ]}
        rows={record.counts.map((sheet) => ({
          key: sheet.sheet,
          tone: sheet.error > 0 ? "warning" : undefined,
          cells: [
            sheetText[sheet.sheet](),
            ...[sheet.create, sheet.update, sheet.unchanged, sheet.error, sheet.excluded].map((n) =>
              formatNumber(n),
            ),
          ],
        }))}
      />
    </Card>
  );
}

function Decide({
  unit,
  record,
  step,
  back,
  onClose,
}: {
  unit: string;
  record: Import;
  step: "save" | "cancel";
  back: () => void;
  onClose: () => void;
}) {
  const { importer } = useRepositories();
  const client = useQueryClient();
  const [key] = useState(() => crypto.randomUUID());
  const totals = importTotals(record);
  if (step === "cancel")
    return (
      <AskDialog
        title={m.imp_cancel_ask()}
        about={m.imp_cancel_about()}
        action={m.imp_cancel()}
        send={() => importer.cancel(unit, record)}
        onDone={back}
        onClose={onClose}
      />
    );
  const about = m.imp_save_about({
    created: formatNumber(totals.created),
    updated: formatNumber(totals.updated),
    skipped: formatNumber(totals.skipped),
  });
  return (
    <AskDialog
      title={m.imp_save_ask()}
      about={record.warningsCount > 0 ? `${about} ${m.imp_save_warned()}` : about}
      action={m.imp_approve()}
      send={() => importer.approve(unit, record, record.warningsCount > 0, key)}
      onDone={(next) => {
        client.setQueryData(["import", unit, record.id], next);
        onClose();
      }}
      onClose={onClose}
    />
  );
}
