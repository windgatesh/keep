import { api } from "@/lib/api";
import type { ServerState, Step } from "@/lib/types";

export function getState() {
  return api<ServerState>("GET", "/state");
}

export function signIn(email: string, password: string) {
  return api<Step>("POST", "/session", { email, password });
}

export function sendCode(ticket: string, code: string) {
  return api("POST", "/session/code", { ticket, code });
}

export function signOut() {
  return api("DELETE", "/session");
}

export function providerLink(id: string): string {
  return `/api/session/provider/${encodeURIComponent(id)}`;
}
