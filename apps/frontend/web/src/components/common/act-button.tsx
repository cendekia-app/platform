import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import {
  createContext,
  useContext,
  useRef,
  useState,
  type ComponentProps,
  type ReactNode,
} from "react";
import { toast } from "sonner";

/** Whether the page lets the person write. Feature pages provide it; a write action outside one assumes it may write. */
export const WriteContext = createContext<{ readOnly: boolean }>({ readOnly: false });

/** The past-tense word of a done message ("Pengingat terkirim ke 5 guru" -> "Terkirim"), shown where the button was. */
export function doneWord(done: string): string {
  const w = done.split(/[\s,;.]+/).find((t) => /^(di|ter)[a-z]{3,}$/i.test(t));
  return w ? w[0]!.toUpperCase() + w.slice(1).toLowerCase() : "Selesai";
}

type ActButtonProps = Omit<ComponentProps<typeof Button>, "onClick" | "loading"> & {
  done: string;
  description?: string;
  failure?: string;
  onAction?: () => Promise<(() => void) | void> | (() => void) | void;
  onDone?: () => void;
  children: ReactNode;
};

/**
 * A one-step write (send a reminder, approve a loan, verify a record). Waits while pending, handles
 * failures with a retry toast, and supports optional undo; once done, the button swaps to a status
 * badge so the page shows the result. Read-only views hide it completely.
 */
export function ActButton({
  done,
  description,
  failure,
  onAction,
  onDone,
  children,
  ...props
}: ActButtonProps) {
  const { readOnly } = useContext(WriteContext);
  const [state, setState] = useState<"idle" | "done">("idle");
  const [pending, setPending] = useState(false);
  const busy = useRef(false);

  if (readOnly) return null;
  if (state === "done") return <Badge tone="success">{doneWord(done)}</Badge>;

  const execute = async () => {
    if (busy.current) return;
    busy.current = true;
    setPending(true);
    try {
      const undo = await onAction?.();
      setState("done");
      onDone?.();
      toast.success(done, {
        description,
        action: undo
          ? {
              label: "Batalkan",
              onClick: () => {
                undo();
                setState("idle");
              },
            }
          : undefined,
        duration: undo ? 8000 : undefined,
      });
    } catch {
      toast.error(failure ?? `${done.split(/[,;]/)[0]} belum berhasil`, {
        description: "Periksa koneksi lalu coba lagi.",
        action: {
          label: "Coba lagi",
          onClick: () => {
            void execute();
          },
        },
        duration: 10000,
      });
    } finally {
      busy.current = false;
      setPending(false);
    }
  };

  return (
    <Button
      {...props}
      loading={pending}
      onClick={() => {
        void execute();
      }}
    >
      {children}
    </Button>
  );
}
