import type { FoundationPolicy } from "@cendekia/api-client/consolidation";
import { formatShortDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { useQuery } from "@tanstack/react-query";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { governanceQueries } from "../hooks/governance-api";
import { useSteps } from "../hooks/use-steps";
import { policyMark, toConfirm } from "../model/policy";
import type { Reader, Viewer } from "../model/reader";
import { type PolicyCan, PolicyDialogs, type PolicyStep } from "./policy-dialogs";

/** The rules of a foundation: the office writes them, a school says that it read them (spec 0055, UX-002). */
export function PoliciesPage({ reader, can }: { reader: Reader; can: PolicyCan }) {
  const query = useQuery(governanceQueries.policies(reader));
  const { step, go, close, done } = useSteps<PolicyStep>(reader);
  const data = query.data;
  const writes = data?.viewer === "office" && can.write;
  const unread = data?.viewer === "school" ? data.items.filter(toConfirm) : [];
  return (
    <Page>
      <PageHeader
        title={m.gov_policies()}
        actions={
          writes && (
            <Button variant="primary" onClick={() => go({ kind: "write" })}>
              {m.gov_policy_write()}
            </Button>
          )
        }
      />
      {unread.length > 0 && (
        <Block>
          <Unread items={unread} onOpen={(one) => go({ kind: "read", id: one.id })} />
        </Block>
      )}
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              data?.items.length === 0 && (
                <EmptyState
                  title={m.gov_policies_none()}
                  description={
                    data.viewer === "office"
                      ? m.gov_policies_none_office()
                      : data.viewer === "school"
                        ? m.gov_policies_none_school()
                        : m.gov_policies_none_board()
                  }
                />
              )
            }
          >
            {({ items, viewer }) => (
              <PolicyList
                items={items}
                viewer={viewer}
                onOpen={(one) => go({ kind: "read", id: one.id })}
              />
            )}
          </ListState>
        </Card>
      </Block>
      {data && step && (
        <PolicyDialogs
          {...{ step, can, data }}
          unit={"unit" in reader ? reader.unit : undefined}
          onStep={go}
          onDone={done}
          onClose={close}
        />
      )}
    </Page>
  );
}

function Unread({
  items,
  onOpen,
}: {
  items: readonly FoundationPolicy[];
  onOpen: (policy: FoundationPolicy) => void;
}) {
  return (
    <Card>
      <CardHeader title={m.gov_policies_unread()} />
      <ul className="divide-y px-5 pb-2">
        {items.map((one) => (
          <li key={one.id} className="flex flex-wrap items-center gap-x-4 gap-y-3 py-4">
            <div className="min-w-48 flex-1">
              <p className="font-medium wrap-anywhere">{one.title}</p>
              <p className="mt-0.5 text-sm text-muted-foreground">
                {m.gov_starts({ day: formatShortDate(one.startsOn) })}
              </p>
            </div>
            <Button variant="primary" className="max-sm:w-full" onClick={() => onOpen(one)}>
              {m.gov_policy_open()}
            </Button>
          </li>
        ))}
      </ul>
    </Card>
  );
}

function PolicyList({
  items,
  viewer,
  onOpen,
}: {
  items: readonly FoundationPolicy[];
  viewer: Viewer;
  onOpen: (policy: FoundationPolicy) => void;
}) {
  return (
    <DataList
      columns={[
        { label: m.gov_policy_title(), main: true },
        { label: m.gov_policy_number(), width: "w-40", hide: "@3xl" },
        { label: m.gov_policy_starts(), width: "w-32", hide: "@2xl" },
        { label: m.gov_state(), width: "w-44" },
      ]}
      rows={items.map((one) => {
        const mark = policyMark(one, viewer);
        return {
          key: one.id,
          onClick: () => onOpen(one),
          cells: [
            <span key="title" className="min-w-0 wrap-anywhere">
              {one.title}
            </span>,
            one.number || "–",
            formatShortDate(one.startsOn),
            <Badge key="state" tone={mark.tone}>
              {mark.text}
            </Badge>,
          ],
        };
      })}
    />
  );
}
