import { ApiError } from "@cendekia/api-client";
import { listActivationRecords, createActivationRecord } from "@cendekia/api-client/billing";
import { createConsoleUpload } from "@cendekia/api-client/document";
import { m } from "@cendekia/i18n/messages";
import { useEffect, useRef, useState } from "react";

import type { Activation, Draft } from "../model/evidence";
import { activationRefusal } from "../model/refusal";
import { consoleError, forbidden, readOptions, writeOptions } from "./console-api";

interface Page {
  items: Activation[];
  nextCursor?: string;
}
class Refusal extends Error {}

async function upload(key: string, unitId: string, file: File) {
  const result = await createConsoleUpload(
    {
      unitId,
      purpose: "billing.activation_evidence",
      contentType: "application/pdf",
      sizeBytes: file.size,
    },
    writeOptions(key),
  );
  if (result.status !== 201) throw new Error();
  const signed = result.data;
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
  const [denied, setDenied] = useState(false);
  const [query, setQuery] = useState<{ cursor?: string }>({});
  useEffect(() => {
    const controller = new AbortController();
    const { cursor } = query;
    void listActivationRecords({ limit: 10, cursor }, { ...readOptions, signal: controller.signal })
      .then((response) => {
        if (controller.signal.aborted) return response;
        if (response.status !== 200) throw new Error();
        const result = response.data;
        setDenied(false);
        setPage((previous) =>
          cursor ? { ...result, items: [...previous.items, ...result.items] } : result,
        );
        setBusy(false);
        return response;
      })
      .catch((error: unknown) => {
        if (controller.signal.aborted) return;
        setPage({ items: [] });
        setDenied(forbidden(error));
        setFailure(consoleError(error));
        setBusy(false);
      });
    return () => controller.abort();
  }, [query]);
  function load(cursor?: string) {
    setBusy(true);
    setFailure("");
    setQuery({ cursor });
  }
  return { page, busy, failure, denied, load };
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
      await createActivationRecord(
        {
          ...draft,
          signedDocumentUploadId: attempt.uploadId,
        },
        writeOptions(attempt.key),
      );
      retry.current = null;
      return true;
    } catch (error) {
      if (error instanceof Refusal || (error instanceof ApiError && error.status < 500))
        retry.current = null;
      setFailure(activationError(error));
      return false;
    } finally {
      setSaving(false);
    }
  }
  return { save, saving, failure };
}

function activationError(error: unknown) {
  if (error instanceof ApiError && error.status < 500 && !forbidden(error)) {
    return activationRefusal(error.type?.split("/").pop() ?? "", error.status);
  }
  return error instanceof Refusal ? error.message : consoleError(error);
}
