import { z } from "zod";

import { phoneNumber } from "./phone-number";

/**
 * An Indonesian phone number, mobile or landline, as typed ("0812-3456-7890", "+62 812 3456 7890",
 * "021 555 1234"), returned in international form: "+6281234567890".
 */
export const phone = z
  .string()
  .transform(phoneNumber)
  .pipe(
    z.string().regex(/^\+62[1-9]\d{7,11}$/, "Nomor telepon tidak valid, contoh: 0812 3456 7890"),
  );
