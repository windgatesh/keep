type RowProps = { icon: React.ReactNode; title: string; text?: string; action?: React.ReactNode; children?: React.ReactNode };

export function Row({ icon, title, text, action, children }: RowProps) {
  return (
    <div className="border-b border-line">
      <div className="flex min-h-[76px] items-center gap-3 py-3 md:gap-4">
        <span className="grid w-[42px] flex-none place-items-center text-lg">{icon}</span>
        <div className="min-w-0 flex-1">
          <b className="block text-base font-semibold">{title}</b>
          {text && <small className="block truncate text-sm text-soft">{text}</small>}
        </div>
        {action}
      </div>
      {children}
    </div>
  );
}
