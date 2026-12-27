import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "VulnSight Portal",
  description: "VulnSight application portal foundation.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return <html lang="en"><body>{children}</body></html>;
}
