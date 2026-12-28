import type { Export } from "@cendekia/api-client/importer";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Menu,
  MenuContent,
  MenuItem,
  MenuSeparator,
  MenuTrigger,
} from "@cendekia/ui/components/menu";
import { DownloadSimpleIcon } from "@phosphor-icons/react";
import { useMutation } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { toast } from "sonner";

import type { Repositories } from "~/api/repositories";
import { useDataReports, useReadPermission } from "~/features/shell";
import { download } from "~/lib/import-report";
import { useRepositories } from "~/providers/repositories";

const formats = { xlsx: () => "Excel", comma: m.imp_comma, semicolon: m.imp_semicolon };
type Format = keyof typeof formats;
type Props = { source: string; filters: Record<string, string> };

/** Exports the list as it is filtered now; the file arrives by itself once the server has made it. */
export function ExportList(props: Props) {
  const { unit, enabled } = useDataReports();
  const allowed = useReadPermission("importer.export.create");
  return unit && enabled && allowed ? <Start key={unit} unit={unit} {...props} /> : null;
}

const pause = (ms: number) =>
  new Promise<void>((resolve) => {
    setTimeout(resolve, ms);
  });

/** Waits for the file. A long export goes on without this page and stays in the list of exports. */
async function finished(importer: Repositories["importer"], unit: string, id: string, tries = 80) {
  const result: Export = await importer.result(unit, id);
  if (result.status !== "queued" && result.status !== "running") return result;
  if (tries === 0) return result;
  await pause(1500);
  return finished(importer, unit, id, tries - 1);
}

function Start({ unit, source, filters }: Props & { unit: string }) {
  const { importer } = useRepositories();
  const start = useMutation({
    mutationFn: async ({ format, key }: { format: Format; key: string }) => {
      const { id } = await importer.start(unit, key, {
        source,
        filters: Object.fromEntries(Object.entries(filters).filter(([, value]) => value)),
        format: format === "xlsx" ? "xlsx" : "csv",
        csvDelimiter: format === "xlsx" ? undefined : format,
      });
      return finished(importer, unit, id);
    },
    onSuccess: ({ status, resultUrl }) => {
      if (resultUrl) {
        download(resultUrl);
        toast.success(m.imp_downloaded());
      } else if (status === "failed" || status === "expired") toast.error(m.imp_export_failed());
      else toast.info(m.imp_export_later());
    },
    onError: () => toast.error(m.imp_export_failed()),
  });
  return (
    <Menu>
      <MenuTrigger asChild>
        <Button loading={start.isPending}>
          <DownloadSimpleIcon aria-hidden />
          {m.imp_export()}
        </Button>
      </MenuTrigger>
      <MenuContent align="end">
        {(Object.keys(formats) as Format[]).map((format) => (
          <MenuItem
            key={format}
            onSelect={() => start.mutate({ format, key: crypto.randomUUID() })}
          >
            {formats[format]()}
          </MenuItem>
        ))}
        <MenuSeparator />
        <MenuItem asChild>
          <Link to="/data-quality/exports" search={{ unit }}>
            {m.imp_history()}
          </Link>
        </MenuItem>
      </MenuContent>
    </Menu>
  );
}
