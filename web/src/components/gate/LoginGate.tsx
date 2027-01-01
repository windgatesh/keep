"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { CodeGate } from "@/components/gate/CodeGate";
import { Gate } from "@/components/gate/Gate";
import { Button, buttonStyle } from "@/components/ui/Button";
import { Field } from "@/components/ui/Field";
import { Icon } from "@/components/ui/Icon";
import { ProviderIcon } from "@/components/ui/ProviderIcon";
import { t } from "@/i18n/t";
import { toastLinkError } from "@/lib/link-error";
import { missingCommon, presetOf } from "@/lib/providers";
import { placeName, useRedirect, useServer } from "@/lib/server-state";
import { providerLink, signIn } from "@/lib/session";
import type { Step } from "@/lib/types";

const named = 2;

export function LoginGate() {
  const { state, refresh } = useServer();
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [step, setStep] = useState<Step | null>(null);
  const [asked, setAsked] = useState(false);
  const [busy, setBusy] = useState(false);

  useRedirect(state?.setup ? "/setup" : null);
  useEffect(toastLinkError, []);

  async function enter() {
    await refresh();
    router.replace("/");
  }

  function back() {
    setAsked(false);
    setPassword("");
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

  if (step) {
    return <CodeGate step={step} onDone={enter} onExpired={() => setStep(null)} />;
  }

  const missing = missingCommon(state.providers.map(({ name }) => name));
  const count = state.providers.length + missing.length;
  const typing = asked && state.accounts;

  return (
    <Gate
      title={typing ? t("login.password") : t("login.title", { place: placeName(state) })}
      text={typing ? email : t("login.text")}
      note={state.accounts ? t("login.forgot") : undefined}
      onSubmit={typing ? submit : () => setAsked(true)}
      footer={
        state.accounts && (
          <>
            {typing && (
              <Button size="large" onClick={back}>
                {t("common.back")}
              </Button>
            )}
            <Button type="submit" tone="strong" size="large" className="flex-1" disabled={busy}>
              {t(typing ? "login.submit" : "common.continue")}
              <Icon name="next" className="size-3" />
            </Button>
          </>
        )
      }
    >
      {!typing && count > 0 && (
        <div className="grid auto-cols-fr grid-flow-col gap-2">
          {state.providers.map(({ id, name }) => (
            <a key={id} href={providerLink(id)} aria-label={t("login.with", { name })} title={name} className={buttonStyle()}>
              <ProviderIcon preset={presetOf(name)} className="size-4" />
              {count <= named && <span className="truncate">{count === 1 ? t("login.with", { name }) : name}</span>}
            </a>
          ))}
          {missing.map((preset) => (
            <span key={preset} title={t("login.off", { name: t(`provider.${preset}`) })} className="grid">
              <Button disabled>
                <ProviderIcon preset={preset} className="size-4 opacity-40 grayscale" />
                <span className="truncate">{t(`provider.${preset}`)}</span>
              </Button>
            </span>
          ))}
        </div>
      )}
      {!typing && count > 0 && state.accounts && (
        <p className="flex items-center gap-4 text-soft before:h-px before:flex-1 before:bg-line after:h-px after:flex-1 after:bg-line">{t("login.or")}</p>
      )}
      {!typing && state.accounts && <Field label={t("common.email")} placeholder={t("login.placeholder")} required autoComplete="username" autoCapitalize="none" value={email} onChange={(event) => setEmail(event.target.value)} />}
      {typing && (
        <>
          <input type="text" name="username" autoComplete="username" value={email} readOnly hidden />
          <Field label={t("common.password")} type="password" required autoFocus autoComplete="current-password" value={password} onChange={(event) => setPassword(event.target.value)} />
        </>
      )}
    </Gate>
  );
}
