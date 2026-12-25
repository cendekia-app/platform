import encodeQR from "qr";

/** The dark squares of a QR code as one SVG path, on a grid of `size` modules. */
export function qrPath(text: string) {
  const grid = encodeQR(text, "raw", { ecc: "medium", border: 1 });
  const path = grid
    .flatMap((row, y) => row.map((dark, x) => (dark ? `M${x} ${y}h1v1h-1z` : "")))
    .join("");
  return { size: grid.length, path };
}
