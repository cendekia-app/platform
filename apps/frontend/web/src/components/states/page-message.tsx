import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import type { ReactNode } from "react";

type PageMessageProps = {
  children: ReactNode;
  /** One sentence on the way out. */
  description?: ReactNode;
  icon?: ReactNode;
  /** Something the person must notice at once, such as a refusal. */
  alert?: boolean;
};

/** A page with nothing to list yet, such as "Pilih lembaga" or a refusal: one line in the middle of a full card. */
export function PageMessage({ children, description, icon, alert }: PageMessageProps) {
  return (
    <Card role={alert ? "alert" : undefined}>
      <EmptyState title={children} description={description} icon={icon} />
    </Card>
  );
}
