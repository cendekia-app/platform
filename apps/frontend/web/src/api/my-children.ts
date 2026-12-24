import { listMyChildren } from "@cendekia/api-client/access";

/** Every child the signed-in guardian may see now. The server asks again on each call. */
async function myChildren() {
  const result = await listMyChildren({ cache: "no-store" });
  if (result.status !== 200) throw new Error("listMyChildren");
  return result.data.items;
}

export const myChildrenQuery = { queryKey: ["family-portal", "children"], queryFn: myChildren };

/** Whether a member of staff is also a guardian here, for the way into the portal. */
export const hasChildren = {
  ...myChildrenQuery,
  select: (children: Awaited<ReturnType<typeof myChildren>>) => children.length > 0,
};
