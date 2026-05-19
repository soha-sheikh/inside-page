"use client";

export default function SectionMetrics() {
  return (
    <div 
      className="relative w-screen h-screen bg-cover bg-center bg-no-repeat select-none flex items-center px-6 md:px-24 lg:px-40"
      style={{ backgroundImage: "url('/image copy 11.png')" }}
    >
      {/* High-Contrast Overlay to make the text pop */}
      <div className="absolute inset-0 bg-gradient-to-t from-black/40 via-black/10 to-transparent pointer-events-none" />
      
      {/* Text Container - Shifted slightly to the right using lg:ml-12 */}
      <div className="relative z-10 w-full max-w-[1314px] mx-auto lg:ml-12">
        <h2 className="font-['Onest'] font-bold text-[34px] md:text-[54px] lg:text-[90px] text-white antialiased tracking-tight leading-tight lg:leading-[100px] drop-shadow-[0_4px_4px_rgba(0,0,0,0.25)]">
          What you build matters.<br />
          How fast you build decides everything.
        </h2>
      </div>
    </div>
  );
}
