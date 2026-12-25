import type { Metadata } from "next";
import { GeistMono } from "geist/font/mono";
import { GeistSans } from "geist/font/sans";
import NextTopLoader from "nextjs-toploader";

import { Providers } from "@/providers/providers";

import "./globals.css";

export const metadata: Metadata = {
  applicationName: "Ten Admin",
  title: {
    default: "Ten Admin 管理后台",
    template: "%s · Ten Admin",
  },
  description: "Ten Admin 管理后台：账号、角色、权限、部门、审计与系统运维。",
  robots: {
    index: false,
    follow: false,
  },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html
      lang="zh-CN"
      data-scroll-behavior="smooth"
      suppressHydrationWarning
      className={`${GeistSans.variable} ${GeistMono.variable}`}
    >
      <body>
        <NextTopLoader
          color="var(--primary)"
          height={2}
          showSpinner={false}
          shadow="0 0 10px var(--primary)"
          zIndex={2000}
        />
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}
