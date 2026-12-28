export type Access = {
  create: boolean;
  /** Change decisions and submit them. */
  update: boolean;
  /** Return a submitted plan. */
  giveBack: boolean;
  open: boolean;
  /** Open the class page of the next year. */
  classes: boolean;
};
