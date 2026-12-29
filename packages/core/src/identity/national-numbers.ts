import { z } from "zod";

import { digits } from "../validation/digits";

/**
 * National identifiers of people as zod schemas: each strips the separators people type, checks the format and
 * returns the bare value. These values are personal data: never log them (AGENTS.md).
 */

const nisnLength = 10;
/** Native form constraints for an unformatted NISN. */
export const nisnInput = { maxLength: nisnLength, pattern: `[0-9]{${nisnLength}}` } as const;

/** Nomor Induk Siswa Nasional (student number): 10 digits. */
export const nisn = digits(nisnLength, "NISN");

/** Nomor Induk Kependudukan (population number on the KTP and KK): 16 digits. */
export const nik = digits(16, "NIK");

/** Nomor Kartu Keluarga (family card number): 16 digits. */
export const nkk = digits(16, "Nomor KK");

/** Nomor Induk Pegawai (civil servant number): 18 digits. */
export const nip = digits(18, "NIP");

/** Nomor Unik Pendidik dan Tenaga Kependidikan (teacher and staff number): 16 digits. */
export const nuptk = digits(16, "NUPTK");

/** NPWP (tax number): 16 digits, or the 15-digit format issued before 2024. */
export const npwp = z
  .string()
  .transform((s) => s.replace(/[\s.-]/g, ""))
  .pipe(z.string().regex(/^\d{15,16}$/, "NPWP harus 15 atau 16 digit angka"));
