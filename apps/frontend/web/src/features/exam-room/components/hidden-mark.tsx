import { useState } from "react";

import { markPixels, markSize } from "~/lib/screen-mark";

/** The pattern as a picture the browser repeats. Without a canvas there is simply no mark. */
function drawn(trace: number) {
  const { side, pixels } = markPixels(trace);
  const canvas = document.createElement("canvas");
  canvas.width = side;
  canvas.height = side;
  const pen = canvas.getContext("2d");
  if (!pen) return undefined;
  pen.putImageData(new ImageData(pixels, side, side), 0, 0);
  return canvas.toDataURL();
}

/** Lies over everything and shows nothing to the eye. A teacher finds back whose screen a screenshot shows. */
export function HiddenMark({ trace }: { trace: number }) {
  const [picture] = useState(() => drawn(trace));
  if (!picture) return null;
  return (
    <div
      aria-hidden
      className="pointer-events-none fixed inset-0 z-100"
      style={{
        backgroundImage: `url(${picture})`,
        backgroundSize: `${markSize}px`,
        imageRendering: "pixelated",
      }}
    />
  );
}
