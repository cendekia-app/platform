/**
 * Keys of this browser that nobody can read out, not even this page: the browser only uses them. They live in IndexedDB,
 * and as long as the page where a browser has none, such as a private window.
 */
type Kept = CryptoKey | CryptoKeyPair;

const shelf = "keys";
const pageOnly = new Map<string, Kept>();

const asked = <T>(request: IDBRequest<T>) =>
  new Promise<T>((resolve, reject) => {
    request.addEventListener("success", () => resolve(request.result));
    request.addEventListener("error", () => reject(request.error ?? new Error("IndexedDB")));
  });

async function store(mode: IDBTransactionMode) {
  const opening = indexedDB.open("cendekia", 1);
  opening.addEventListener("upgradeneeded", () => opening.result.createObjectStore(shelf));
  const base = await asked(opening);
  const transaction = base.transaction(shelf, mode);
  transaction.addEventListener("complete", () => base.close());
  return transaction.objectStore(shelf);
}

/** Returns the key of this name, made on first use. Two calls at once get the same one. */
export async function keptKey<T extends Kept>(name: string, make: () => Promise<T>): Promise<T> {
  const known = pageOnly.get(name);
  if (known) return known as T;
  const made = await make();
  let key: Kept = made;
  try {
    const keys = await store("readwrite");
    const before = await asked<Kept | undefined>(keys.get(name));
    if (before) key = before;
    else await asked(keys.put(made, name));
  } catch {
    /* Without IndexedDB the key lives as long as the page. */
  }
  const first = pageOnly.get(name) ?? key;
  pageOnly.set(name, first);
  return first as T;
}

/** Keys that stay after signing out: what they lock exists nowhere else until it is sent. */
const stays = (name: unknown) => typeof name === "string" && name.startsWith("unsent-");

/** What was locked with these keys can never be opened again. */
export async function forgetKeys() {
  for (const name of pageOnly.keys()) if (!stays(name)) pageOnly.delete(name);
  try {
    const keys = await store("readwrite");
    for (const name of await asked(keys.getAllKeys())) if (!stays(name)) keys.delete(name);
  } catch {
    /* There was nothing to forget. */
  }
}
