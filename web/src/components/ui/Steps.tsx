export function Steps({ steps }: { steps: string[] }) {
  return (
    <ol className="stagger grid gap-3 text-sm">
      {steps.map((step, index) => (
        <li key={step} className="flex items-center gap-3">
          <span className="grid size-7 flex-none place-items-center rounded-full bg-surface text-[13px] font-semibold tabular-nums">{index + 1}</span>
          {step}
        </li>
      ))}
    </ol>
  );
}
