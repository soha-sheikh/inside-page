"use client";

import React from "react";
import Image from "next/image";

export default function Brand() {
  return (
    <section className="relative w-full bg-white pt-[100px] pb-[140px] overflow-hidden font-['Onest'] select-none">
      {/* Container with balanced padding right and left across screen breakpoints */}
      <div className="mx-auto max-w-[1305px] px-6 md:px-12 lg:px-16 relative">
        
        {/* HEADER AREA */}
        <div className="flex flex-col lg:flex-row items-start mb-20 select-none">
          <div className="lg:w-[320px] flex items-center shrink-0 mb-6 lg:mb-0">
            <div className="shrink-0 relative w-[24px] h-[24px]">
              <Image 
                src="/image copy 24.png" 
                alt="Insights Icon" 
                fill
                className="object-contain"
              />
            </div>
            {/* Updated typography according to Figma spec: 24px size, 42px leading, removed uppercase */}
            <h2 className="ml-3 font-bold text-[24px] leading-[42px] text-black selection:bg-transparent selection:text-black">
              Insights
            </h2>
          </div>

          <div className="max-w-[780px]">
            <h1 className="font-bold text-[42px] leading-[45px] text-black tracking-tight selection:bg-transparent selection:text-black">
              Thoughtful insights on branding, digital design, and crafting websites built to perform.
            </h1>
          </div>
        </div>

        {/* INSIGHT CARDS - BALANCED ASYMMETRIC GRID */}
        <div className="grid grid-cols-1 md:grid-cols-12 gap-10 w-full items-start">
          
          {/* CARD 1 - Clean, Static Layout (Stays Black Always) */}
          <div className="group flex flex-col gap-6 w-full md:col-span-8 cursor-pointer select-none">
            <div className="relative overflow-hidden bg-[#F2F2F2] rounded-[24px] w-full h-[527px]">
              <Image
                src="/image copy 22.png" 
                alt="Designing for Generative AI"
                fill
                className="object-cover group-hover:scale-105 transition-transform duration-500"
                unoptimized
              />
            </div>
            <div className="pr-4">
              <h3 className="font-bold text-[28px] leading-[1.2] text-black mb-3 selection:bg-transparent selection:text-black">
                Designing for Generative AI
              </h3>
              <p className="text-[18px] leading-[1.4] text-zinc-500 selection:bg-transparent selection:text-zinc-500">
                AI is transforming the design landscape, reshaping user <br/>experiences in profound ways.
              </p>
            </div>
          </div>

          {/* CARD 2 - Clean, Static Layout (Stays Black Always) */}
          <div className="group flex flex-col gap-6 w-full md:col-span-4 cursor-pointer select-none">
            <div className="relative overflow-hidden bg-[#F2F2F2] rounded-[24px] w-full h-[527px]">
              <Image
                src="/image copy 23.png"
                alt="Screen Reader Testing"
                fill
                className="object-cover group-hover:scale-105 transition-transform duration-500"
                unoptimized
              />
            </div>
            <div className="pr-4">
              <h3 className="font-bold text-[28px] leading-[1.2] text-black mb-3 selection:bg-transparent selection:text-black">
                Screen Reader Testing: A Practical Guide for Designers & Developers
              </h3>
              <p className="text-[18px] leading-[1.4] text-zinc-500 selection:bg-transparent selection:text-zinc-500">
                {/* Ensuring digital products are accessible and inclusive for every user interaction. */}
              </p>
            </div>
          </div>

        </div>
      </div>
    </section>
  );
}