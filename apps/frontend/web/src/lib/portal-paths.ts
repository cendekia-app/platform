/** Where the guardian's invitation email leads. */
export const invitationPath = "/undangan-wali";
export const portalHome = "/my-children";

/** The portal has its own frame and never loads the staff workspace. */
export const isPortalPath = (path: string) =>
  path === portalHome || path.startsWith(portalHome + "/");
