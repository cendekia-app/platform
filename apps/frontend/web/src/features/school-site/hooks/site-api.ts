import { ApiError } from "@cendekia/api-client";
import {
  addSitePhoto,
  changeSitePhoto,
  getSite,
  openSite,
  publishSitePage,
  saveSite,
  saveSitePage,
  setSiteNews,
  type SchoolSite,
  type SiteForm,
  type SiteItemStateState,
  type SitePage,
  type SitePageForm,
} from "@cendekia/api-client/communication";
import { m } from "@cendekia/i18n/messages";

import { json, ok } from "~/api/desk-requests";
import { FormError, problemCode } from "~/api/errors";
import { photoText } from "~/lib/form-photo";

/** Wide enough for a screen, and light enough for a visitor with a slow connection. */
const photoEdge = 1600;

export const siteKey = (unit: string) => ["school-site", unit];

/** A refusal to publish names the children, so that the office knows whom to ask. */
async function named<T>(request: Promise<T>): Promise<T> {
  try {
    return await request;
  } catch (error) {
    if (error instanceof ApiError && problemCode(error) === "child-no-consent")
      throw new FormError(
        m.web_no_consent({ names: error.errors.map(({ message }) => message).join(", ") }),
      );
    throw error;
  }
}

export const siteApi = {
  read: (unit: string) => ok<SchoolSite>(getSite({ ...json(unit), cache: "no-store" })),
  save: (unit: string, version: number, form: SiteForm) =>
    saveSite(form, { headers: { "X-Unit-ID": unit, "If-Match": `"${version}"` } }),
  open: (unit: string, open: boolean) => openSite({ open }, json(unit)),
  savePage: (unit: string, slug: string, form: SitePageForm) =>
    saveSitePage(slug, form, json(unit)),
  setPage: (unit: string, { slug, pageId, version }: SitePage, state: SiteItemStateState) =>
    named(publishSitePage(slug, { state, pageId, version }, json(unit))),
  setNews: (unit: string, id: string, on: boolean) => named(setSiteNews(id, { on }, json(unit))),
  addPhoto: async (unit: string, photo: File, caption: string, children: string[]) =>
    addSitePhoto(
      { data: await photoText(photo, photoEdge), caption, children, nobody: children.length === 0 },
      json(unit),
    ),
  setPhoto: (unit: string, id: string, state: SiteItemStateState) =>
    named(changeSitePhoto(id, { state }, json(unit))),
};
