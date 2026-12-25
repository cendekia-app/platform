/** Where a family follows its application. The code stands behind "#", so no server or log ever sees it. */
export const followPage = "/pendaftaran";

export type FamilyAdmission =
  | { page: "apply"; address: string }
  | { page: "schools"; address: string }
  | { page: "follow" };

/** The public admission page at `path`; undefined on every other page. Nobody signs in for these. */
export function familyAdmission(path: string): FamilyAdmission | undefined {
  if (path === followPage) return { page: "follow" };
  const [, foundation, address] = /^\/daftar\/(yayasan\/)?([a-z0-9-]{1,40})\/?$/.exec(path) ?? [];
  return address ? { page: foundation ? "schools" : "apply", address } : undefined;
}

export const applyLink = (origin: string, address: string) => `${origin}/daftar/${address}`;
/** The page that shows every school of a foundation (spec 0057). */
export const centralLink = (origin: string, address: string) =>
  `${origin}/daftar/yayasan/${address}`;
export const followLink = (code: string) => `${followPage}#${code}`;

/** "abcd efgh..." as it is printed, "ABCD-EFGH-..."; undefined when it cannot be a code. */
export function admissionCode(typed: string): string | undefined {
  const marks = typed.replace(/[^0-9A-Za-z]/g, "").toUpperCase();
  return marks.length === 16 ? marks.replace(/(.{4})(?=.)/g, "$1-") : undefined;
}
