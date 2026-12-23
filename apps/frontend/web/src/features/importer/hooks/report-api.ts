import {
  listExports,
  createExport,
  getExport,
  type CreateExportRequest,
} from "@cendekia/api-client/importer";
import {
  getCompletenessReport,
  getFoundationCompletenessReport,
  getImportErrorReport,
  listImports,
} from "@cendekia/api-client/importer";

import { importApi } from "./import-api";
import { scoped } from "./scope";

export const reportApi = {
  ...importApi,
  async completeness(unit: string | null, foundation: string) {
    if (unit) {
      const r = await getCompletenessReport(scoped(unit));
      if (r.status !== 200) throw new Error("getCompletenessReport");
      return { units: [r.data], studentAndClassPercentTenths: r.data.studentAndClassPercentTenths };
    }
    const r = await getFoundationCompletenessReport({
      headers: { "X-Foundation-ID": foundation },
      cache: "no-store",
    });
    if (r.status !== 200) throw new Error("getFoundationCompletenessReport");
    return r.data;
  },
  async imports(unit: string, cursor?: string) {
    const r = await listImports({ limit: 20, cursor }, scoped(unit));
    if (r.status !== 200) throw new Error("listImports");
    return r.data;
  },
  async errors(unit: string, id: string, format: "csv" | "xlsx") {
    const r = await getImportErrorReport(id, { format }, scoped(unit));
    if (r.status !== 200) throw new Error("getImportErrorReport");
    return r.data.url;
  },
  async exports(unit: string, cursor?: string) {
    const r = await listExports({ limit: 20, cursor }, scoped(unit));
    if (r.status !== 200) throw new Error("listExports");
    return r.data;
  },
  async start(unit: string, key: string, body: CreateExportRequest) {
    const r = await createExport(body, {
      headers: { ...scoped(unit).headers, "Idempotency-Key": key },
    });
    if (r.status !== 202) throw new Error("createExport");
    return r.data;
  },
  async result(unit: string, id: string) {
    const r = await getExport(id, scoped(unit));
    if (r.status !== 200) throw new Error("getExport");
    return r.data;
  },
};
