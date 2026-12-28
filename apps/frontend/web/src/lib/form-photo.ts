import { m } from "@cendekia/i18n/messages";

import { FormError } from "~/api/errors";

/** The server takes a photo of a signed form up to 1 MB. */
const limit = 1024 * 1024;
const attempts = [
  { edge: 2000, quality: 0.8 },
  { edge: 1600, quality: 0.7 },
  { edge: 1200, quality: 0.6 },
];

/**
 * A phone photo made small enough to send while the writing stays readable. Drawing it again also drops what the
 * camera wrote into the file, such as where it was taken.
 */
export async function formPhoto(file: File, maxEdge = 2000): Promise<Blob> {
  const image = await createImageBitmap(file).catch(() => {
    throw new FormError(m.privacy_photo_unreadable());
  });
  try {
    for (const { edge, quality } of attempts) {
      if (edge > maxEdge) continue;
      const scale = Math.min(1, edge / Math.max(image.width, image.height));
      const canvas = document.createElement("canvas");
      canvas.width = Math.round(image.width * scale);
      canvas.height = Math.round(image.height * scale);
      const context = canvas.getContext("2d");
      if (!context) break;
      // A transparent PNG would turn black as a JPEG.
      context.fillStyle = "white";
      context.fillRect(0, 0, canvas.width, canvas.height);
      context.drawImage(image, 0, 0, canvas.width, canvas.height);
      // oxlint-disable-next-line no-await-in-loop -- each try is smaller than the one that was too large
      const photo = await new Promise<Blob | null>((resolve) => {
        canvas.toBlob(resolve, "image/jpeg", quality);
      });
      if (photo && photo.size <= limit) return photo;
    }
  } finally {
    image.close();
  }
  throw new FormError(m.privacy_photo_unreadable());
}

/** The same photo as base64, for a request that carries it in JSON. */
export async function photoText(file: File, maxEdge?: number): Promise<string> {
  const bytes = new Uint8Array(await (await formPhoto(file, maxEdge)).arrayBuffer());
  let text = "";
  for (let at = 0; at < bytes.length; at += 0x8000)
    text += String.fromCharCode(...bytes.subarray(at, at + 0x8000));
  return btoa(text);
}
