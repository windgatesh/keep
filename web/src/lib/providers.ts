import { t } from "@/i18n/t";
import { api } from "@/lib/api";
import type { ProviderInput } from "@/lib/types";

export const presets = ["microsoft", "google", "okta", "keycloak", "authentik", "other"] as const;

export type Preset = (typeof presets)[number];
export type ProviderDraft = { name: string; address: string; clientId: string; secret: string; allow: string };

export const emptyDraft: ProviderDraft = { name: "", address: "", clientId: "", secret: "", allow: "" };

export const consoles: Partial<Record<Preset, string>> = {
  microsoft: "https://entra.microsoft.com/#view/Microsoft_AAD_RegisteredApps/ApplicationsListBlade",
  google: "https://console.cloud.google.com/apis/credentials",
};

const common: Preset[] = ["google", "microsoft"];
const googleIssuer = "https://accounts.google.com";

function issuerOf(preset: Preset, address: string): string {
  const clean = address.trim();

  if (preset === "google") {
    return googleIssuer;
  }

  if (preset === "microsoft") {
    return `https://login.microsoftonline.com/${encodeURIComponent(clean)}/v2.0`;
  }

  if (/^https?:\/\//.test(clean)) {
    return clean;
  }

  return `https://${clean}`;
}

export function providerInput(preset: Preset, draft: ProviderDraft): ProviderInput {
  return {
    name: preset === "other" ? draft.name.trim() : t(`provider.${preset}`),
    issuer: issuerOf(preset, draft.address),
    clientId: draft.clientId,
    secret: draft.secret,
    allow: draft.allow.split(/[\s,]+/).filter(Boolean),
  };
}

export function draftIsReady(preset: Preset, draft: ProviderDraft): boolean {
  const addressed = preset === "google" ? draft.allow.trim() !== "" : draft.address.trim() !== "";

  return addressed && draft.clientId.trim() !== "" && draft.secret.trim() !== "" && (preset !== "other" || draft.name.trim() !== "");
}

export function presetOf(name: string): Preset {
  const lower = name.toLowerCase();

  return presets.find((preset) => lower.includes(preset)) ?? "other";
}

export function missingCommon(names: string[]): Preset[] {
  const connected = names.map(presetOf);

  if (connected.some((preset) => !common.includes(preset))) {
    return [];
  }

  return common.filter((preset) => !connected.includes(preset));
}

export function addProvider(input: ProviderInput) {
  return api("POST", "/providers", input);
}

export function changeSecret(id: string, secret: string) {
  return api("PUT", `/providers/${encodeURIComponent(id)}/secret`, { secret });
}

export function removeProvider(id: string) {
  return api("DELETE", `/providers/${encodeURIComponent(id)}`);
}
