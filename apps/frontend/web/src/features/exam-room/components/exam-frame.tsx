import type { ReactNode } from "react";

/** The room of one exam: nothing around it leads a student away. */
export const ExamFrame = ({ children }: { children: ReactNode }) => (
  <div className="flex min-h-dvh flex-col bg-canvas text-foreground">
    <main className="mx-auto flex w-full max-w-3xl flex-1 flex-col px-4 py-4 sm:py-6">
      {children}
    </main>
  </div>
);
