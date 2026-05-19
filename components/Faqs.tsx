"use client";

import React, { useState } from "react";
import SectionWrapper from "./SectionWrapper";

const faqData = [
  {
    question: "How long does a project take?",
    answer: "Most projects fall between 2 to 8 weeks depending on complexity. A brand identity with a simple website might take closer to two weeks, while a larger project with UX, UI, and multiple page templates could take longer."
  },
  { question: "Can I update the site myself?", answer: "Yes, we build using modern CMS tools and clean code that allows for easy updates." },
  { question: "Do you offer support after launch?", answer: "We provide 30 days of post-launch support to ensure everything runs smoothly." },
  { question: "What's your typical process?", answer: "Our process involves Research, Strategy, Design, and Development phases." },
  { question: "How do payments work?", answer: "We typically work on a 50% upfront and 50% upon completion milestone basis." }
];

export default function BrandDesign() {
  const [openIndex, setOpenIndex] = useState<number | null>(0);
  const [step, setStep] = useState<"initial" | "typing" | "sent">("initial");
  const [userInput, setUserInput] = useState("");
  const [isSending, setIsSending] = useState(false);

  const handleSend = () => {
    if (!userInput.trim()) return;
    setIsSending(true);
    setTimeout(() => {
      setIsSending(false);
      setStep("sent");
    }, 1200);
  };

  return (
    <SectionWrapper id="faq" className="bg-[#050505] text-white pt-[140px] pb-[140px] font-['Onest']">
      <div className="mx-auto max-w-[1305px] px-6 md:px-0 grid grid-cols-1 lg:grid-cols-12 gap-16 lg:gap-20">
        
        {/* Left Column: Interactive Sidebar */}
        <div className="lg:col-span-4 lg:pl-10">
          <div className="flex items-center gap-[12px] mb-8">
             <div className="w-[24px] h-[24px] flex items-center justify-center bg-transparent rounded-sm">
                <img 
                  src="/image copy 21.png" 
                  alt="FAQs Tracking Icon" 
                  className="w-full h-full object-contain"
                />
             </div>
             <span className="font-bold text-[24px] tracking-tight text-white">Faqs</span>
          </div>
          
          <h3 className="text-[32px] font-bold mb-6 leading-[1.2] tracking-tight">Not finding what you need?</h3>
          <p className="text-white/60 mb-8 text-[16px]">Reach out anytime. We're happy to answer any questions before you commit to working together.</p>
          
          <div className="flex flex-col gap-4">
            {step === "initial" && (
              <button 
                onClick={() => setStep("typing")}
                className="bg-[#FF0000] text-white w-fit px-10 py-[14px] rounded-full font-bold text-[16px] hover:bg-[#D10000] transition-all active:scale-95"
              >
                Ask a Question
              </button>
            )}

            {step === "typing" && (
              <div className="flex flex-col gap-4 animate-in fade-in slide-in-from-bottom-4">
                <div className="bg-[#111] p-4 rounded-[16px] border border-white/10">
                  <textarea 
                    autoFocus
                    value={userInput}
                    onChange={(e) => setUserInput(e.target.value)}
                    placeholder="Your question..."
                    className="w-full bg-transparent text-white focus:outline-none text-[16px] resize-none h-[80px]"
                  />
                </div>
                <button 
                  onClick={handleSend}
                  disabled={isSending || !userInput.trim()}
                  className="bg-white text-black w-full py-[14px] rounded-full font-bold text-[16px]"
                >
                  {isSending ? "Sending..." : "Send Question"}
                </button>
              </div>
            )}

            {step === "sent" && (
              <p className="text-green-500 font-bold text-[16px]">Message sent successfully!</p>
            )}
          </div>
        </div>

        {/* Right Column: Accordion */}
        <div className="lg:col-span-8">
          <h2 className="text-[40px] md:text-[48px] font-bold leading-[1.1] mb-8 max-w-[700px] tracking-tight">
            Before we begin, here are answers to the questions clients ask most often.
          </h2>
          
          {/* Subtext exactly as per Figma: 24px size, 36px line-height, 400 weight */}
          <p className="text-white text-[24px] leading-[36px] mb-12 max-w-[822px] font-normal opacity-100">
            We start with research and strategy, shape it into a strong creative direction, and deliver branding, design, and development that aligns with your goals. Simple, effective, and always tailored to your business.
          </p>

          <div className="space-y-3">
            {faqData.map((item, index) => {
              const isOpen = openIndex === index;
              const isFirstCard = index === 0;
              
              return (
                <div 
                  key={index} 
                  className={`rounded-[20px] transition-all duration-300 border
                    ${isOpen ? 'bg-[#161616] border-white/5' : 'bg-[#111] border-transparent hover:border-white/10'}`}
                >
                  <button 
                    onClick={() => setOpenIndex(isOpen ? null : index)} 
                    className="w-full px-8 py-7 flex justify-between items-center text-left"
                  >
                    <span className="text-[20px] font-bold tracking-tight">{item.question}</span>
                    
                    {/* Fixed: Completely removed placeholder elements from card 1 */}
                    {!isFirstCard && (
                      <div className={`w-8 h-8 flex-shrink-0 flex items-center justify-center rounded-full bg-white/5 transition-transform ${isOpen ? 'rotate-45' : ''}`}>
                        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="white" strokeWidth="2">
                          <line x1="12" y1="5" x2="12" y2="19" />
                          <line x1="5" y1="12" x2="19" y2="12" />
                        </svg>
                      </div>
                    )}
                  </button>

                  {isOpen && (
                    <div className="px-8 pb-8 text-white/50 text-[18px] leading-relaxed max-w-[90%] animate-in fade-in duration-200">
                      {item.answer}
                    </div>
                  )}
                </div>
              );
            })}
          </div>
        </div>
      </div>
    </SectionWrapper>
  );
}