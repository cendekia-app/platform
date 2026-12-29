/** Normalize a phone for a lookup that applies its own validation rules. */
export const phoneNumber = (typed: string) =>
  typed.replace(/[\s().-]/g, "").replace(/^(\+62|62|0)/, "+62");
