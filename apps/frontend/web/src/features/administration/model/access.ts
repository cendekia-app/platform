/** What a person may do with letters, or with a graduation. Reading needs no entry: the page is not shown without it. */
export type OfficeAccess = {
  write: boolean;
  /** Signs: issues, returns and voids. */
  approve: boolean;
};
