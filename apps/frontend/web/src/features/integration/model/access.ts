/** What the signed-in person may do with keys and addresses. */
export type Access = {
  askKey: boolean;
  approveKey: boolean;
  endKey: boolean;
  readWebhooks: boolean;
  addWebhook: boolean;
  changeWebhook: boolean;
};
