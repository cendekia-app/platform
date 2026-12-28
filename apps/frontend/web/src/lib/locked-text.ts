import { fromBase64, toBase64 } from "./bytes";
import { keptKey } from "./key-store";

const lock = (name: string) =>
  keptKey(name, () =>
    crypto.subtle.generateKey({ name: "AES-GCM", length: 256 }, false, ["encrypt", "decrypt"]),
  );
const boxOf = (iv: Uint8Array<ArrayBuffer>, place: string) => ({
  name: "AES-GCM",
  iv,
  additionalData: new TextEncoder().encode(place),
});

/** Locks a text for one place in the browser's storage, so that the storage of a shared computer shows nothing. */
export async function lockText(name: string, place: string, text: string): Promise<string> {
  const iv = crypto.getRandomValues(new Uint8Array(12));
  const bytes = new TextEncoder().encode(text);
  const data = await crypto.subtle.encrypt(boxOf(iv, place), await lock(name), bytes);
  return toBase64(iv) + toBase64(data);
}

/** Fails for a text that was changed, moved to another place, or locked with a key that is gone. */
export async function unlockText(name: string, place: string, kept: string): Promise<string> {
  const bytes = fromBase64(kept);
  const box = boxOf(bytes.slice(0, 12), place);
  const text = await crypto.subtle.decrypt(box, await lock(name), bytes.subarray(12));
  return new TextDecoder().decode(text);
}
