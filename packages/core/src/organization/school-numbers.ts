import { z } from "zod";

import { digits } from "../validation/digits";
import { npsnPattern, nsmLength } from "./registry-fields";

/** Nomor Statistik Madrasah: 12 digits. */
export const nsm = digits(nsmLength, "NSM");

/**
 * Nomor Pokok Sekolah Nasional: 8 characters, digits or capital letters (non-formal units start with a letter).
 * Same rule as the unit table's CHECK constraint in the backend.
 */
export const npsn = z
  .string()
  .transform((s) => s.trim().toUpperCase())
  .pipe(z.string().regex(new RegExp(`^${npsnPattern}$`), "NPSN harus 8 karakter huruf atau angka"));
