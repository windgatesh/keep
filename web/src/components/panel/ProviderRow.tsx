"use client";

import { useState } from "react";
import { Button } from "@/components/ui/Button";
import { Input } from "@/components/ui/Field";
import { Fold } from "@/components/ui/Fold";
import { ProviderIcon } from "@/components/ui/ProviderIcon";
import { Row } from "@/components/ui/Row";
import { SureButton } from "@/components/ui/SureButton";
import { t } from "@/i18n/t";
import { changeSecret, presetOf, removeProvider } from "@/lib/providers";
import { toast } from "@/lib/toast";
import type { ProviderChoice } from "@/lib/types";

type ProviderRowProps = { provider: ProviderChoice; text: string; editable: boolean; onChanged: () => Promise<void> };

export function ProviderRow({ provider, text, editable, onChanged }: ProviderRowProps) {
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

  const edit = (
    <Button small onClick={() => setOpen(!open)}>
      {t(open ? "common.cancel" : "common.edit")}
    </Button>
  );

  return (
    <Row icon={<ProviderIcon preset={presetOf(provider.name)} />} title={provider.name} text={text} action={editable && edit}>
      <Fold open={open}>
        <form onSubmit={save} className="flex gap-2">
          <Input type="password" autoComplete="new-password" placeholder={t("signIn.newSecret")} aria-label={t("signIn.newSecret")} value={secret} onChange={(event) => setSecret(event.target.value)} />
          <Button type="submit" tone="strong" disabled={busy || !secret.trim()}>
            {t("common.save")}
          </Button>
        </form>
        <div>
          <SureButton label={t("signIn.disconnect")} question={t("signIn.disconnectSure")} onConfirm={disconnect} />
        </div>
      </Fold>
    </Row>
  );
}
