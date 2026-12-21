import {
  createReportExport,
  getFinanceJob,
  downloadReport,
  type CreateReportExportRequest,
} from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";

type Format = "pdf" | "xlsx";
async function prepare(request: CreateReportExportRequest) {
  const response = await createReportExport(request, {
    headers: { "Idempotency-Key": crypto.randomUUID() },
  });
  if (response.status !== 202) throw new Error();
  return retrieve(response.data.id, 60);
}

async function retrieve(id: string, remaining: number): Promise<Blob> {
  const job = await getFinanceJob(id);
  if (job.status !== 200 || job.data.status === "failed") throw new Error();
  if (job.data.status === "succeeded") {
    if (!job.data.resultUrl) throw new Error();
    const file = await downloadReport(id);
    if (file.status === 200 && file.data instanceof Blob) return file.data;
    throw new Error();
  }
  if (remaining <= 1) throw new Error();
  await new Promise((resolve) => setTimeout(resolve, 1500));
  return retrieve(id, remaining - 1);
}
type Source =
  | { request: Omit<CreateReportExportRequest, "format"> }
  | { direct: (format: Format) => Promise<Blob> };
export function ReportDownload({
  source,
  label,
  pdfOnly = false,
}: {
  source: Source;
  label: string;
  pdfOnly?: boolean;
}) {
  const [open, setOpen] = useState(false);
  const download = useMutation({
    mutationFn: async (format: Format) => {
      const file =
        "direct" in source
          ? await source.direct(format)
          : await prepare({ ...source.request, format });
      const link = document.createElement("a");
      link.href = URL.createObjectURL(file);
      link.download = "laporan." + format;
      link.click();
      setTimeout(() => URL.revokeObjectURL(link.href), 30000);
    },
    onSuccess: () => setOpen(false),
  });
  if (!open) return <Button onClick={() => setOpen(true)}>{m.sr_export()}</Button>;
  return (
    <div className="flex flex-wrap items-center gap-2 rounded-lg border p-3">
      <span>{label}</span>
      {download.isPending ? (
        <output>{m.sr_working()}</output>
      ) : (
        <>
          <Button onClick={() => download.mutate("pdf")}>PDF</Button>
          {!pdfOnly && <Button onClick={() => download.mutate("xlsx")}>XLSX</Button>}
          <Button
            variant="secondary"
            onClick={() => {
              download.reset();
              setOpen(false);
            }}
          >
            {m.sr_cancel()}
          </Button>
        </>
      )}
      {download.isError && <span role="alert">{m.sr_failed()}</span>}
    </div>
  );
}
