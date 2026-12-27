import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "VulnSight",
  description: "Finding-centered vulnerability management for authorized web assessments.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return <html lang="en"><body>{children}</body></html>;
}
