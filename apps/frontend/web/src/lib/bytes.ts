export function toBase64(bytes: ArrayBuffer | Uint8Array) {
  let text = "";
  for (const byte of new Uint8Array(bytes)) text += String.fromCharCode(byte);
  return btoa(text);
}

export const fromBase64 = (text: string) =>
  Uint8Array.from(atob(text), (sign) => sign.charCodeAt(0));
