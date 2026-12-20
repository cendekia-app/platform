import { m } from "@cendekia/i18n/messages";
import { useEffect, useRef, useState } from "react";

import type { Activation, Draft } from "../model/evidence";

const recordsUrl = "/api/v1/billing/console/activation-records";
const uploadsUrl = "/api/v1/document/console/uploads";

interface Page {
  items: Activation[];
  nextCursor?: string;
}
interface Upload {
  id: string;
  uploadUrl: string;
  headers: Record<string, string>;
}

const problems: Record<string, () => string> = {
  "completeness-below-threshold": m.activation_below,
  "savings-not-cleared": m.activation_blocked,
  "deployment-not-cleared": m.activation_deployment,
  "activation-exists": m.activation_exists,
  "first-unit-not-proven": m.activation_week,
  "upload-not-found": m.activation_upload,
  "upload-too-large": m.activation_pdf_hint,
  "upload-type-not-allowed": m.activation_pdf_hint,
};

class Refusal extends Error {}

async function request<T>(url: string, init: RequestInit): Promise<T> {
  const response = await fetch(url, { ...init, cache: "no-store", redirect: "error" });
  if (response.status === 401 || response.status === 403)
    throw new Refusal(m.activation_forbidden());
  if (!response.ok) {
    const problem = (await response.json()) as { type?: string };
    const code = problem.type?.split("/").pop() ?? "";
    const title =
      problems[code]?.() ??
      (response.status === 422 ? m.activation_invalid() : m.activation_failed());
    if (response.status < 500) throw new Refusal(title);
    throw new Error();
  }
  return response.json() as Promise<T>;
}

function post<T>(url: string, key: string, data: unknown) {
  return request<T>(url, {
    method: "POST",
    headers: { "Content-Type": "application/json", "Idempotency-Key": key },
    body: JSON.stringify(data),
  });
}

async function upload(key: string, unitId: string, file: File) {
  const signed = await post<Upload>(uploadsUrl, key, {
    unitId,
    purpose: "billing.activation_evidence",
    contentType: file.type,
    sizeBytes: file.size,
  });
  const response = await fetch(signed.uploadUrl, {
    method: "PUT",
    headers: signed.headers,
    body: file,
    credentials: "omit",
    redirect: "error",
  });
  if (!response.ok) throw new Refusal(m.activation_upload());
  return signed.id;
}

export function useActivationHistory() {
  const [page, setPage] = useState<Page>({ items: [] });
  const [busy, setBusy] = useState(true);
  const [failure, setFailure] = useState("");
  const [query, setQuery] = useState<{ cursor?: string }>({});
  useEffect(() => {
    const controller = new AbortController();
    const { cursor } = query;
    const params = new URLSearchParams({ limit: "10" });
    if (cursor) params.set("cursor", cursor);
    void request<Page>(recordsUrl + "?" + params.toString(), { signal: controller.signal }).then(
      (result) => {
        if (controller.signal.aborted) return result;
        setPage((previous) =>
          cursor ? { ...result, items: [...previous.items, ...result.items] } : result,
        );
        setBusy(false);
        return result;
      },
      (error: unknown) => {
        if (controller.signal.aborted) return;
        setPage({ items: [] });
        setFailure(error instanceof Refusal ? error.message : m.activation_failed());
        setBusy(false);
      },
    );
    return () => controller.abort();
  }, [query]);
  function load(cursor?: string) {
    setBusy(true);
    setFailure("");
    setQuery({ cursor });
  }
  return { page, busy, failure, load };
}

interface Attempt {
  key: string;
  file: File;
  draft: string;
  uploadId?: string;
}

export function useSaveActivation() {
  const retry = useRef<Attempt | null>(null);
  const [saving, setSaving] = useState(false);
  const [failure, setFailure] = useState("");
  async function save(draft: Draft, file: File) {
    if (saving) return false;
    setSaving(true);
    setFailure("");
    try {
      const serialized = JSON.stringify(draft);
      if (retry.current?.draft !== serialized || retry.current.file !== file) {
        retry.current = { draft: serialized, file, key: crypto.randomUUID() };
      }
      const attempt = retry.current;
      attempt.uploadId ??= await upload(attempt.key + "-pdf", draft.unitId, file);
      await post<Activation>(recordsUrl, attempt.key, {
        ...draft,
        signedDocumentUploadId: attempt.uploadId,
      });
      retry.current = null;
      return true;
    } catch (error) {
      if (error instanceof Refusal) retry.current = null;
      setFailure(error instanceof Refusal ? error.message : m.activation_failed());
      return false;
    } finally {
      setSaving(false);
    }
  }
  return { save, saving, failure };
}
