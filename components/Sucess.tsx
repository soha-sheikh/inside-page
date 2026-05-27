"use client";

import SectionWrapper from "./SectionWrapper";

export default function Success() {
  return (
    <SectionWrapper
      id="success-metrics"
      // Updated background to white
      className="bg-[#FFFFFF] text-black pt-24 pb-32 w-full flex flex-col items-center select-none"
    >
      {/* Main Grid Wrapper with updated white background */}
      <div className="w-full max-w-[1400px] px-6 lg:px-10 grid grid-cols-1 lg:grid-cols-12 gap-8 items-start bg-[#FFFFFF]">
        
        {/* LEFT COLUMN */}
        <div className="lg:col-span-4 flex justify-center lg:justify-start lg:pt-2 bg-[#FFFFFF]">
          <div className="flex items-center gap-3">
            <span className="font-['Onest'] font-bold text-[24px] text-black tracking-tight whitespace-nowrap flex items-center gap-3">
              <img 
                src="/image copy 6.png" 
                alt="Success Section Icon" 
                className="w-auto h-[24px] object-contain inline-block"
              />
              Success
            </span>
          </div>
        </div>

        {/* RIGHT COLUMN Content Stack */}
        <div className="lg:col-span-8 flex flex-col w-full max-w-[869px] mx-auto lg:mx-0 bg-[#FFFFFF]">
          
          {/* Main Statement Frame */}
          <div className="w-full max-w-[843px] mb-4">
            <h2 className="font-['Onest'] font-bold text-[32px] md:text-[38px] lg:text-[42px] text-black antialiased tracking-normal leading-[43px]">
              The results we’ve delivered, measured in real numbers that show how design translates into growth.
            </h2>
          </div>

          {/* Subtext Paragraph Frame */}
          <div className="w-full max-w-[726px] mb-16">
            <p className="font-['Onest'] font-normal text-[18px] md:text-[21px] lg:text-[24px] text-black/80 antialiased leading-[34px]">
              We measure success not just in design quality, but in the results our work delivers. These are a few numbers that reflect the difference our projects make.
            </p>
          </div>

          {/* STAGGERED METRIC ROW */}
          <div className="flex flex-col md:flex-row gap-[22px] items-start w-full bg-[#FFFFFF]">
            
            <div className="w-full md:w-[422px] h-[325px] bg-[#0C0C16] text-white p-8 flex flex-col justify-between rounded-[24px] shadow-md transition-all hover:translate-y-[-2px] duration-300">
              <div>
                <h3 className="font-['Onest'] font-bold text-[48px] md:text-[54px] lg:text-[64px] tracking-tight leading-none mb-4">
                  12+
                </h3>
                <p className="font-['Onest'] font-normal text-[16px] lg:text-[18px] text-white/70 leading-snug">
                  Brands, Apps and Websites built across industries
                </p>
              </div>
            </div>

            <div className="w-full md:w-[422px] h-[442px] bg-[#0C0C16] text-white p-8 flex flex-col justify-between rounded-[24px] shadow-xl ring-4 ring-black/5 transition-all hover:translate-y-[-2px] duration-300">
              <div>
                <h3 className="font-['Onest'] font-bold text-[48px] md:text-[54px] lg:text-[64px] tracking-tight leading-none mb-4">
                  2x Faster
                </h3>
                <p className="font-['Onest'] font-normal text-[16px] lg:text-[18px] text-white/70 leading-snug">
                  project delivery compared to traditional agencies
                </p>
              </div>
            </div>

            <div className="w-full md:w-[422px] h-[368px] bg-[#0C0C16] text-white p-8 flex flex-col justify-between rounded-[24px] shadow-md transition-all hover:translate-y-[-2px] duration-300">
              <div>
                <h3 className="font-['Onest'] font-bold text-[48px] md:text-[54px] lg:text-[64px] tracking-tight leading-none mb-4">
                  90%
                </h3>
                <p className="font-['Onest'] font-normal text-[16px] lg:text-[18px] text-white/70 leading-snug">
                  of clients return for next assignments with us.
                </p>
              </div>
            </div>

          </div>

        </div>

      </div>
    </SectionWrapper>
  );
}