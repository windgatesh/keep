import { PiArrowLeftBold, PiArrowUpRightBold, PiBuildingsFill, PiCaretRightBold, PiCheckBold, PiClockCounterClockwiseFill, PiCopyFill, PiCrownSimpleFill, PiDesktopFill, PiDevicesFill, PiEnvelopeSimpleFill, PiEyeFill, PiEyeSlashFill, PiGaugeFill, PiGearSixFill, PiHandWavingFill, PiHardDrivesFill, PiHouseFill, PiImageFill, PiInfoFill, PiKeyFill, PiLinkBold, PiMagnifyingGlassBold, PiPaperPlaneTiltFill, PiPasswordFill, PiPlugsConnectedFill, PiPlugsFill, PiPlusBold, PiProhibitBold, PiShieldCheckFill, PiShieldSlashFill, PiSignInBold, PiSignInFill, PiSignOutBold, PiSignOutFill, PiSlidersHorizontalFill, PiTerminalWindowFill, PiUserFill, PiUserMinusFill, PiUsersFill, PiUsersThreeFill, PiXBold } from "react-icons/pi";
import { cn } from "@/lib/cn";

const icons = {
  admin: PiCrownSimpleFill, devices: PiDevicesFill, refused: PiProhibitBold, invited: PiPaperPlaneTiltFill, joined: PiHandWavingFill, removed: PiUserMinusFill, permissions: PiSlidersHorizontalFill,
  plugged: PiPlugsConnectedFill, unplugged: PiPlugsFill, unshield: PiShieldSlashFill, entered: PiSignInFill, left: PiSignOutFill, password: PiPasswordFill, terminal: PiTerminalWindowFill, picture: PiImageFill, outside: PiArrowUpRightBold,
  close: PiXBold, enter: PiSignInBold, next: PiCaretRightBold, activity: PiClockCounterClockwiseFill, add: PiPlusBold, address: PiLinkBold, back: PiArrowLeftBold, check: PiCheckBold,
  company: PiBuildingsFill, copy: PiCopyFill, device: PiDesktopFill, hide: PiEyeSlashFill, home: PiHouseFill, info: PiInfoFill, key: PiKeyFill, leave: PiSignOutBold, mail: PiEnvelopeSimpleFill,
  teams: PiUsersThreeFill, servers: PiHardDrivesFill, overview: PiGaugeFill, people: PiUsersFill, person: PiUserFill, search: PiMagnifyingGlassBold, settings: PiGearSixFill, shield: PiShieldCheckFill, show: PiEyeFill,
};

export type IconName = keyof typeof icons;

export function Icon({ name, className }: { name: IconName; className?: string }) {
  const Shape = icons[name];

  return <Shape aria-hidden="true" className={cn("flex-none", !className?.includes("size-") && "size-5", className)} />;
}
