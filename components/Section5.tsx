"use client";

import React from 'react';

export default function TheDifferenceWeBring() {
  const team = [
    {
      name: "Prashant Kashyap",
      image: "/image copy 35.png",
      hideTextOverlay: false, // Needs the code to overlay the name
    },
    {
      name: "Javed Khan",
      image: "/image copy 34.png",
      hideTextOverlay: false, // Needs the code to overlay the name
    },
    {
      name: "Yathish Venkatesh",
      image: "/image copy 33.png",
      hideTextOverlay: true,  // TRUE because the text is already baked into image 33.png
    }
  ];

  return (
    <section className="w-full bg-[#EBEBEB] text-[#000000] pt-24 pb-32 flex flex-col items-center select-none overflow-hidden">
      {/* Design-constrained Layout Canvas Container */}
      <div className="w-full max-w-[1400px] px-6 lg:px-10 grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
        
        {/* LEFT COLUMN: Section Title Tracking Badge Component */}
        <div className="lg:col-span-4 flex items-center justify-center lg:justify-start gap-3 lg:pt-1">
          <span className="font-['Onest'] font-bold text-[24px] text-black tracking-tight whitespace-nowrap flex items-center gap-3">
            {/* Ruler & Pen Icon placed exactly on the left side of the title text */}
            <img 
              src="/ruler&pen.png" 
              alt="Ruler and Pen Icon" 
              className="w-6 h-6 object-contain select-none pointer-events-none"
            />
            The Difference We Bring
          </span>
        </div>

        {/* RIGHT COLUMN: Typography Header & Paragraph Node Group */}
        <div className="lg:col-span-8 flex flex-col w-full max-w-[887px] mx-auto lg:mx-0">
          
          {/* Main Statement Node */}
          <h2 className="font-['Onest'] font-bold text-[28px] md:text-[36px] lg:text-[42px] lg:leading-[45px] text-[#000000] antialiased tracking-normal mb-6">
            At RadicalNow Labs, every project is driven by a team with diverse expertise and a shared commitment to clarity, quality, and real outcomes.
          </h2>

          {/* Subtext Body Paragraph */}
          <p className="font-['Onest'] font-normal text-[16px] md:text-[20px] lg:text-[24px] lg:leading-[36px] text-[#312F2F] antialiased max-w-[745px]">
            Our team is small but highly organized, working seamlessly across branding, design, and development. We run projects with precision, clear communication, and full transparency, so nothing slips through the cracks.
          </p>

        </div>
      </div>

      {/* THREE-COLUMN FULL IMAGE COVER CARD GRID SYSTEM */}
      <div className="w-full max-w-[1400px] px-6 lg:px-10 mt-20 grid grid-cols-1 md:grid-cols-3 gap-6 lg:gap-8 justify-items-center">
        
        {team.map((member, index) => (
          <div 
            key={index} 
            className="w-full max-w-[420px] h-[719px] rounded-[32px] bg-white shadow-sm transition-all hover:shadow-md duration-300 border border-neutral-100 overflow-hidden relative"
          >
            {/* The background asset contains both the avatar profile and badge directly */}
            <img 
              src={member.image} 
              alt={`${member.name} Profile`} 
              className="w-full h-full object-cover object-center select-none pointer-events-none"
            />

            {/* Render the overlay text ONLY if it isn't already built into the image asset */}
            {!member.hideTextOverlay && (
              <div 
                className="font-['Onest'] font-normal text-[28px] lg:text-[32px] text-[#8A8A8A] tracking-tight whitespace-nowrap absolute right-8 top-12 mix-blend-multiply"
                style={{ 
                  writingMode: 'vertical-rl', 
                  transform: 'rotate(180deg)' 
                }}
              >
                {member.name}
              </div>
            )}
          </div>
        ))}

      </div>
    </section>
  );
}
