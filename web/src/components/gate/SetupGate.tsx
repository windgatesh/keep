"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { CodeGate } from "@/components/gate/CodeGate";
import { Gate } from "@/components/gate/Gate";
import { Button } from "@/components/ui/Button";
import { CopyLine } from "@/components/ui/CopyLine";
import { Field, Input } from "@/components/ui/Field";
import { Options } from "@/components/ui/Options";
import { ProviderFields } from "@/components/ui/ProviderFields";
import { ProviderIcon } from "@/components/ui/ProviderIcon";
import { t } from "@/i18n/t";
import { toastLinkError } from "@/lib/link-error";
import { draftIsReady, emptyDraft, presetOf, presets, providerInput, type Preset } from "@/lib/providers";
import { looksLikeEmail, minPassword } from "@/lib/rules";
import { useRedirect, useServer } from "@/lib/server-state";
import { checkSetup, setupAccount, setupProvider } from "@/lib/setup";
import { dropDraft, loadDraft, newDraft, saveDraft, stepsFor, type SetupDraft } from "@/lib/setup-draft";
import type { ServerState, Step } from "@/lib/types";

const codeSize = 9;

function formatCode(text: string): string {
  const clean = text.replace(/[^a-z0-9]/gi, "").toUpperCase().slice(0, codeSize - 1);

  return clean.length > 4 ? `${clean.slice(0, 4)}-${clean.slice(4)}` : clean;
}

export function SetupGate() {
  const { state } = useServer();

  if (!state) {
    return null;
  }

  return <SetupSteps state={state} />;
}

function SetupSteps({ state }: { state: ServerState }) {
  const { refresh } = useServer();
  const router = useRouter();
  const [draft, setDraft] = useState<SetupDraft>(() => loadDraft() ?? newDraft(state));
  const [password, setPassword] = useState("");
  const [secret, setSecret] = useState("");
  const [step, setStep] = useState<Step | null>(null);
  const [busy, setBusy] = useState(false);
  const [finished, setFinished] = useState(false);

  useRedirect(!state.setup && !step && !finished ? "/" : null);
  useEffect(toastLinkError, []);

  const steps = stepsFor(draft, state);
  const index = Math.max(0, steps.indexOf(draft.step));
  const current = steps[index];
  const choice = { code: draft.code, mode: draft.mode, organization: draft.organization };
  const provider = { ...emptyDraft, ...draft.provider, secret };
  const ownProvider = state.providers.find((candidate) => candidate.id === draft.way);

  function change(patch: Partial<SetupDraft>) {
    setDraft((before) => ({ ...before, ...patch }));
  }

  function back() {
    change({ step: steps[index - 1] });
  }

  async function ready() {
    setFinished(true);
    dropDraft();
    await refresh();
    router.replace("/ready");
  }

  async function createAccount() {
    const { status, data } = await setupAccount(choice, { name: draft.name, email: draft.email, password });

    if (status !== 200 || !data) {
      return;
    }

    if (data.ticket) {
      setStep(data);
      return;
    }

    await ready();
  }

  async function goToProvider() {
    saveDraft(draft);
    const { status, data } = await setupProvider(choice, ownProvider?.id ?? "", ownProvider ? undefined : providerInput(draft.preset, provider));

    if (status === 200 && data) {
      window.location.assign(data.link);
    }
  }

  async function checkCode() {
    const { status } = await checkSetup(draft.code);

    if (status === 204) {
      change({ step: steps[index + 1] });
    }
  }

  async function submit() {
    const actions: Partial<Record<SetupDraft["step"], () => Promise<void>>> = { code: checkCode, account: createAccount, connect: goToProvider };
    const action = current === "way" && ownProvider ? goToProvider : actions[current];

    if (!action) {
      change({ step: steps[index + 1] });
      return;
    }

    setBusy(true);
    await action();
    setBusy(false);
  }

  if (step) {
    return <CodeGate place={t("brand")} step={step} onDone={ready} onExpired={() => router.replace("/login")} />;
  }

  if (!state.setup) {
    return null;
  }

  const complete: Record<SetupDraft["step"], boolean> = {
    code: draft.code.length === codeSize,
    mode: draft.mode !== "",
    company: draft.organization.trim() !== "",
    way: true,
    account: draft.name.trim() !== "" && looksLikeEmail(draft.email) && password.length >= minPassword,
    provider: true,
    connect: draftIsReady(draft.preset, provider),
  };

  const other = draft.preset === "other";
  const presetName = t(`provider.${draft.preset}`);
  const title = current === "connect" ? t(other ? "setup.connect.other" : "setup.connect.title", { name: presetName }) : t(`setup.${current}.title`);
  const described = current !== "mode" && current !== "provider" && !(current === "way" && state.managed);

  return (
    <Gate
      place={t("brand")}
      title={title}
      text={described ? t(`setup.${current}.text`) : undefined}
      onSubmit={submit}
      footer={
        <>
          <Button type="submit" tone="strong" disabled={busy || !complete[current]}>
            {current === "connect" ? t(other ? "setup.connect.submitOther" : "setup.connect.submit", { name: presetName }) : t("common.continue")}
          </Button>
          {index > 0 && <Button onClick={back}>{t("common.back")}</Button>}
          <small className="ml-auto text-sm text-faint">{t("setup.step", { step: index + 1, total: steps.length })}</small>
        </>
      }
    >
      {current === "code" && (
        <>
          <Input large autoFocus autoComplete="off" placeholder="XXXX-XXXX" aria-label={t("setup.code.label")} value={draft.code} onChange={(event) => change({ code: formatCode(event.target.value) })} />
          <CopyLine text={t("setup.code.command")} />
        </>
      )}
      {current === "mode" && (
        <Options
          label={title}
          value={draft.mode || "business"}
          onChange={(mode) => change({ mode })}
          options={[
            { id: "personal", title: t("setup.mode.personal"), text: t("setup.mode.personalText") },
            { id: "business", title: t("setup.mode.business"), text: t("setup.mode.businessText") },
          ]}
        />
      )}
      {current === "company" && <Input autoFocus maxLength={64} aria-label={t("setup.company.label")} value={draft.organization} onChange={(event) => change({ organization: event.target.value })} />}
      {current === "way" && (
        <Options
          label={title}
          value={draft.way}
          onChange={(way) => change({ way })}
          options={[
            ...(state.accounts || !state.managed ? [{ id: "account", title: t("setup.way.account"), text: t("setup.way.accountText") }] : []),
            ...(state.managed ? state.providers.map(({ id, name }) => ({ id, title: name, icon: <ProviderIcon preset={presetOf(name)} /> })) : [{ id: "provider", title: t(draft.mode === "personal" ? "setup.way.personal" : "setup.way.business"), text: t("setup.way.providerText") }]),
          ]}
        />
      )}
      {current === "account" && (
        <>
          <Field label={t("common.name")} autoFocus autoComplete="name" maxLength={64} value={draft.name} onChange={(event) => change({ name: event.target.value })} />
          <Field label={t("common.email")} type="email" autoComplete="username" value={draft.email} onChange={(event) => change({ email: event.target.value })} />
          <Field label={t("common.newPassword")} type="password" autoComplete="new-password" value={password} onChange={(event) => setPassword(event.target.value)} />
        </>
      )}
      {current === "provider" && (
        <Options<Preset> label={title} value={draft.preset} onChange={(preset) => change({ preset, provider: {} })} options={presets.map((preset) => ({ id: preset, title: t(`provider.${preset}`), icon: <ProviderIcon preset={preset} /> }))} />
      )}
      {current === "connect" && (
        <>
          <CopyLine text={`${state.address}/oauth/callback`} />
          <ProviderFields
            preset={draft.preset}
            draft={provider}
            onChange={({ secret: typed, ...rest }) => {
              setSecret(typed);
              change({ provider: rest });
            }}
          />
        </>
      )}
    </Gate>
  );
}
