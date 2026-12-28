import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ArrowLeftIcon } from "@phosphor-icons/react";

import type { Origin } from "../model/origin";

/** The way back to the page a person left for help, as they left it. Nothing when they came from nowhere. */
export function BackToWork({
  origin,
  onBack,
}: {
  origin: Origin | undefined;
  onBack: (href: string) => void;
}) {
  if (!origin) return null;
  return (
    <Button onClick={() => onBack(origin.href)}>
      <ArrowLeftIcon aria-hidden />
      {origin.page ? m.help_back_to({ page: origin.page.name }) : m.status_back()}
    </Button>
  );
}
