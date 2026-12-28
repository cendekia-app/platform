import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { EntryFrame } from "@cendekia/ui/components/entry-frame";
import type { ReactNode } from "react";

import { AppVersion } from "~/components/app-version";

/** The frame of the pages a family opens without an account. */
export function PublicPage({
  title,
  description,
  children,
}: {
  title: ReactNode;
  description?: ReactNode;
  children?: ReactNode;
}) {
  return (
    <EntryFrame
      wide
      label={m.apply_label()}
      title={title}
      description={description}
      footer={<AppVersion />}
    >
      {children}
    </EntryFrame>
  );
}

/** A page that could not be read, with another try. */
export function PublicFailure({ text, retry }: { text: string; retry: () => void }) {
  return (
    <>
      <p role="alert" className="text-sm">
        {text}
      </p>
      <Button onClick={retry}>{m.list_retry()}</Button>
    </>
  );
}
