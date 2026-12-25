import { Card, CardHeader, CardTitle } from "@cendekia/ui/components/card";
import { GlyphTile } from "@cendekia/ui/components/icon-tile";
import { Block } from "@cendekia/ui/components/page";
import { Tag } from "@cendekia/ui/components/tag";
import type { UserCircleIcon } from "@heroicons/react/24/outline";
import type { ReactNode } from "react";

export function SettingsSplit({ children: [main, side] }: { children: [ReactNode, ReactNode] }) {
  return (
    <Block className="grid grid-rows-[auto_1fr] gap-3 @5xl:grid-cols-12 @5xl:grid-rows-none">
      <div className="flex min-w-0 flex-col gap-3 @5xl:col-span-8">{main}</div>
      <div className="flex min-w-0 flex-col gap-3 @5xl:col-span-4">{side}</div>
    </Block>
  );
}

export function SettingsCard({
  icon: Icon,
  title,
  fact,
  children,
  fill,
}: {
  icon: typeof UserCircleIcon;
  title: string;
  fact?: string;
  children: ReactNode;
  fill?: boolean;
}) {
  return (
    <Card className={`flex min-w-0 flex-col overflow-hidden ${fill ? "flex-1" : ""}`}>
      <CardHeader className="min-h-14 flex-row flex-wrap items-center gap-3 px-5 pt-5 pb-1">
        <GlyphTile className="size-10 rounded-lg text-foreground [&_svg]:size-5">
          <Icon />
        </GlyphTile>
        <div className="min-w-0 flex-1">
          <CardTitle className="text-md font-semibold tracking-snug">{title}</CardTitle>
          {fact && <Tag className="rounded-md">{fact}</Tag>}
        </div>
      </CardHeader>
      {children}
    </Card>
  );
}

export function SettingRow({
  title,
  description,
  children,
}: {
  title: string;
  description: string;
  children: ReactNode;
}) {
  return (
    <div className="flex items-center gap-4 py-3">
      <div className="min-w-0 flex-1">
        <div className="text-sm font-medium">{title}</div>
        <div className="mt-0.5 text-xs text-muted-foreground">{description}</div>
      </div>
      {children}
    </div>
  );
}
