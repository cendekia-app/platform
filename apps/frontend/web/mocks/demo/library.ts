import type {
  LendingRules,
  LibraryAccount,
  LibraryBook,
  LibraryBookPage,
  LibraryLoan,
  LibraryLoanPage,
  LibraryPeople,
} from "@cendekia/api-client/library";
import { http, HttpResponse } from "msw";

import { demoClassPupils } from "./grading";

// A synthetic library to look around in mock mode. The server keeps the rules.
const base = "*/api/v1/library";
const classId = "demo-class-4a";
const pupils = demoClassPupils()
  .filter(({ classGroupId }) => classGroupId === classId)
  .map(({ studentId: id, name, nis }) => ({ id, name, nis }));

const plain = {
  publisher: "Penerbit Contoh",
  isbn: "",
  year: 2020,
  lendable: true,
  canEdit: true,
  version: 1,
};
const copiesOf = (book: number, dueOn?: string) =>
  Array.from({ length: 3 }, (_, index) => ({
    id: `demo-copy-${book}-${index}`,
    code: `B0000${book}${index}`,
    state: index === 2 ? ("damaged" as const) : ("available" as const),
    version: 1,
    ...(index === 0 && dueOn ? { dueOn } : {}),
  }));
const books: LibraryBook[] = [
  {
    ...plain,
    id: "demo-book-1",
    title: "Petualangan di Kebun Raya",
    authors: "Penulis Contoh",
    callNumber: "813 PEN p",
    subject: "Novel anak",
    copies: copiesOf(1, "2026-12-18"),
  },
  {
    ...plain,
    id: "demo-book-2",
    title: "Ensiklopedia Hewan Nusantara",
    authors: "Tim Contoh",
    callNumber: "R 590 TIM e",
    subject: "Hewan, Referensi",
    lendable: false,
    copies: copiesOf(2),
  },
];
const loans: LibraryLoan[] = pupils.slice(0, 1).map(({ id, name, nis }) => ({
  id: "demo-loan-1",
  reader: { id, name, nis, kind: "student", className: "4A", left: false },
  bookId: "demo-book-1",
  title: "Petualangan di Kebun Raya",
  code: "B000010",
  borrowedOn: "2026-12-11",
  dueOn: "2026-12-18",
  lateDays: 7,
  renewals: 0,
  version: 1,
}));
const missing = () =>
  HttpResponse.json({ status: 404, title: "Buku tidak ditemukan" }, { status: 404 });

export const demoLibraryHandlers = [
  http.get(`${base}/books`, ({ request }) => {
    const q = new URL(request.url).searchParams.get("q")?.toLowerCase() ?? "";
    return HttpResponse.json({
      canEdit: true,
      items: books
        .filter(({ title, authors }) => `${title} ${authors}`.toLowerCase().includes(q))
        .map(({ copies, canEdit: _, version: __, ...book }) => {
          const inUse = copies.filter(({ state }) => state === "available");
          return {
            ...book,
            copies: inUse.length,
            onShelf: inUse.filter(({ dueOn }) => !dueOn).length,
          };
        }),
    } satisfies LibraryBookPage);
  }),
  http.get(`${base}/books/:id`, ({ params }) => {
    const found = books.find(({ id }) => id === params.id);
    return found ? HttpResponse.json(found) : missing();
  }),
  http.get(`${base}/lending-rules`, () =>
    HttpResponse.json({
      canEdit: true,
      pupils: { books: 2, days: 7, renewals: 1 },
      staff: { books: 5, days: 14, renewals: 1 },
      version: 1,
    } satisfies LendingRules),
  ),
  http.get(`${base}/people`, ({ request }) =>
    HttpResponse.json({
      classes: [{ id: classId, name: "4A" }],
      staff: [{ id: "demo-staff-1", name: "Guru Contoh" }],
      pupils: new URL(request.url).searchParams.has("classId") ? pupils : [],
    } satisfies LibraryPeople),
  ),
  http.post(`${base}/borrower-lookups`, () => {
    const [first] = loans;
    if (!first) return missing();
    return HttpResponse.json({
      reader: first.reader,
      loans,
      room: 1,
      renewable: [],
    } satisfies LibraryAccount);
  }),
  http.get(`${base}/loans`, () =>
    HttpResponse.json({
      items: loans,
      out: loans.length,
      late: loans.length,
    } satisfies LibraryLoanPage),
  ),
];
