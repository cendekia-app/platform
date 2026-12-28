import { Card, CardHeader } from "@cendekia/ui/components/card";
import { Block } from "@cendekia/ui/components/page";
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
    <Card className={fill ? "flex-1" : undefined}>
      <CardHeader icon={<Icon />} title={title} description={fact} />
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
