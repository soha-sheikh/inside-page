"use client";

import React, { useState } from "react";
import Link from "next/link";

export default function DifferenceSection() {
  const [menuOpen, setMenuOpen] = useState(false);
  const closeMenu = () => setMenuOpen(false);

  return (
    <section className="relative bg-[#050505] text-white min-h-screen overflow-hidden font-['Urbanist',_sans-serif]">
      {/* BACKGROUND IMAGE */}
      <div
        className="absolute inset-0 bg-cover bg-center opacity-25"
        style={{ backgroundImage: "url('/image copy 38.png')" }}
      />

      {/* DARK OVERLAY */}
      <div className="absolute inset-0 bg-black/40" />

      {/* GLOW EFFECTS */}
      <div className="absolute inset-0 pointer-events-none">
        <div className="absolute top-[10%] left-[-10%] w-[70%] h-[70%] opacity-40 blur-[140px] bg-[radial-gradient(circle_at_center,#2563EB_0%,transparent_70%)]" />
        <div className="absolute top-[-10%] right-[-10%] w-[90%] h-[90%] opacity-40 blur-[120px] bg-[radial-gradient(circle_at_center,#d01e1e_0%,transparent_70%)]" />
      </div>

      {/* MAIN CONTENT */}
      <div className="relative z-20 w-full max-w-[1440px] mx-auto px-6 lg:px-[110px]">
        
        {/* HEADER: Tightened top padding to shift content up */}
        <header className="flex justify-between items-center pt-[20px] lg:pt-[30px] w-full">
          <Link href="/">
            <img src="/image.png" alt="RadicalNow Labs" className="w-[170px] lg:w-[220px] h-auto object-contain" />
          </Link>

          {/* DESKTOP NAV */}
          <nav className="hidden lg:flex gap-10 text-[11px] uppercase tracking-[0.25em] text-white/70 font-medium">
            {['work', 'capabilities', 'ai-solutions', 'insights', 'about'].map((item) => (
              <Link key={item} href={`/${item}`} className="hover:text-white transition-colors">{item.replace('-', ' ')}</Link>
            ))}
          </nav>

          {/* HAMBURGER */}
          <button onClick={() => setMenuOpen(!menuOpen)} className="lg:hidden flex flex-col gap-[5px] z-[9999]">
            <span className={`block w-7 h-[2px] bg-white transition-all ${menuOpen ? "rotate-45 translate-y-[7px]" : ""}`} />
            <span className={`block w-7 h-[2px] bg-white transition-all ${menuOpen ? "opacity-0" : ""}`} />
            <span className={`block w-7 h-[2px] bg-white transition-all ${menuOpen ? "-rotate-45 -translate-y-[7px]" : ""}`} />
          </button>
        </header>

        {/* HERO: Tightened margin-top to pull text upward */}
        <div className="mt-[80px] md:mt-[120px] lg:mt-[160px] max-w-[1202px]">
          <h1 className="text-[44px] sm:text-[58px] md:text-[64px] lg:text-[80px] tracking-tight text-white leading-[1.05] font-light">
            AI-first UI/UX Design Company, building{" "}
            <span className="font-normal text-zinc-100">Web, App, and SaaS</span>{" "}
            experiences that drive real business impact.
          </h1>
        </div>
      </div>

      {/* MOBILE MENU */}
      <div className={`fixed inset-0 bg-black z-[999] flex flex-col items-center justify-center gap-8 transition-all ${menuOpen ? "opacity-100 visible" : "opacity-0 invisible"}`}>
        {['work', 'capabilities', 'ai-solutions', 'insights', 'about'].map((item) => (
          <Link key={item} href={`/${item}`} onClick={closeMenu} className="text-3xl uppercase tracking-[0.15em]">{item.replace('-', ' ')}</Link>
        ))}
      </div>
    </section>
  );
}