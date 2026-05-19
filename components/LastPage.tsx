"use client";

import React from "react";
import Image from "next/image";
import Link from "next/link";

export default function Footer() {
  return (
    <footer className="relative w-full bg-[#EBEBEB] pt-20 lg:pt-[120px] pb-10 lg:pb-[80px] overflow-hidden px-6 lg:px-10">
      
      <div className="mx-auto max-w-[1290px] relative z-10">
        <div className="flex flex-col lg:flex-row items-start justify-between gap-12 lg:gap-0 relative">
          
          {/* BRANDING SECTION */}
          <section className="flex flex-col relative z-20 w-full lg:w-auto">
            <div className="flex items-center mb-8 lg:mb-10">
              <div className="relative w-[280px] h-[54px]">
                <Image 
                  src="/image copy 28.png" 
                  alt="RadicalNow Labs Logo" 
                  fill
                  className="object-contain object-left"
                  priority
                />
              </div>
            </div>
            <p className="text-zinc-700 text-[18px] md:text-[20px] font-['Onest'] font-normal mb-8 lg:mb-12 max-w-[466px] leading-relaxed lg:leading-[32px]">
              With RadicalNow Labs, every part of your website is engineered to 
              create clarity, build trust, and drive momentum – not just polished 
              visuals, but purposeful outcomes.
            </p>
            <div className="text-zinc-500 font-['Onest'] text-[18px] md:text-[20px] leading-relaxed md:leading-[45px]">
              <p>Bangalore, KA, India</p>
              <a href="mailto:hello@radicalnow.com" className="text-black underline underline-offset-8 hover:text-[#FF0000] transition-colors block mt-2 md:mt-0">
                hello@radicalnow.com
              </a>
            </div>
          </section>

          {/* NAVIGATION LINKS CONTAINER */}
          <nav className="grid grid-cols-2 md:grid-cols-3 gap-x-8 md:gap-x-12 gap-y-10 lg:flex lg:flex-row lg:gap-24 w-full lg:w-auto relative z-20 lg:pt-4">
            
            {/* Core Links List */}
            <div className="flex flex-col">
              <ul className="flex flex-col font-bold text-black text-[18px] lg:text-[20px] leading-[40px] lg:leading-[49px]">
                <li><Link href="/work" className="hover:text-[#FF0000]">Work</Link></li>
                <li><Link href="/capabilities" className="hover:text-[#FF0000]">Capabilities</Link></li>
                <li><Link href="/ai-solutions" className="hover:text-[#FF0000]">AI Solutions</Link></li>
                <li><Link href="/insights" className="hover:text-[#FF0000]">Insights</Link></li>
                {/* About in Column 1 */}
                <li><Link href="/About" className="hover:text-[#FF0000]">About</Link></li>
              </ul>
            </div>

            {/* Social Links List */}
            <div className="flex flex-col">
              <ul className="flex flex-col font-bold text-black text-[18px] lg:text-[20px] leading-[40px] lg:leading-[49px]">
                <li><a href="https://linkedin.com" target="_blank" rel="noopener noreferrer" className="hover:text-[#FF0000]">Linkedin</a></li>
                <li><a href="https://instagram.com" target="_blank" rel="noopener noreferrer" className="hover:text-[#FF0000]">Instagram</a></li>
                <li><a href="https://behance.net" target="_blank" rel="noopener noreferrer" className="hover:text-[#FF0000]">Behance</a></li>
                <li><a href="https://dribbble.com" target="_blank" rel="noopener noreferrer" className="hover:text-[#FF0000]">Dribbble</a></li>
                {/* About in Column 2 */}
                <li><Link href="/About" className="hover:text-[#FF0000]">About</Link></li>
              </ul>
            </div>

            {/* Legal Links List */}
            <div className="flex flex-col">
              <ul className="flex flex-col font-bold text-black text-[18px] lg:text-[20px] leading-[40px] lg:leading-[49px]">
                <li><Link href="/terms-of-service" className="hover:text-[#FF0000] whitespace-nowrap">Terms of Service</Link></li>
                <li><Link href="/privacy-policy" className="hover:text-[#FF0000] whitespace-nowrap">Privacy Policy</Link></li>
              </ul>
            </div>
          </nav>

        </div>

        {/* BOTTOM COPYRIGHT BAR */}
        <section className="mt-20 lg:mt-32 pt-8 border-t border-zinc-300/50 flex flex-col md:flex-row justify-between items-center gap-4 relative z-20">
          <p className="text-zinc-500 font-bold text-[14px] lg:text-[16px]">© 2026 RadicalNow Labs</p>
        </section>
      </div>

      {/* PIXEL-PERFECT FIGMA POSITIONED HUMMINGBIRD */}
      <div 
        className="absolute pointer-events-none select-none z-0 hidden lg:block" 
        style={{ 
          width: '701px', 
          height: '694px', 
          right: '-40px',     
          bottom: '-70px',    
        }}
      >
        <div className="relative w-full h-full">
          <Image 
            src="/image copy 26.png" 
            alt="Hummingbird Decoration" 
            fill 
            className="object-contain" 
            unoptimized 
          />
        </div>
      </div>
    </footer>
  );
}


