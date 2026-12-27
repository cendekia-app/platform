export function percentage(tenths: number) {
  return (tenths / 10).toFixed(1).replace(".", ",") + "%";
}
export function download(url: string) {
  const file = new URL(url, window.location.origin);
  if (file.protocol !== "https:" && file.origin !== window.location.origin)
    throw new Error("download");
  const a = document.createElement("a");
  a.href = file.href;
  a.rel = "noreferrer";
  a.download = "";
  a.click();
}
