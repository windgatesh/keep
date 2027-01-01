"use client";

import { Backdrop } from "@/components/gate/Backdrop";
import { CompanyMark } from "@/components/ui/CompanyMark";
import { Logo } from "@/components/ui/Logo";
import { t } from "@/i18n/t";
import { cn } from "@/lib/cn";
import { useServer } from "@/lib/server-state";

type Steps = { current: number; total: number };
type GateProps = { title: string; text?: string; footer: React.ReactNode; note?: string; place?: string; steps?: Steps; children?: React.ReactNode; onSubmit?: () => void };

export function Gate({ title, text, footer, note, place, steps, children, onSubmit }: GateProps) {
  const { state } = useServer();
  const organization = place ?? state?.organization ?? "";

  function submit(event: React.FormEvent) {
    event.preventDefault();
    onSubmit?.();
  }

  return (
    <div className="gate relative isolate flex min-h-dvh overflow-hidden bg-page px-4 py-8 text-sm">
      <Backdrop />
      <main className="m-auto grid w-full max-w-[400px] animate-rise grid-cols-[minmax(0,1fr)] gap-5">
        <div className="flex items-center justify-center gap-3">
          <CompanyMark logo={state?.logo ?? ""} organization={organization} />
          <b className="min-w-0 truncate text-2xl font-semibold tracking-[-0.03em]">{organization || t("brand")}</b>
        </div>
        <div className="rounded-2xl border border-line bg-surface shadow-[0_30px_90px_rgb(0_0_0/0.12)] dark:shadow-[0_30px_90px_rgb(0_0_0/0.5)]">
          <div className="-mx-px -mt-px rounded-2xl border border-line bg-pane px-6 pt-8 pb-8 sm:px-10">
            <form key={title} onSubmit={submit} className="animate-slide">
              <h1 className="text-center text-[19px] font-semibold tracking-[-0.015em] text-balance">{title}</h1>
              {text && <p className="mt-1 text-center text-balance text-soft">{text}</p>}
              <div className="mt-7 grid grid-cols-[minmax(0,1fr)] gap-5 empty:hidden">{children}</div>
              <div className="mt-6 flex gap-2 empty:hidden">{footer}</div>
            </form>
          </div>
          {note && <p className="pt-4 text-center text-soft">{note}</p>}
          {steps && (
            <div role="img" aria-label={t("setup.step", { step: steps.current, total: steps.total })} className="flex justify-center gap-1.5 pt-5 pb-1">
              {Array.from({ length: steps.total }, (_, index) => (
                <span key={index} className={cn("h-1.5 rounded-full transition-[width,background-color] duration-300", index + 1 === steps.current ? "w-5 bg-fill" : "w-1.5", index + 1 < steps.current && "bg-soft", index + 1 > steps.current && "bg-raised")} />
              ))}
            </div>
          )}
          <p className="flex items-center justify-center gap-1.5 pt-2.5 pb-4 text-[13px] font-medium text-soft">
            {t("secured")}
            <Logo className="ml-0.5 w-5!" />
            {t("brand")}
          </p>
        </div>
      </main>
    </div>
  );
}
