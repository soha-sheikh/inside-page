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



// "use client";

// import React, { useState } from "react";
// import Link from "next/link";

// export default function DifferenceSection() {
//   return (
//     <section className="relative bg-[#050505] text-white min-h-[854px] overflow-hidden">
      
//       {/* MESH BACKGROUND EFFECT (Red Glow) */}
//       <div className="absolute inset-0 pointer-events-none z-0">
//         <div 
//           className="absolute top-0 right-0 w-[80%] h-full opacity-40 blur-[120px]"
//           style={{ background: 'radial-gradient(circle at center, #FF0000 0%, transparent 70%)' }}
//         />
//       </div>

//       <div className="relative w-full max-w-[1440px] mx-auto px-6 lg:px-[110px] z-20">
        
//         {/* HEADER */}
//         <header className="flex justify-between items-center pt-[54px] w-full">
//           <Link href="/">
//             <img src="/image.png" alt="RadicalNow Labs" className="w-[180px] lg:w-[220px] h-auto" />
//           </Link>

//           {/* NAV */}
//           <nav className="hidden lg:flex gap-10 text-[11px] uppercase tracking-[0.25em] text-white/70 font-medium">
//             <Link href="/work" className="hover:text-white transition-colors">Work</Link>
//             <Link href="/capabilities" className="hover:text-white transition-colors">Capabilities</Link>
//             <Link href="/ai-solutions" className="hover:text-white transition-colors">AI Solutions</Link>
//             <Link href="/insights" className="hover:text-white transition-colors">Insights</Link>
//             <Link href="/About" className="hover:text-white transition-colors">About</Link>
//           </nav>
//         </header>

//         {/* CONTENT FROM IMAGE 1 */}
//         <div className="mt-[150px] relative z-20">
//           <h1 
//             className="text-[38px] md:text-[64px] lg:text-[80px] leading-[1.1] tracking-tight font-light max-w-[1000px]"
//           >
//             AI-first UI/UX Design Company, building{" "}
//             <span className="font-normal text-zinc-100">
//               Web, App, and SaaS
//             </span>{" "}
//             experiences that drive real business impact.
//           </h1>
//         </div>
//       </div>
//     </section>
//   );
// }


// "use client";

// import React, { useState } from "react";
// import Link from "next/link";

// export default function DifferenceSection() {
//   const [menuOpen, setMenuOpen] = useState(false);

//   return (
//     <section className="relative bg-[#050505] text-white min-h-screen overflow-hidden font-['Urbanist',_sans-serif]">
//       {/* MESH BACKGROUND EFFECT - Red Glow */}
//       <div className="absolute inset-0 pointer-events-none z-0">
//         <div 
//           className="absolute top-[-10%] right-[-10%] w-[90%] h-[90%] opacity-40 blur-[120px]"
//           style={{ background: 'radial-gradient(circle at center, #FF0000 0%, transparent 70%)' }}
//         />
//       </div>

//       <div className="relative w-full max-w-[1440px] mx-auto px-6 lg:px-[110px] z-20">
        
//         {/* HEADER */}
//         <header className="flex justify-between items-center pt-[54px] w-full">
//           <Link href="/">
//             <img src="/image.png" alt="RadicalNow Labs" className="w-[180px] lg:w-[220px] h-auto" />
//           </Link>

//           {/* DESKTOP NAV */}
//           <nav className="hidden lg:flex gap-10 text-[11px] uppercase tracking-[0.25em] text-white/70 font-medium">
//             <Link href="/work" className="hover:text-white transition-colors">Work</Link>
//             <Link href="/capabilities" className="hover:text-white transition-colors">Capabilities</Link>
//             <Link href="/ai-solutions" className="hover:text-white transition-colors">AI Solutions</Link>
//             <Link href="/insights" className="hover:text-white transition-colors">Insights</Link>
//             <Link href="/About" className="hover:text-white transition-colors">About</Link>
//           </nav>

//           {/* HAMBURGER BUTTON */}
//           <button onClick={() => setMenuOpen(!menuOpen)} className="lg:hidden flex flex-col gap-1.5 z-50">
//             <span className={`w-6 h-0.5 bg-white transition-transform ${menuOpen ? 'rotate-45 translate-y-2' : ''}`} />
//             <span className={`w-6 h-0.5 bg-white ${menuOpen ? 'opacity-0' : ''}`} />
//             <span className={`w-6 h-0.5 bg-white transition-transform ${menuOpen ? '-rotate-45 -translate-y-2' : ''}`} />
//           </button>
//         </header>

//         {/* HERO CONTENT - Exact Figma Specs */}
//         <div className="mt-[298px] max-w-[1202px]">
//           <h1 
//             className="text-[40px] md:text-[64px] lg:text-[80px] text-white tracking-tight"
//             style={{ 
//               fontWeight: 300, 
//               lineHeight: '92px' 
//             }}
//           >
//             AI-first UI/UX Design Company, building{" "}
//             <span className="font-normal text-zinc-100">
//               Web, App, and SaaS
//             </span>{" "}
//             experiences that drive real business impact.
//           </h1>
//         </div>
//       </div>

//       {/* MOBILE MENU OVERLAY */}
//       {menuOpen && (
//         <div className="fixed inset-0 bg-[#050505] z-40 flex flex-col items-center justify-center gap-8">
//           <Link href="/work" onClick={() => setMenuOpen(false)} className="text-2xl uppercase">Work</Link>
//           <Link href="/capabilities" onClick={() => setMenuOpen(false)} className="text-2xl uppercase">Capabilities</Link>
//           <Link href="/ai-solutions" onClick={() => setMenuOpen(false)} className="text-2xl uppercase">AI Solutions</Link>
//         </div>
//       )}
//     </section>
//   );
// }


// "use client";

// import React, { useState } from "react";
// import Link from "next/link";

// export default function DifferenceSection() {
//   const [menuOpen, setMenuOpen] = useState(false);

//   return (
//     <section className="relative bg-[#050505] text-white min-h-screen overflow-hidden font-['Urbanist',_sans-serif]">
      
//       {/* BACKGROUND IMAGE */}
//       <div
//         className="absolute inset-0 bg-cover bg-center opacity-25 z-0"
//         style={{
//           backgroundImage: "url('/image copy 38.png')",
//         }}
//       />

//       {/* DARK OVERLAY */}
//       <div className="absolute inset-0 bg-black/40 z-0" />

//       {/* LEFT BLUE GLOW */}
//       <div className="absolute inset-0 pointer-events-none z-0">
//         <div
//           className="absolute top-[10%] left-[-10%] w-[70%] h-[70%] opacity-40 blur-[140px]"
//           style={{
//             background:
//               "radial-gradient(circle at center, #2563EB 0%, transparent 70%)",
//           }}
//         />
//       </div>

//       {/* RIGHT RED GLOW */}
//       <div className="absolute inset-0 pointer-events-none z-0">
//         <div
//           className="absolute top-[-10%] right-[-10%] w-[90%] h-[90%] opacity-40 blur-[120px]"
//           style={{
//             background:
//               "radial-gradient(circle at center, #FF0000 0%, transparent 70%)",
//           }}
//         />
//       </div>

//       {/* MAIN CONTENT */}
//       <div className="relative z-20 w-full max-w-[1440px] mx-auto px-6 lg:px-[110px]">
        
//         {/* HEADER */}
//         <header className="flex justify-between items-center pt-[54px] w-full">
          
//           {/* LOGO */}
//           <Link href="/">
//             <img
//               src="/image.png"
//               alt="RadicalNow Labs"
//               className="w-[180px] lg:w-[220px] h-auto object-contain"
//             />
//           </Link>

//           {/* DESKTOP NAV */}
//           <nav className="hidden lg:flex gap-10 text-[11px] uppercase tracking-[0.25em] text-white/70 font-medium">
//             <Link
//               href="/work"
//               className="hover:text-white transition-colors duration-300"
//             >
//               Work
//             </Link>

//             <Link
//               href="/capabilities"
//               className="hover:text-white transition-colors duration-300"
//             >
//               Capabilities
//             </Link>

//             <Link
//               href="/ai-solutions"
//               className="hover:text-white transition-colors duration-300"
//             >
//               AI Solutions
//             </Link>

//             <Link
//               href="/insights"
//               className="hover:text-white transition-colors duration-300"
//             >
//               Insights
//             </Link>

//             <Link
//               href="/about"
//               className="hover:text-white transition-colors duration-300"
//             >
//               About
//             </Link>
//           </nav>

//           {/* MOBILE MENU BUTTON */}
//           <button
//             onClick={() => setMenuOpen(!menuOpen)}
//             className="lg:hidden flex flex-col gap-1.5 z-50"
//           >
//             <span
//               className={`w-6 h-0.5 bg-white transition-all duration-300 ${
//                 menuOpen ? "rotate-45 translate-y-2" : ""
//               }`}
//             />

//             <span
//               className={`w-6 h-0.5 bg-white transition-all duration-300 ${
//                 menuOpen ? "opacity-0" : ""
//               }`}
//             />

//             <span
//               className={`w-6 h-0.5 bg-white transition-all duration-300 ${
//                 menuOpen ? "-rotate-45 -translate-y-2" : ""
//               }`}
//             />
//           </button>
//         </header>

//         {/* HERO SECTION
//         <div className="mt-[180px] md:mt-[240px] lg:mt-[298px] max-w-[1202px]">
          
//           {/* SMALL LABEL */}
//           <p className="uppercase tracking-[0.35em] text-[11px] text-white/60 mb-8">
//             AI-FIRST DIGITAL EXPERIENCE STUDIO
//           </p> */

//           {/* MAIN HEADING */}
//           <h1
//             className="text-[40px] md:text-[64px] lg:text-[80px] tracking-tight text-white"
//             style={{
//               fontWeight: 300,
//               lineHeight: "1.1",
//             }}
//           >
//             AI-first UI/UX Design Company, building{" "}
//             <span className="font-normal text-zinc-100">
//               Web, App, and SaaS
//             </span>{" "}
//             experiences that drive real business impact.
//           </h1>

//           {/* SUBTEXT */}
//           <p className="mt-10 max-w-[760px] text-[16px] md:text-[18px] text-white/70 leading-[32px] font-light">
//             We create premium AI-powered digital products, immersive interfaces,
//             and conversion-focused experiences for ambitious brands and startups.
//           </p>

//           {/* BUTTONS */}
//           <div className="mt-12 flex flex-col sm:flex-row gap-5">
            
//             <button className="px-8 py-4 bg-white text-black rounded-full text-sm uppercase tracking-[0.2em] font-semibold hover:bg-zinc-200 transition-all duration-300">
//               Start Project
//             </button>

//             <button className="px-8 py-4 border border-white/20 rounded-full text-sm uppercase tracking-[0.2em] font-semibold hover:bg-white/10 transition-all duration-300">
//               View Work
//             </button>
//           </div>
//         </div>
//       </div>

//       {/* MOBILE MENU */}
//       {menuOpen && (
//         <div className="fixed inset-0 bg-[#050505] z-40 flex flex-col items-center justify-center gap-10">
          
//           <Link
//             href="/work"
//             onClick={() => setMenuOpen(false)}
//             className="text-3xl uppercase tracking-[0.15em]"
//           >
//             Work
//           </Link>

//           <Link
//             href="/capabilities"
//             onClick={() => setMenuOpen(false)}
//             className="text-3xl uppercase tracking-[0.15em]"
//           >
//             Capabilities
//           </Link>

//           <Link
//             href="/ai-solutions"
//             onClick={() => setMenuOpen(false)}
//             className="text-3xl uppercase tracking-[0.15em]"
//           >
//             AI Solutions
//           </Link>

//           <Link
//             href="/insights"
//             onClick={() => setMenuOpen(false)}
//             className="text-3xl uppercase tracking-[0.15em]"
//           >
//             Insights
//           </Link>

//           <Link
//             href="/about"
//             onClick={() => setMenuOpen(false)}
//             className="text-3xl uppercase tracking-[0.15em]"
//           >
//             About
//           </Link>
//         </div>
//       )}
//     </section>
//   );
// }

// "use client";

// import React, { useState } from "react";
// import Link from "next/link";

// export default function DifferenceSection() {
//   const [menuOpen, setMenuOpen] = useState(false);

//   return (
//     <section className="relative bg-[#050505] text-white min-h-screen overflow-hidden font-['Urbanist',_sans-serif]">
      
//       {/* BACKGROUND IMAGE */}
//       <div
//         className="absolute inset-0 bg-cover bg-center opacity-25 z-0"
//         style={{
//           backgroundImage: "url('/image copy 38.png')",
//         }}
//       />

//       {/* DARK OVERLAY */}
//       <div className="absolute inset-0 bg-black/40 z-0" />

//       {/* LEFT BLUE GLOW */}
//       <div className="absolute inset-0 pointer-events-none z-0">
//         <div
//           className="absolute top-[10%] left-[-10%] w-[70%] h-[70%] opacity-40 blur-[140px]"
//           style={{
//             background:
//               "radial-gradient(circle at center, #2563EB 0%, transparent 70%)",
//           }}
//         />
//       </div>

//       {/* RIGHT RED GLOW */}
//       <div className="absolute inset-0 pointer-events-none z-0">
//         <div
//           className="absolute top-[-10%] right-[-10%] w-[90%] h-[90%] opacity-40 blur-[120px]"
//           style={{
//             background:
//               "radial-gradient(circle at center, #d01e1e 0%, transparent 70%)",
//           }}
//         />
//       </div>

//       {/* MAIN CONTENT */}
//       <div className="relative z-20 w-full max-w-[1440px] mx-auto px-6 lg:px-[110px]">
        
//         {/* HEADER */}
//         <header className="flex justify-between items-center pt-[54px] w-full">
          
//           {/* LOGO */}
//           <Link href="/">
//             <img
//               src="/image.png"
//               alt="RadicalNow Labs"
//               className="w-[180px] lg:w-[220px] h-auto object-contain"
//             />
//           </Link>

//           {/* DESKTOP NAV */}
//           <nav className="hidden lg:flex gap-10 text-[11px] uppercase tracking-[0.25em] text-white/70 font-medium">
            
//             <Link
//               href="/work"
//               className="hover:text-white transition-colors duration-300"
//             >
//               WORK
//             </Link>

//             <Link
//               href="/capabilities"
//               className="hover:text-white transition-colors duration-300"
//             >
//               CAPABILITIES
//             </Link>

//             <Link
//               href="/ai-solutions"
//               className="hover:text-white transition-colors duration-300"
//             >
//               AI SOLUTIONS
//             </Link>

//             <Link
//               href="/insights"
//               className="hover:text-white transition-colors duration-300"
//             >
//               INSIGHTS
//             </Link>

//             <Link
//               href="/about"
//               className="hover:text-white transition-colors duration-300"
//             >
//               ABOUT
//             </Link>
//           </nav>

//           {/* MOBILE MENU BUTTON */}
//           <button
//             onClick={() => setMenuOpen(!menuOpen)}
//             className="lg:hidden flex flex-col gap-1.5 z-50"
//           >
//             <span
//               className={`w-6 h-0.5 bg-white transition-all duration-300 ${
//                 menuOpen ? "rotate-45 translate-y-2" : ""
//               }`}
//             />

//             <span
//               className={`w-6 h-0.5 bg-white transition-all duration-300 ${
//                 menuOpen ? "opacity-0" : ""
//               }`}
//             />

//             <span
//               className={`w-6 h-0.5 bg-white transition-all duration-300 ${
//                 menuOpen ? "-rotate-45 -translate-y-2" : ""
//               }`}
//             />
//           </button>
//         </header>

//         {/* HERO SECTION */}
//         <div className="mt-[180px] md:mt-[240px] lg:mt-[298px] max-w-[1202px]">
          
//           <h1
//             className="text-[40px] md:text-[64px] lg:text-[80px] tracking-tight text-white"
//             style={{
//               fontWeight: 300,
//               lineHeight: "1.1",
//             }}
//           >
//             AI-first UI/UX Design Company, building{" "}
//             <span className="font-normal text-zinc-100">
//               Web, App, and SaaS
//             </span>{" "}
//             experiences that drive real business impact.
//           </h1>
//         </div>
//       </div>

//       {/* MOBILE MENU */}
//       {menuOpen && (
//         <div className="fixed inset-0 bg-[#050505] z-40 flex flex-col items-center justify-center gap-10">
          
//           <Link
//             href="/work"
//             onClick={() => setMenuOpen(false)}
//             className="text-3xl uppercase tracking-[0.15em]"
//           >
//             WORK
//           </Link>

//           <Link
//             href="/capabilities"
//             onClick={() => setMenuOpen(false)}
//             className="text-3xl uppercase tracking-[0.15em]"
//           >
//             CAPABILITIES
//           </Link>

//           <Link
//             href="/ai-solutions"
//             onClick={() => setMenuOpen(false)}
//             className="text-3xl uppercase tracking-[0.15em]"
//           >
//             AI SOLUTIONS
//           </Link>

//           <Link
//             href="/insights"
//             onClick={() => setMenuOpen(false)}
//             className="text-3xl uppercase tracking-[0.15em]"
//           >
//             INSIGHTS
//           </Link>

//           <Link
//             href="/about"
//             onClick={() => setMenuOpen(false)}
//             className="text-3xl uppercase tracking-[0.15em]"
//           >
//             ABOUT
//           </Link>
//         </div>
//       )}
//     </section>
//   );
// }


// "use client";

// import React, { useState } from "react";
// import Link from "next/link";

// export default function DifferenceSection() {
//   const [menuOpen, setMenuOpen] = useState(false);

//   const closeMenu = () => setMenuOpen(false);

//   return (
//     <section className="relative bg-[#050505] text-white min-h-screen overflow-hidden font-['Urbanist',_sans-serif]">

//       {/* BACKGROUND IMAGE */}
//       <div
//         className="absolute inset-0 bg-cover bg-center opacity-25 z-0"
//         style={{
//           backgroundImage: "url('/image copy 38.png')",
//         }}
//       />

//       {/* DARK OVERLAY */}
//       <div className="absolute inset-0 bg-black/40 z-0" />

//       {/* LEFT BLUE GLOW */}
//       <div className="absolute inset-0 pointer-events-none z-0">
//         <div
//           className="absolute top-[10%] left-[-10%] w-[70%] h-[70%] opacity-40 blur-[140px]"
//           style={{
//             background:
//               "radial-gradient(circle at center, #2563EB 0%, transparent 70%)",
//           }}
//         />
//       </div>

//       {/* RIGHT RED GLOW */}
//       <div className="absolute inset-0 pointer-events-none z-0">
//         <div
//           className="absolute top-[-10%] right-[-10%] w-[90%] h-[90%] opacity-40 blur-[120px]"
//           style={{
//             background:
//               "radial-gradient(circle at center, #d01e1e 0%, transparent 70%)",
//           }}
//         />
//       </div>

//       {/* MAIN CONTENT */}
//       <div className="relative z-20 w-full max-w-[1440px] mx-auto px-6 lg:px-[110px]">

//         {/* HEADER */}
//         <header className="flex justify-between items-center pt-[54px] w-full">

//           {/* LOGO */}
//           <Link href="/">
//             <img
//               src="/image.png"
//               alt="RadicalNow Labs"
//               className="w-[180px] lg:w-[220px] h-auto object-contain"
//             />
//           </Link>

//           {/* DESKTOP NAV */}
//           <nav className="hidden lg:flex gap-10 text-[11px] uppercase tracking-[0.25em] text-white/70 font-medium">

//             <Link
//               href="/work"
//               className="hover:text-white transition-colors duration-300"
//             >
//               WORK
//             </Link>

//             <Link
//               href="/capabilities"
//               className="hover:text-white transition-colors duration-300"
//             >
//               CAPABILITIES
//             </Link>

//             <Link
//               href="/ai-solutions"
//               className="hover:text-white transition-colors duration-300"
//             >
//               AI SOLUTIONS
//             </Link>

//             <Link
//               href="/insights"
//               className="hover:text-white transition-colors duration-300"
//             >
//               INSIGHTS
//             </Link>

//             <Link
//               href="/about"
//               className="hover:text-white transition-colors duration-300"
//             >
//               ABOUT
//             </Link>
//           </nav>

//           {/* MOBILE HAMBURGER */}
//           <button
//             onClick={() => setMenuOpen(!menuOpen)}
//             className="lg:hidden flex flex-col gap-1.5 z-[100] relative"
//             aria-label="Toggle Menu"
//           >
//             <span
//               className={`w-6 h-0.5 bg-white transition-all duration-300 ${
//                 menuOpen ? "rotate-45 translate-y-2" : ""
//               }`}
//             />

//             <span
//               className={`w-6 h-0.5 bg-white transition-all duration-300 ${
//                 menuOpen ? "opacity-0" : ""
//               }`}
//             />

//             <span
//               className={`w-6 h-0.5 bg-white transition-all duration-300 ${
//                 menuOpen ? "-rotate-45 -translate-y-2" : ""
//               }`}
//             />
//           </button>
//         </header>

//         {/* HERO SECTION */}
//         <div className="mt-[180px] md:mt-[240px] lg:mt-[298px] max-w-[1202px]">

//           <h1
//             className="text-[40px] md:text-[64px] lg:text-[80px] tracking-tight text-white"
//             style={{
//               fontWeight: 300,
//               lineHeight: "1.1",
//             }}
//           >
//             AI-first UI/UX Design Company, building{" "}
//             <span className="font-normal text-zinc-100">
//               Web, App, and SaaS
//             </span>{" "}
//             experiences that drive real business impact.
//           </h1>
//         </div>
//       </div>

//       {/* MOBILE MENU */}
//       {menuOpen && (
//         <div className="fixed inset-0 bg-[#050505] z-[90] flex flex-col items-center justify-center gap-8 px-6 text-center">

//           <Link
//             href="/work"
//             onClick={closeMenu}
//             className="text-3xl uppercase tracking-[0.15em]"
//           >
//             WORK
//           </Link>

//           <Link
//             href="/capabilities"
//             onClick={closeMenu}
//             className="text-3xl uppercase tracking-[0.15em]"
//           >
//             CAPABILITIES
//           </Link>

//           <Link
//             href="/ai-solutions"
//             onClick={closeMenu}
//             className="text-3xl uppercase tracking-[0.15em]"
//           >
//             AI SOLUTIONS
//           </Link>

//           <Link
//             href="/insights"
//             onClick={closeMenu}
//             className="text-3xl uppercase tracking-[0.15em]"
//           >
//             INSIGHTS
//           </Link>

//           <Link
//             href="/about"
//             onClick={closeMenu}
//             className="text-3xl uppercase tracking-[0.15em]"
//           >
//             ABOUT
//           </Link>

//           <Link
//             href="/terms-of-service"
//             onClick={closeMenu}
//             className="text-xl uppercase tracking-[0.15em] text-white/70"
//           >
//             TERMS OF SERVICE
//           </Link>

//           <Link
//             href="/privacy-policy"
//             onClick={closeMenu}
//             className="text-xl uppercase tracking-[0.15em] text-white/70"
//           >
//             PRIVACY POLICY
//           </Link>
//         </div>
//       )}
//     </section>
//   );
// }


"use client";

import React, { useState } from "react";
import Link from "next/link";

export default function DifferenceSection() {
  const [menuOpen, setMenuOpen] = useState(false);

  const closeMenu = () => {
    setMenuOpen(false);
  };

  return (
    <section className="relative bg-[#050505] text-white min-h-screen overflow-hidden font-['Urbanist',_sans-serif]">

      {/* BACKGROUND IMAGE */}
      <div
        className="absolute inset-0 bg-cover bg-center opacity-25"
        style={{
          backgroundImage: "url('/image copy 38.png')",
        }}
      />

      {/* DARK OVERLAY */}
      <div className="absolute inset-0 bg-black/40" />

      {/* LEFT BLUE GLOW */}
      <div className="absolute inset-0 pointer-events-none">
        <div
          className="absolute top-[10%] left-[-10%] w-[70%] h-[70%] opacity-40 blur-[140px]"
          style={{
            background:
              "radial-gradient(circle at center, #2563EB 0%, transparent 70%)",
          }}
        />
      </div>

      {/* RIGHT RED GLOW */}
      <div className="absolute inset-0 pointer-events-none">
        <div
          className="absolute top-[-10%] right-[-10%] w-[90%] h-[90%] opacity-40 blur-[120px]"
          style={{
            background:
              "radial-gradient(circle at center, #d01e1e 0%, transparent 70%)",
          }}
        />
      </div>

      {/* MAIN CONTENT */}
      <div className="relative z-20 w-full max-w-[1440px] mx-auto px-6 lg:px-[110px]">

        {/* HEADER */}
        <header className="flex justify-between items-center pt-[40px] lg:pt-[54px] w-full">

          {/* LOGO */}
          <Link href="/">
            <img
              src="/image.png"
              alt="RadicalNow Labs"
              className="w-[170px] lg:w-[220px] h-auto object-contain"
            />
          </Link>

          {/* DESKTOP NAV */}
          <nav className="hidden lg:flex gap-10 text-[11px] uppercase tracking-[0.25em] text-white/70 font-medium">

            <Link
              href="/work"
              className="hover:text-white transition-colors duration-300"
            >
              WORK
            </Link>

            <Link
              href="/capabilities"
              className="hover:text-white transition-colors duration-300"
            >
              CAPABILITIES
            </Link>

            <Link
              href="/ai-solutions"
              className="hover:text-white transition-colors duration-300"
            >
              AI SOLUTIONS
            </Link>

            <Link
              href="/insights"
              className="hover:text-white transition-colors duration-300"
            >
              INSIGHTS
            </Link>

            <Link
              href="/about"
              className="hover:text-white transition-colors duration-300"
            >
              ABOUT
            </Link>
          </nav>

          {/* HAMBURGER */}
          <button
            onClick={() => setMenuOpen(!menuOpen)}
            className="lg:hidden relative z-[9999] flex flex-col justify-center items-center gap-[5px]"
            aria-label="Toggle Menu"
          >
            <span
              className={`block w-7 h-[2px] bg-white transition-all duration-300 ${
                menuOpen ? "rotate-45 translate-y-[7px]" : ""
              }`}
            />

            <span
              className={`block w-7 h-[2px] bg-white transition-all duration-300 ${
                menuOpen ? "opacity-0" : ""
              }`}
            />

            <span
              className={`block w-7 h-[2px] bg-white transition-all duration-300 ${
                menuOpen ? "-rotate-45 -translate-y-[7px]" : ""
              }`}
            />
          </button>
        </header>

        {/* HERO */}
        <div className="mt-[140px] md:mt-[220px] lg:mt-[298px] max-w-[1202px]">

          <h1
            className="text-[44px] sm:text-[58px] md:text-[64px] lg:text-[80px] tracking-tight text-white leading-[1.05]"
            style={{
              fontWeight: 300,
            }}
          >
            AI-first UI/UX Design Company, building{" "}
            <span className="font-normal text-zinc-100">
              Web, App, and SaaS
            </span>{" "}
            experiences that drive real business impact.
          </h1>
        </div>
      </div>

      {/* MOBILE MENU */}
      <div
        className={`fixed inset-0 bg-black z-[999] flex flex-col items-center justify-center gap-8 transition-all duration-300 ${
          menuOpen
            ? "opacity-100 visible"
            : "opacity-0 invisible"
        }`}
      >

        <Link
          href="/work"
          onClick={closeMenu}
          className="text-3xl uppercase tracking-[0.15em]"
        >
          WORK
        </Link>

        <Link
          href="/capabilities"
          onClick={closeMenu}
          className="text-3xl uppercase tracking-[0.15em]"
        >
          CAPABILITIES
        </Link>

        <Link
          href="/ai-solutions"
          onClick={closeMenu}
          className="text-3xl uppercase tracking-[0.15em]"
        >
          AI SOLUTIONS
        </Link>

        <Link
          href="/insights"
          onClick={closeMenu}
          className="text-3xl uppercase tracking-[0.15em]"
        >
          INSIGHTS
        </Link>

        <Link
          href="/about"
          onClick={closeMenu}
          className="text-3xl uppercase tracking-[0.15em]"
        >
          ABOUT
        </Link>

        <Link
          href="/terms-of-service"
          onClick={closeMenu}
          className="text-lg uppercase tracking-[0.15em] text-white/70"
        >
          TERMS OF SERVICE
        </Link>

        <Link
          href="/privacy-policy"
          onClick={closeMenu}
          className="text-lg uppercase tracking-[0.15em] text-white/70"
        >
          PRIVACY POLICY
        </Link>
      </div>
    </section>
  );
}

