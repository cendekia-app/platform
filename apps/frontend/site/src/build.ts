import { copyFile, mkdir, rename, rm, writeFile } from "node:fs/promises";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

import type { VisitedPhotoLink, VisitedSite } from "@cendekia/api-client/communication";

import { filesOf } from "./pages";

/* oxlint-disable no-await-in-loop -- one request after the other: a school has few photos, and the API counts requests */

/** Undefined when the school shows no site under this address, for whatever reason. */
async function read<T>(url: string): Promise<T | undefined> {
  const answer = await fetch(url, { headers: { Accept: "application/json" } });
  if (answer.status === 404) return undefined;
  if (!answer.ok) throw new Error(`${new URL(url).pathname} answered ${answer.status}`);
  return (await answer.json()) as T;
}

/** A name from the answer becomes a path, so it may not climb out of its folder. */
function plain(name: string) {
  if (!/^[a-z0-9-]+$/.test(name)) throw new Error("not a name for a folder");
  return name;
}

/**
 * Writes one site to `<out>/<address>`. The new one takes the place of the old one only when it is complete. A site
 * that was closed, and everything taken down or withdrawn since the last time, is gone afterwards.
 */
async function publish(api: string, out: string, address: string): Promise<"written" | "removed"> {
  const path = `${api}/api/v1/communication/sites/${plain(address)}`;
  const site = await read<VisitedSite>(path);
  const place = join(out, address);
  if (!site) {
    await rm(place, { recursive: true, force: true });
    return "removed";
  }
  for (const { slug } of site.pages) plain(slug);
  for (const { id } of [...site.news, ...site.photos]) plain(id);
  const next = join(out, `.${address}-next`);
  await rm(next, { recursive: true, force: true });
  await mkdir(join(next, "foto"), { recursive: true });
  const photos: VisitedSite["photos"] = [];
  for (const photo of site.photos) {
    const link = await read<VisitedPhotoLink>(`${path}/photos/${photo.id}`);
    if (!link) continue; // Taken down while this runs.
    const picture = await fetch(new URL(link.url, api));
    if (!picture.ok) throw new Error(`a photo answered ${picture.status}`);
    await writeFile(
      join(next, "foto", `${photo.id}.jpg`),
      Buffer.from(await picture.arrayBuffer()),
    );
    photos.push(photo);
  }
  for (const [name, text] of filesOf({ ...site, photos })) {
    await mkdir(dirname(join(next, name)), { recursive: true });
    await writeFile(join(next, name), text);
  }
  await copyFile(
    fileURLToPath(
      import.meta
        .resolve("@fontsource-variable/plus-jakarta-sans/files/plus-jakarta-sans-latin-wght-normal.woff2"),
    ),
    join(next, "huruf.woff2"),
  );
  await rm(place, { recursive: true, force: true });
  await rename(next, place);
  return "written";
}

const [api, out, ...addresses] = process.argv.slice(2);
if (!api || !out || addresses.length === 0)
  throw new Error("use: node dist/build.js <address of the API> <folder> <address of a site>...");
for (const address of addresses)
  process.stdout.write(`${address} ${await publish(new URL(api).origin, resolve(out), address)}\n`);
