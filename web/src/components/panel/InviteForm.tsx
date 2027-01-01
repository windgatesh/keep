"use client";

import { useState } from "react";
import { Button } from "@/components/ui/Button";
import { CopyLine } from "@/components/ui/CopyLine";
import { Field } from "@/components/ui/Field";
import { t } from "@/i18n/t";
import { invite } from "@/lib/people";
import { looksLikeEmail } from "@/lib/rules";

export function InviteForm({ onInvited }: { onInvited: () => Promise<void> }) {
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [link, setLink] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    setBusy(true);
    const { status, data } = await invite(name, email);
    setBusy(false);

    if (status === 201 && data) {
      setLink(data.link);
      await onInvited();
    }
  }

  return (
    <div className="animate-slide rounded-2xl border border-line bg-pane p-6">
      <h2 className="text-xl font-semibold tracking-[-0.025em]">{t("people.inviteTitle")}</h2>
      {link && (
        <div className="mt-6 grid grid-cols-[minmax(0,1fr)] gap-3">
          <p className="text-soft">{t("people.send", { name })}</p>
          <CopyLine text={link} strong />
        </div>
      )}
      {!link && (
        <form onSubmit={submit} className="mt-6 grid gap-4">
          <Field label={t("common.name")} autoFocus maxLength={64} value={name} onChange={(event) => setName(event.target.value)} />
          <Field label={t("common.email")} type="email" value={email} onChange={(event) => setEmail(event.target.value)} />
          <Button type="submit" tone="strong" size="large" disabled={busy || !name.trim() || !looksLikeEmail(email)}>
            {t("people.create")}
          </Button>
        </form>
      )}
    </div>
  );
}
