/** Where the invitation email of a guardian or a student leads. */
const invitationPaths = { guardian: "/undangan-wali", student: "/undangan-siswa" } as const;

/** Whom the invitation page at `path` is for; undefined on every other page. */
export function invitedTo(path: string) {
  if (path === invitationPaths.guardian) return "guardian" as const;
  return path === invitationPaths.student ? ("student" as const) : undefined;
}

export const portalHome = "/my-children";

/** An exam that is being taken has no way out around it. */
export const isExamPath = (path: string) => /^\/my-children\/[^/]+\/exams\//.test(path);

/** The portal has its own frame and never loads the staff workspace. */
export const isPortalPath = (path: string) =>
  path === portalHome || path.startsWith(portalHome + "/");
