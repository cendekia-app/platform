import { z } from "zod";

import { digits } from "../validation/digits";

/**
 * An Indonesian phone number, mobile or landline, as typed ("0812-3456-7890", "+62 812 3456 7890",
 * "021 555 1234"), returned in international form: "+6281234567890".
 */
export const phone = z
  .string()
  .transform((s) => s.replace(/[\s().-]/g, "").replace(/^(\+62|62|0)/, "+62"))
  .pipe(
    z.string().regex(/^\+62[1-9]\d{7,11}$/, "Nomor telepon tidak valid, contoh: 0812 3456 7890"),
  );

/** Kode pos (postal code): 5 digits. */
export const postalCode = digits(5, "Kode pos");
