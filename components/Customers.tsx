"use client";

import React from 'react';
import Image from 'next/image';
import SectionWrapper from "./SectionWrapper";

export default function Customers() {
  const stats = [
    {
      value: "12+",
      label: "Brands, Apps and Websites built across industries",
    },
    {
      value: "2x Faster",
      label: "project delivery compared to traditional agencies",
    },
    {
      value: "90%",
      label: "of clients return for next assignments with us.",
    },
  ];

  return (
    <SectionWrapper
      id="customers-testimonial"
      className="w-full bg-[#EBEBEB] text-[#000000] pt-24 pb-32 flex flex-col items-center select-none overflow-hidden font-['Onest']"
    >
      <div className="w-full max-w-[1400px] px-6 lg:px-10">
        
        {/* HEADER AREA */}
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start mb-20">
          {/* LEFT COLUMN: Section Tracker Badge */}
          <div className="lg:col-span-4 flex items-center justify-center lg:justify-start gap-3 lg:pt-1">
            <span className="font-bold text-[24px] text-black tracking-tight whitespace-nowrap flex items-center gap-3">
              <img 
                src="/image copy 20.png" 
                alt="Our Customers Section Tracker Accent Badge" 
                className="w-[24px] h-[24px] object-contain" 
              />
              Our Customers
            </span>
          </div>

          {/* RIGHT COLUMN: Typography Section Main Heading */}
          <div className="lg:col-span-8 flex flex-col w-full max-w-[887px] mx-auto lg:mx-0">
            <h2 className="font-bold text-[28px] md:text-[36px] lg:text-[42px] lg:leading-[50px] text-[#000000] antialiased tracking-tight">
              The results speak for our work. Here's what our clients say about working with us.
            </h2>
          </div>
        </div>

        {/* MAIN RATING & TESTIMONIAL DISPLAY ROW */}
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-12 items-center mb-[100px]">
          
          {/* LEFT: Figma Dimension Rating Block (Card 1) */}
          <div className="lg:col-span-4 flex justify-center lg:justify-start w-full">
            <div className="w-[419px] h-[561px] rounded-[24px] bg-white border border-neutral-200/60 shadow-sm relative overflow-hidden">
              <Image
                src="/image copy 17.png"
                alt="Client Rating Validation Card Graphic"
                fill
                priority
                className="object-cover"
              />
            </div>
          </div>

          {/* RIGHT: Dynamic Testimonial Canvas Block */}
          <div className="lg:col-span-8 flex flex-col items-start w-full max-w-[780px] mx-auto lg:mx-0">
            
            {/* Star Node Group Array */}
            <div className="flex gap-0.5 mb-8">
              {[...Array(5)].map((_, i) => (
                <svg key={i} width="18" height="18" viewBox="0 0 24 24" fill="#FF3B30">
                  <path d="M12 2L14.85 8.4L22 9.27L16.5 14.14L18.18 21.02L12 17.27L5.82 21.02L7.5 14.14L2 9.27L9.15 8.4L12 2Z" />
                </svg>
              ))}
            </div>

            {/* Testimonial Quote Block */}
            <blockquote className="font-bold text-[24px] md:text-[32px] lg:text-[42px] lg:leading-[52px] text-black mb-12 antialiased">
              “Working with Radical Now Labs felt effortless. The final result wasn’t just a website — it was a brand we’re proud to show off.”
            </blockquote>

            {/* Author Meta Info Row & Slider Controls */}
            <div className="w-full flex items-center justify-between border-t border-zinc-300/60 pt-8">
              
              {/* Author Profile Information Node */}
              <div className="flex items-center gap-4">
                <div className="relative w-12 h-12 rounded-full overflow-hidden bg-zinc-200">
                  <Image
                    src="/image copy 18.png"
                    alt="Dr Adarsh S."
                    fill
                    className="object-cover"
                  />
                </div>
                <div className="flex flex-col">
                  <span className="font-bold text-[18px] text-black">
                    Dr Adarsh S.
                  </span>
                  <span className="font-medium text-[14px] text-zinc-500 mt-0.5">
                    CEO Ovum Hospitals
                  </span>
                </div>
              </div>

              {/* Navigation Arrows: Styled Stick Paths */}
              <div className="hidden sm:flex gap-[12px]">
                <button className="w-[74px] h-[59px] rounded-full border border-black/5 flex items-center justify-center bg-white hover:bg-gray-50 transition-colors shadow-sm">
                  <svg width="24" height="24" viewBox="0 0 24 24" fill="none">
                    <path 
                      d="M20 12H4M4 12L10 18M4 12L10 6" 
                      stroke="#FF3B30" 
                      strokeWidth="1.5" 
                      strokeLinecap="round" 
                      strokeLinejoin="round"
                    />
                  </svg>
                </button>

                <button className="w-[74px] h-[59px] rounded-full border border-black/5 flex items-center justify-center bg-white hover:bg-gray-50 transition-colors shadow-sm">
                  <svg width="24" height="24" viewBox="0 0 24 24" fill="none">
                    <path 
                      d="M4 12H20M20 12L14 6M20 12L14 18" 
                      stroke="#FF3B30" 
                      strokeWidth="1.5" 
                      strokeLinecap="round" 
                      strokeLinejoin="round"
                    />
                  </svg>
                </button>
              </div>

            </div>

          </div>
        </div>

        {/* ACCENT VISUAL SEPARATOR */}
        <div className="w-full h-[1px] bg-black/10 mb-[60px]" />

        {/* FOOTER METRICS SYSTEM */}
        <div className="grid grid-cols-1 md:grid-cols-3 gap-12 lg:gap-8">
          {stats.map((stat, idx) => (
            <div key={idx} className="flex flex-col gap-2">
              <span className="font-bold text-[64px] leading-[1] text-black tracking-tight">
                {stat.value}
              </span>
              <p className="w-full max-w-[300px] font-normal text-[20px] leading-[26px] text-black opacity-80">
                {stat.label}
              </p>
            </div>
          ))}
        </div>

      </div>
    </SectionWrapper>
  );
}