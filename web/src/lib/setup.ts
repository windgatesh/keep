import { api } from "@/lib/api";
import type { Mode, ProviderInput, Step } from "@/lib/types";

type Choice = { code: string; mode: Mode; organization: string };
type Account = { name: string; email: string; password: string };

export function checkSetup(code: string) {
  return api("POST", "/setup/check", { code });
}

export function setupAccount(choice: Choice, account: Account) {
  return api<Step>("POST", "/setup/account", { ...choice, ...account });
}

export function setupProvider(choice: Choice, providerId: string, provider?: ProviderInput) {
  return api<{ link: string }>("POST", "/setup/provider", { ...choice, providerId, provider });
}
