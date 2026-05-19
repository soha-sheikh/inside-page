"use client";

import React, { useState } from 'react';

export default function PrivacyPolicy() {
  const [activeSection, setActiveSection] = useState('collection');

  const sections = [
    { id: 'collection', label: '1. Information We Collect' },
    { id: 'usage', label: '2. How We Use Information' },
    { id: 'sharing', label: '3. Information Sharing' },
    { id: 'security', label: '4. Data Security' },
    { id: 'retention', label: '5. Data Retention' },
    { id: 'rights', label: '6. Your Privacy Rights' },
    { id: 'cookies', label: '7. Cookies & Tracking' },
    { id: 'contact', label: '8. Privacy Contact' },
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
              Data Protection
            </span>
          </div>
          <div className="lg:col-span-8">
            <h1 className="text-[40px] md:text-[56px] lg:text-[64px] font-bold tracking-tight leading-[1.1] mb-4">
              Privacy Policy
            </h1>
            <p className="text-[16px] md:text-[18px] text-[#312F2F] max-w-[600px]">
              Last Updated: May 19, 2026. This policy outlines how RadicalNow Labs manages, processes, protects, and handles your digital identity and user data metrics.
            </p>
          </div>
        </div>
      </header>

      {/* MAIN CONTENT CANVAS */}
      <section className="w-full py-20 flex justify-center">
        <div className="w-full max-w-[1400px] px-6 lg:px-10 grid grid-cols-1 lg:grid-cols-12 gap-12 items-start">
          
          {/* STICKY LEFT COLUMN NAVIGATION */}
          <aside className="hidden lg:block lg:col-span-4 sticky top-24 space-y-2 pr-6">
            <p className="text-[12px] font-bold text-[#8A8A8A] uppercase tracking-wider mb-4 px-3">
              Policy Structure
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
            
            <article id="collection" className="scroll-mt-24">
              <h2 className="text-[24px] md:text-[28px] font-bold tracking-tight mb-4">
                1. Information We Collect
              </h2>
              <div className="text-[16px] md:text-[18px] leading-[1.6] text-[#312F2F] space-y-4 font-normal">
                <p>
                  We process data you supply directly to RadicalNow Labs via contact submissions, contract processing portals, or project onboarding pipelines. This includes identification items like name, active business email, company name, and technical project criteria details.
                </p>
                <p>
                  Additionally, device interaction variables such as network IP logs, browser configurations, viewport sizes, and aggregate interaction paths are monitored natively to optimize layout responses.
                </p>
              </div>
            </article>

            <article id="usage" className="scroll-mt-24">
              <h2 className="text-[24px] md:text-[28px] font-bold tracking-tight mb-4">
                2. How We Use Information
              </h2>
              <div className="text-[16px] md:text-[18px] leading-[1.6] text-[#312F2F] space-y-4 font-normal">
                <p>
                  Your collected information directly feeds our development cycles and communication logic. Specifically, we use it to:
                </p>
                <ul className="list-disc list-inside space-y-2 pl-2">
                  <li>Initiate strategic software consulting and bespoke development cycles.</li>
                  <li>Maintain secure access routes to staging environments and preview blocks.</li>
                  <li>Fulfill diagnostic analysis to safeguard cloud servers from threats.</li>
                </ul>
              </div>
            </article>

            <article id="sharing" className="scroll-mt-24">
              <h2 className="text-[24px] md:text-[28px] font-bold tracking-tight mb-4">
                3. Information Sharing
              </h2>
              <div className="text-[16px] md:text-[18px] leading-[1.6] text-[#312F2F] space-y-4 font-normal">
                <p>
                  RadicalNow Labs enforces zero monetization protocols regarding consumer telemetry. We never sell, rent, or lease digital identity records to commercial marketing brokers.
                </p>
                <p>
                  Information sharing occurs only with essential cloud infrastructure services (e.g., global hosting nodes, internal repository controllers, CRM logs) directly necessary to keep operations running smoothly.
                </p>
              </div>
            </article>

            <article id="security" className="scroll-mt-24">
              <h2 className="text-[24px] md:text-[28px] font-bold tracking-tight mb-4">
                4. Data Security
              </h2>
              <div className="text-[16px] md:text-[18px] leading-[1.6] text-[#312F2F] space-y-4 font-normal">
                <p>
                  We implement production-grade security setups including full end-to-end TLS layer encryption for incoming transit vectors, strictly controlled IAM system parameters, and isolation logic on sandboxed databases.
                </p>
                <p>
                  However, please note that no server deployment system globally can be claimed as 100% impenetrable; as such, total security risk during online transmission can never be completely eradicated.
                </p>
              </div>
            </article>

            <article id="retention" className="scroll-mt-24">
              <h2 className="text-[24px] md:text-[28px] font-bold tracking-tight mb-4">
                5. Data Retention
              </h2>
              <div className="text-[16px] md:text-[18px] leading-[1.6] text-[#312F2F] space-y-4 font-normal">
                <p>
                  We keep personal profile entries active only for as long as needed to fulfill your active project dependencies, maintain invoicing histories, or resolve continuous compliance tasks.
                </p>
              </div>
            </article>

            <article id="rights" className="scroll-mt-24">
              <h2 className="text-[24px] md:text-[28px] font-bold tracking-tight mb-4">
                6. Your Privacy Rights
              </h2>
              <div className="text-[16px] md:text-[18px] leading-[1.6] text-[#312F2F] space-y-4 font-normal">
                <p>
                  Depending on your physical operating jurisdiction (such as GDPR, CCPA), you hold distinct legal rights to examine the structural records we keep regarding your profile, demand editing corrections, or ask for total data erasure from all historical logs.
                </p>
              </div>
            </article>

            <article id="cookies" className="scroll-mt-24">
              <h2 className="text-[24px] md:text-[28px] font-bold tracking-tight mb-4">
                7. Cookies & Tracking Technologies
              </h2>
              <div className="text-[16px] md:text-[18px] leading-[1.6] text-[#312F2F] space-y-4 font-normal">
                <p>
                  Our system places small configuration files known as cookies onto local devices. These help preserve specific state settings, evaluate visitor traffic counts anonymously, and verify user credentials across active workspace screens.
                </p>
              </div>
            </article>

            <article id="contact" className="scroll-mt-24">
              <h2 className="text-[24px] md:text-[28px] font-bold tracking-tight mb-4">
                8. Privacy Contact
              </h2>
              <div className="text-[16px] md:text-[18px] leading-[1.6] text-[#312F2F] space-y-4 font-normal">
                <p>
                  To exercise your privacy choices, pull data transcripts, or file formal inquiries regarding our storage procedures, communicate directly with our operations team:
                </p>
                <div className="bg-white rounded-2xl p-6 border border-neutral-200 shadow-sm inline-block mt-2">
                  <p className="font-bold text-black mb-1">RadicalNow Labs Privacy Office</p>
                  <p className="text-[#312F2F] text-[15px]">Email: privacy@radicalnowlabs.com</p>
                </div>
              </div>
            </article>

          </div>
        </div>
      </section>
    </main>
  );
}