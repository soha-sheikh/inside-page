"use client";

import Link from "next/link";
import SectionWrapper from "@/components/SectionWrapper";

export default function WorkPage() {
  return (
    <SectionWrapper
      id="work-page"
      className="min-h-screen bg-zinc-950 text-white font-['Urbanist']"
    >
      {/* HEADER */}
      <header className="w-full border-b border-zinc-900">
        <div className="max-w-[1400px] mx-auto h-[78px] px-6 lg:px-10 flex items-center justify-between">
          
          {/* LOGO */}
          <Link href="/" className="text-[24px] font-semibold tracking-tight">
            RadicalNow
          </Link>

          {/* NAVIGATION */}
          <nav className="hidden md:flex items-center gap-8 font-['Onest'] text-[18px] text-white">
            <Link href="/work" className="text-zinc-400 font-medium">
              Work
            </Link>

            <Link
              href="/capabilities"
              className="hover:text-zinc-300 transition-colors"
            >
              Capabilities
            </Link>

            <Link
              href="/ai-solutions"
              className="hover:text-zinc-300 transition-colors"
            >
              AI Solutions
            </Link>

            <Link
              href="/insights"
              className="hover:text-zinc-300 transition-colors"
            >
              Insights
            </Link>

            <Link
              href="/about"
              className="hover:text-zinc-300 transition-colors"
            >
              About
            </Link>
          </nav>
        </div>
      </header>

      {/* CONTENT */}
      <section className="w-full">
        <div className="max-w-[1400px] mx-auto px-6 lg:px-10 pt-20 pb-28">
          
          {/* TITLE */}
          <div className="max-w-4xl">
            <h1 className="text-[48px] md:text-[72px] lg:text-[88px] leading-[0.95] font-light tracking-tight mb-8">
              Our Work
            </h1>

            <p className="text-zinc-400 text-lg md:text-xl leading-relaxed font-['Onest'] max-w-2xl">
              We create AI-first digital products, scalable platforms, and
              modern brand experiences designed to help companies grow faster.
            </p>
          </div>

          {/* CONTENT POINTS */}
          <div className="mt-20 grid grid-cols-1 md:grid-cols-2 gap-12">
            
            <div className="border border-zinc-800 rounded-3xl p-10 bg-zinc-900/40">
              <h2 className="text-[28px] font-semibold mb-6">
                Product Design
              </h2>

              <ul className="space-y-4 text-zinc-400 font-['Onest'] text-[17px] leading-relaxed">
                <li>• AI-first UI/UX systems</li>
                <li>• Mobile & web application design</li>
                <li>• SaaS dashboard experiences</li>
                <li>• Scalable design systems</li>
                <li>• User-focused product strategy</li>
              </ul>
            </div>

            <div className="border border-zinc-800 rounded-3xl p-10 bg-zinc-900/40">
              <h2 className="text-[28px] font-semibold mb-6">
                Development
              </h2>

              <ul className="space-y-4 text-zinc-400 font-['Onest'] text-[17px] leading-relaxed">
                <li>• Modern frontend development</li>
                <li>• High-performance websites</li>
                <li>• Full-stack SaaS platforms</li>
                <li>• AI integrations & automation</li>
                <li>• Responsive & scalable architecture</li>
              </ul>
            </div>

          </div>
        </div>
      </section>
    </SectionWrapper>
  );
}