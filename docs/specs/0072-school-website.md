# 0072. School website

Status: Adopted for build under Fariz's delegation, 2026-12-26; awaiting his review
Owner: Fariz
Lane: 3
Release: v1.0.0
Epics: EP-54
Modules: communication, org, privacy, people, roster, audit, access, apps/frontend/web, apps/frontend/site
Depends on: 0002 (school profile), 0005 (permissions), 0009 (consent), 0034 (announcements), 0050 (school copy)
Updated: 2026-12-26

## Objective

A family that looks for a school finds a page with its own name, how to reach it and what is new, also on a cheap phone. The
office writes that page where it already writes announcements, the principal decides what goes out, and no child appears on it
without the agreement of a guardian.

## Evidence and assumptions

- Schools' own sites look alike. [MAN 2 Kota Malang](https://man2kotamalang.sch.id), [MTsN 1 Kota Malang](https://mtsn1kotamalang.sch.id),
  [Tebuireng](https://tebuireng.online) and [Al Azhar](https://al-azhar.or.id) all have a welcome, a history, vision and mission,
  who leads the school, facilities, clubs, achievements, news and a way to complain. Foundations link to their schools.
- England lists [what a school must publish](https://www.gov.uk/guidance/what-maintained-schools-must-publish-online): contact
  details, admissions, curriculum, values, opening hours, uniform, charges and the complaints procedure. Parents get a paper
  copy for free. The search found no such list for Indonesia, so the page offers these as suggestions and requires none.
- A child's name and face are personal data. Publishing them needs the consent of a parent or guardian
  ([Hukumonline](https://www.hukumonline.com/klinik/a/akibat-hukum-posting-data-anak-di-medsos-tanpa-izin-ortu-lt6932e75e4ab29/), UU 27/2022
  article 25), and a parent can ask to take them down. PP 33/2026 adds from 16 January 2027 that a controller identifies
  children and can show the consent ([Katadata](https://katadata.co.id/finansial/makro/6a9979b7c5745/pp-pelindungan-data-pribadi-berlaku-januari-2027-ini-aturan-baru-data-anak)).
- Assumption: a site is read far more often than it changes. If wrong: the pages are rendered on request instead of built.
- Assumption: text, a few photos and news are enough. If wrong: a school keeps its own site and links to the forms here.

## Non-Goals

- A page builder, themes, colours of the school, video, comments, a contact form, visitor statistics and cookies.
- Addresses such as `sekolah.sch.id`. A domain needs a registrar and Cloudflare, which are infrastructure (open question 1).
- A list of teachers or pupils. A school names people in a text when they agree.

## Requirements

### Writing

- FR-001: When the operator or the principal saves the site, communication shall keep its address and its line under the name.
  An address is 3 to 40 lower-case letters, digits and hyphens and is unique across Cendekia.
- FR-002: When one of them saves a page, communication shall keep its title and text as a draft. What visitors read stays as it is.
- FR-003: A change of page state names the page ID and version read. When the principal publishes it, communication shall show that draft to visitors. When they take it down, visitors no
  longer find it.
- FR-004: When the principal puts a published announcement for the whole school on the site, communication shall show it as news.
  When the announcement is withdrawn or taken off, the news disappears.
- FR-005: When one of them adds a photo, communication shall keep it with a caption and the pupils who can be recognised, or the
  statement that nobody can. The principal publishes it.
- FR-006: When the principal opens or closes the site, communication shall show or hide all of it at once.

### Children

- FR-007: If a text or a caption that would be published holds the full name of a pupil without consent for the purpose
  `public_media`, then communication shall refuse it and tell the principal whose name it is.
- FR-008: If a pupil who can be recognised on a photo has no such consent, then communication shall refuse to publish the photo.
- FR-009: When a guardian withdraws the consent, communication shall stop showing the texts and photos of that child to visitors
  from that moment, without anybody taking them down.

### Reading

- FR-010: When somebody asks for an address, communication shall give what is published: the school's name, number, address and
  contact, the pages, the news and the photos. When the site is closed, the flag is off or the address is unknown, then it shall
  give one and the same answer. The site of a foundation's office also lists the foundation's schools with an open site.
- FR-011: The site app shall turn that answer into plain pages that need no script to read.

## Business Rules

- BR-001: Only a principal publishes. An operator prepares.
- BR-002: A visitor never learns that something was hidden, or why.
- BR-003: The full name of a pupil counts when it has two words or more. A single word would hide ordinary words.
- BR-004: Without the purpose `public_media` in the foundation's register, no pupil has consent.

## Quality Requirements

- NFR-001: The answer for visitors holds no personal data but the contact of the school and what the principal published.
- NFR-002: A page of the site weighs less than 100 KB without photos, meets WCAG 2.2 AA and works without scripts.
- NFR-003: The public operations run as `cendekia_applicant`, the database role for people without an account, which reads one
  address only.

## User Experience

- UX-001: `Situs Sekolah` lists the pages with their state in words: `Draf`, `Tampil`, `Ada perubahan`. The first visit offers the pages
  that school sites usually have, each with a hint of what belongs in it.
- UX-002: A refusal names the child and what to do: ask the guardian for consent, or take the name out.
- UX-003: The site starts with the name of the school, a photo, the news and the way to reach it. A phone number and an email open
  the phone and the mail app.

## Contract

| Operation         | Method and path                                | Permission                   | Scope  |
| ----------------- | ---------------------------------------------- | ---------------------------- | ------ |
| `getSite`         | GET /communication/site                        | `communication.site.read`    | unit   |
| `saveSite`        | PUT /communication/site                        | `communication.site.update`  | unit   |
| `openSite`        | POST /communication/site/opening               | `communication.site.publish` | unit   |
| `saveSitePage`    | PUT /communication/site/pages/{slug}           | `communication.site.update`  | unit   |
| `publishSitePage` | POST /communication/site/pages/{slug}/state    | `communication.site.publish` | unit   |
| `setSiteNews`     | PUT /communication/site/news/{id}              | `communication.site.publish` | unit   |
| `addSitePhoto`    | POST /communication/site/photos                | `communication.site.update`  | unit   |
| `changeSitePhoto` | PUT /communication/site/photos/{id}            | `communication.site.publish` | unit   |
| `showSite`        | GET /communication/sites/{address}             | —                            | public |
| `showSitePhoto`   | GET /communication/sites/{address}/photos/{id} | —                            | public |

Everything is behind the flag `communication.school_site`, which is off.

| Code               | Status | Title (shown to users)                        | When                             |
| ------------------ | ------ | --------------------------------------------- | -------------------------------- |
| `site-off`         | 403    | Situs sekolah belum dibuka untuk sekolah ini  | The flag is off                  |
| `address-taken`    | 409    | Alamat ini sudah dipakai sekolah lain         | FR-001                           |
| `child-no-consent` | 422    | Ada murid yang walinya belum menyetujui       | FR-007, FR-008. Names the pupils |
| `site-not-found`   | 404    | Situs tidak ditemukan                         | FR-010                           |
| `rate-limited`     | 429    | Terlalu banyak permintaan. Coba lagi sebentar | Public operations                |

## Data

`communication` gains `site`, `site_page` (draft and published text), `site_news` (which announcement), `site_photo` and
`site_child` (whose name or face a published item holds, so that a withdrawal hides it). Photos lie in private storage; a
visitor gets a link that lasts for minutes, and the site app copies the photo when it builds.

## Threats

| Threat                                             | Answer                                                                                  |
| -------------------------------------------------- | --------------------------------------------------------------------------------------- |
| A child's name or face goes online without consent | Refused at publishing, and hidden when the consent ends                                 |
| Somebody guesses which schools use Cendekia        | A closed, an unknown and a switched-off site give the same answer; requests are limited |
| A text carries a script or a false link            | Texts are plain; the site app writes them as text and links only to `https` addresses   |
| A photo carries where it was taken                 | It is drawn again when it is added, which leaves out what the camera wrote              |
| An operator publishes alone                        | Publishing is the principal's                                                           |

## Acceptance criteria

- AC-001 (FR-002, FR-003, BR-001): a draft is not on the site; an operator cannot publish; a page that was taken down is gone.
- AC-002 (FR-004): a withdrawn announcement leaves the news; one for a class or the staff cannot get in.
- AC-003 (FR-007 to FR-009, BR-003, BR-004): a name without consent is refused with the name; after consent it goes out; after the
  withdrawal it is gone at the next request.
- AC-004 (FR-010, BR-002, NFR-003): closed, unknown and switched-off give the same answer; the visitor's role reads one address and
  no draft; another unit's site is untouched.
- AC-005 (FR-005): a photo without a statement about children is refused; what the camera wrote is not in the stored photo.
- AC-006 (FR-011, NFR-002): the built pages hold no script, pass axe, and a text with markup shows the markup as text.
- AC-007: the operator prepares, the principal publishes, and a visitor reads the built site at 360 and 1280 px on the live stack.

## Open Questions

1. Where are the sites hosted and under which address? It needs a Cloudflare project, a token and a domain, and a rule for
   `sch.id` domains of the schools. Until then the site is built and served locally only.
2. How long may a photo of a child stay after the child left the school? Until a rule exists it stays while the consent stands.
