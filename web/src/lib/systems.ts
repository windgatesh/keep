import type { Device } from "@/lib/types";

export const families = ["apple", "windows", "linux", "android", "other"] as const;

export type Family = (typeof families)[number];

const patterns: [Family, RegExp][] = [
  ["windows", /windows/i],
  ["apple", /mac|ios|ipad|darwin/i],
  ["android", /android/i],
  ["linux", /linux|ubuntu|debian|fedora|arch/i],
];

export function familyOf(system: string): Family {
  return patterns.find(([, pattern]) => pattern.test(system))?.[0] ?? "other";
}

export function countFamilies(devices: Device[]): { family: Family; count: number }[] {
  return families.map((family) => ({ family, count: devices.filter((device) => familyOf(device.system) === family).length })).filter((entry) => entry.count > 0);
}
