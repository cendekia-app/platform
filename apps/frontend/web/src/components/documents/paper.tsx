import { m } from "@cendekia/i18n/messages";
import { cn } from "@cendekia/ui/lib/utils";
import {
  useEffect,
  useEffectEvent,
  useRef,
  useState,
  type CSSProperties,
  type ReactNode,
} from "react";
import { createPortal } from "react-dom";

/** A4 at 96 dots an inch: 210 mm, or 297 mm lying down. */
const dots = (millimetres: number) => (millimetres / 25.4) * 96;

/** One A4 sheet in the school's print type. */
export function Paper({ children }: { children: ReactNode }) {
  return <article className="doc-sheet doc-a4 doc-font-times wrap-anywhere">{children}</article>;
}

/** The school's heading: name, number, address and how to reach it over a double rule. */
export function Letterhead({
  name,
  number,
  address,
  contact,
}: {
  name: string;
  number: string;
  address: string;
  contact?: string;
}) {
  return (
    <header className="doc-kop-rule pb-2 text-center">
      <p className="doc-text-kop uppercase">{name}</p>
      {address && <p className="doc-text-small">{address}</p>}
      {contact && <p className="doc-text-small">{contact}</p>}
      {number && <p className="doc-text-small">{m.doc_npsn({ number })}</p>}
    </header>
  );
}

/** Arabic words on a sheet, from right to left, and named as Arabic for a screen reader. */
export const Arabic = ({ children }: { children: ReactNode }) => (
  <span lang="ar" dir="rtl" className="doc-arabic block">
    {children}
  </span>
);

const Watermark = ({ className }: { className?: string }) => (
  <div
    aria-hidden
    className={cn("pointer-events-none grid place-items-center overflow-hidden", className)}
  >
    <span className="doc-watermark">{m.doc_draft()}</span>
  </div>
);

/** Shows a sheet as it prints, made smaller as a whole where the screen is narrower than the paper. */
export function PaperPreview({
  draft,
  landscape = false,
  children,
}: {
  draft?: boolean;
  landscape?: boolean;
  children: ReactNode;
}) {
  const sheetWidth = dots(landscape ? 297 : 210);
  const frame = useRef<HTMLDivElement>(null);
  const [zoom, setZoom] = useState(1);
  useEffect(() => {
    const element = frame.current;
    if (!element || typeof ResizeObserver === "undefined") return undefined;
    const observer = new ResizeObserver(([entry]) => {
      if (entry) setZoom(Math.min(1, entry.contentRect.width / sheetWidth));
    });
    observer.observe(element);
    return () => observer.disconnect();
  }, [sheetWidth]);
  return (
    <div ref={frame} className="flex w-full justify-center overflow-hidden">
      <div
        className="doc-zoom doc-sheet-shadow relative"
        style={{ "--zoom": zoom } as CSSProperties}
      >
        {children}
        {draft && <Watermark className="absolute inset-0" />}
      </div>
    </div>
  );
}

/** Sends its sheets to the printer as soon as it appears, then says it is done. A draft is marked on every page. */
export function PrintJob({
  draft,
  children,
  onDone,
}: {
  draft?: boolean;
  children: ReactNode;
  onDone: () => void;
}) {
  const done = useEffectEvent(onDone);
  useEffect(() => {
    const { classList } = document.body;
    const finish = () => done();
    classList.add("doc-printing");
    window.addEventListener("afterprint", finish);
    let gone = false;
    const frame = requestAnimationFrame(() => {
      const print = () => {
        if (!gone) window.print();
      };
      const pictures = Array.from(document.querySelectorAll<HTMLImageElement>(".doc-print img"));
      // A picture that is still being read would print as an empty place.
      if (pictures.length) void Promise.allSettled(pictures.map((one) => one.decode())).then(print);
      else print();
    });
    return () => {
      gone = true;
      cancelAnimationFrame(frame);
      window.removeEventListener("afterprint", finish);
      classList.remove("doc-printing");
    };
  }, []);
  return createPortal(
    <div className="doc-print">
      {draft && <Watermark className="fixed inset-0" />}
      {children}
    </div>,
    document.body,
  );
}
