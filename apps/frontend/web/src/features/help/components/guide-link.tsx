import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { ArrowSquareOutIcon, BookOpenIcon } from "@phosphor-icons/react";

/** The one guide that fits where the person came from, on the docs site. */
export function GuideLink({ url, title }: { url: string; title: string }) {
  return (
    <Card>
      <a
        href={url}
        target="_blank"
        rel="noopener noreferrer"
        className="flex items-center gap-4 rounded-xl p-4 outline-none hover:bg-subtle focus-visible:shadow-focus sm:p-5"
      >
        <BookOpenIcon aria-hidden className="size-5 shrink-0" />
        <span className="flex min-w-0 flex-1 flex-col gap-1">
          <span className="font-semibold wrap-anywhere">{title}</span>
          <span className="text-sm text-muted-foreground">{m.help_guide_tab()}</span>
        </span>
        <ArrowSquareOutIcon aria-hidden className="size-5 shrink-0 text-faint-foreground" />
      </a>
    </Card>
  );
}
