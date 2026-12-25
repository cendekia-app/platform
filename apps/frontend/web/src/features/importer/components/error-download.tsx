import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@cendekia/ui/components/menu";
import { DownloadSimpleIcon } from "@phosphor-icons/react";
import { useMutation } from "@tanstack/react-query";
import { toast } from "sonner";

import { download } from "~/lib/import-report";
import { useRepositories } from "~/providers/repositories";

/** The rows with a problem as a file, for whoever corrects the original. */
export function ErrorDownload({ unit, id }: { unit: string; id: string }) {
  const { importer } = useRepositories();
  const request = useMutation({
    mutationFn: async (format: "csv" | "xlsx") => download(await importer.errors(unit, id, format)),
    onError: () => toast.error(m.imp_download_error()),
  });
  return (
    <Menu>
      <MenuTrigger asChild>
        <Button loading={request.isPending}>
          <DownloadSimpleIcon aria-hidden />
          {m.imp_errors()}
        </Button>
      </MenuTrigger>
      <MenuContent align="end">
        <MenuItem onSelect={() => request.mutate("xlsx")}>Excel</MenuItem>
        <MenuItem onSelect={() => request.mutate("csv")}>CSV</MenuItem>
      </MenuContent>
    </Menu>
  );
}
