/** Download the server's printable copy without putting document data in a remote URL. */
export function openPdf(data: unknown, filename: string) {
  if (!(data instanceof Blob)) throw new Error("Expected PDF");
  const link = document.createElement("a");
  const url = URL.createObjectURL(data);
  link.href = url;
  link.download = filename;
  try {
    link.click();
  } finally {
    setTimeout(() => URL.revokeObjectURL(url), 60000);
  }
}
