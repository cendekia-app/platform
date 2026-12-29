import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Page, PageHeader } from "@cendekia/ui/components/page";
import { ArrowsRightLeftIcon } from "@heroicons/react/20/solid";
import { Link } from "@tanstack/react-router";
import { type ReactNode, useState } from "react";

export function DeskLayout({
  title,
  actions,
  children,
}: {
  title: string;
  actions?: ReactNode;
  children?: ReactNode;
}) {
  const [today] = useState(() => formatDate(new Date(), { weekday: true }));
  return (
    <Page className="text-sm wrap-anywhere">
      <PageHeader title={title} actions={actions} meta={children ? [today] : []} />
      {children ?? <Card pad>{m.teller_offline()}</Card>}
    </Page>
  );
}

export function CashLink({ primary = false }: { primary?: boolean }) {
  if (primary) {
    return (
      <Button variant="primary" asChild className="ml-auto">
        <Link to="/teller-desk/handover" search={true}>
          <ArrowsRightLeftIcon />
          {m.teller_count()}
        </Link>
      </Button>
    );
  }
  return (
    <Link
      to="/teller-desk/handover"
      search={true}
      className="w-full text-left transition-colors hover:text-foreground"
    >
      {m.teller_count()}
    </Link>
  );
}
