import { Icon } from "@/components/ui/Icon";
import { t } from "@/i18n/t";
import { cn } from "@/lib/cn";

export function AdminBadge({ className }: { className?: string }) {
  return (
    <span className={cn("inline-flex h-[22px] flex-none items-center gap-1 rounded-md bg-raised px-1.5 text-[11px] font-medium text-ink", className)}>
      <Icon name="admin" className="size-3" />
      {t("people.admin")}
    </span>
  );
}
