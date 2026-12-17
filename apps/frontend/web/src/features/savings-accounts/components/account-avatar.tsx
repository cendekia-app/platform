import { Avatar } from "@cendekia/ui/components/avatar";

import type { AccountRecord } from "../model/savings-accounts-repository";

// The preview's DiceBear ToonHead SVGs retain Johan Melin's CC BY 4.0 attribution in their metadata.
export function AccountAvatar({
  account,
  large = false,
}: {
  account: Pick<AccountRecord, "name" | "portrait">;
  large?: boolean;
}) {
  if (!account.portrait) return <Avatar name={account.name} size={large ? "lg" : "md"} />;
  return (
    <img
      src={account.portrait}
      alt=""
      decoding="async"
      className={
        large
          ? "size-12 shrink-0 rounded-full ring-hairline"
          : "size-8 shrink-0 rounded-full ring-hairline"
      }
    />
  );
}
