import { z } from "zod";

/**
 * A schema for a number people type with separators: it trims and strips spaces, dots and dashes, checks for exactly
 * n digits and returns the bare value. The message names the field in plain Indonesian.
 */
export const digits = (n: number, label: string) =>
  z
    .string()
    .transform((s) => s.replace(/[\s.-]/g, ""))
    .pipe(z.string().regex(new RegExp(`^\\d{${n}}$`), `${label} harus ${n} digit angka`));
