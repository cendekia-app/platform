import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { useMutation } from "@tanstack/react-query";

import { download } from "~/lib/import-report";
import { useRepositories } from "~/providers/repositories";
export function ErrorDownload({ unit, id }: { unit: string; id: string }) {
  const { importer } = useRepositories();
  const request = useMutation({
    mutationFn: async (format: "csv" | "xlsx") => download(await importer.errors(unit, id, format)),
  });
  return (
    <div className="flex flex-wrap items-center gap-2">
      <span className="text-sm">{m.imp_errors()}</span>
      {(["xlsx", "csv"] as const).map((format) => (
        <Button
          key={format}
          variant="secondary"
          disabled={request.isPending}
          onClick={() => request.mutate(format)}
        >
          {format === "xlsx" ? "Excel" : "CSV"}
        </Button>
      ))}
      {request.isError && <p role="alert">{m.imp_download_error()}</p>}
    </div>
  );
}
