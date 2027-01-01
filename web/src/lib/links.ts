import { api } from "@/lib/api";
import type { Step } from "@/lib/types";

export type OpenedLink = { kind: string; name: string; email: string };

export function openLink(token: string) {
  return api<OpenedLink>("POST", "/links/open", { token }, true);
}

export function acceptLink(token: string, password: string) {
  return api<Step>("POST", "/links/accept", { token, password });
}
