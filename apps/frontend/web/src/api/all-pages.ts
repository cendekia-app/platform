type Page<T> = { items: T[]; nextCursor?: string };
export async function allPages<T>(load: (cursor?: string) => Promise<Page<T>>) {
  const items: T[] = [];
  async function read(cursor?: string): Promise<T[]> {
    const page = await load(cursor);
    items.push(...page.items);
    return page.nextCursor ? read(page.nextCursor) : items;
  }
  return read();
}
