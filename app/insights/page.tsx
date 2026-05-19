"use client";

export default function Insights() {
  return (
    <section
      id="insights"
      className="w-full min-h-screen bg-black text-white py-28 px-6 md:px-12 lg:px-20"
    >
      <div className="max-w-[1400px] mx-auto">

        <h2 className="text-5xl md:text-7xl font-bold tracking-tight mb-10">
          Insights
        </h2>

        <p className="text-lg md:text-2xl leading-relaxed max-w-4xl opacity-90 mb-16">
          Exploring the future of design, AI, culture, and digital
          technology through ideas, experiments, and creative thinking.
        </p>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-8">

          <div className="bg-white/5 border border-white/10 rounded-[32px] p-8">
            <h3 className="text-2xl font-semibold mb-4">
              Simplicity in Modern Interfaces
            </h3>

            <p className="text-lg leading-relaxed opacity-80">
              Minimal and purposeful experiences are redefining how
              users connect with digital products.
            </p>
          </div>

          <div className="bg-white/5 border border-white/10 rounded-[32px] p-8">
            <h3 className="text-2xl font-semibold mb-4">
              Human-Centered Intelligence
            </h3>

            <p className="text-lg leading-relaxed opacity-80">
              The future of AI lies in systems that feel intuitive,
              ethical, collaborative, and deeply human.
            </p>
          </div>

          <div className="bg-white/5 border border-white/10 rounded-[32px] p-8">
            <h3 className="text-2xl font-semibold mb-4">
              Immersive Web Experiences
            </h3>

            <p className="text-lg leading-relaxed opacity-80">
              Interactive storytelling and motion-driven interfaces
              are shaping the next generation of digital products.
            </p>
          </div>

        </div>
      </div>
    </section>
  );
}