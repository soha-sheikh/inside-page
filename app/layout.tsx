import type { Metadata } from "next";
import "./globals.css"; // Path to your Tailwind file

export const metadata: Metadata = {
  title: "Creative Landing Agency",
  description: "Delivering digital transformation across multiple domains.",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body className="antialiased bg-white text-black">
        {/* You can add a global Navbar component here later */}
        {children}
        {/* You can add a global Footer component here later */}
      </body>
    </html>
  );
}


