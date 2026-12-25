/** What the signed-in person may do with the school's privacy register. */
export type Access = {
  notice: boolean;
  consent: boolean;
  recordConsent: boolean;
  requests: boolean;
  recordRequest: boolean;
  workRequest: boolean;
  refuseRequest: boolean;
};
