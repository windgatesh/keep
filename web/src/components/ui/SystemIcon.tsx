import { FaApple, FaWindows } from "react-icons/fa6";
import { SiAndroid, SiUbuntu } from "react-icons/si";
import { Icon } from "@/components/ui/Icon";
import { cn } from "@/lib/cn";
import { familyOf, type Family } from "@/lib/systems";

const icons: Record<Family, React.ComponentType<{ className?: string; title?: string }>> = { apple: FaApple, windows: FaWindows, linux: SiUbuntu, android: SiAndroid, other: DeviceIcon };

function DeviceIcon({ className }: { className?: string }) {
  return <Icon name="device" className={className} />;
}

export function SystemIcon({ system, className }: { system: string; className?: string }) {
  const Glyph = icons[familyOf(system)];

  return <Glyph className={cn("size-4 flex-none", className)} title={system || undefined} />;
}
