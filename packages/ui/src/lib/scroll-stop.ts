/**
 * Ref of a box that scrolls. While its content does not fit, Tab reaches it so that the arrow keys can scroll it; not every
 * browser does that by itself.
 */
export function scrollStop(box: HTMLElement | null) {
  if (!box) return undefined;
  const measure = () => {
    const scrolls = box.scrollWidth > box.clientWidth || box.scrollHeight > box.clientHeight;
    box.tabIndex = scrolls ? 0 : -1;
  };
  if (typeof ResizeObserver === "undefined") {
    measure();
    window.addEventListener("resize", measure);
    return () => window.removeEventListener("resize", measure);
  }
  const sizes = new ResizeObserver(measure);
  for (const part of [box, ...box.children]) sizes.observe(part);
  return () => sizes.disconnect();
}
