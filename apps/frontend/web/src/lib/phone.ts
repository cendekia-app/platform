/** "0812-3456-7890" and "62 812 3456 7890" both become "+6281234567890". */
export const phoneNumber = (typed: string) =>
  typed.replace(/[\s().-]/g, "").replace(/^(\+62|62|0)/, "+62");
