// "use client";

// import React from "react";
// import Image from "next/image";
// import Link from "next/link";

// export default function LastPage() {
//   return (
//     <footer className="relative w-full bg-[#EBEBEB] pt-20 lg:pt-[120px] pb-10 lg:pb-[80px] overflow-hidden px-6 lg:px-10">
      
//       <div className="mx-auto max-w-[1290px] relative z-10">
        
//         <div className="flex flex-col lg:flex-row items-start justify-between gap-12 lg:gap-0 relative">
          
//           {/* BRANDING SECTION */}
//           <section className="flex flex-col relative z-20 w-full lg:w-auto">
            
//             {/* LOGO */}
//             <div className="flex items-center mb-8 lg:mb-10">
//               <div className="relative w-[240px] md:w-[280px] h-[54px]">
//                 <Image
//                   src="/image copy 28.png"
//                   alt="RadicalNow Labs Logo"
//                   fill
//                   className="object-contain object-left"
//                   priority
//                 />
//               </div>
//             </div>

//             {/* DESCRIPTION */}
//             <p className="text-zinc-700 text-[16px] md:text-[20px] font-['Onest'] font-normal mb-8 lg:mb-12 max-w-[466px] leading-relaxed lg:leading-[32px]">
//               With RadicalNow Labs, every part of your website is engineered to
//               create clarity, build trust, and drive momentum – not just
//               polished visuals, but purposeful outcomes.
//             </p>

//             {/* CONTACT */}
//             <div className="text-zinc-500 font-['Onest'] text-[16px] md:text-[20px] leading-relaxed md:leading-[45px]">
              
//               <p>Bangalore, KA, India</p>

//               <a
//                 href="mailto:hello@radicalnow.com"
//                 className="text-black underline underline-offset-8 hover:text-[#FF0000] transition-colors block mt-2 md:mt-0"
//               >
//                 hello@radicalnow.com
//               </a>

//             </div>
//           </section>

//           {/* NAVIGATION */}
//           <nav className="grid grid-cols-2 md:grid-cols-3 gap-x-8 md:gap-x-12 gap-y-10 lg:flex lg:flex-row lg:gap-24 w-full lg:w-auto relative z-20 lg:pt-4">

//             {/* COLUMN 1 */}
//             <div className="flex flex-col">
//               <ul className="flex flex-col font-bold text-black text-[18px] lg:text-[20px] leading-[40px] lg:leading-[49px]">

//                 <li>
//                   <Link href="/work" className="hover:text-[#FF0000] transition-colors">
//                     Work
//                   </Link>
//                 </li>

//                 <li>
//                   <Link href="/capabilities" className="hover:text-[#FF0000] transition-colors">
//                     Capabilities
//                   </Link>
//                 </li>

//                 <li>
//                   <Link href="/ai-solutions" className="hover:text-[#FF0000] transition-colors">
//                     AI Solutions
//                   </Link>
//                 </li>

//                 <li>
//                   <Link href="/insights" className="hover:text-[#FF0000] transition-colors">
//                     Insights
//                   </Link>
//                 </li>

//                 <li>
//                   <Link href="/about" className="hover:text-[#FF0000] transition-colors">
//                     About
//                   </Link>
//                 </li>

//               </ul>
//             </div>

//             {/* COLUMN 2 */}
//             <div className="flex flex-col">
//               <ul className="flex flex-col font-bold text-black text-[18px] lg:text-[20px] leading-[40px] lg:leading-[49px]">

//                 <li>
//                   <a
//                     href="https://linkedin.com"
//                     target="_blank"
//                     rel="noopener noreferrer"
//                     className="hover:text-[#FF0000] transition-colors"
//                   >
//                     Linkedin
//                   </a>
//                 </li>

//                 <li>
//                   <a
//                     href="https://instagram.com"
//                     target="_blank"
//                     rel="noopener noreferrer"
//                     className="hover:text-[#FF0000] transition-colors"
//                   >
//                     Instagram
//                   </a>
//                 </li>

//                 <li>
//                   <a
//                     href="https://behance.net"
//                     target="_blank"
//                     rel="noopener noreferrer"
//                     className="hover:text-[#FF0000] transition-colors"
//                   >
//                     Behance
//                   </a>
//                 </li>

//                 <li>
//                   <a
//                     href="https://dribbble.com"
//                     target="_blank"
//                     rel="noopener noreferrer"
//                     className="hover:text-[#FF0000] transition-colors"
//                   >
//                     Dribbble
//                   </a>
//                 </li>

//                 <li>
//                   <Link href="/about" className="hover:text-[#FF0000] transition-colors">
//                     About
//                   </Link>
//                 </li>

//               </ul>
//             </div>

//             {/* COLUMN 3 */}
//             <div className="flex flex-col">
//               <ul className="flex flex-col font-bold text-black text-[18px] lg:text-[20px] leading-[40px] lg:leading-[49px]">

//                 <li>
//                   <Link
//                     href="/terms-of-service"
//                     className="hover:text-[#FF0000] whitespace-nowrap transition-colors"
//                   >
//                     Terms of Service
//                   </Link>
//                 </li>

//                 <li>
//                   <Link
//                     href="/privacy-policy"
//                     className="hover:text-[#FF0000] whitespace-nowrap transition-colors"
//                   >
//                     Privacy Policy
//                   </Link>
//                 </li>

//               </ul>
//             </div>

//           </nav>
//         </div>

//         {/* COPYRIGHT */}
//         <section className="mt-20 lg:mt-32 pt-8 border-t border-zinc-300/50 flex flex-col md:flex-row justify-between items-center gap-4 relative z-20">
          
//           <div className="flex items-center gap-4">
            
//             {/* SMALL ICON */}
//             <div className="w-10 h-10 rounded-full bg-zinc-800 flex items-center justify-center text-white text-sm">
//               N
//             </div>

//             <p className="text-zinc-500 font-bold text-[14px] lg:text-[16px]">
//               © 2026 RadicalNow Labs
//             </p>

//           </div>

//         </section>
//       </div>

//       {/* HUMMINGBIRD IMAGE */}
//       <div
//         className="
//           absolute 
//           pointer-events-none 
//           select-none 
//           z-0
          
//           w-[260px]
//           h-[260px]
//           right-[-90px]
//           bottom-[-20px]

//           md:w-[420px]
//           md:h-[420px]
//           md:right-[-120px]
//           md:bottom-[-40px]

//           lg:w-[701px]
//           lg:h-[694px]
//           lg:right-[-40px]
//           lg:bottom-[-70px]
//         "
//       >
//         <div className="relative w-full h-full">
//           <Image
//             src="/image copy 26.png"
//             alt="Hummingbird Decoration"
//             fill
//             className="object-contain opacity-80"
//             unoptimized
//             priority
//           />
//         </div>
//       </div>

//     </footer>
//   );
// }

"use client";

import React from "react";
import Image from "next/image";
import Link from "next/link";

export default function LastPage() {
  return (
    <footer className="relative w-full bg-[#EBEBEB] pt-20 lg:pt-[120px] pb-10 lg:pb-[80px] overflow-hidden px-6 lg:px-10">
      
      {/* MAIN CONTENT CONTAINER */}
      <div className="mx-auto max-w-[1290px] relative z-20">
        <div className="flex flex-col lg:flex-row items-start justify-between gap-12 lg:gap-0">
          
          {/* BRANDING SECTION */}
          <section className="flex flex-col w-full lg:w-auto">
            <div className="flex items-center mb-8 lg:mb-10">
              <div className="relative w-[240px] md:w-[280px] h-[54px]">
                <Image src="/image copy 28.png" alt="RadicalNow Labs Logo" fill className="object-contain object-left" priority />
              </div>
            </div>

            <p className="text-zinc-700 text-[16px] md:text-[20px] font-normal mb-8 lg:mb-12 max-w-[466px] leading-relaxed lg:leading-[32px]">
              With RadicalNow Labs, every part of your website is engineered to
              create clarity, build trust, and drive momentum – not just
              polished visuals, but purposeful outcomes.
            </p>

            <div className="text-zinc-500 text-[16px] md:text-[20px] leading-relaxed md:leading-[45px]">
              <p>Bangalore, KA, India</p>
              <a href="mailto:hello@radicalnow.com" className="text-black underline underline-offset-8 hover:text-[#FF0000] transition-colors block mt-2 md:mt-0">
                hello@radicalnow.com
              </a>
            </div>
          </section>

          {/* NAVIGATION */}
          <nav className="grid grid-cols-2 md:grid-cols-3 gap-x-8 md:gap-x-12 gap-y-10 lg:flex lg:flex-row lg:gap-24 w-full lg:w-auto pt-4">
            {/* COLUMN 1 */}
            <ul className="flex flex-col font-bold text-black text-[18px] lg:text-[20px] leading-[40px] lg:leading-[49px]">
              <li><Link href="/work" className="hover:text-[#FF0000] transition-colors">Work</Link></li>
              <li><Link href="/capabilities" className="hover:text-[#FF0000] transition-colors">Capabilities</Link></li>
              <li><Link href="/ai-solutions" className="hover:text-[#FF0000] transition-colors">AI Solutions</Link></li>
              <li><Link href="/insights" className="hover:text-[#FF0000] transition-colors">Insights</Link></li>
              <li><Link href="/about" className="hover:text-[#FF0000] transition-colors">About</Link></li>
            </ul>

            {/* COLUMN 2 */}
            <ul className="flex flex-col font-bold text-black text-[18px] lg:text-[20px] leading-[40px] lg:leading-[49px]">
              <li><a href="https://linkedin.com" target="_blank" rel="noopener noreferrer" className="hover:text-[#FF0000] transition-colors">Linkedin</a></li>
              <li><a href="https://instagram.com" target="_blank" rel="noopener noreferrer" className="hover:text-[#FF0000] transition-colors">Instagram</a></li>
              <li><a href="https://behance.net" target="_blank" rel="noopener noreferrer" className="hover:text-[#FF0000] transition-colors">Behance</a></li>
              <li><a href="https://dribbble.com" target="_blank" rel="noopener noreferrer" className="hover:text-[#FF0000] transition-colors">Dribbble</a></li>
               <li><Link href="/about" className="hover:text-[#FF0000] transition-colors">About</Link></li>
            </ul>

            {/* COLUMN 3 */}
            <ul className="flex flex-col font-bold text-black text-[18px] lg:text-[20px] leading-[40px] lg:leading-[49px]">
              <li><Link href="/terms-of-service" className="hover:text-[#FF0000] transition-colors">Terms of Service</Link></li>
              <li><Link href="/privacy-policy" className="hover:text-[#FF0000] transition-colors">Privacy Policy</Link></li>
            </ul>
          </nav>
        </div>

        {/* COPYRIGHT */}
        <section className="mt-20 lg:mt-32 pt-8 border-t border-zinc-300/50">
          <p className="text-zinc-500 font-bold text-[14px] lg:text-[16px]">© 2026 RadicalNow Labs</p>
        </section>
      </div>

      {/* HUMMINGBIRD DECORATION */}
      <div className="absolute z-10 bottom-[-50px] right-[-50px] lg:right-[5%] pointer-events-none select-none">
        <div className="w-[300px] h-[300px] md:w-[500px] md:h-[500px] lg:w-[650px] lg:h-[650px] rotate-[-20deg]">
          <Image
            src="/image copy 26.png"
            alt="Hummingbird Decoration"
            fill
            className="object-contain"
            priority
          />
        </div>
      </div>
    </footer>
  );
}