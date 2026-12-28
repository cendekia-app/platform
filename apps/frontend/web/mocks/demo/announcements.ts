import type { Announcement, AnnouncementForm } from "@cendekia/api-client/communication";
import { http, HttpResponse } from "msw";

// Synthetic announcements for mock mode; the server decides who may write and read what.
const DAY = 86_400_000;
const ago = (days: number) => new Date(Date.now() - days * DAY).toISOString();
type Seed = Pick<Announcement, "title" | "body" | "audience" | "status" | "authorName"> & {
  days: number;
  className?: string;
};
const seeds: Seed[] = [
  {
    title: "Pembagian rapor semester 1",
    body: "Bapak dan Ibu wali murid,\n\nRapor semester 1 dibagikan hari Sabtu pukul 08.00 sampai 11.00 di kelas masing-masing.\n\nMohon datang sendiri dan membawa kartu identitas. Wali yang berhalangan bisa mengambilnya di kantor tata usaha pada hari Senin.",
    audience: "school",
    status: "published",
    authorName: "Hj. Siti Aminah",
    days: 1,
  },
  {
    title: "Rapat guru sebelum libur",
    body: "Rapat dimulai pukul 13.00 di ruang guru. Bawa daftar nilai yang belum lengkap.",
    audience: "staff",
    status: "published",
    authorName: "Hj. Siti Aminah",
    days: 3,
  },
  {
    title: "Kunjungan ke perpustakaan daerah",
    body: "Kelas 4A berangkat hari Rabu pukul 07.30 dan kembali pukul 11.00. Murid memakai seragam olahraga dan membawa bekal.",
    audience: "class",
    className: "4A",
    status: "published",
    authorName: "Rina Wulandari",
    days: 6,
  },
  {
    title: "Jadwal masuk semester 2",
    body: "Murid masuk kembali hari Senin, 4 Januari 2027, pukul 07.00.",
    audience: "school",
    status: "draft",
    authorName: "Hj. Siti Aminah",
    days: 0,
  },
];
const units = new Map<string, Announcement[]>();

const problem = (code: string, title: string, status: number) =>
  HttpResponse.json(
    { type: "about:blank", title, status, code, traceId: "0".repeat(32) },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );

function open(request: Request): Announcement[] {
  const unit = request.headers.get("X-Unit-ID") ?? "";
  const known = units.get(unit);
  if (known) return known;
  const rows = seeds.map(({ days, className, ...row }, i): Announcement =>
    Object.assign(row, {
      id: `demo-announcement-${i + 1}`,
      ...(className ? { classGroupId: "demo-class-4a", classGroupName: className } : {}),
      createdAt: ago(days),
      ...(row.status === "published" ? { publishedAt: ago(days) } : {}),
      editable: true,
      version: 1,
    }),
  );
  units.set(unit, rows);
  return rows;
}

const addressed = (body: AnnouncementForm) => ({
  title: body.title,
  body: body.body,
  audience: body.audience,
  classGroupId: body.classGroupId,
  classGroupName: body.classGroupId?.replace(/^.*-/, "").toUpperCase(),
});

const base = "*/api/v1/communication/announcements";
const onRow = (
  path: string,
  method: "patch" | "post",
  change: (body: unknown) => Partial<Announcement>,
) =>
  http[method](`${base}/:id${path}`, async ({ request, params }) => {
    const row = open(request).find(({ id }) => id === params.id);
    if (!row) return problem("not-found", "Data tidak ditemukan", 404);
    if (request.headers.get("If-Match") !== `"${row.version}"`)
      return problem("version-conflict", "Data sudah berubah. Muat ulang, lalu coba lagi", 412);
    const body: unknown = await request.json().catch(() => ({}));
    Object.assign(row, change(body), { version: row.version + 1 });
    return HttpResponse.json(row);
  });

export const demoAnnouncementHandlers = [
  http.get(base, ({ request }) => {
    const status = new URL(request.url).searchParams.get("status") ?? "published";
    return HttpResponse.json({ items: open(request).filter((row) => row.status === status) });
  }),
  http.get(`${base}/:id`, ({ request, params }) => {
    const row = open(request).find(({ id }) => id === params.id);
    return row ? HttpResponse.json(row) : problem("not-found", "Data tidak ditemukan", 404);
  }),
  http.post(base, async ({ request }) => {
    const rows = open(request);
    const row: Announcement = {
      ...addressed((await request.json()) as AnnouncementForm),
      id: `demo-announcement-${rows.length + 1}`,
      status: "draft",
      authorName: "Anda",
      createdAt: ago(0),
      editable: true,
      version: 1,
    };
    rows.unshift(row);
    return HttpResponse.json(row, { status: 201 });
  }),
  onRow("", "patch", (body) => addressed(body as AnnouncementForm)),
  onRow("/publish", "post", () => ({ status: "published", publishedAt: ago(0) })),
  onRow("/withdraw", "post", (body) => ({
    status: "withdrawn",
    withdrawnAt: ago(0),
    reason: (body as { reason?: string }).reason,
  })),
];
