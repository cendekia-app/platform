import { ApiError } from "@cendekia/api-client";
import { createActivationRecord } from "@cendekia/api-client/billing";
import { createConsoleUpload } from "@cendekia/api-client/document";
import { m } from "@cendekia/i18n/messages";
import { useRef } from "react";

import { forbidden, Refusal, writeOptions } from "~/lib/console-api";

import type { Draft } from "../model/evidence";
import { activationRefusal } from "../model/refusal";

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

interface Attempt {
  key: string;
  file: File;
  draft: string;
  uploadId?: string;
}

/**
 * Sends a signed record. The same record and file keep their key and their upload, so trying again after a lost
 * answer neither uploads nor records twice.
 */
export function useSaveActivation() {
  const retry = useRef<Attempt | null>(null);
  return async (draft: Draft, file: File) => {
    const serialized = JSON.stringify(draft);
    if (retry.current?.draft !== serialized || retry.current.file !== file)
      retry.current = { draft: serialized, file, key: crypto.randomUUID() };
    const attempt = retry.current;
    try {
      attempt.uploadId ??= await upload(attempt.key + "-pdf", draft.unitId, file);
      await createActivationRecord(
        { ...draft, signedDocumentUploadId: attempt.uploadId },
        writeOptions(attempt.key),
      );
    } catch (error) {
      if (error instanceof Refusal || (error instanceof ApiError && error.status < 500))
        retry.current = null;
      if (error instanceof ApiError && error.status < 500 && !forbidden(error))
        throw new Refusal(activationRefusal(error.type?.split("/").pop() ?? "", error.status));
      throw error;
    }
  };
}
