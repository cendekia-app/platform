import { type CollectiveDeposit, getDepositReceipts } from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";
export function depositCode(deposit: Pick<CollectiveDeposit, "id">): string {
  return deposit.id.split("-")[0]!.toUpperCase();
}
/**
 * Fetches the receipts PDF of the deposit and hands it to the device: the share sheet where it can share files, else
 * the PDF in a new tab, where the viewer prints it. A person who closes the share sheet is not told of an error.
 */
export async function shareReceipts(deposit: Pick<CollectiveDeposit, "id">) {
  const { data } = await getDepositReceipts(deposit.id);
  // apiFetch throws for any refusal, so a PDF answer is always a Blob.
  if (!(data instanceof Blob)) throw new Error("receipts: unexpected answer");
  const code = depositCode(deposit);
  const file = new File([data], `struk-${code}.pdf`, { type: "application/pdf" });
  if (navigator.canShare?.({ files: [file] })) {
    try {
      await navigator.share({ files: [file], title: m.deposit_receipt_share_title({ code }) });
    } catch (error) {
      if (!(error instanceof DOMException && error.name === "AbortError")) throw error;
    }
    return;
  }
  const url = URL.createObjectURL(data);
  window.open(url, "_blank", "noopener");
  setTimeout(() => URL.revokeObjectURL(url), 60_000);
}
