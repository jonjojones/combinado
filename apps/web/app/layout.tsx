import type { Metadata, Viewport } from "next";
import { displayName } from "../lib/config";
import { t } from "../lib/strings";
import { ServiceWorker } from "./service-worker";
import "./globals.css";

export function generateMetadata(): Metadata {
  return {
    title: displayName(),
    description: t("tagline"),
    robots: { index: false, follow: false },
    appleWebApp: { capable: true, title: displayName() },
    icons: { apple: "/icon-180.png", icon: "/icon-192.png" },
  };
}

export const viewport: Viewport = { width: "device-width", initialScale: 1, viewportFit: "cover" };

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="pt-BR">
      <body>
        {children}
        <ServiceWorker />
      </body>
    </html>
  );
}
