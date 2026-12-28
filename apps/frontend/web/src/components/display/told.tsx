/** A longer text under its name, inside a `dl`. */
export const Told = ({ name, text }: { name: string; text: string }) => (
  <div>
    <dt className="text-muted-foreground">{name}</dt>
    <dd className="max-w-prose whitespace-pre-line">{text}</dd>
  </div>
);
