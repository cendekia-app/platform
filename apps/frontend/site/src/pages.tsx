/* oxlint-disable shadcn/no-unknown-classes -- these pages use the plain stylesheet situs.css; Tailwind does not run in this app */
import type { VisitedNews, VisitedPage, VisitedSite } from "@cendekia/api-client/communication";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { ReactNode } from "react";
import { renderToStaticMarkup } from "react-dom/server";

import { start, Words } from "./words";

import styles from "./situs.css?raw";

/** Nothing but the site's own photos, font and styles may load, and nothing may run. */
const policy =
  "default-src 'none'; img-src 'self'; style-src 'self'; font-src 'self'; base-uri 'none'; form-action 'none'";

type View = {
  site: VisitedSite;
  /** The way back to the first page of the site: "" there, "../" one step further in. */
  up: string;
};

const day = (at: string) => formatDate(new Date(at), { timeZone: "Asia/Jakarta" });
const photo = (id: string) => `foto/${id}.jpg`;

type Entry = { href: string; label: string };
const entries = ({ pages, news, photos }: VisitedSite): Entry[] => [
  { href: "", label: m.pub_home() },
  ...pages.map(({ slug, title }) => ({ href: `${slug}/`, label: title })),
  ...(news.length > 0 ? [{ href: "berita/", label: m.pub_news() }] : []),
  ...(photos.length > 0 ? [{ href: "galeri/", label: m.pub_photos() }] : []),
];

/** How many entries a wide menu shows before "Lainnya". */
const shownAtOnce = 6;

function Menu({ site, up, here }: View & { here: string }) {
  const all = entries(site);
  if (all.length < 2) return null;
  const items = (some: Entry[]) => (
    <ul>
      {some.map(({ href, label }) => (
        <li key={href}>
          <a href={up + href || "./"} aria-current={href === here ? "page" : undefined}>
            {label}
          </a>
        </li>
      ))}
    </ul>
  );
  const rest = all.slice(shownAtOnce);
  return (
    <nav aria-label={m.pub_menu()} className="menu">
      <details className="menu-narrow">
        <summary>{m.pub_menu()}</summary>
        {items(all)}
      </details>
      <div className="menu-wide">
        {items(all.slice(0, shownAtOnce))}
        {rest.length > 0 && (
          <details>
            <summary>{m.pub_more()}</summary>
            {items(rest)}
          </details>
        )}
      </div>
    </nav>
  );
}

const reachable = ({ location, phone, email }: VisitedSite) =>
  location.length + phone.length + email.length > 0;

const Contact = ({ site }: Pick<View, "site">) => {
  const { name, location, phone, email } = site;
  return (
    reachable(site) && (
      <section id="kontak" className="contact" aria-labelledby="kontak-judul">
        <h2 id="kontak-judul">{m.pub_contact()}</h2>
        {location.length > 0 && (
          <address>
            {location.map((line) => (
              <span key={line}>{line}</span>
            ))}
            <a
              href={`https://www.google.com/maps/search/?api=1&query=${encodeURIComponent([name, ...location].join(", "))}`}
              rel="noopener"
            >
              {m.pub_map()}
            </a>
          </address>
        )}
        {(phone || email) && (
          <ul>
            {phone && (
              <li>
                <a href={`tel:${phone.replace(/[^\d+]/g, "")}`}>{phone}</a>
              </li>
            )}
            {email && (
              <li>
                <a href={`mailto:${email}`}>{email}</a>
              </li>
            )}
          </ul>
        )}
      </section>
    )
  );
};

/** The frame of every page: who the school is on top, how to reach it below. */
function page(
  { site, up }: View,
  {
    title,
    about,
    here,
    head,
    children,
  }: { title?: string; about: string; here: string; head: ReactNode; children: ReactNode },
) {
  const full = title ? `${title}, ${site.name}` : site.name;
  return `<!doctype html>${renderToStaticMarkup(
    <html lang="id">
      <head>
        <meta charSet="utf-8" />
        <meta httpEquiv="Content-Security-Policy" content={policy} />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <title>{full}</title>
        {about && <meta name="description" content={about} />}
        <meta property="og:title" content={full} />
        <meta property="og:type" content="website" />
        <link rel="preload" href={`${up}huruf.woff2`} as="font" type="font/woff2" crossOrigin="" />
        <link rel="stylesheet" href={`${up}situs.css`} />
        <link rel="icon" href={`${up}ikon.svg`} type="image/svg+xml" />
      </head>
      <body>
        <a className="skip" href="#isi">
          {m.pub_skip()}
        </a>
        {head}
        <Menu site={site} up={up} here={here} />
        <main id="isi" className={here === "" && !title ? "home" : undefined}>
          {children}
        </main>
        <footer>
          <Contact site={site} />
          <p>{[site.name, site.foundationName].filter(Boolean).join(", ")}</p>
        </footer>
      </body>
    </html>,
  )}`;
}

/** Every page but the first carries the name of the school as a way home. */
const inner = (view: View, title: string, here: string, about: string, children: ReactNode) =>
  page(view, {
    title,
    about,
    here,
    head: (
      <header className="board board-small">
        <a href={view.up}>{view.site.name}</a>
      </header>
    ),
    children: (
      <>
        <h1>{title}</h1>
        {children}
      </>
    ),
  });

const NewsList = ({ news, up }: { news: VisitedNews[]; up: string }) => (
  <ol className="news">
    {news.map(({ id, title, body, publishedAt }) => (
      <li key={id}>
        <time dateTime={publishedAt.slice(0, 10)}>{day(publishedAt)}</time>
        <a href={`${up}berita/${id}/`}>{title}</a>
        <p>{start(body)}</p>
      </li>
    ))}
  </ol>
);

const Gallery = ({ photos, up }: { photos: VisitedSite["photos"]; up: string }) => (
  <ul className="gallery">
    {photos.map(({ id, caption, width, height }) => (
      <li key={id}>
        <figure>
          <img
            src={up + photo(id)}
            alt=""
            width={width}
            height={height}
            loading="lazy"
            decoding="async"
          />
          <figcaption>{caption}</figcaption>
        </figure>
      </li>
    ))}
  </ul>
);

function Home({ site, up }: View) {
  const { news, pages, photos, schools } = site;
  return (
    <>
      {news.length > 0 && (
        <section aria-labelledby="berita">
          <h2 id="berita">{m.pub_news()}</h2>
          <NewsList news={news.slice(0, 3)} up={up} />
          {news.length > 3 && <a href={`${up}berita/`}>{m.pub_news_all()}</a>}
        </section>
      )}
      {pages.length > 0 && (
        <section aria-labelledby="tentang">
          <h2 id="tentang">{m.pub_about()}</h2>
          <ul className="topics">
            {pages.map(({ slug, title, body }: VisitedPage) => (
              <li key={slug}>
                <a href={`${up}${slug}/`}>{title}</a>
                <p>{start(body, 100)}</p>
              </li>
            ))}
          </ul>
        </section>
      )}
      {schools.length > 0 && (
        <section aria-labelledby="sekolah" className="across">
          <h2 id="sekolah">{m.pub_schools()}</h2>
          <ul className="topics">
            {schools.map(({ address, name }) => (
              <li key={address}>
                {/* Every site is a folder beside this one, until schools have domains of their own. */}
                <a href={`${up}../${address}/`}>{name}</a>
              </li>
            ))}
          </ul>
        </section>
      )}
      {photos.length > 1 && (
        <section aria-labelledby="foto" className="across">
          <h2 id="foto">{m.pub_photos()}</h2>
          <Gallery photos={photos.slice(1, 7)} up={up} />
          {photos.length > 7 && <a href={`${up}galeri/`}>{m.pub_photos_all()}</a>}
        </section>
      )}
    </>
  );
}

/** The name board that stands in front of every school: the foundation, the school, its number and where it is. */
function Front({ site }: { site: VisitedSite }) {
  const { name, foundationName, schoolNumber, location, tagline, photos, pages } = site;
  const [first] = photos;
  const enrols = pages.some(({ slug }) => slug === "pendaftaran");
  return (
    <header className={first ? "front" : "front front-plain"}>
      {first && (
        <img
          src={photo(first.id)}
          alt={first.caption}
          width={first.width}
          height={first.height}
          fetchPriority="high"
        />
      )}
      <div className="board">
        {foundationName && <p className="board-owner">{foundationName}</p>}
        <h1>{name}</h1>
        {tagline && <p className="board-line">{tagline}</p>}
        {(schoolNumber || location.length > 0) && (
          <p className="board-facts">
            {schoolNumber && (
              <span>{`${schoolNumber.length > 8 ? "NSM" : "NPSN"} ${schoolNumber}`}</span>
            )}
            {location.length > 0 && <span>{location.at(-1)?.split(",")[0]}</span>}
          </p>
        )}
        {(enrols || reachable(site)) && (
          <p className="board-doors">
            {enrols && <a href="pendaftaran/">{m.pub_enrol()}</a>}
            {reachable(site) && <a href="#kontak">{m.pub_reach()}</a>}
          </p>
        )}
      </div>
    </header>
  );
}

/** The colour of a level, after the uniforms and signs of schools: red for SD, navy for SMP, grey for SMA, green for madrasah. */
const boards: Record<string, string> = {
  tk: "#0b5a70",
  sd: "#8f1d1d",
  smp: "#1c3664",
  ...Object.fromEntries(["sma", "smk", "pkbm", "lkp"].map((level) => [level, "#3a4351"])),
  ...Object.fromEntries(
    ["ra", "mi", "mts", "ma", "pesantren", "mdt_ula", "mdt_wustha", "mdt_ulya"].map((level) => [
      level,
      "#12533a",
    ]),
  ),
};
const colourOf = ({ level }: VisitedSite) => boards[level] ?? "#26324a";

const icon = (site: VisitedSite) =>
  renderToStaticMarkup(
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32">
      <rect width="32" height="32" rx="6" fill={colourOf(site)} />
      <text
        x="16"
        y="22.5"
        textAnchor="middle"
        // oxlint-disable-next-line shadcn/no-raw-colors -- a file of its own; no theme reaches it
        fill="#fff"
        fontFamily="sans-serif"
        fontSize="18"
        fontWeight="700"
      >
        {site.name.trim().charAt(0).toUpperCase()}
      </text>
    </svg>,
  );

/** Every file of a site but its photos and font, by path. */
export function filesOf(site: VisitedSite): Map<string, string> {
  const files = new Map<string, string>();
  const root: View = { site, up: "" };
  const about = site.tagline || m.pub_about_school({ name: site.name });
  files.set(
    "index.html",
    page(root, { about, here: "", head: <Front site={site} />, children: <Home {...root} /> }),
  );
  const one: View = { site, up: "../" };
  for (const { slug, title, body, publishedAt } of site.pages)
    files.set(
      `${slug}/index.html`,
      inner(
        one,
        title,
        `${slug}/`,
        start(body),
        <>
          <Words>{body}</Words>
          <p className="stamp">{m.pub_updated({ day: day(publishedAt) })}</p>
        </>,
      ),
    );
  if (site.news.length > 0)
    files.set(
      "berita/index.html",
      inner(
        one,
        m.pub_news(),
        "berita/",
        m.pub_news_about({ name: site.name }),
        <NewsList news={site.news} up="../" />,
      ),
    );
  for (const { id, title, body, publishedAt } of site.news)
    files.set(
      `berita/${id}/index.html`,
      inner(
        { site, up: "../../" },
        title,
        "",
        start(body),
        <>
          <p className="stamp">{day(publishedAt)}</p>
          <Words>{body}</Words>
        </>,
      ),
    );
  if (site.photos.length > 0)
    files.set(
      "galeri/index.html",
      inner(
        one,
        m.pub_photos(),
        "galeri/",
        m.pub_photos_about({ name: site.name }),
        <Gallery photos={site.photos} up="../" />,
      ),
    );
  files.set("ikon.svg", icon(site));
  files.set("situs.css", `:root{--board:${colourOf(site)}}\n${styles}`);
  return files;
}
