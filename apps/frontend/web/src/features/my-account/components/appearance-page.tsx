import { m } from "@cendekia/i18n/messages";
import { getLocale, getTextDirection, isLocale, setLocale } from "@cendekia/i18n/runtime";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { PaintBrushIcon } from "@phosphor-icons/react";
import { useMemo } from "react";

import { OptionRow } from "~/components/common/settings-split";

const appearanceIcon = <PaintBrushIcon />;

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
  const themeControl = useMemo(
    () => (
      <Segmented
        className="flex-wrap pointer-coarse:[&_button]:h-11"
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
    ),
    [theme, toggleTheme],
  );
  const languageLabel = useMemo(
    () => <label htmlFor="appearance-language">{m.appearance_language()}</label>,
    [],
  );
  const languageControl = useMemo(
    () => (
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
    ),
    [language],
  );

  return (
    <Page>
      <PageHeader title={m.nav_appearance()} />
      <Block>
        <Card lang={language} dir={getTextDirection(language)}>
          <CardHeader icon={appearanceIcon} title={m.appearance_card_title()} />
          <ul className="divide-y divide-border px-5">
            <OptionRow
              label={m.appearance_theme()}
              sub={m.appearance_device_only()}
              control={themeControl}
            />
            <OptionRow label={languageLabel} control={languageControl} />
          </ul>
        </Card>
      </Block>
    </Page>
  );
}
