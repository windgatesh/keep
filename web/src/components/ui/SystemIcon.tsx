import { FaApple, FaWindows } from "react-icons/fa6";
import { LuMonitor } from "react-icons/lu";
import { SiAndroid, SiUbuntu } from "react-icons/si";

const icons = [
  { match: /windows/i, Icon: FaWindows, color: "text-windows" },
  { match: /mac|ios|ipad|darwin/i, Icon: FaApple, color: "" },
  { match: /android/i, Icon: SiAndroid, color: "text-android" },
  { match: /linux|ubuntu|debian|fedora|arch/i, Icon: SiUbuntu, color: "text-linux" },
];

export function SystemIcon({ system }: { system: string }) {
  const found = icons.find((icon) => icon.match.test(system));

  if (!found) {
    return <LuMonitor className="size-[17px] flex-none text-soft" aria-hidden="true" />;
  }

  return <found.Icon className={`size-[17px] flex-none ${found.color}`} title={system} />;
}
