"use client";

import { useState } from "react";
import { Network } from "@/components/panel/Network";
import { Box } from "@/components/ui/Box";
import { Button, buttonStyle } from "@/components/ui/Button";
import { CompanyMark } from "@/components/ui/CompanyMark";
import { CopyLine } from "@/components/ui/CopyLine";
import { Icon } from "@/components/ui/Icon";
import { ProviderFields } from "@/components/ui/ProviderFields";
import { ProviderIcon } from "@/components/ui/ProviderIcon";
import { Steps } from "@/components/ui/Steps";
import { Tile } from "@/components/ui/Tile";
import { t } from "@/i18n/t";
import { addProvider, consoles, draftIsReady, emptyDraft, presets, providerInput, type Preset } from "@/lib/providers";
import { toast } from "@/lib/toast";
import type { ServerState } from "@/lib/types";

const drawn: Preset[] = ["microsoft", "google", "okta", "keycloak"];

export function ConnectBox({ state, onConnected }: { state: ServerState; onConnected: () => Promise<void> }) {
  const [preset, setPreset] = useState<Preset | null>(null);
  const [draft, setDraft] = useState(emptyDraft);
  const [busy, setBusy] = useState(false);

  function close() {
    setPreset(null);
    setDraft(emptyDraft);
  }

  async function submit(event: React.FormEvent) {
    event.preventDefault();

    if (!preset) {
      return;
    }

    const input = providerInput(preset, draft);
    setBusy(true);
    const { status } = await addProvider(input);
    setBusy(false);

    if (status === 201) {
      toast(t("signIn.connected", { name: input.name }));
      close();
      await onConnected();
    }
  }

  if (!preset) {
    return (
      <Box className="gap-8 md:p-8! lg:flex-row! lg:items-center">
        <div className="flex-none lg:w-[340px]">
          <h2 className="text-[28px] leading-[1.1] font-semibold tracking-[-0.035em]">{t("signIn.connectTitle")}</h2>
          <p className="mt-2 text-sm text-soft">{t("signIn.connectText")}</p>
          <div className="mt-2 max-lg:hidden">
            <Network compact hub={<CompanyMark logo={state.logo} organization={state.organization} size="large" />} nodes={drawn.map((name) => ({ id: name, icon: <ProviderIcon preset={name} className="size-5" /> }))} />
          </div>
        </div>
        <div className="stagger grid flex-1 gap-2 sm:grid-cols-2">
          {presets.map((name) => (
            <button key={name} type="button" onClick={() => setPreset(name)} className="group flex items-center gap-4 rounded-2xl bg-surface p-4 text-left transition-[background-color,scale] duration-150 hover:bg-raised active:scale-[0.98]">
              <span className="grid size-13 flex-none place-items-center rounded-xl bg-pane">
                <ProviderIcon preset={name} className="size-6" />
              </span>
              <span className="min-w-0 flex-1">
                <b className="block truncate text-[15px] font-semibold">{t(`provider.${name}`)}</b>
                <span className="block truncate text-[13px] text-soft">{t(`signIn.about.${name}`)}</span>
              </span>
              <Icon name="next" className="size-3.5 text-faint transition-[translate] duration-200 group-hover:translate-x-0.5" />
            </button>
          ))}
        </div>
      </Box>
    );
  }

  const name = t(`provider.${preset}`);
  const site = consoles[preset];

  return (
    <Box className="gap-8 md:p-8! lg:flex-row!">
      <div key={preset} className="flex-none animate-rise lg:w-[340px]">
        <button type="button" onClick={close} className="mb-6 flex items-center gap-2 text-sm text-soft transition-colors duration-150 hover:text-ink">
          <Icon name="back" className="size-4" />
          {t("common.back")}
        </button>
        <Tile className="size-16! rounded-[20px]! bg-surface">
          <ProviderIcon preset={preset} className="size-8" />
        </Tile>
        <h2 className="mt-5 text-[28px] leading-[1.1] font-semibold tracking-[-0.035em]">{name}</h2>
        <div className="mt-6">
          <Steps steps={[t("signIn.steps.create"), t("signIn.steps.paste"), t("signIn.steps.fill")]} />
        </div>
        {site && (
          <a href={site} target="_blank" rel="noreferrer" className={`${buttonStyle()} mt-6`}>
            {t("signIn.openConsole", { name })}
            <Icon name="outside" className="size-3.5" />
          </a>
        )}
      </div>
      <form onSubmit={submit} className="grid flex-1 animate-slide grid-cols-[minmax(0,1fr)] content-start gap-4">
        <div>
          <p className="pb-1.5 text-[13px] font-medium">{t("signIn.callback")}</p>
          <CopyLine text={`${state.address}/oauth/callback`} />
        </div>
        <ProviderFields preset={preset} draft={draft} onChange={setDraft} />
        <div className="mt-1 flex justify-end">
          <Button type="submit" tone="strong" size="large" disabled={busy || !draftIsReady(preset, draft)}>
            {t("signIn.connect")}
          </Button>
        </div>
      </form>
    </Box>
  );
}
