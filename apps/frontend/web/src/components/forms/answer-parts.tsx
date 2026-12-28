import type { BiodataAnswer } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { LockSimpleIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";
import { toast } from "sonner";

import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import {
  answered,
  type AnswerPart,
  formAgreed,
  formAnswers,
  labelOf,
  progress,
} from "~/lib/biodata";

import { AnswerFields } from "./answer-fields";
import { FormDialog } from "./form-sheet";

type Source<P, T> = {
  writes: (part: P) => boolean;
  /** Reads one sensitive part on its own, which the server records. Without it every part is there already. */
  open?: ((part: P) => Promise<P>) | undefined;
  save: (part: P, answers: BiodataAnswer[], agreed: boolean) => Promise<T>;
  onSaved: (saved: T) => void;
  explain: (error: unknown) => string;
};

/** A long form as one row per part, each opened and changed in a window of its own. */
export function AnswerParts<P extends AnswerPart, T>({
  parts,
  ...source
}: Source<P, T> & { parts: readonly P[] }) {
  const [opened, setOpened] = useState<P>();
  const { writes, open } = source;
  const apart = (part: P) => part.sensitive && !!open;
  const action = (part: P) => {
    if (apart(part)) return m.bio_open();
    if (!writes(part)) return m.bio_view();
    return part.answers.length ? m.bio_edit() : m.bio_fill();
  };
  const close = () => setOpened(undefined);
  return (
    <>
      <ul className="flex flex-col divide-y text-sm">
        {parts.map((part) => (
          <li key={part.key} className="flex min-h-14 items-center gap-3 py-2">
            <div className="min-w-0 flex-1">
              <p className="font-medium">{labelOf(part)}</p>
              <p className="text-muted-foreground tabular">
                {apart(part) ? (
                  <span className="inline-flex items-center gap-1">
                    <LockSimpleIcon aria-hidden className="size-3.5 shrink-0" />
                    {m.bio_recorded()}
                  </span>
                ) : (
                  progress(part)
                )}
              </p>
            </div>
            {(writes(part) || apart(part) || part.answers.length > 0) && (
              <Button
                size="sm"
                aria-label={m.bio_action_of({ action: action(part), part: labelOf(part) })}
                onClick={() => setOpened(part)}
              >
                {action(part)}
              </Button>
            )}
          </li>
        ))}
      </ul>
      {opened &&
        (open && opened.sensitive ? (
          <ApartPart {...source} open={open} part={opened} close={close} />
        ) : (
          <Part {...source} part={opened} close={close} />
        ))}
    </>
  );
}

type PartProps<P, T> = Source<P, T> & { part: P; close: () => void };

function ApartPart<P extends AnswerPart, T>({
  open,
  ...props
}: PartProps<P, T> & { open: (part: P) => Promise<P> }) {
  const { part, explain, close } = props;
  // One key per opened window: health and income leave memory with it.
  const [key] = useState(() => ["answer-part", crypto.randomUUID()]);
  const query = useQuery({
    queryKey: key,
    queryFn: () => open(part),
    // A refocus must not record another read.
    gcTime: 0,
    staleTime: Infinity,
  });
  if (query.data) return <Part {...props} part={query.data} />;
  return (
    <Window title={labelOf(part)} close={close}>
      <ListState query={query} explain={explain}>
        {() => null}
      </ListState>
    </Window>
  );
}

function Part<P extends AnswerPart, T>({ part, writes, save, onSaved, close }: PartProps<P, T>) {
  if (!writes(part)) {
    const items = answered(part);
    return (
      <Window title={labelOf(part)} close={close}>
        {items.length ? <Facts items={items} /> : <p className="text-sm">{m.bio_empty()}</p>}
      </Window>
    );
  }
  return (
    <FormDialog
      wide
      title={labelOf(part)}
      description={m.bio_form_hint()}
      submit={m.period_save()}
      send={(_, form) => save(part, formAnswers(part.fields, form), formAgreed(form))}
      onSaved={(saved) => {
        toast.success(m.bio_saved({ part: labelOf(part) }));
        onSaved(saved);
        close();
      }}
      onClose={close}
    >
      {(errors, changed) => <AnswerFields {...{ part, errors, changed }} />}
    </FormDialog>
  );
}

/** Something to read, with nothing to send. */
export function Window({
  title,
  close,
  children,
}: {
  title: string;
  close: () => void;
  children: ReactNode;
}) {
  return (
    <Dialog open onOpenChange={(next) => !next && close()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
        </DialogHeader>
        <DialogBody>{children}</DialogBody>
      </DialogContent>
    </Dialog>
  );
}
