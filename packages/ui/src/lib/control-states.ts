// The five control states from DESIGN.md (rest, hover, focus, invalid, disabled), shared so every text control
// looks the same. `controlStates` styles a control that is itself the input; `controlGroupStates` styles a wrapper
// around an input and reads the states from the input inside it.
export const controlStates = [
  "rounded-sm bg-card text-sm text-foreground shadow-control transition-shadow outline-none placeholder:text-faint-foreground",
  "hover:shadow-control-hover focus-visible:shadow-focus read-only:bg-subtle",
  "aria-invalid:shadow-danger-ring aria-invalid:hover:shadow-danger-ring aria-invalid:focus-visible:shadow-danger-ring",
  "aria-invalid:focus-visible:outline-2 aria-invalid:focus-visible:outline-solid aria-invalid:focus-visible:outline-offset-2 aria-invalid:focus-visible:outline-ring",
  "disabled:cursor-not-allowed disabled:bg-subtle disabled:opacity-60",
].join(" ");

export const controlGroupStates = [
  "rounded-sm bg-card text-sm text-foreground shadow-control transition-shadow",
  "hover:shadow-control-hover focus-within:shadow-focus has-[input:read-only]:bg-subtle",
  "has-aria-invalid:shadow-danger-ring has-aria-invalid:hover:shadow-danger-ring has-aria-invalid:focus-within:shadow-danger-ring",
  "has-[input:disabled]:cursor-not-allowed has-[input:disabled]:bg-subtle has-[input:disabled]:opacity-60",
].join(" ");
