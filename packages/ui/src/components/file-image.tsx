import { useEffect, useRef, type ComponentProps } from "react";

import { cn } from "../lib/utils";

/** Shows a picture that this page holds, such as a chosen file; its object URL is released when the file changes or the image goes. */
export function FileImage({
  file,
  alt,
  sheet,
  className,
  ...props
}: ComponentProps<"img"> & {
  file: Blob;
  /** Drawn for paper, so it keeps a white sheet behind it in the dark as well. */
  sheet?: boolean;
}) {
  const image = useRef<HTMLImageElement>(null);
  useEffect(() => {
    const node = image.current;
    if (!node) return undefined;
    const url = URL.createObjectURL(file);
    node.src = url;
    return () => URL.revokeObjectURL(url);
  }, [file]);
  return (
    <img
      ref={image}
      alt={alt}
      className={cn(sheet && "rounded-md bg-white object-contain", className)}
      {...props}
    />
  );
}
