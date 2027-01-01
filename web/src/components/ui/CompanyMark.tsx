import { Logo } from "@/components/ui/Logo";
import { t } from "@/i18n/t";
import { cn } from "@/lib/cn";

const sizes = { small: "size-8 rounded-[10px] text-sm", medium: "size-14 rounded-2xl text-2xl", large: "size-20 rounded-3xl text-4xl" };

type CompanyMarkProps = { logo: string; organization: string; size?: keyof typeof sizes };

export function CompanyMark({ logo, organization, size = "small" }: CompanyMarkProps) {
  const style = cn("grid flex-none place-items-center font-semibold", sizes[size]);

  if (logo) {
    return <span role="img" aria-label={organization} className={cn(style, "bg-contain bg-center bg-no-repeat")} style={{ backgroundImage: `url("/api/logo?v=${logo}")` }} />;
  }

  if (!organization) {
    return (
      <span className={cn(style, "bg-fill text-fill-ink")}>
        <Logo className="w-3/5!" />
      </span>
    );
  }

  return (
    <span aria-label={t("settings.logo")} className={cn(style, "bg-fill text-fill-ink")}>
      {organization.charAt(0).toUpperCase()}
    </span>
  );
}
