"use client";

import { useState } from "react";
import { LuPlus } from "react-icons/lu";
import { Button } from "@/components/ui/Button";
import { CopyLine } from "@/components/ui/CopyLine";
import { Fold } from "@/components/ui/Fold";
import { ProviderFields } from "@/components/ui/ProviderFields";
import { ProviderIcon } from "@/components/ui/ProviderIcon";
import { Row } from "@/components/ui/Row";
import { t } from "@/i18n/t";
import { addProvider, draftIsReady, emptyDraft, presets, providerInput, type Preset } from "@/lib/providers";
import { toast } from "@/lib/toast";

export function ConnectProvider({ address, onConnected }: { address: string; onConnected: () => Promise<void> }) {
  const [open, setOpen] = useState(false);
  const [preset, setPreset] = useState<Preset | null>(null);
  const [draft, setDraft] = useState(emptyDraft);
  const [busy, setBusy] = useState(false);

  function toggle() {
    setOpen(!open);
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
      toggle();
      await onConnected();
    }
  }

  const action = (
    <Button small onClick={toggle}>
      {t(open ? "common.cancel" : "signIn.connect")}
    </Button>
  );

  return (
    <Row icon={<LuPlus aria-hidden="true" />} title={t("signIn.connectTitle")} text={t("signIn.connectText")} action={action}>
      <Fold open={open}>
        <div className="flex flex-wrap gap-2">
          {presets.map((name) => (
            <Button key={name} small tone={preset === name ? "strong" : "plain"} aria-pressed={preset === name} onClick={() => setPreset(name)}>
              <ProviderIcon preset={name} className="size-4" />
              {t(`provider.${name}`)}
            </Button>
          ))}
        </div>
        {preset && (
          <form onSubmit={submit} className="mt-2 grid grid-cols-[minmax(0,1fr)] gap-3.5">
            <p className="-mb-2 pl-0.5 text-sm text-soft">{t("signIn.callback")}</p>
            <CopyLine text={`${address}/oauth/callback`} />
            <ProviderFields preset={preset} draft={draft} onChange={setDraft} />
            <div>
              <Button type="submit" tone="strong" disabled={busy || !draftIsReady(preset, draft)}>
                {t("signIn.connect")}
              </Button>
            </div>
          </form>
        )}
      </Fold>
    </Row>
  );
}
