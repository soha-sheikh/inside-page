"use client";

import SectionWrapper from "./SectionWrapper";

export default function PassionToPurpose() {
  return (
    <SectionWrapper
      id="intro-manifesto"
      className="bg-[background: #EBEBEB;
] text-black pt-24 pb-32 w-full flex flex-col items-center select-none overflow-hidden"
    >
      {/* Main layout container constrained to design max parameters */}
      <div className="w-full max-w-[1400px] px-6 lg:px-10 grid grid-cols-1 lg:grid-cols-12 gap-8 items-start bg-[#FFFFFF]">
        
        {/* LEFT COLUMN: Section Title Tracking Badge & Underlined Bird Illustration */}
        <div className="lg:col-span-4 flex flex-col items-center lg:items-start gap-8 lg:pt-2 bg-[#FFFFFF]">
          {/* Header tracking tag section */}
          <div className="flex items-center gap-3">
            <span className="font-['Onest'] font-bold text-[24px] text-black tracking-tight whitespace-nowrap flex items-center gap-3">
              <img 
                src="/image copy 6.png" 
                alt="Passion to Purpose Section Icon" 
                className="w-auto h-[24px] object-contain inline-block"
              />
              Passion to Purpose
            </span>
          </div>

          {/* Sized and nested bird asset block mirroring layout spacing */}
          <div className="w-full max-w-[260px] md:max-w-[320px] lg:max-w-[360px] aspect-square flex items-center justify-center pt-2">
            <img 
              src="/image copy 8.png" 
              alt="RadicalNow Hummingbird Graphic" 
              className="w-full h-full object-contain"
            />
          </div>
        </div>

        {/* RIGHT COLUMN (lg:col-span-8): Text and 2x2 grid system alignment */}
        <div className="lg:col-span-8 flex flex-col w-full max-w-[869px] mx-auto lg:mx-0 bg-[#FFFFFF]">

          {/* MAIN STATEMENT HERO TEXT BLOCK */}
          <div className="mb-14 max-w-[869px]">
            <h1 className="font-['Cal_Sans'] font-bold text-[32px] md:text-[38px] lg:text-[42px] text-black antialiased leading-[53px] tracking-[0.03em]">
              At Radical Now Labs, we believe that great design is more than aesthetics. 
              It’s about solving real problems for real people. We’re a team of passionate 
              designers, developers, and strategists obsessed with creating experiences that matter.
            </h1>
          </div>

          {/* THE 2X2 IMAGE GRID WORKSPACE */}
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-[41px] w-full bg-[#FFFFFF]">
            
            {/* Card 1: Sketching Layout Node */}
            <div className="w-full max-w-[414px] aspect-square bg-white rounded-[24px] overflow-hidden shadow-sm transition-transform hover:scale-[1.01] duration-300">
              <img 
                src="/image copy 2.png" 
                alt="UX Sketching Workspace" 
                className="w-full h-full object-cover"
              />
            </div>

            {/* Card 2: Environment Code Workspace Node */}
            <div className="w-full max-w-[414px] aspect-square bg-white rounded-[24px] overflow-hidden shadow-sm transition-transform hover:scale-[1.01] duration-300">
              <img 
                src="/image copy 3.png" 
                alt="Development Workspace" 
                className="w-full h-full object-cover"
              />
            </div>

            {/* Card 3: Metrics Strategy Node */}
            <div className="w-full max-w-[414px] aspect-square bg-white rounded-[24px] overflow-hidden shadow-sm transition-transform hover:scale-[1.01] duration-300">
              <img 
                src="/image copy 4.png" 
                alt="Strategy Data Analytics Panel" 
                className="w-full h-full object-cover"
              />
            </div>

            {/* Card 4: Minimal Blank Placeholder Canvas */}
            <div className="w-full max-w-[414px] aspect-square bg-white rounded-[24px] shadow-sm flex items-center justify-center transition-transform hover:scale-[1.01] duration-300">
              {/* Ready for your custom branding node widget parameters */}
            </div>

          </div>

        </div>

      </div>
    </SectionWrapper>
  );
}
