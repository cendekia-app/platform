import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import type { Reader } from "../model/reader";
import { governanceKey } from "./governance-api";

/** The step that is open on a governance page, and what happens after a write. */
export function useSteps<Step>(reader: Reader) {
  const client = useQueryClient();
  const [step, go] = useState<Step>();
  const close = () => go(undefined);
  return {
    step,
    go,
    close,
    done: (message: string) => {
      close();
      toast.success(message);
      void client.invalidateQueries({ queryKey: governanceKey(reader) });
    },
  };
}
