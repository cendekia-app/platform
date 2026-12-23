import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Menu, MenuContent, MenuTrigger, MenuItem } from "@cendekia/ui/components/menu";
import { DownloadSimpleIcon } from "@phosphor-icons/react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import { useDataReports, useReadPermission } from "~/features/shell";
import { download } from "~/lib/import-report";
import { useRepositories } from "~/providers/repositories";

const formats = { xlsx: "Excel", comma: m.imp_comma, semicolon: m.imp_semicolon };
type Props = { source: string; filters: Record<string, string> };
export function ExportList(props: Props) {
  const { unit, enabled } = useDataReports();
  const allowed = useReadPermission("importer.export.create");
  return unit && enabled && allowed ? <Start key={unit} unit={unit} {...props} /> : null;
}
function Start({ unit, source, filters }: Props & { unit: string }) {
  const { importer } = useRepositories();
  const start = useMutation({
    mutationFn: ({ format, key }: { format: keyof typeof formats; key: string }) =>
      importer.start(unit, key, {
        source,
        filters: Object.fromEntries(Object.entries(filters).filter(([, v]) => v)),
        format: format === "xlsx" ? "xlsx" : "csv",
        csvDelimiter: format === "xlsx" ? undefined : format,
      }),
    retry: 1,
  });
  const id = start.data?.id;
  const result = useQuery({
    queryKey: ["export", unit, id],
    queryFn: () => importer.result(unit, id!),
    enabled: !!id,
    gcTime: 0,
    refetchInterval: (q) =>
      ["queued", "running"].includes(q.state.data?.status ?? "") ? 1500 : false,
  });
  const file = useMutation({
    mutationFn: async () => {
      const x = await importer.result(unit, id!);
      if (!x.resultUrl) throw new Error("expired");
      download(x.resultUrl);
    },
  });
  const busy =
    start.isPending ||
    (!!id &&
      ((!result.data && !result.isError) ||
        ["queued", "running"].includes(result.data?.status ?? "")));
  return (
    <div className="flex flex-wrap items-center gap-2">
      <Menu>
        <MenuTrigger asChild>
          <Button variant="secondary" disabled={busy}>
            <DownloadSimpleIcon aria-hidden />
            {busy ? m.imp_running() : m.imp_export()}
          </Button>
        </MenuTrigger>
        <MenuContent>
          {(["xlsx", "comma", "semicolon"] as const).map((format) => (
            <MenuItem
              key={format}
              onSelect={() => {
                file.reset();
                start.mutate({ format, key: crypto.randomUUID() });
              }}
            >
              {format === "xlsx" ? "Excel" : formats[format]()}
            </MenuItem>
          ))}
        </MenuContent>
      </Menu>
      {result.data?.status === "succeeded" && (
        <Button onClick={() => file.mutate()} disabled={file.isPending}>
          {m.imp_download()}
        </Button>
      )}
      {id && (
        <Link to="/data-quality/exports" search={{ unit }}>
          {m.imp_history()}
        </Link>
      )}
      {(start.isError || result.isError || result.data?.status === "failed") && (
        <span role="alert">{m.imp_export_failed()}</span>
      )}
      {file.isError && <span role="alert">{m.imp_download_error()}</span>}
    </div>
  );
}
