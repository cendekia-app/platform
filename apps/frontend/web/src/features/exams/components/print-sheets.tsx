import type { ExamItem, ExamPaper, ExamQuestion } from "@cendekia/api-client/exam";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { ReactNode } from "react";

import { Letterhead, Paper } from "~/components/documents/paper";
import { Picture } from "~/components/questions/files";
import { Line as Written, Words } from "~/components/questions/words";

import { passageSpan } from "../model/print";
import { hasKey, keyWords, kindName, letter, matchesOf } from "../model/question";

// The options stand on paper in a fixed order.
/* oxlint-disable react/no-array-index-key */

export type SheetProps = {
  paper: ExamPaper;
  subject: string;
  school: { name: string; number: string; address: string };
};

const cell = "border doc-rule px-2 py-1 align-top";

function Head({ paper, subject, school, title }: SheetProps & { title: string }) {
  return (
    <>
      <Letterhead {...school} />
      <h2 className="doc-text-title mt-4 text-center uppercase">{title}</h2>
      <dl className="mt-3 grid grid-cols-2 gap-x-8 gap-y-0.5">
        <Line name={m.exm_subject()} value={subject} />
        <Line name={m.exm_grade()} value={paper.grade} />
        <Line name={m.exm_time()} value={m.exm_minutes_of({ count: paper.minutes })} />
        <Line name={m.exm_question_count()} value={formatNumber(paper.items.length)} />
      </dl>
    </>
  );
}

const Line = ({ name, value }: { name: string; value: string }) => (
  <div className="flex gap-2">
    <dt className="w-24 shrink-0">{name}</dt>
    <dd>: {value}</dd>
  </div>
);

/** Room for the pupil to write who they are. */
const Pupil = () => (
  <dl className="doc-rule mt-3 grid grid-cols-2 gap-x-8 gap-y-2 border-y py-3">
    {[m.rcd_name(), m.rcd_class(), m.exm_roll_number(), m.exm_date()].map((name) => (
      <div key={name} className="flex items-end gap-2">
        <dt className="w-24 shrink-0">{name}</dt>
        <dd className="doc-rule flex-1 border-b border-dotted">:</dd>
      </div>
    ))}
  </dl>
);

/** The questions as pupils get them. */
export function QuestionPaper(props: SheetProps) {
  const { paper } = props;
  return (
    <Paper>
      <Head {...props} title={paper.title} />
      <Pupil />
      {paper.instructions && (
        <section className="mt-3">
          <h3 className="font-bold">{m.exm_instructions()}</h3>
          <Words text={paper.instructions} />
        </section>
      )}
      <ol className="mt-4 flex flex-col gap-4">
        {paper.items.map((item, index) => (
          <li key={item.number}>
            <Passage items={paper.items} index={index} />
            <div className="flex break-inside-avoid gap-2">
              <span className="w-7 shrink-0">{item.number}.</span>
              <div className="min-w-0 flex-1">
                <Words text={item.question.text} />
                {item.question.picture && (
                  <Picture media={item.question.picture} className="mt-2 max-h-64" />
                )}
                {item.question.audio && <p className="mt-1 italic">{m.exm_sound_played()}</p>}
                <Asked question={item.question} />
              </div>
            </div>
          </li>
        ))}
      </ol>
    </Paper>
  );
}

/** A passage prints once, above the first of the questions that share it. */
function Passage({ items, index }: { items: readonly ExamItem[]; index: number }) {
  const span = passageSpan(items, index);
  if (!span) return null;
  const picture = items[index]?.question.passagePicture;
  return (
    <div className="mb-3">
      <p className="font-bold">
        {span.from === span.to
          ? m.exm_passage_one({ number: span.from })
          : m.exm_passage_many(span)}
      </p>
      <Words text={items[index]?.question.passage ?? ""} />
      {picture && <Picture media={picture} className="mt-2 max-h-72" />}
    </div>
  );
}

function Asked({ question: { kind, options } }: { question: ExamQuestion }) {
  if (kind === "short") return <p className="mt-2">{m.exm_answer_dots()}</p>;
  if (kind === "statement")
    return (
      <Ruled head={[m.exm_statement(), m.exm_true(), m.exm_false()]}>
        {options.map(({ text, picture }, i) => (
          <tr key={i}>
            <td className={cell}>
              {i + 1}. <Written text={text} />
              {picture && <Picture media={picture} className="max-h-32" />}
            </td>
            <td className={`${cell} w-20 text-center`}>{tick}</td>
            <td className={`${cell} w-20 text-center`}>{tick}</td>
          </tr>
        ))}
      </Ruled>
    );
  if (kind === "match") {
    const matches = matchesOf(options);
    return (
      <Ruled head={[m.exm_left_side(), m.exm_right_side()]}>
        {options.map(({ text, picture }, i) => (
          <tr key={i}>
            <td className={`${cell} w-1/2`}>
              {i + 1}. <Written text={text} />
              {picture && <Picture media={picture} className="max-h-32" />}
            </td>
            <td className={cell}>
              {letter(i)}. <Written text={matches[i] ?? ""} />
            </td>
          </tr>
        ))}
      </Ruled>
    );
  }
  return (
    <>
      {kind === "multiple" && <p className="italic">{m.exm_choose_all()}</p>}
      <ol className="mt-1">
        {options.map(({ text, picture }, i) => (
          <li key={i} className="flex gap-2">
            <span className="w-5 shrink-0">{letter(i)}.</span>
            <div className="min-w-0">
              {text && <Words text={text} />}
              {picture && <Picture media={picture} className="max-h-32" />}
            </div>
          </li>
        ))}
      </ol>
    </>
  );
}

/** Room for a tick, as schools print it. */
const tick = "(\u00A0\u00A0\u00A0)";

const Ruled = ({ head, children }: { head: string[]; children: ReactNode }) => (
  <table className="mt-2 w-full border-collapse">
    <thead>
      <tr>
        {head.map((name) => (
          <th key={name} className={`${cell} whitespace-nowrap`}>
            {name}
          </th>
        ))}
      </tr>
    </thead>
    <tbody>{children}</tbody>
  </table>
);

/** Where pupils mark their answers: circles for letters, lines for words. */
export function AnswerForm(props: SheetProps) {
  const { items, title } = props.paper;
  const keyed = items.filter(({ question }) => hasKey(question.kind));
  const written = items.filter(({ question }) => !hasKey(question.kind));
  return (
    <Paper>
      <Head {...props} title={m.exm_answer_sheet_of({ title })} />
      <Pupil />
      {keyed.length > 0 && (
        <ol className="mt-4 columns-2 gap-8">
          {keyed.map(({ number, question }) => (
            <li key={number} className="mb-1.5 flex break-inside-avoid gap-2">
              <span className="w-7 shrink-0 text-right">{number}.</span>
              <Circles question={question} />
            </li>
          ))}
        </ol>
      )}
      {written.length > 0 && (
        <ol className="mt-4 flex flex-col gap-5">
          {written.map(({ number, question }) => (
            <li key={number} className="flex break-inside-avoid gap-2">
              <span className="w-7 shrink-0 text-right">{number}.</span>
              <div className="flex-1">
                {Array.from({ length: question.kind === "essay" ? 6 : 1 }, (_, line) => (
                  <div key={line} className="doc-rule mb-1 h-7 border-b border-dotted" />
                ))}
              </div>
            </li>
          ))}
        </ol>
      )}
    </Paper>
  );
}

function Circles({ question: { kind, options } }: { question: ExamQuestion }) {
  const letters = kind === "statement" ? ["B", "S"] : options.map((_, i) => letter(i));
  const row = (
    <span className="flex gap-1.5">
      {letters.map((one) => (
        <span
          key={one}
          className="doc-text-tiny doc-rule grid size-5 place-items-center rounded-full border"
        >
          {one}
        </span>
      ))}
    </span>
  );
  if (kind === "choice" || kind === "multiple") return row;
  return (
    <span className="flex flex-col gap-1">
      {options.map((_, i) => (
        <span key={i} className="flex gap-2">
          <span className="w-4">{i + 1}</span>
          {row}
        </span>
      ))}
    </span>
  );
}

/** The key with points and how to mark what has no key. */
export function KeyPaper(props: SheetProps) {
  const { items, title, maxPoints } = props.paper;
  return (
    <Paper>
      <Head {...props} title={m.exm_key_of({ title })} />
      <Ruled head={[m.exm_number(), m.exm_kind(), m.exm_key(), m.exm_points(), m.exm_guide()]}>
        {items.map(({ number, question, maxPoints: most }) => (
          <tr key={number} className="break-inside-avoid">
            <td className={`${cell} text-center`}>{number}</td>
            <td className={cell}>{kindName(question.kind)}</td>
            <td className={cell}>
              {question.kind === "essay" ? "–" : <Written text={keyWords(question)} />}
            </td>
            <td className={`${cell} text-center`}>{most}</td>
            <td className={`${cell} w-2/5`}>
              {question.kind === "short" ? "" : <Words text={question.guide} />}
            </td>
          </tr>
        ))}
      </Ruled>
      <p className="mt-3">{m.exm_mark_formula({ points: formatNumber(maxPoints) })}</p>
    </Paper>
  );
}

/** Which topic and indicator each question covers. */
export function Blueprint(props: SheetProps) {
  const { items, title } = props.paper;
  return (
    <Paper>
      <Head {...props} title={m.exm_blueprint_of({ title })} />
      <Ruled
        head={[m.exm_number(), m.exm_topic(), m.exm_indicator(), m.exm_kind(), m.exm_points()]}
      >
        {items.map(({ number, question, maxPoints }) => (
          <tr key={number} className="break-inside-avoid">
            <td className={`${cell} text-center`}>{number}</td>
            <td className={cell}>{question.topic}</td>
            <td className={`${cell} w-2/5`}>{question.indicator || "–"}</td>
            <td className={cell}>{kindName(question.kind)}</td>
            <td className={`${cell} text-center`}>{maxPoints}</td>
          </tr>
        ))}
      </Ruled>
    </Paper>
  );
}
