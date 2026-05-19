"use client";

export default function Capabilities() {
  return (
    <section
      id="capabilities"
      className="w-full min-h-screen bg-black text-white py-28 px-6 md:px-12 lg:px-20"
    >
      <div className="max-w-[1400px] mx-auto">

        <h2 className="text-5xl md:text-7xl font-bold tracking-tight mb-10">
          Capabilities
        </h2>

        <p className="text-lg md:text-2xl leading-relaxed max-w-4xl opacity-90 mb-16">
          A multidisciplinary creative and technology studio delivering
          seamless solutions across branding, product design, development,
          and innovation.
        </p>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-y-8 gap-x-16 text-2xl">
          <p>Brand Strategy & Identity</p>
          <p>UI/UX Design Systems</p>
          <p>Creative Direction</p>
          <p>Web Design & Development</p>
          <p>Motion & Interactive Design</p>
          <p>Digital Product Experiences</p>
          <p>Frontend Engineering</p>
          <p>Visual Storytelling</p>
        </div>

      </div>
    </section>
  );
}