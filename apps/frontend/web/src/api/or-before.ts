import type { QueryFunctionContext } from "@tanstack/react-query";

import { isNetworkError } from "./errors";

/**
 * A refresh that never reached the server says nothing new, so what was read before it still stands. School Wi-Fi often
 * stays connected while the internet behind it is gone. After a refusal nothing comes back this way.
 */
export const orBefore =
  <T>(read: () => Promise<T>) =>
  async ({ client, queryKey }: Pick<QueryFunctionContext, "client" | "queryKey">): Promise<T> => {
    try {
      return await read();
    } catch (error) {
      const before = client.getQueryState<T>(queryKey);
      if (isNetworkError(error) && before?.status === "success" && before.data !== undefined)
        return before.data;
      throw error;
    }
  };
