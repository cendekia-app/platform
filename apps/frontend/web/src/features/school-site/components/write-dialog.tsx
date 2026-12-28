import type { SitePage } from "@cendekia/api-client/communication";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Textarea } from "@cendekia/ui/components/textarea";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { siteApi } from "../hooks/site-api";
import { type PageLine, slugOf, titleProblem } from "../model/site";

/** Writes the draft of a page. Its address comes from the first title and stays, so that links keep working. */
export const WriteDialog = ({
  unit,
  pages,
  line: { slug: known, title, hint, place, page },
  onSaved,
  onClose,
}: {
  unit: string;
  pages: readonly SitePage[];
  line: PageLine;
  onSaved: (slug: string) => void;
  onClose: () => void;
}) => (
  <FormDialog
    wide
    title={page ? m.web_page_edit() : title ? m.web_page_write({ name: title }) : m.web_page_new()}
    description={hint}
    submit={m.web_page_save()}
    send={async (_, form) => {
      const written = formText(form, "title");
      const slug = known || slugOf(written);
      const problem = known ? undefined : titleProblem(slug, pages);
      if (problem) throw new FormError(problem);
      await siteApi.savePage(unit, slug, { title: written, body: formText(form, "body"), place });
      return slug;
    }}
    onSaved={onSaved}
    onClose={onClose}
  >
    {(errors) => (
      <>
        <Field label={m.web_page_title()} error={errors.title}>
          <Input name="title" required maxLength={80} defaultValue={title} />
        </Field>
        <Field label={m.web_page_body()} hint={m.web_page_body_hint()} error={errors.body}>
          <Textarea
            name="body"
            required
            maxLength={10_000}
            className="min-h-64"
            defaultValue={page?.body}
          />
        </Field>
      </>
    )}
  </FormDialog>
);
