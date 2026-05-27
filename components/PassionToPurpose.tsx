// "use client";

// import React from "react";
// import SectionWrapper from "./SectionWrapper";

// export default function PassionToPurpose() {
//   return (
//     <SectionWrapper
//       id="intro-manifesto"
//       // 'overflow-hidden' ensures the bird doesn't bleed into the section below
//       className="bg-[#EBEBEB] text-black pt-24 pb-32 w-full relative overflow-hidden"
//     >
//       {/* BACKGROUND GRAPHIC: Absolute positioned, z-0 */}
//       <div 
//         className="absolute pointer-events-none z-0"
//         style={{
//           width: '677px',
//           height: '671px',
//           top: '200px', 
//           left: '-47px',
//           // transform: 'rotate(-165deg)',
//         }}
//       >
//         <img 
//           src="/image copy 8.png" 
//           alt="RadicalNow Hummingbird Graphic" 
//           className="w-full h-full object-contain"
//         />
//       </div>

//       {/* CONTENT CONTAINER: Relative z-10 ensures it stays above the bird */}
//       <div className="relative z-10 w-full max-w-[1400px] mx-auto px-6 lg:px-10 grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
        
//         {/* LEFT COLUMN: Section Title */}
//         <div className="lg:col-span-4 flex flex-col gap-8 lg:pt-2">
//           <div className="flex items-center gap-3">
//             <span className="font-['Onest'] font-bold text-[24px] text-black tracking-tight whitespace-nowrap flex items-center gap-3">
//               <img src="/image copy 6.png" alt="Icon" className="w-auto h-[24px] object-contain" />
//               Passion to Purpose
//             </span>
//           </div>
//         </div>

//         {/* RIGHT COLUMN: Hero Text + 2x2 Grid */}
//         <div className="lg:col-span-8 flex flex-col w-full max-w-[869px]">
//           <div className="mb-14">
//             <h1 className="font-['Onest'] font-bold text-[42px] leading-[53px] tracking-[0.03em] text-black">
//               At Radical Now Labs, we believe that great design is more than aesthetics. 
//               It’s about solving real problems for real people. We’re a team of passionate 
//               designers, developers, and strategists obsessed with creating experiences that matter.
//             </h1>
//           </div>

//           {/* 2X2 GRID: Exact 414px card sizing */}
//           <div className="grid grid-cols-1 sm:grid-cols-2 gap-[41px] w-full justify-items-center lg:justify-items-start">
            
//             {/* Card 1 */}
//             <div className="w-[414px] max-w-full aspect-square bg-white rounded-[24px] overflow-hidden shadow-sm">
//               <img src="/image copy 2.png" alt="UX Sketching" className="w-full h-full object-cover" />
//             </div>

//             {/* Card 2 */}
//             <div className="w-[414px] max-w-full aspect-square bg-white rounded-[24px] overflow-hidden shadow-sm">
//               <img src="/image copy 3.png" alt="Development" className="w-full h-full object-cover" />
//             </div>

//             {/* Card 3 */}
//             <div className="w-[414px] max-w-full aspect-square bg-white rounded-[24px] overflow-hidden shadow-sm">
//               <img src="/image copy 4.png" alt="Strategy" className="w-full h-full object-cover" />
//             </div>

//             {/* Card 4 */}
//             <div className="w-[414px] max-w-full aspect-square bg-white rounded-[24px] shadow-sm" />
//           </div>
//         </div>
//       </div>
//     </SectionWrapper>
//   );
// }

// "use client";

// import React from "react";
// import SectionWrapper from "./SectionWrapper";

// export default function PassionToPurpose() {
//   return (
//     <SectionWrapper
//       id="intro-manifesto"
//       className="bg-[#EBEBEB] text-black pt-24 pb-32 w-full relative overflow-hidden"
//     >
//       {/* BACKGROUND GRAPHIC: Positioned to hang off the left side */}
//       <div 
//         className="absolute pointer-events-none z-0"
//         style={{
//           width: '677px',
//           height: '671px',
//           top: '150px', // Adjusted to align with Figma top offset
//           left: '-150px', // Pulls it further left to "hang off" as seen in Figma
//           // transform: 'rotate(-165deg)',
//         }}
//       >
//         <img 
//           src="/image copy 8.png" 
//           alt="RadicalNow Hummingbird Graphic" 
//           className="w-full h-full object-contain"
//         />
//       </div>

//       {/* CONTENT CONTAINER */}
//       <div className="relative z-10 w-full max-w-[1400px] mx-auto px-6 lg:px-10 grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
        
//         {/* LEFT COLUMN: Icon (col-span-3 to make more room for bird) */}
//         <div className="lg:col-span-3 flex flex-col gap-8 lg:pt-2">
//           <div className="flex items-center gap-3">
//             <span className="font-['Onest'] font-bold text-[24px] text-black tracking-tight whitespace-nowrap flex items-center gap-3">
//               <img src="/image copy 6.png" alt="Icon" className="w-auto h-[24px] object-contain" />
//               Passion to Purpose
//             </span>
//           </div>
//         </div>

//         {/* RIGHT COLUMN: Hero Text + 2x2 Grid (col-span-9) */}
//         <div className="lg:col-span-9 flex flex-col w-full max-w-[869px]">
//           <div className="mb-14">
//             <h1 className="font-['Onest'] font-bold text-[42px] leading-[53px] tracking-[0.03em] text-black">
//               At Radical Now Labs, we believe that great design is more than aesthetics. 
//               It’s about solving real problems for real people. We’re a team of passionate 
//               designers, developers, and strategists obsessed with creating experiences that matter.
//             </h1>
//           </div>

//           {/* 2X2 GRID: 414px constraint maintained */}
//           <div className="grid grid-cols-1 sm:grid-cols-2 gap-[41px] w-full justify-items-center lg:justify-items-start">
//             <div className="w-[414px] max-w-full aspect-square bg-white rounded-[24px] overflow-hidden shadow-sm">
//               <img src="/image copy 2.png" alt="UX Sketching" className="w-full h-full object-cover" />
//             </div>
//             <div className="w-[414px] max-w-full aspect-square bg-white rounded-[24px] overflow-hidden shadow-sm">
//               <img src="/image copy 3.png" alt="Development" className="w-full h-full object-cover" />
//             </div>
//             <div className="w-[414px] max-w-full aspect-square bg-white rounded-[24px] overflow-hidden shadow-sm">
//               <img src="/image copy 4.png" alt="Strategy" className="w-full h-full object-cover" />
//             </div>
//             <div className="w-[414px] max-w-full aspect-square bg-white rounded-[24px] shadow-sm" />
//           </div>
//         </div>
//       </div>
//     </SectionWrapper>
//   );
// }


// "use client";

// import React from "react";
// import SectionWrapper from "./SectionWrapper";

// export default function PassionToPurpose() {
//   return (
//     <SectionWrapper
//       id="intro-manifesto"
//       // 'overflow-hidden' clips the absolute bird so it doesn't cause page scrolling
//       className="bg-[#EBEBEB] text-black pt-24 pb-32 w-full relative overflow-hidden"
//     >
//       {/* BACKGROUND GRAPHIC: Absolute positioned to "hang" off the left side */}
//       <div 
//         className="absolute pointer-events-none z-0"
//         style={{
//           width: '677px',
//           height: '671px',
//           top: '150px', 
//           left: '-150px', // Pulls it further left to bleed off the page edge
//         }}
//       >
//         <img 
//           src="/image copy 8.png" 
//           alt="RadicalNow Hummingbird Graphic" 
//           className="w-full h-full object-contain"
//         />
//       </div>

//       {/* CONTENT CONTAINER: Balanced with equal side padding */}
//       <div className="relative z-10 w-full max-w-[1400px] mx-auto px-6 md:px-12 lg:px-16 grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
        
//         {/* LEFT COLUMN: Section Title */}
//         <div className="lg:col-span-3 flex flex-col gap-8 lg:pt-2">
//           <div className="flex items-center gap-3">
//             <span className="font-['Onest'] font-bold text-[24px] text-black tracking-tight whitespace-nowrap flex items-center gap-3">
//               <img src="/image copy 6.png" alt="Icon" className="w-auto h-[24px] object-contain" />
//               Passion to Purpose
//             </span>
//           </div>
//         </div>

//         {/* RIGHT COLUMN: Hero Text + 2x2 Grid */}
//         <div className="lg:col-span-9 flex flex-col w-full max-w-[869px] mx-auto lg:mx-0">
//           <div className="mb-14">
//             <h1 className="font-['Onest'] font-bold text-[42px] leading-[53px] tracking-[0.03em] text-black">
//               At Radical Now Labs, we believe that great design is more than aesthetics. 
//               It’s about solving real problems for real people. We’re a team of passionate 
//               designers, developers, and strategists obsessed with creating experiences that matter.
//             </h1>
//           </div>

//           {/* 2X2 GRID: Fixed 414px cards with responsive safety */}
//           <div className="grid grid-cols-1 sm:grid-cols-2 gap-[41px] w-full justify-items-center lg:justify-items-start">
            
//             {/* Card 1 */}
//             <div className="w-[414px] max-w-full aspect-square bg-white rounded-[24px] overflow-hidden shadow-sm">
//               <img src="/image copy 2.png" alt="UX Sketching" className="w-full h-full object-cover" />
//             </div>

//             {/* Card 2 */}
//             <div className="w-[414px] max-w-full aspect-square bg-white rounded-[24px] overflow-hidden shadow-sm">
//               <img src="/image copy 3.png" alt="Development" className="w-full h-full object-cover" />
//             </div>

//             {/* Card 3 */}
//             <div className="w-[414px] max-w-full aspect-square bg-white rounded-[24px] overflow-hidden shadow-sm">
//               <img src="/image copy 4.png" alt="Strategy" className="w-full h-full object-cover" />
//             </div>

//             {/* Card 4 */}
//             <div className="w-[414px] max-w-full aspect-square bg-white rounded-[24px] shadow-sm" />
//           </div>
//         </div>
//       </div>
//     </SectionWrapper>
//   );
// }

"use client";

import React from "react";
import SectionWrapper from "./SectionWrapper";

export default function PassionToPurpose() {
  return (
    <SectionWrapper
      id="intro-manifesto"
      // Added 'flex flex-col items-center' to SectionWrapper to ensure centered flow
      className="bg-[#EBEBEB] text-black pt-24 pb-32 w-full relative overflow-hidden flex flex-col items-center"
    >
      {/* BACKGROUND GRAPHIC: Absolute position is fine as long as container is centered */}
      <div 
        className="absolute pointer-events-none z-0 left-0 top-[150px]"
        style={{
          width: '677px',
          height: '671px',
        }}
      >
        <img 
          src="/image copy 8.png" 
          alt="RadicalNow Hummingbird Graphic" 
          className="w-full h-full object-contain"
        />
      </div>

      {/* CONTENT CONTAINER: This is the ONLY part that matters for your "equal space" goal */}
      {/* mx-auto centers this container, px-6 ensures consistent padding */}
      <div className="relative z-10 w-full max-w-[1400px] mx-auto px-6 lg:px-20 grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
        
        {/* LEFT COLUMN: Icon */}
        <div className="lg:col-span-3">
          <div className="flex items-center gap-3">
            <span className="font-['Onest'] font-bold text-[24px] text-black tracking-tight whitespace-nowrap flex items-center gap-3">
              <img src="/image copy 6.png" alt="Icon" className="w-auto h-[24px] object-contain" />
              Passion to Purpose
            </span>
          </div>
        </div>

        {/* RIGHT COLUMN: Text + Grid */}
        <div className="lg:col-span-9 flex flex-col w-full max-w-[869px]">
          <div className="mb-14">
            <h1 className="font-['Onest'] font-bold text-[42px] leading-[53px] tracking-[0.03em] text-black">
              At Radical Now Labs, we believe that great design is more than aesthetics. 
              It’s about solving real problems for real people. We’re a team of passionate 
              designers, developers, and strategists obsessed with creating experiences that matter.
            </h1>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-[41px] w-full">
            {/* 414px Cards */}
            <div className="w-[414px] max-w-full aspect-square bg-white rounded-[24px] overflow-hidden shadow-sm">
              <img src="/image copy 2.png" alt="UX Sketching" className="w-full h-full object-cover" />
            </div>
            <div className="w-[414px] max-w-full aspect-square bg-white rounded-[24px] overflow-hidden shadow-sm">
              <img src="/image copy 3.png" alt="Development" className="w-full h-full object-cover" />
            </div>
            <div className="w-[414px] max-w-full aspect-square bg-white rounded-[24px] overflow-hidden shadow-sm">
              <img src="/image copy 4.png" alt="Strategy" className="w-full h-full object-cover" />
            </div>
            <div className="w-[414px] max-w-full aspect-square bg-white rounded-[24px] shadow-sm" />
          </div>
        </div>
      </div>
    </SectionWrapper>
  );
}