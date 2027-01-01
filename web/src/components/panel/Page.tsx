type PageProps = { title: string; action?: React.ReactNode; children?: React.ReactNode };

export function Page({ title, action, children }: PageProps) {
  return (
    <div className="mx-auto w-full max-w-[1320px] px-4 pb-28 lg:pb-12">
      <header className="flex items-center justify-between gap-4 pt-7 pb-5">
        <h1 className="truncate text-[26px] leading-10 font-semibold tracking-[-0.03em]">{title}</h1>
        {action}
      </header>
      <div className="grid grid-cols-[minmax(0,1fr)] content-start gap-4">{children}</div>
    </div>
  );
}
