import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { Progress } from "@cendekia/ui/components/progress";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";

import { exportJob, requestExport } from "../hooks/audit-api";
import { exportDays, maxExportDays } from "../model/export-period";

/** Asks for the log of a period as a file, waits for it and offers the download. */
export function ExportDialog({ unit, onClose }: { unit: string; onClose: () => void }) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const [from, setFrom] = useState(`${today.slice(0, 8)}01`);
  const [to, setTo] = useState(today);
  // One key per period, so asking again after a lost answer returns the same file.
  const [key, setKey] = useState(() => crypto.randomUUID());
  const start = useMutation({
    mutationFn: () => requestExport(unit, key, { from, to }),
    gcTime: 0,
  });
  const id = start.data?.id;
  const job = useQuery({
    queryKey: ["audit-export", unit, id],
    queryFn: () => exportJob(unit, id ?? ""),
    enabled: id !== undefined,
    // The link lives 15 minutes and is a key to the file, so it is never kept.
    gcTime: 0,
    refetchInterval: ({ state }) =>
      state.data?.status === "succeeded" || state.data?.status === "failed" ? false : 2_000,
  });
  const restart = () => {
    setKey(crypto.randomUUID());
    start.reset();
  };
  const choose = (set: (day: string) => void) => (day: string) => {
    set(day);
    restart();
  };
  const failed = job.data?.status === "failed";
  const tooLong = exportDays(from, to) > maxExportDays;
  const problem = start.error ?? job.error;
  return (
    <Dialog open onOpenChange={(visible) => !visible && onClose()}>
      <DialogContent size="sm">
        <DialogHeader>
          <DialogTitle>{m.audit_export()}</DialogTitle>
          <DialogDescription>{m.audit_export_intro()}</DialogDescription>
        </DialogHeader>
        <DialogBody className="flex flex-col gap-4">
          {id === undefined ? (
            <div className="grid gap-4 sm:grid-cols-2">
              <Field label={m.prepaid_from()}>
                <DatePicker value={from} max={to} onChange={choose(setFrom)} />
              </Field>
              <Field label={m.prepaid_to()} error={tooLong ? m.audit_export_too_long() : undefined}>
                <DatePicker value={to} min={from} max={today} onChange={choose(setTo)} />
              </Field>
            </div>
          ) : null}
          <ExportState asked={id !== undefined} job={job.data} problem={problem} />
        </DialogBody>
        <DialogFooter>
          {id === undefined ? (
            <Button
              variant="primary"
              disabled={!from || !to || tooLong}
              loading={start.isPending}
              onClick={() => start.mutate()}
            >
              {m.audit_export_start()}
            </Button>
          ) : (
            <>
              {(job.data?.status === "succeeded" || failed || job.isError) && (
                <Button onClick={restart}>{m.audit_export_again()}</Button>
              )}
              {job.data?.resultUrl && (
                <Button asChild variant="primary">
                  <a href={job.data.resultUrl} download rel="noreferrer">
                    {m.audit_export_download()}
                  </a>
                </Button>
              )}
            </>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

/** Where the export stands: being made, ready, or why there is none. */
function ExportState({
  asked,
  job,
  problem,
}: {
  asked: boolean;
  job: Awaited<ReturnType<typeof exportJob>> | undefined;
  problem: Error | null;
}) {
  const failed = job?.status === "failed";
  const refused = failed || !!problem;
  return (
    <>
      {job?.status === "succeeded" && <output className="text-sm">{m.audit_export_ready()}</output>}
      {asked && job?.status !== "succeeded" && !refused && (
        <output className="grid gap-2 text-sm text-muted-foreground">
          {m.audit_export_waiting()}
          <Progress value={job?.progress ?? 0} aria-label={m.audit_export_waiting()} />
        </output>
      )}
      {refused && (
        <p role="alert" className="text-sm text-destructive-ink">
          {failed ? m.audit_export_failed() : errorMessage(problem)}
        </p>
      )}
    </>
  );
}
