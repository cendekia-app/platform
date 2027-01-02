type WithValue<T> = {
  [K in keyof T]-?: T & { [P in K]-?: Exclude<T[P], undefined> };
}[keyof T];

export function hasValue<T extends object>(draft: T): draft is WithValue<T> {
  return Object.values(draft).some((value) => value !== undefined);
}
