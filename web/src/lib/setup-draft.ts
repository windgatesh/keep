import type { Preset, ProviderDraft } from "@/lib/providers";
import type { Mode, ServerState } from "@/lib/types";

export type SetupStep = "code" | "mode" | "company" | "way" | "account" | "provider" | "connect";

export type SetupDraft = {
  step: SetupStep;
  code: string;
  mode: Mode;
  organization: string;
  way: string;
  name: string;
  email: string;
  preset: Preset;
  provider: Partial<Omit<ProviderDraft, "secret">>;
};

const storageKey = "windgate-setup";

export function newDraft(state: ServerState): SetupDraft {
  const way = state.managed && !state.accounts ? (state.providers[0]?.id ?? "") : "account";

  return { step: "code", code: "", mode: state.mode || "business", organization: state.organization, way, name: "", email: "", preset: "microsoft", provider: {} };
}

export function stepsFor(draft: SetupDraft, state: ServerState): SetupStep[] {
  if (state.managed) {
    const account: SetupStep[] = draft.way === "account" ? ["account"] : [];

    return state.providers.length > 0 ? ["code", "way", ...account] : ["code", ...account];
  }

  const company: SetupStep[] = draft.mode === "business" ? ["company"] : [];
  const entry: SetupStep[] = draft.way === "account" ? ["account"] : ["provider", "connect"];

  return ["code", "mode", ...company, "way", ...entry];
}

export function saveDraft(draft: SetupDraft) {
  sessionStorage.setItem(storageKey, JSON.stringify(draft));
}

export function loadDraft(): SetupDraft | null {
  const saved = sessionStorage.getItem(storageKey);

  return saved ? (JSON.parse(saved) as SetupDraft) : null;
}

export function dropDraft() {
  sessionStorage.removeItem(storageKey);
}
