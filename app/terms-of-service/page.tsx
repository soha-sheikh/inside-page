"use client";

import React, { useState } from 'react';

export default function TermsOfPolicy() {
  const [activeSection, setActiveSection] = useState('introduction');

  const sections = [
    { id: 'introduction', label: '1. Introduction' },
    { id: 'services', label: '2. Scope of Services' },
    { id: 'intellectual-property', label: '3. Intellectual Property' },
    { id: 'user-obligations', label: '4. User Obligations' },
    { id: 'limitation', label: '5. Limitation of Liability' },
    { id: 'termination', label: '6. Termination' },
    { id: 'changes', label: '7. Changes to Terms' },
    { id: 'contact', label: '8. Contact Information' },
  ];

  const scrollToSection = (id: string) => {
    setActiveSection(id);
    const element = document.getElementById(id);
    if (element) {
      element.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }
  };

  return (
    <main className="w-full bg-[#EBEBEB] text-[#000000] min-h-screen font-['Onest'] antialiased select-none selection:bg-black selection:text-white">
      
      {/* HEADER HERO BANNER */}
      <header className="w-full pt-32 pb-16 border-b border-neutral-300 flex justify-center">
        <div className="w-full max-w-[1400px] px-6 lg:px-10 grid grid-cols-1 lg:grid-cols-12 gap-6">
          <div className="lg:col-span-4">
            <span className="text-[14px] font-bold tracking-widest text-[#312F2F] uppercase block mb-3">
              Legal Framework
            </span>
          </div>
          <div className="lg:col-span-8">
            <h1 className="text-[40px] md:text-[56px] lg:text-[64px] font-bold tracking-tight leading-[1.1] mb-4">
              Terms of Policy
            </h1>
            <p className="text-[16px] md:text-[18px] text-[#312F2F] max-w-[600px]">
              Last Updated: May 19, 2026. Please read these terms and conditions carefully before utilizing services provided by RadicalNow Labs.
            </p>
          </div>
        </div>
      </header>

      {/* MAIN CONTENT CANVAS */}
      <section className="w-full py-20 flex justify-center">
        <div className="w-full max-w-[1400px] px-6 lg:px-10 grid grid-cols-1 lg:grid-cols-12 gap-12 items-start">
          
          {/* STICKY LEFT COLUMN NAVIGATION (DESKTOP ONLY) */}
          <aside className="hidden lg:block lg:col-span-4 sticky top-24 space-y-2 pr-6">
            <p className="text-[12px] font-bold text-[#8A8A8A] uppercase tracking-wider mb-4 px-3">
              Table of Contents
            </p>
            <nav className="flex flex-col space-y-1">
              {sections.map((section) => (
                <button
                  key={section.id}
                  onClick={() => scrollToSection(section.id)}
                  className={`text-left text-[16px] font-medium py-2.5 px-4 rounded-xl transition-all duration-200 ${
                    activeSection === section.id
                      ? 'bg-white text-black font-bold shadow-sm border border-neutral-200/50'
                      : 'text-[#312F2F] hover:text-black hover:bg-neutral-200/50'
                  }`}
                >
                  {section.label}
                </button>
              ))}
            </nav>
          </aside>

          {/* RIGHT COLUMN LEGAL TEXT NODE ARTICLES */}
          <div className="col-span-1 lg:col-span-8 space-y-16 max-w-[800px] select-text">
            
            {/* ARTICLE 1 */}
            <article id="introduction" className="scroll-mt-24">
              <h2 className="text-[24px] md:text-[28px] font-bold tracking-tight mb-4">
                1. Introduction
              </h2>
              <div className="text-[16px] md:text-[18px] leading-[1.6] text-[#312F2F] space-y-4 font-normal">
                <p>
                  Welcome to RadicalNow Labs. By accessing our platform, products, or engaging our consulting, design, and technical engineering services, you unconditionally agree to be bound by the statutory operational rules outline herein.
                </p>
                <p>
                  If you disagree with any portion of these structural requirements, you must immediately cease code utilization, asset access, or project collaboration cycles.
                </p>
              </div>
            </article>

            {/* ARTICLE 2 */}
            <article id="services" className="scroll-mt-24">
              <h2 className="text-[24px] md:text-[28px] font-bold tracking-tight mb-4">
                2. Scope of Services
              </h2>
              <div className="text-[16px] md:text-[18px] leading-[1.6] text-[#312F2F] space-y-4 font-normal">
                <p>
                  RadicalNow Labs provides digital transformation architectures encompassing branding strategy, product user experience prototyping, backend development, and product deployment setups. 
                </p>
                <p>
                  All project timelines, explicit feature deliverables, and clear milestones are governed independently via standalone Statements of Work (SOW) executed dynamically per client engagement blueprint.
                </p>
              </div>
            </article>

            {/* ARTICLE 3 */}
            <article id="intellectual-property" className="scroll-mt-24">
              <h2 className="text-[24px] md:text-[28px] font-bold tracking-tight mb-4">
                3. Intellectual Property Rights
              </h2>
              <div className="text-[16px] md:text-[18px] leading-[1.6] text-[#312F2F] space-y-4 font-normal">
                <p>
                  Unless specified differently inside your explicit SOW transaction agreement, all raw codebase scaffolds, UI layout components, internal software toolkits, and baseline structural assets remain the sole property of RadicalNow Labs.
                </p>
                <p>
                  Upon final invoice clearance, tailored brand elements, final UI interface components, and bespoke feature software built explicitly for your platform transfer directly to you as proprietary client capital.
                </p>
              </div>
            </article>

            {/* ARTICLE 4 */}
            <article id="user-obligations" className="scroll-mt-24">
              <h2 className="text-[24px] md:text-[28px] font-bold tracking-tight mb-4">
                4. User Obligations
              </h2>
              <div className="text-[16px] md:text-[18px] leading-[1.6] text-[#312F2F] space-y-4 font-normal">
                <p>
                  While exploring our staging builds or interactive tools, you commit to avoid attempting to reverse engineer infrastructure arrays, scrape proprietary interface schemas, or generate hostile node vulnerabilities.
                </p>
                <p>
                  You agree to supply transparent, accurate asset keys, operational inputs, and requirements requested during live sprint iteration review sessions.
                </p>
              </div>
            </article>

            {/* ARTICLE 5 */}
            <article id="limitation" className="scroll-mt-24">
              <h2 className="text-[24px] md:text-[28px] font-bold tracking-tight mb-4">
                5. Limitation of Liability
              </h2>
              <div className="text-[16px] md:text-[18px] leading-[1.6] text-[#312F2F] space-y-4 font-normal">
                <p>
                  In no specific scenario shall RadicalNow Labs, its operating partners, or its engineering team be held liable for indirect, incidental, or secondary structural performance loss resulting from third-party hosting server dropouts, API deprecations, or malicious system infiltration events.
                </p>
              </div>
            </article>

            {/* ARTICLE 6 */}
            <article id="termination" className="scroll-mt-24">
              <h2 className="text-[24px] md:text-[28px] font-bold tracking-tight mb-4">
                6. Termination
              </h2>
              <div className="text-[16px] md:text-[18px] leading-[1.6] text-[#312F2F] space-y-4 font-normal">
                <p>
                  We preserve structural legal authority to halt access immediately to staging sandboxes, production repositories, or development branches if a material breach of payment terms or systemic compliance behavior is flagged.
                </p>
              </div>
            </article>

            {/* ARTICLE 7 */}
            <article id="changes" className="scroll-mt-24">
              <h2 className="text-[24px] md:text-[28px] font-bold tracking-tight mb-4">
                7. Changes to Terms
              </h2>
              <div className="text-[16px] md:text-[18px] leading-[1.6] text-[#312F2F] space-y-4 font-normal">
                <p>
                  We continuously iterate structural processes. As a result, RadicalNow Labs updates these conditions unexpectedly. Continuing to communicate or run engineering branches post-release signifies full acknowledgement.
                </p>
              </div>
            </article>

            {/* ARTICLE 8 */}
            <article id="contact" className="scroll-mt-24">
              <h2 className="text-[24px] md:text-[28px] font-bold tracking-tight mb-4">
                8. Contact Information
              </h2>
              <div className="text-[16px] md:text-[18px] leading-[1.6] text-[#312F2F] space-y-4 font-normal">
                <p>
                  If you have structural questions, point ambiguities, or documentation concerns regarding our legal policy framework, reach out straight to our operational desk:
                </p>
                <div className="bg-white rounded-2xl p-6 border border-neutral-200 shadow-sm inline-block mt-2">
                  <p className="font-bold text-black mb-1">RadicalNow Labs Legal Desk</p>
                  <p className="text-[#312F2F] text-[15px]">Email: hello@radicalnowlabs.com</p>
                </div>
              </div>
            </article>

          </div>
        </div>
      </section>
    </main>
  );
}