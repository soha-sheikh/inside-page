"use client";

import React, { useState } from "react";
import Image from "next/image";

export default function Enquiry() {
  // 1. State to track if the form was submitted successfully
  const [isSubmitted, setIsSubmitted] = useState(false);
  const [isLoading, setIsLoading] = useState(false);

  // 2. Handle Form Submission
  const handleSubmit = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    setIsLoading(true);

    // Simulate an API call (Replace this with your actual backend logic)
    try {
      await new Promise((resolve) => setTimeout(resolve, 1500));
      setIsSubmitted(true);
    } catch (error) {
      console.error("Submission failed", error);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <section className="relative w-full bg-[#0A0A0A] pt-[140px] pb-[140px] overflow-hidden px-6 font-['Onest']">
      {/* Background Asset */}
      <div className="absolute inset-0 z-0">
        <Image 
          src="/image copy 25.png" 
          alt="Contact Background" 
          fill 
          className="object-cover opacity-20"
          priority
        />
      </div>

      <div className="max-w-[1200px] mx-auto relative z-10 text-center">
        {/* Toggle View based on submission status */}
        {!isSubmitted ? (
          <>
            <p className="text-white font-bold text-[24px] md:text-[32px] mb-6 tracking-tight">
              Got an Idea?
            </p>

            <h2 className="text-white font-bold text-[48px] md:text-[88px] leading-[1] tracking-[-0.03em] mb-20">
              Let’s craft brilliance together!
            </h2>

            <form 
              className="max-w-[1064px] mx-auto grid grid-cols-1 md:grid-cols-2 gap-6 text-left" 
              onSubmit={handleSubmit}
            >
              <div className="flex flex-col gap-[24px] w-full max-w-[520px]">
                <input 
                  required
                  type="text" 
                  name="name"
                  placeholder="Name" 
                  className="w-full h-[66px] bg-[#343434] border border-[#505050] rounded-[12px] px-6 text-white placeholder:text-zinc-500 outline-none focus:border-[#FF0000] transition-all text-[18px]" 
                />
                <input 
                  required
                  type="tel" 
                  name="phone"
                  placeholder="Contact Number" 
                  className="w-full h-[66px] bg-[#343434] border border-[#505050] rounded-[12px] px-6 text-white placeholder:text-zinc-500 outline-none focus:border-[#FF0000] transition-all text-[18px]" 
                />
                <input 
                  required
                  type="email" 
                  name="email"
                  placeholder="Email" 
                  className="w-full h-[66px] bg-[#343434] border border-[#505050] rounded-[12px] px-6 text-white placeholder:text-zinc-500 outline-none focus:border-[#FF0000] transition-all text-[18px]" 
                />
              </div>
              
              <textarea 
                required
                name="message"
                placeholder="Express your requirement in few words" 
                className="w-full max-w-[520px] h-[246px] bg-[#343434] border border-[#505050] rounded-[12px] p-6 text-white placeholder:text-zinc-500 outline-none focus:border-[#FF0000] transition-all text-[18px] resize-none" 
              />
              
              <div className="md:col-span-2 flex justify-center mt-16">
                <button 
                  disabled={isLoading}
                  type="submit"
                  className="bg-[#FF0000] text-white font-bold text-[24px] md:text-[34px] py-6 px-20 rounded-full hover:bg-[#E60000] transition-all active:scale-95 shadow-[0_10px_30px_rgba(255,0,0,0.2)] disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  <span style={{ textShadow: '0px 3px 6px rgba(0,0,0,0.4)' }}>
                    {isLoading ? "Sending..." : "Get a Free Audit"}
                  </span>
                </button>
              </div>
            </form>
          </>
        ) : (
          /* 3. SUCCESS RESPONSE MESSAGE */
          <div className="py-20 animate-in fade-in zoom-in duration-500">
            <div className="w-24 h-24 bg-[#FF0000] rounded-full flex items-center justify-center mx-auto mb-8 shadow-[0_0_50px_rgba(255,0,0,0.3)]">
              <svg className="w-12 h-12 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="3" d="M5 13l4 4L19 7" />
              </svg>
            </div>
            <h2 className="text-white font-bold text-[40px] md:text-[60px] leading-tight mb-4">
              Awesome!
            </h2>
            <p className="text-zinc-400 text-[20px] md:text-[24px] max-w-[600px] mx-auto">
              Your audit request is on its way. Our team will reach out to you within 24 hours.
            </p>
            <button 
              onClick={() => setIsSubmitted(false)}
              className="mt-12 text-[#FF0000] font-bold text-[18px] underline underline-offset-8 hover:text-white transition-colors"
            >
              Go Back
            </button>
          </div>
        )}
      </div>
    </section>
  );
}