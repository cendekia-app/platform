export type Install = "button" | "iphone";

/**
 * How this device can put the portal on its home screen; undefined when there is nothing to offer. Only the browser
 * knows whether its own installation is ready, and an iPhone leaves the steps to the person.
 */
export function installOf(device: {
  installed: boolean;
  closed: boolean;
  ready: boolean;
  userAgent: string;
}): Install | undefined {
  if (device.installed || device.closed) return undefined;
  if (device.ready) return "button";
  return /iPhone|iPad/.test(device.userAgent) ? "iphone" : undefined;
}
