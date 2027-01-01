import { en } from "@/i18n/messages/en";

type Vars = Record<string, string | number>;

function lookup(key: string): unknown {
  return key.split(".").reduce<unknown>((node, part) => {
    if (node === null || typeof node !== "object") {
      return undefined;
    }

    return (node as Record<string, unknown>)[part];
  }, en);
}

export function t(key: string, vars: Vars = {}): string {
  const value = lookup(key);

  if (typeof value !== "string") {
    return key;
  }

  return value.replace(/\{(\w+)\}/g, (match, name: string) => String(vars[name] ?? match));
}

export function tCount(key: string, count: number): string {
  return t(`${key}.${count === 1 ? "one" : "many"}`, { count });
}
