import { type ReactNode, useEffect, useId, useRef } from "react";

type StatusScreenProps = {
  /** The bare status code, such as "404"; the title still says what happened in words. */
  code: "403" | "404" | "500";
  title: string;
  description: string;
  /** The actions: at most two buttons, secondary first and primary last. */
  children: ReactNode;
};

/**
 * The one layout for a route that cannot show its content (DESIGN.md "States", spec 0031 UX-004): centred in the
 * page panel, the status code set large in place of an icon, a title, one sentence and at most two actions, stacked
 * on a phone. The title takes focus when the screen appears, so a screen reader reads why the page did not open even
 * when it replaced the page after a workspace switch; the title is described by the sentence under it.
 */
export function StatusScreen({ code, title, description, children }: StatusScreenProps) {
  const id = useId();
  const descriptionId = useId();
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => heading.current?.focus({ preventScroll: true }), []);
  return (
    <section
      aria-labelledby={id}
      className="relative isolate grid flex-1 place-items-center px-6 py-16"
    >
      <div aria-hidden className="pointer-events-none absolute inset-0 -z-10 bg-status-field" />
      <div className="flex w-full max-w-md flex-col items-center text-center">
        <p className="text-status-code">{code}</p>
        <h1
          id={id}
          ref={heading}
          tabIndex={-1}
          aria-describedby={descriptionId}
          className="mt-4 text-2xl font-semibold tracking-display text-balance outline-none"
        >
          {title}
        </h1>
        <p id={descriptionId} className="mt-2 max-w-sm text-md text-pretty text-muted-foreground">
          {description}
        </p>
        <div className="mt-6 flex w-full flex-col gap-2 sm:w-auto sm:flex-row sm:justify-center">
          {children}
        </div>
      </div>
    </section>
  );
}
