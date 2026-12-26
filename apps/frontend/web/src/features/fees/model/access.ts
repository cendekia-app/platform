/** What the signed-in person may do with the school's fees. Reading a list and writing to it are asked for apart. */
export type Access = Record<
  | "createPlan"
  | "publishPlan"
  | "issue"
  | "pay"
  | "receipts"
  | "corrections"
  | "correct"
  | "decideCorrection"
  | "propose"
  | "decideRelief"
  | "arrears"
  | "proposeArrears"
  | "decideArrears"
  | "aging"
  | "contribute"
  | "cash"
  | "submit"
  | "count"
  | "resolve"
  | "deposits"
  | "deposit"
  | "bank",
  boolean
>;
