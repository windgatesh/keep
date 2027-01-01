type PageProps = { title: string; text?: string; action?: React.ReactNode; children?: React.ReactNode };

export function Page({ title, text, action, children }: PageProps) {
  return (
    <div className="mx-auto w-[calc(100%-36px)] animate-rise pt-[22px] pb-36 md:w-[min(740px,calc(100%-72px))] md:pt-[34px]">
      <div className="mb-7 flex items-start justify-between gap-4">
        <div className="min-w-0">
          <h1 className="text-[28px] leading-[1.15] font-semibold tracking-[-0.03em] md:text-[34px]">{title}</h1>
          {text && <p className="mt-[3px] text-base text-soft">{text}</p>}
        </div>
        {action}
      </div>
      {children}
    </div>
  );
}
