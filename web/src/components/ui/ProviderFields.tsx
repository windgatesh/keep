import { Field } from "@/components/ui/Field";
import { t } from "@/i18n/t";
import type { Preset, ProviderDraft } from "@/lib/providers";

type ProviderFieldsProps = { preset: Preset; draft: ProviderDraft; onChange: (draft: ProviderDraft) => void };

export function ProviderFields({ preset, draft, onChange }: ProviderFieldsProps) {
  function bind(key: keyof ProviderDraft) {
    return { value: draft[key], autoComplete: "off", onChange: (event: React.ChangeEvent<HTMLInputElement>) => onChange({ ...draft, [key]: event.target.value }) };
  }

  const microsoft = preset === "microsoft";

  return (
    <>
      {preset === "other" && <Field label={t("provider.name")} {...bind("name")} />}
      {preset !== "google" && <Field label={t(microsoft ? "provider.tenant" : "provider.address")} {...bind("address")} />}
      <Field label={t(microsoft ? "provider.application" : "provider.client")} {...bind("clientId")} />
      <Field label={t("provider.secret")} type="password" {...bind("secret")} autoComplete="new-password" />
      {!microsoft && <Field label={t(preset === "google" ? "provider.allow" : "provider.allowOptional")} {...bind("allow")} />}
    </>
  );
}
