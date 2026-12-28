/** What a person may do with letters, or with a graduation. Reading needs no entry: the page is not shown without it. */
export type OfficeAccess = {
  write: boolean;
  /** Signs: issues, returns and voids. */
  approve: boolean;
};

/** Preparing documents may show a gap in a pupil's own record. Not everybody who prepares them may change that record. */
export type GraduationAccess = OfficeAccess & { record: boolean };
