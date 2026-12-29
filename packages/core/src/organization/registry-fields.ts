/** Match the whole NPSN field after the form has uppercased its input. */
export const npsnPattern = "[0-9A-Z]{8}";

/** Match a bare NSM in forms that forbid separators. */
export const nsmLength = 12;
export const nsmPattern = `[0-9]{${nsmLength}}`;
