import { m } from "@cendekia/i18n/messages";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { useNavigate } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { PageMessage } from "~/components/states/page-message";
import { useScopeFoundation } from "~/features/shell";

/** Opens one school of the foundation on its own home. */
export function useOpenSchool() {
  const navigate = useNavigate();
  return (unit: string) => void navigate({ to: "/", search: { unit } });
}

/** A page about the whole foundation asks for that view first. */
export function ForFoundation({
  title,
  children,
}: {
  title: string;
  children: (foundation: string) => ReactNode;
}) {
  const foundation = useScopeFoundation();
  if (foundation) return children(foundation);
  return (
    <Page>
      <PageHeader title={title} />
      <Block>
        <PageMessage>{m.foundation_pick()}</PageMessage>
      </Block>
    </Page>
  );
}
