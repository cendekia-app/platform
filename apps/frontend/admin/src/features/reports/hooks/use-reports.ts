import {
  createClientReport,
  getClientReport,
  listClientReports,
  recordClientReportSent,
  type ClientReport,
  type CreateClientReportRequest,
  type RecordClientReportSentRequest,
} from "@cendekia/api-client/billing";
import { useMutation, useQuery } from "@tanstack/react-query";

import { matchOptions, ok, readOptions, writeOptions } from "~/lib/console-api";
import { usePages } from "~/lib/use-pages";
export function useReportList(foundationId: string) {
  return usePages<ClientReport>(["client-reports", foundationId], (cursor) =>
    ok(listClientReports({ foundationId, ...(cursor ? { cursor } : {}) }, readOptions)),
  );
}

export function useReport(foundationId: string, id: string) {
  return useQuery({
    queryKey: ["client-report", foundationId, id],
    queryFn: async () => {
      const data = await ok(getClientReport(id, { foundationId }, readOptions));
      if (data instanceof Blob || data.id !== id || data.foundationId !== foundationId)
        throw new Error("Invalid report response");
      return data;
    },
    retry: false,
  });
}

export function useDownloadReport(report: ClientReport) {
  return useMutation({
    mutationFn: async () => {
      const file = await ok(
        getClientReport(
          report.id,
          { foundationId: report.foundationId },
          { ...readOptions, headers: { Accept: "application/pdf" } },
        ),
      );
      if (!(file instanceof Blob) || !file.size) throw new Error("Invalid PDF response");
      const link = document.createElement("a");
      link.href = URL.createObjectURL(file);
      link.download = "laporan-" + report.month + ".pdf";
      link.click();
      setTimeout(() => URL.revokeObjectURL(link.href), 60000);
    },
  });
}

export function makeReport(input: CreateClientReportRequest, key: string) {
  return ok(createClientReport(input, writeOptions(key)));
}
export function recordDelivery(report: ClientReport, input: RecordClientReportSentRequest) {
  return ok(
    recordClientReportSent(
      report.id,
      input,
      { foundationId: report.foundationId },
      matchOptions(report.version),
    ),
  );
}
