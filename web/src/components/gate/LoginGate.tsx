"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { CodeGate } from "@/components/gate/CodeGate";
import { Gate } from "@/components/gate/Gate";
import { Button, buttonStyle } from "@/components/ui/Button";
import { Field } from "@/components/ui/Field";
import { ProviderIcon } from "@/components/ui/ProviderIcon";
import { t } from "@/i18n/t";
import { cn } from "@/lib/cn";
import { toastLinkError } from "@/lib/link-error";
import { presetOf } from "@/lib/providers";
import { placeName, useRedirect, useServer } from "@/lib/server-state";
import { providerLink, signIn } from "@/lib/session";
import type { Step } from "@/lib/types";

export function LoginGate() {
  const { state, refresh } = useServer();
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [step, setStep] = useState<Step | null>(null);
  const [busy, setBusy] = useState(false);

  useRedirect(state?.setup ? "/setup" : null);
  useEffect(toastLinkError, []);

  async function enter() {
    await refresh();
    router.replace("/");
  }

  async function submit() {
    setBusy(true);
    const { status, data } = await signIn(email, password);
    setBusy(false);

    if (status !== 200 || !data) {
      return;
    }

    if (data.ticket) {
      setPassword("");
      setStep(data);
      return;
    }

    await enter();
  }

  if (!state || state.setup) {
    return null;
  }

  const place = placeName(state);

  if (step) {
    return <CodeGate place={place} step={step} onDone={enter} onExpired={() => setStep(null)} />;
  }

  return (
    <Gate
      place={place}
      title={t("login.title")}
      onSubmit={submit}
      footer={
        state.accounts && (
          <Button type="submit" tone="strong" disabled={busy || !email || !password}>
            {t("login.submit")}
          </Button>
        )
      }
    >
      {state.providers.map((provider) => (
        <a key={provider.id} href={providerLink(provider.id)} className={cn(buttonStyle(), "w-full")}>
          <ProviderIcon preset={presetOf(provider.name)} className="size-4" />
          {t("login.with", { name: provider.name })}
        </a>
      ))}
      {state.accounts && (
        <div className={cn("grid gap-3.5", state.providers.length > 0 && "mt-3.5")}>
          <Field label={t("common.email")} autoComplete="username" autoCapitalize="none" value={email} onChange={(event) => setEmail(event.target.value)} />
          <Field label={t("common.password")} type="password" autoComplete="current-password" value={password} onChange={(event) => setPassword(event.target.value)} />
        </div>
      )}
    </Gate>
  );
}
