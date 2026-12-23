import { useEffect, useRef, type ComponentProps } from "react";

/** Shows a picture that is still a local file; its object URL is released when the file changes or the image goes. */
export function FileImage({ file, alt, ...props }: ComponentProps<"img"> & { file: File }) {
  const image = useRef<HTMLImageElement>(null);
  useEffect(() => {
    const node = image.current;
    if (!node) return undefined;
    const url = URL.createObjectURL(file);
    node.src = url;
    return () => URL.revokeObjectURL(url);
  }, [file]);
  return <img ref={image} alt={alt} {...props} />;
}
