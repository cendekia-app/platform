import {
  createReportExport,
  getFinanceJob,
  downloadReport,
  type CreateReportExportRequest,
} from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@cendekia/ui/components/menu";
import { CaretDownIcon, DownloadSimpleIcon, FilePdfIcon, FileXlsIcon } from "@phosphor-icons/react";
import { useMutation } from "@tanstack/react-query";
import { toast } from "sonner";

import { FormError } from "~/api/errors";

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
  if (job.status !== 200) throw new Error();
  if (job.data.status === "failed") throw new FormError(m.sr_failed());
  if (job.data.status === "succeeded") {
    if (!job.data.resultUrl) throw new Error();
    const file = await downloadReport(id);
    if (file.status === 200 && file.data instanceof Blob) return file.data;
    throw new Error();
  }
  if (remaining <= 1) throw new FormError(m.sr_failed());
  await new Promise((resolve) => setTimeout(resolve, 1500));
  return retrieve(id, remaining - 1);
}
type Source =
  | { request: Omit<CreateReportExportRequest, "format"> }
  | { direct: (format: Format) => Promise<Blob> };
/** The one way to take a report out: the file is prepared on the server, so it holds every row, not only those on screen. */
export function ReportDownload({
  source,
  label,
  pdfOnly = false,
}: {
  source: Source;
  /** Names the file and the notice, for example "Rekap 7A". */
  label: string;
  pdfOnly?: boolean;
}) {
  const download = useMutation({
    mutationFn: async (format: Format) => {
      const file =
        "direct" in source
          ? await source.direct(format)
          : await prepare({ ...source.request, format });
      const link = document.createElement("a");
      link.href = URL.createObjectURL(file);
      link.download = `${label}.${format}`;
      link.click();
      setTimeout(() => URL.revokeObjectURL(link.href), 30000);
      return link.download;
    },
    onSuccess: (name) => toast.success(m.sr_downloaded(), { description: name }),
    // Any other failure is told by the app's query client.
    onError: (error) => {
      if (error instanceof FormError) toast.error(error.message);
    },
  });
  if (pdfOnly)
    return (
      <Button loading={download.isPending} onClick={() => download.mutate("pdf")}>
        <DownloadSimpleIcon aria-hidden />
        {m.sr_export()}
      </Button>
    );
  return (
    <Menu>
      <MenuTrigger asChild>
        <Button loading={download.isPending}>
          <DownloadSimpleIcon aria-hidden />
          {m.sr_export()}
          <CaretDownIcon aria-hidden className="-mr-1 text-faint-foreground" />
        </Button>
      </MenuTrigger>
      <MenuContent align="end" className="min-w-52">
        <MenuItem onSelect={() => download.mutate("pdf")}>
          <FilePdfIcon aria-hidden />
          {m.sr_pdf()}
        </MenuItem>
        <MenuItem onSelect={() => download.mutate("xlsx")}>
          <FileXlsIcon aria-hidden />
          {m.sr_xlsx()}
        </MenuItem>
      </MenuContent>
    </Menu>
  );
}
