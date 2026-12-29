import { m } from "@cendekia/i18n/messages";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { LockClosedIcon } from "@heroicons/react/24/outline";

const LOCK_ICON = <LockClosedIcon />;

export function CashClosingState({ title }: { title: string }) {
  return (
    <Page>
      <PageHeader title={title} />
      <Block>
        <EmptyState
          icon={LOCK_ICON}
          title={m.closing_unavailable()}
          description={m.closing_unavailable_hint()}
        />
      </Block>
    </Page>
  );
}
