import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Cost Guard – AWS Cost Optimization",
  description: "Detect waste, anomalies and get actionable fixes for early-stage SaaS teams",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body className="min-h-screen bg-slate-950 text-slate-100 antialiased">
        {children}
      </body>
    </html>
  );
}
