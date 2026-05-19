// "use client";

// import React, { useState } from "react";
// import SectionWrapper from "./SectionWrapper";
// import Link from "next/link";

// export default function DifferenceSection() {
//   const [isMenuOpen, setIsMenuOpen] = useState(false);

//   const toggleMenu = () => {
//     setIsMenuOpen(!isMenuOpen);
//   };

//   const closeMenu = () => {
//     setIsMenuOpen(false);
//   };

//   return (
//     <SectionWrapper
//       id="hero"
//       className="text-white pt-[39px] pb-24 lg:pb-32 font-['Urbanist'] relative w-full bg-[url('/image%20copy.png')] bg-cover bg-center bg-no-repeat"
//     >
//       {/* HEADER NAV - Box Height: 66px, Top Position: 39px */}
//       <header className="w-full max-w-[1400px] px-6 lg:px-10 flex items-center justify-between h-[66px] mb-[140px] mx-auto relative z-50">
//         {/* LOGO CONTAINER */}
//         <div className="flex items-center gap-2">
//           <img 
//             src="/image.png" 
//             alt="RadicalNow Labs Logo" 
//             className="h-[32px] w-auto object-contain"
//           />
//         </div>
        
//         {/* DESKTOP NAVIGATION LINKS */}
//         <nav className="hidden md:flex items-center gap-[34px] h-full justify-end font-['Onest'] text-[20px] font-normal text-[#FFFFFF] whitespace-nowrap">
//           <Link href="/work" className="hover:text-zinc-300 transition-colors">Work</Link>
//           <Link href="/capabilities" className="hover:text-zinc-300 transition-colors">Capabilities</Link>
//           <Link href="/ai-solutions" className="hover:text-zinc-300 transition-colors">AI Solutions</Link>
//           <Link href="/insights" className="hover:text-zinc-300 transition-colors">Insights</Link>
//           <Link href="/About" className="hover:text-zinc-300 transition-colors">About</Link>
//         </nav>

//         {/* MOBILE HAMBURGER TRIGGER BUTTON */}
//         <button
//           onClick={toggleMenu}
//           className="flex flex-col justify-center items-center w-10 h-10 md:hidden z-50 relative focus:outline-none"
//           aria-label="Toggle navigation menu"
//           aria-expanded={isMenuOpen}
//         >
//           <div className="space-y-1.5 w-6">
//             {/* Top Line */}
//             <span
//               className={`block h-0.5 bg-white transition-all duration-300 ease-out rounded-full ${
//                 isMenuOpen ? 'rotate-45 translate-y-2' : 'w-6'
//               }`}
//             />
//             {/* Middle Line */}
//             <span
//               className={`block h-0.5 bg-white transition-all duration-300 ease-out rounded-full ${
//                 isMenuOpen ? 'opacity-0 w-0' : 'w-6'
//               }`}
//             />
//             {/* Bottom Line */}
//             <span
//               className={`block h-0.5 bg-white transition-all duration-300 ease-out rounded-full ${
//                 isMenuOpen ? '-rotate-45 -translate-y-2' : 'w-6'
//               }`}
//             />
//           </div>
//         </button>
//       </header>

//       {/* FULLSCREEN MOBILE NAVIGATION OVERLAY DRAWER */}
//       <div
//         className={`fixed inset-0 bg-[#0F0F11]/98 backdrop-blur-md z-40 flex flex-col justify-center px-8 transition-all duration-500 ease-in-out md:hidden ${
//           isMenuOpen 
//             ? 'opacity-100 pointer-events-auto translate-y-0' 
//             : 'opacity-0 pointer-events-none -translate-y-4'
//         }`}
//       >
//         <nav className="flex flex-col space-y-6 w-full font-['Onest'] select-none">
//           <p className="text-[12px] font-bold text-zinc-500 uppercase tracking-widest mb-2">
//             Menu
//           </p>
//           <Link 
//             href="/work" 
//             onClick={closeMenu}
//             className="text-[32px] font-medium text-white tracking-tight hover:text-zinc-300 transition-colors"
//           >
//             Work
//           </Link>
//           <Link 
//             href="/capabilities" 
//             onClick={closeMenu}
//             className="text-[32px] font-medium text-white tracking-tight hover:text-zinc-300 transition-colors"
//           >
//             Capabilities
//           </Link>
//           <Link 
//             href="/ai-solutions" 
//             onClick={closeMenu}
//             className="text-[32px] font-medium text-white tracking-tight hover:text-zinc-300 transition-colors"
//           >
//             AI Solutions
//           </Link>
//           <Link 
//             href="/insights" 
//             onClick={closeMenu}
//             className="text-[32px] font-medium text-white tracking-tight hover:text-zinc-300 transition-colors"
//           >
//             Insights
//           </Link>
//           <Link 
//             href="/About" 
//             onClick={closeMenu}
//             className="text-[32px] font-medium text-white tracking-tight hover:text-zinc-300 transition-colors"
//           >
//             About
//           </Link>
//         </nav>
//       </div>

//       {/* HERO BODY */}
//       <div className="w-full max-w-[1400px] px-6 lg:px-10 flex flex-col items-start mx-auto relative z-10">
//         <h1 
//           className="font-light text-[44px] md:text-[68px] lg:text-[80px] tracking-tight text-white"
//           style={{ 
//             maxWidth: '1202px', 
//             height: 'auto',
//             lineHeight: '1.15',
//             fontWeight: 300 
//           }}
//         >
//           AI-first UI/UX Design Company, building{" "}
//           <span className="font-normal text-zinc-100" style={{ fontWeight: 400 }}>
//             Web, App, and SaaS
//           </span>{" "}
//           experiences that drive real business impact.
//         </h1>
//       </div>
//     </SectionWrapper>
//   );
// }


// "use client";

// import React, { useState } from "react";
// import SectionWrapper from "./SectionWrapper";
// import Link from "next/link";

// export default function DifferenceSection() {
//   const [isMenuOpen, setIsMenuOpen] = useState(false);

//   const toggleMenu = () => {
//     setIsMenuOpen(!isMenuOpen);
//   };

//   const closeMenu = () => {
//     setIsMenuOpen(false);
//   };

//   return (
//     <SectionWrapper
//       id="hero"
//       className="text-white pt-[39px] pb-24 lg:pb-32 font-['Urbanist'] relative w-full bg-[url('/image%20copy.png')] bg-cover bg-center bg-no-repeat"
//     >
//       {/* HEADER NAV - Box Height: 66px, Top Position: 39px */}
//       <header className="w-full max-w-[1400px] px-6 lg:px-10 flex items-center justify-between h-[66px] mb-[140px] mx-auto relative z-50">
//         {/* LOGO CONTAINER */}
//         <div className="flex items-center gap-2">
//           <img 
//             src="/image.png" 
//             alt="RadicalNow Labs Logo" 
//             className="h-[32px] w-auto object-contain"
//           />
//         </div>
        
//         {/* DESKTOP NAVIGATION LINKS */}
//         <nav className="hidden md:flex items-center gap-[34px] h-full justify-end font-['Onest'] text-[20px] font-normal text-[#FFFFFF] whitespace-nowrap">
//           <Link href="/work" className="hover:text-zinc-300 transition-colors">Work</Link>
//           <Link href="/capabilities" className="hover:text-zinc-300 transition-colors">Capabilities</Link>
//           <Link href="/ai-solutions" className="hover:text-zinc-300 transition-colors">AI Solutions</Link>
//           <Link href="/insights" className="hover:text-zinc-300 transition-colors">Insights</Link>
//           <Link href="/About" className="hover:text-zinc-300 transition-colors">About</Link>
//         </nav>

//         {/* RESPONSIVE ROUNDED HAMBURGER TRIGGER */}
//         <button
//           onClick={toggleMenu}
//           className="md:hidden flex flex-col justify-center items-center w-14 h-12 bg-white/10 backdrop-blur-sm rounded-full border border-white/10 hover:bg-white/20 transition-all duration-300 z-50 relative focus:outline-none"
//           aria-label="Toggle navigation menu"
//           aria-expanded={isMenuOpen}
//         >
//           <div className="space-y-1.5 w-6">
//             <span className={`block h-0.5 bg-white transition-all duration-300 ease-out rounded-full ${isMenuOpen ? 'rotate-45 translate-y-2' : 'w-6'}`} />
//             <span className={`block h-0.5 bg-white transition-all duration-300 ease-out rounded-full ${isMenuOpen ? 'opacity-0 w-0' : 'w-6'}`} />
//             <span className={`block h-0.5 bg-white transition-all duration-300 ease-out rounded-full ${isMenuOpen ? '-rotate-45 -translate-y-2' : 'w-6'}`} />
//           </div>
//         </button>
//       </header>

//       {/* FULLSCREEN MOBILE NAVIGATION OVERLAY DRAWER */}
//       <div
//         className={`fixed inset-0 bg-[#0F0F11]/98 backdrop-blur-md z-40 flex flex-col justify-center px-8 transition-all duration-500 ease-in-out md:hidden ${
//           isMenuOpen 
//             ? 'opacity-100 pointer-events-auto translate-y-0' 
//             : 'opacity-0 pointer-events-none -translate-y-4'
//         }`}
//       >
//         <nav className="flex flex-col space-y-6 w-full font-['Onest'] select-none">
//           <p className="text-[12px] font-bold text-zinc-500 uppercase tracking-widest mb-2">
//             Menu
//           </p>
//           <Link href="/work" onClick={closeMenu} className="text-[32px] font-medium text-white tracking-tight hover:text-zinc-300 transition-colors">Work</Link>
//           <Link href="/capabilities" onClick={closeMenu} className="text-[32px] font-medium text-white tracking-tight hover:text-zinc-300 transition-colors">Capabilities</Link>
//           <Link href="/ai-solutions" onClick={closeMenu} className="text-[32px] font-medium text-white tracking-tight hover:text-zinc-300 transition-colors">AI Solutions</Link>
//           <Link href="/insights" onClick={closeMenu} className="text-[32px] font-medium text-white tracking-tight hover:text-zinc-300 transition-colors">Insights</Link>
//           <Link href="/About" onClick={closeMenu} className="text-[32px] font-medium text-white tracking-tight hover:text-zinc-300 transition-colors">About</Link>
//         </nav>
//       </div>

//       {/* HERO BODY (Unchanged) */}
//       <div className="w-full max-w-[1400px] px-6 lg:px-10 flex flex-col items-start mx-auto relative z-10">
//         <h1 
//           className="font-light text-[44px] md:text-[68px] lg:text-[80px] tracking-tight text-white"
//           style={{ 
//             maxWidth: '1202px', 
//             height: 'auto',
//             lineHeight: '1.15',
//             fontWeight: 300 
//           }}
//         >
//           AI-first UI/UX Design Company, building{" "}
//           <span className="font-normal text-zinc-100" style={{ fontWeight: 400 }}>
//             Web, App, and SaaS
//           </span>{" "}
//           experiences that drive real business impact.
//         </h1>
//       </div>
//     </SectionWrapper>
//   );
// }


"use client";

import React, { useState, useEffect } from "react";
import SectionWrapper from "./SectionWrapper";
import Link from "next/link";

export default function DifferenceSection() {
  const [isMenuOpen, setIsMenuOpen] = useState(false);
  const [isScrolled, setIsScrolled] = useState(false);

  // This hook ensures the header style updates on scroll across all pages
  useEffect(() => {
    const handleScroll = () => setIsScrolled(window.scrollY > 50);
    window.addEventListener("scroll", handleScroll);
    return () => window.removeEventListener("scroll", handleScroll);
  }, []);

  const toggleMenu = () => setIsMenuOpen(!isMenuOpen);
  const closeMenu = () => setIsMenuOpen(false);

  return (
    <SectionWrapper
      id="hero"
      className="text-white pt-[39px] pb-24 lg:pb-32 font-['Urbanist'] relative w-full bg-[url('/image%20copy.png')] bg-cover bg-center bg-no-repeat"
    >
      {/* PERSISTENT HEADER NAV - Now includes scroll state for visibility */}
      <header className={`fixed top-0 left-0 w-full z-50 transition-all duration-300 ${isScrolled ? 'bg-[#0F0F11]/90 backdrop-blur-md h-[70px]' : 'bg-transparent h-[100px]'}`}>
        <div className="w-full max-w-[1400px] px-6 lg:px-10 flex items-center justify-between h-full mx-auto">
          
          <div className="flex items-center gap-2">
            <img src="/image.png" alt="RadicalNow Labs Logo" className="h-[32px] w-auto object-contain" />
          </div>
          
          {/* DESKTOP NAV */}
          <nav className="hidden md:flex items-center gap-[34px] font-['Onest'] text-[20px] font-normal text-[#FFFFFF] whitespace-nowrap">
            <Link href="/work" className="hover:text-zinc-300 transition-colors">Work</Link>
            <Link href="/capabilities" className="hover:text-zinc-300 transition-colors">Capabilities</Link>
            <Link href="/ai-solutions" className="hover:text-zinc-300 transition-colors">AI Solutions</Link>
            <Link href="/insights" className="hover:text-zinc-300 transition-colors">Insights</Link>
            <Link href="/About" className="hover:text-zinc-300 transition-colors">About</Link>
          </nav>

          {/* RESPONSIVE ROUNDED PILL HAMBURGER */}
          <button
            onClick={toggleMenu}
            className="md:hidden flex flex-col justify-center items-center w-14 h-12 bg-white/10 backdrop-blur-sm rounded-full border border-white/10 hover:bg-white/20 transition-all duration-300 z-50 relative focus:outline-none"
            aria-label="Toggle navigation menu"
          >
            <div className="space-y-1.5 w-6">
              <span className={`block h-0.5 bg-white transition-all duration-300 ease-out rounded-full ${isMenuOpen ? 'rotate-45 translate-y-2' : 'w-6'}`} />
              <span className={`block h-0.5 bg-white transition-all duration-300 ease-out rounded-full ${isMenuOpen ? 'opacity-0 w-0' : 'w-6'}`} />
              <span className={`block h-0.5 bg-white transition-all duration-300 ease-out rounded-full ${isMenuOpen ? '-rotate-45 -translate-y-2' : 'w-6'}`} />
            </div>
          </button>
        </div>
      </header>

      {/* MOBILE OVERLAY - Now includes Terms and Privacy */}
      <div className={`fixed inset-0 bg-[#0F0F11]/98 backdrop-blur-md z-40 flex flex-col justify-center px-8 transition-all duration-500 ease-in-out md:hidden ${isMenuOpen ? 'opacity-100 pointer-events-auto translate-y-0' : 'opacity-0 pointer-events-none -translate-y-4'}`}>
        <nav className="flex flex-col space-y-6 w-full font-['Onest'] select-none">
          <p className="text-[12px] font-bold text-zinc-500 uppercase tracking-widest mb-2">Menu</p>
          <Link href="/work" onClick={closeMenu} className="text-[32px] font-medium text-white hover:text-zinc-300 transition-colors">Work</Link>
          <Link href="/capabilities" onClick={closeMenu} className="text-[32px] font-medium text-white hover:text-zinc-300 transition-colors">Capabilities</Link>
          <Link href="/ai-solutions" onClick={closeMenu} className="text-[32px] font-medium text-white hover:text-zinc-300 transition-colors">AI Solutions</Link>
          <Link href="/insights" onClick={closeMenu} className="text-[32px] font-medium text-white hover:text-zinc-300 transition-colors">Insights</Link>
          <Link href="/About" onClick={closeMenu} className="text-[32px] font-medium text-white hover:text-zinc-300 transition-colors">About</Link>
          <Link href="/terms-of-service" onClick={closeMenu} className="text-[32px] font-medium text-white hover:text-zinc-300 transition-colors">Terms of Service</Link>
          <Link href="/privacy-policy" onClick={closeMenu} className="text-[32px] font-medium text-white hover:text-zinc-300 transition-colors">Privacy Policy</Link>
        </nav>
      </div>

      {/* HERO BODY */}
      <div className="w-full max-w-[1400px] px-6 lg:px-10 flex flex-col items-start mx-auto mt-[100px] relative z-10">
        <h1 
          className="font-light text-[44px] md:text-[68px] lg:text-[80px] tracking-tight text-white"
          style={{ maxWidth: '1202px', lineHeight: '1.15', fontWeight: 300 }}
        >
          AI-first UI/UX Design Company, building{" "}
          <span className="font-normal text-zinc-100" style={{ fontWeight: 400 }}>
            Web, App, and SaaS
          </span>{" "}
          experiences that drive real business impact.
        </h1>
      </div>
    </SectionWrapper>
  );
}