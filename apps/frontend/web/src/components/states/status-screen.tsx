import { useId, type ReactNode } from "react";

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
 * on a phone.
 */
export function StatusScreen({ code, title, description, children }: StatusScreenProps) {
  const id = useId();
  return (
    <section aria-labelledby={id} className="grid flex-1 place-items-center px-6 py-16">
      <div className="flex w-full max-w-md flex-col items-center text-center">
        <p className="text-status-code">{code}</p>
        <h1 id={id} className="mt-4 text-2xl font-semibold tracking-display text-balance">
          {title}
        </h1>
        <p className="mt-2 max-w-sm text-md text-pretty text-muted-foreground">{description}</p>
        <div className="mt-6 flex w-full flex-col-reverse gap-2 sm:w-auto sm:flex-row sm:justify-center">
          {children}
        </div>
      </div>
    </section>
  );
}
