import { Block } from "@cendekia/ui/components/page";

import { Notices } from "./components/notices";
import { Purposes } from "./components/purposes";

/** What guardians of the foundation's schools are told about their data, and what they are asked to agree to. */
export function FoundationPrivacy({ foundation }: { foundation: string }) {
  return (
    <>
      <Block>
        <Notices foundation={foundation} />
      </Block>
      <Block>
        <Purposes foundation={foundation} />
      </Block>
    </>
  );
}
