import { m } from "@cendekia/i18n/messages";
import { WarningCircleIcon } from "@phosphor-icons/react";
import {
  type AriaAttributes,
  type ComponentProps,
  createContext,
  type ReactNode,
  useContext,
  useEffect,
  useId,
  useMemo,
  useState,
} from "react";

import { cn } from "../lib/utils";
import { Label } from "./label";

type FieldContextValue = {
  controlId: string;
  /** Makes an id the control brings the Field's control id, so the label and the hint ids follow it. */
  claim: (id: string | undefined) => void;
  labelId: string;
  describedBy: string | undefined;
  invalid: boolean;
};

const FieldContext = createContext<FieldContextValue | null>(null);

type ControlAria = {
  id?: string;
  "aria-describedby"?: string;
  "aria-invalid"?: AriaAttributes["aria-invalid"];
};

/**
 * Wires a control's props to the Field around it: the Field's id (so its label points here), its hint and error
 * added to the description, and `aria-invalid` while it shows an error. A control that brings its own id keeps it,
 * and the Field points its label at that id instead. Outside a Field the props pass through.
 */
export function useFieldControl<P extends ControlAria>(props: P): P {
  const field = useContext(FieldContext);
  const claim = field?.claim;
  const ownId = props.id;
  useEffect(() => {
    if (!claim || ownId === undefined) return undefined;
    claim(ownId);
    return () => claim(undefined);
  }, [claim, ownId]);
  if (!field) return props;
  const describedBy = [props["aria-describedby"], field.describedBy].filter(Boolean).join(" ");
  return {
    ...props,
    id: ownId ?? field.controlId,
    "aria-describedby": describedBy || undefined,
    "aria-invalid": field.invalid || props["aria-invalid"],
  };
}

/** The id of the surrounding Field's label, for controls that a `<label for>` cannot name, such as a radio group. */
export function useFieldLabelId(): string | undefined {
  return useContext(FieldContext)?.labelId;
}

type FieldProps = Omit<ComponentProps<"div">, "children"> & {
  label: ReactNode;
  /** A short note under the control: a format, a limit or an example. */
  hint?: ReactNode;
  /** What is wrong and how to fix it; marks the control invalid and is announced when it appears. */
  error?: ReactNode;
  /** Adds "Opsional" to the label; fields are required unless marked. */
  optional?: boolean;
  /** The control's id, for forms that name controls themselves; an id on the control itself wins, else generated. */
  htmlFor?: string;
  children: ReactNode;
};

/** A form row: label above the control, hint and error below, linked by `aria-describedby`. */
export function Field({
  label,
  hint,
  error,
  optional,
  htmlFor,
  className,
  children,
  ...props
}: FieldProps) {
  const generatedId = useId();
  const [claimedId, setClaimedId] = useState<string>();
  const controlId = claimedId ?? htmlFor ?? generatedId;
  const labelId = `${controlId}-label`;
  const hintId = hint ? `${controlId}-hint` : undefined;
  const errorId = error ? `${controlId}-error` : undefined;
  const describedBy = [hintId, errorId].filter(Boolean).join(" ") || undefined;
  const invalid = Boolean(error);
  const context = useMemo(
    () => ({ controlId, claim: setClaimedId, labelId, describedBy, invalid }),
    [controlId, labelId, describedBy, invalid],
  );

  return (
    <div data-slot="field" className={cn("flex flex-col gap-1.5", className)} {...props}>
      <Label id={labelId} htmlFor={controlId}>
        {label}
        {optional && (
          <>
            {" "}
            <span className="font-normal text-faint-foreground">{m.field_optional()}</span>
          </>
        )}
      </Label>
      <FieldContext value={context}>{children}</FieldContext>
      {hint && (
        <p id={hintId} className="text-sm text-muted-foreground">
          {hint}
        </p>
      )}
      {error && (
        <p
          id={errorId}
          role="alert"
          className="flex items-start gap-1.5 text-sm text-destructive-ink"
        >
          <WarningCircleIcon className="mt-0.5 size-4 shrink-0" aria-hidden />
          {error}
        </p>
      )}
    </div>
  );
}
