import type { StudentExamSealed } from "@cendekia/api-client/exam";

import { fromBase64, toBase64 } from "~/lib/bytes";
import { keptKey } from "~/lib/key-store";

// The words the server mixes in as well (exam/internal/domain/device.go).
const signedFor = "cendekia-exam-1";
const sealedFor = "cendekia-exam-seal-1";

const curve = { name: "ECDSA", namedCurve: "P-256" };
const agree = { name: "ECDH", namedCurve: "P-256" };
const utf8 = new TextEncoder();

/** Names this tab, so a reload finds its key again and another tab makes its own. */
function tab() {
  const key = "exam-device";
  try {
    const known = sessionStorage.getItem(key);
    if (known) return known;
    sessionStorage.setItem(key, unstored);
  } catch {
    /* The name lives as long as the page. */
  }
  return unstored;
}
const unstored = crypto.randomUUID();

const publicPart = async ({ publicKey }: CryptoKeyPair) =>
  toBase64(await crypto.subtle.exportKey("raw", publicKey));

/**
 * Proves that this tab, and no copy of its session elsewhere, does something with an exam. The private key cannot leave
 * the browser.
 */
export async function proof(operation: string, exam: string, ...words: string[]) {
  const pair = await keptKey(`exam-device:${tab()}`, () =>
    crypto.subtle.generateKey(curve, false, ["sign", "verify"]),
  );
  const text = [signedFor, operation, exam, ...words].join("\n");
  const signature = await crypto.subtle.sign(
    { name: "ECDSA", hash: "SHA-256" },
    pair.privateKey,
    utf8.encode(text),
  );
  return { key: await publicPart(pair), signature: toBase64(signature) };
}

let page: Promise<CryptoKeyPair> | undefined;
/** Questions are sealed for this page alone: after a reload the server seals them again. */
const pageKey = () => (page ??= crypto.subtle.generateKey(agree, false, ["deriveBits"]));

export const sealKey = async () => publicPart(await pageKey());

/** Opens what the server sealed for this page. */
export async function unseal(sealed: StudentExamSealed, exam: string) {
  const theirs = await crypto.subtle.importKey("raw", fromBase64(sealed.key), agree, false, []);
  const shared = await crypto.subtle.deriveBits(
    { name: "ECDH", public: theirs },
    (await pageKey()).privateKey,
    256,
  );
  const key = await crypto.subtle.deriveKey(
    { name: "HKDF", hash: "SHA-256", salt: new Uint8Array(), info: utf8.encode(sealedFor) },
    await crypto.subtle.importKey("raw", shared, "HKDF", false, ["deriveKey"]),
    { name: "AES-GCM", length: 256 },
    false,
    ["decrypt"],
  );
  const data = fromBase64(sealed.data);
  return crypto.subtle.decrypt(
    { name: "AES-GCM", iv: data.subarray(0, 12), additionalData: utf8.encode(exam) },
    key,
    data.subarray(12),
  );
}
