import { m } from "@cendekia/i18n/messages";
import { getLocale, getTextDirection, isLocale, setLocale } from "@cendekia/i18n/runtime";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { PaintBrushIcon } from "@phosphor-icons/react";

import { Block, Page, PageHeader } from "~/components/page/page";

const languages = [
  { value: "id", label: <span lang="id">Bahasa Indonesia</span> },
  { value: "en", label: <span lang="en">English</span> },
  { value: "ar", label: <span lang="ar">العربية</span> },
];

export function AppearancePage({
  theme,
  toggleTheme,
}: {
  theme: "light" | "dark";
  toggleTheme: () => void;
}) {
  const language = getLocale();

  return (
    <Page>
      <PageHeader title={m.nav_appearance()} />
      <Block>
        <Card lang={language} dir={getTextDirection(language)}>
          <CardHeader className="flex-row items-center gap-3 px-5 pt-5 pb-1">
            <span className="grid size-10 shrink-0 place-items-center rounded-md bg-card shadow-raised">
              <PaintBrushIcon className="size-5" aria-hidden />
            </span>
            <h2 className="min-w-0 text-base font-semibold tracking-tight">
              {m.appearance_card_title()}
            </h2>
          </CardHeader>
          <div className="divide-y divide-border px-5">
            <div className="flex flex-col items-start gap-x-4 gap-y-2 py-3 @sm:flex-row @sm:items-center @sm:justify-between">
              <div className="min-w-0">
                <p className="text-sm font-medium">{m.appearance_theme()}</p>
                <p className="mt-0.5 text-xs text-muted-foreground">{m.appearance_device_only()}</p>
              </div>
              <Segmented
                className="@max-sm:[&_button]:px-1.5 pointer-coarse:[&_button]:h-11"
                label={m.appearance_theme()}
                value={theme}
                onChange={(value) => {
                  if (value !== theme) toggleTheme();
                }}
                options={[
                  { value: "light", label: m.appearance_light() },
                  { value: "dark", label: m.appearance_dark() },
                ]}
              />
            </div>
            <div className="flex flex-col items-start gap-x-4 gap-y-2 py-3 @sm:flex-row @sm:items-center @sm:justify-between">
              <label htmlFor="appearance-language" className="text-sm font-medium">
                {m.appearance_language()}
              </label>
              <Select
                id="appearance-language"
                className="h-auto min-h-9 w-44 max-w-full py-2 pointer-coarse:min-h-11 [&>span]:wrap-break-word [&>span]:whitespace-normal"
                options={languages}
                value={language}
                dir={getTextDirection(language)}
                onValueChange={(value) => {
                  if (isLocale(value) && value !== language) void setLocale(value);
                }}
              />
            </div>
          </div>
        </Card>
      </Block>
    </Page>
  );
}
