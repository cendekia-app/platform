import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { FileTextIcon, PlusIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { ownPage, type PageLine, pageLines } from "../model/site";
import { PageSheet } from "./page-sheet";
import { PageState } from "./page-state";
import type { TabProps } from "./site-page";
import { WriteDialog } from "./write-dialog";

const columns: DataColumn[] = [
  { label: m.web_page(), main: true },
  { label: m.web_page_state(), width: "w-32" },
];

/** The pages of the school, and those that school sites usually have (0072 UX-001). */
export function PagesTab(props: TabProps) {
  const { site, can, unit, onSaved } = props;
  const [opened, open] = useState<string>();
  const [writing, write] = useState<PageLine>();
  const lines = pageLines(site.pages).filter(({ page }) => page || can.write);
  const page = site.pages.find(({ slug }) => slug === opened);
  return (
    <>
      <Card>
        <CardHeader
          icon={<FileTextIcon />}
          title={m.web_tab_pages()}
          actions={
            can.write && (
              <Button
                className="pointer-coarse:min-h-11"
                onClick={() => write(ownPage(site.pages))}
              >
                <PlusIcon aria-hidden />
                {m.web_page_new()}
              </Button>
            )
          }
        />
        <DataList
          columns={columns}
          rows={lines.map((line) => ({
            key: line.slug,
            onClick: () => (line.page ? open(line.slug) : write(line)),
            cells: [
              <span key="title" className="flex min-w-0 flex-col">
                <span className="font-medium">{line.title}</span>
                {line.hint && (
                  <span className="text-sm font-normal text-muted-foreground">{line.hint}</span>
                )}
              </span>,
              <PageState key="state" page={line.page} />,
            ],
          }))}
        />
      </Card>
      {page && (
        <PageSheet
          {...props}
          page={page}
          onEdit={() => write({ ...page, page })}
          onClose={() => open(undefined)}
        />
      )}
      {writing && (
        <WriteDialog
          unit={unit}
          pages={site.pages}
          line={writing}
          onSaved={(slug) => {
            onSaved(m.web_page_saved());
            write(undefined);
            open(slug);
          }}
          onClose={() => write(undefined)}
        />
      )}
    </>
  );
}
