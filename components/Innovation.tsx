"use client";

import React, { useState } from "react";
import Image from "next/image";
import SectionWrapper from "./SectionWrapper";

const clientCategories = [
  {
    title: "Healthcare and Wellness",
    image: "/image copy 12.png",
    heightClass: "h-[585px]",
  },
  {
    title: "SaaS and Technology",
    image: "/image copy 13.png",
    heightClass: "h-[401px]",
  },
  {
    title: "E-Commerce and Retail",
    image: "/image copy 16.png",
    heightClass: "h-[550px]",
  },
  {
    title: "Stockmarket and Finance",
    image: "/image copy 15.png",
    heightClass: "h-[454px]",
  },
];

export default function TrustBlock() {
  const [status, setStatus] = useState("idle");

  const handleExploreClick = () => {
    setStatus("loading");
    setTimeout(() => {
      setStatus("success");
      setTimeout(() => setStatus("idle"), 2000);
    }, 800);
  };

  return (
    <SectionWrapper
      id="trust-transformation"
      className="!bg-white !text-black py-[120px] flex flex-col items-center relative overflow-hidden"
    >
      <div className="w-full max-w-[1400px] mx-auto relative z-10 flex flex-col items-center">
        
        {/* HEADING SECTION */}
        <div className="text-center w-full mb-20 px-6">
          <h2 className="text-black mb-8 mx-auto max-w-[1000px] font-['Onest'] font-bold text-[32px] md:text-[42px] leading-[1.2]">
            Delivering digital transformation across <br className="hidden md:block" />
            <span className="text-[#FF3B30]">10+ domains and 6+ industries</span>, <br className="hidden md:block" />
            driving growth and innovation for modern brands.
          </h2>

          <p className="text-zinc-600 max-w-[700px] mx-auto font-['Onest'] text-[18px] md:text-[20px] leading-[1.5]">
            Combining bold strategy with close collaboration, we challenge the
            usual and create solutions that drive real, lasting impact.
          </p>
        </div>

        {/* CARDS GRID SECTION */}
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6 w-full mb-16 px-6 lg:px-10 items-start">
          {clientCategories.map((cat, idx) => (
            <div 
              key={idx}
              className={`relative w-full ${cat.heightClass} rounded-[32px] overflow-hidden group cursor-pointer border border-zinc-100 shadow-xl transition-all duration-300 hover:shadow-2xl hover:-translate-y-1`}
            >
              <Image 
                src={cat.image} 
                alt={cat.title} 
                fill 
                sizes="(max-width: 640px) 100vw, (max-width: 1024px) 50vw, 25vw"
                className="object-cover transition-transform duration-700 group-hover:scale-110" 
              />
              {/* Gradient Overlay */}
              <div className="absolute inset-0 bg-gradient-to-t from-black/90 via-black/20 to-transparent" />
              
              {/* Text Content */}
              <div className="absolute bottom-8 left-8 right-8 z-20">
                <h3 className="text-white font-['Onest'] font-bold text-[22px] md:text-[24px] leading-[1.2]">
                  {cat.title.split(' and ').map((part, i) => (
                    <span key={i} className="block">
                      {i === 1 ? `and ${part}` : part}
                    </span>
                  ))}
                </h3>
              </div>
            </div>
          ))}
        </div>

        {/* BUTTON SECTION */}
        <div className="w-full flex flex-col items-center justify-center mt-6 px-6">
          <button 
            onClick={handleExploreClick}
            disabled={status === "loading"}
            className={`${
              status === "success" ? "bg-green-600" : "bg-[#FF0000]"
            } text-white font-['Onest'] font-bold text-[18px] md:text-[20px] px-10 py-5 rounded-full hover:bg-black transition-all duration-300 hover:scale-105 active:scale-95 shadow-xl min-w-[280px] flex items-center justify-center gap-3`}
          >
            {status === "idle" && "Explore Our Projects"}
            {status === "loading" && (
              <>
                <div className="w-5 h-5 border-2 border-white border-t-transparent rounded-full animate-spin" />
                Loading...
              </>
            )}
            {status === "success" && "Opening Portfolio..."}
          </button>
          
          {status === "success" && (
            <p className="mt-4 text-green-600 font-bold animate-bounce text-sm">
              Great choice! Preparing the gallery.
            </p>
          )}
        </div>
      </div>
    </SectionWrapper>
  );
}