import { createUpload } from "@cendekia/api-client/document";
import {
  cancelImport,
  createImport,
  commitImport,
  getImport,
  getImporterJob,
  listImportRows,
  setImportRowExclusions,
  downloadImportTemplate,
  type Import,
  type CreateImportRequest,
  type ListImportRowsOutcome,
  type RowRef,
} from "@cendekia/api-client/importer";

import { scoped } from "./scope";

const versioned = (unit: string, record: Import) => ({
  ...scoped(unit).headers,
  "If-Match": '"' + record.version + '"',
});
export const importApi = {
  async template(unit: string, kind: Import["kind"]) {
    const r = await downloadImportTemplate(kind, scoped(unit));
    if (r.status !== 200) throw new Error("template");
    const url = URL.createObjectURL(r.data);
    const link = document.createElement("a");
    link.href = url;
    link.download = "templat-" + kind + ".xlsx";
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 10000);
  },
  async upload(unit: string, file: File) {
    const contentType = file.name.toLowerCase().endsWith(".csv")
      ? "text/csv"
      : "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet";
    const r = await createUpload(
      { contentType, purpose: "importer.import", sizeBytes: file.size },
      { headers: { ...scoped(unit).headers, "Idempotency-Key": crypto.randomUUID() } },
    );
    if (r.status !== 201) throw new Error("upload");
    const target = new URL(r.data.uploadUrl);
    if (target.protocol !== "https:" && target.origin !== location.origin)
      throw new Error("upload");
    const signed = new Headers(r.data.headers);
    signed.delete("Content-Length");
    const sent = await fetch(target, {
      method: "PUT",
      headers: signed,
      body: file,
      credentials: "omit",
      redirect: "error",
      referrerPolicy: "no-referrer",
    });
    if (!sent.ok) throw new Error("upload");
    return r.data.id;
  },
  async submit(unit: string, key: string, body: CreateImportRequest) {
    const r = await createImport(body, {
      headers: { ...scoped(unit).headers, "Idempotency-Key": key },
    });
    if (r.status !== 202) throw new Error("createImport");
    return r.data;
  },
  async record(unit: string, id: string) {
    const r = await getImport(id, scoped(unit));
    if (r.status !== 200) throw new Error("getImport");
    return r.data;
  },
  async progress(unit: string, id: string) {
    const r = await getImporterJob(id, scoped(unit));
    if (r.status !== 200) throw new Error("getImporterJob");
    return r.data.progress;
  },
  async rows(
    unit: string,
    id: string,
    outcome?: ListImportRowsOutcome,
    cursor?: string,
    sheet?: RowRef["sheet"],
  ) {
    const r = await listImportRows(id, { outcome, cursor, sheet, limit: 30 }, scoped(unit));
    if (r.status !== 200) throw new Error("listImportRows");
    return r.data;
  },
  async exclude(unit: string, record: Import, row: RowRef, excluded: boolean) {
    const r = await setImportRowExclusions(
      record.id,
      { rows: [{ sheet: row.sheet, rowNumber: row.rowNumber }], excluded },
      { headers: versioned(unit, record) },
    );
    if (r.status !== 202) throw new Error("exclude");
    return r.data;
  },
  async approve(unit: string, record: Import, ack: boolean, key: string) {
    const r = await commitImport(
      record.id,
      { previewDigest: record.previewDigest ?? "", acknowledgeWarnings: ack },
      { headers: { ...versioned(unit, record), "Idempotency-Key": key } },
    );
    if (r.status !== 202) throw new Error("approve");
    return r.data;
  },
  async cancel(unit: string, record: Import) {
    const r = await cancelImport(record.id, { headers: versioned(unit, record) });
    if (r.status !== 200) throw new Error("cancel");
  },
};
