import type { Metadata, Viewport } from "next";
import localFont from "next/font/local";
import { Toaster } from "@/components/ui/Toaster";
import { t } from "@/i18n/t";
import { ServerProvider } from "@/lib/server-state";
import "./globals.css";

const sans = localFont({
  variable: "--font-geist",
  src: [
    { path: "../fonts/Geist-Regular.woff2", weight: "400" },
    { path: "../fonts/Geist-Medium.woff2", weight: "500" },
    { path: "../fonts/Geist-SemiBold.woff2", weight: "600" },
  ],
});

export const viewport: Viewport = {
  themeColor: [
    { media: "(prefers-color-scheme: dark)", color: "#090909" },
    { media: "(prefers-color-scheme: light)", color: "#ffffff" },
  ],
};

export const metadata: Metadata = { title: t("meta.title"), icons: { icon: "/favicon.svg" }, robots: { index: false } };

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className={`${sans.variable} antialiased`}>
      <body className="bg-page font-sans text-[15px] leading-[1.45] text-ink">
        <ServerProvider>{children}</ServerProvider>
        <Toaster />
      </body>
    </html>
  );
}
