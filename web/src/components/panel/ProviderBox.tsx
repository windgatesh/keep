"use client";

import { useState } from "react";
import { Box } from "@/components/ui/Box";
import { Button } from "@/components/ui/Button";
import { Input } from "@/components/ui/Field";
import { ProviderIcon } from "@/components/ui/ProviderIcon";
import { SureButton } from "@/components/ui/SureButton";
import { Tile } from "@/components/ui/Tile";
import { t } from "@/i18n/t";
import { changeSecret, presetOf, removeProvider } from "@/lib/providers";
import { toast } from "@/lib/toast";
import type { ProviderChoice } from "@/lib/types";

type ProviderBoxProps = { provider: ProviderChoice; text: string; editable: boolean; onChanged: () => Promise<void> };

export function ProviderBox({ provider, text, editable, onChanged }: ProviderBoxProps) {
  const [open, setOpen] = useState(false);
  const [secret, setSecret] = useState("");
  const [busy, setBusy] = useState(false);

  async function save(event: React.FormEvent) {
    event.preventDefault();
    setBusy(true);
    const { status } = await changeSecret(provider.id, secret);
    setBusy(false);

    if (status === 204) {
      setSecret("");
      setOpen(false);
      toast(t("signIn.secretSaved"));
    }
  }

  async function disconnect() {
    const { status } = await removeProvider(provider.id);

    if (status === 204) {
      toast(t("signIn.disconnected", { name: provider.name }));
      await onChanged();
    }
  }

  return (
    <Box>
      <div className="flex items-center gap-3.5">
        <Tile>
          <ProviderIcon preset={presetOf(provider.name)} className="size-5" />
        </Tile>
        <div className="min-w-0 flex-1">
          <h2 className="truncate text-sm font-medium">{provider.name}</h2>
          <p className="truncate text-[13px] text-soft">{text}</p>
        </div>
      </div>
      {editable && !open && (
        <div className="mt-5 flex flex-wrap gap-2">
          <Button onClick={() => setOpen(true)}>{t("signIn.secret")}</Button>
          <SureButton label={t("signIn.disconnect")} question={t("signIn.disconnectSure")} onConfirm={disconnect} />
        </div>
      )}
      {open && (
        <form onSubmit={save} className="mt-5 flex animate-rise gap-2">
          <Input type="password" autoFocus autoComplete="new-password" placeholder={t("signIn.newSecret")} aria-label={t("signIn.newSecret")} value={secret} onChange={(event) => setSecret(event.target.value)} />
          <Button size="large" onClick={() => setOpen(false)}>
            {t("common.cancel")}
          </Button>
          <Button type="submit" tone="strong" size="large" disabled={busy || !secret.trim()}>
            {t("common.save")}
          </Button>
        </form>
      )}
    </Box>
  );
}
