"use client";

export default function AISolutions() {
  return (
    <section
      id="ai-solutions"
      className="w-full min-h-screen bg-white text-black py-28 px-6 md:px-12 lg:px-20"
    >
      <div className="max-w-[1400px] mx-auto">

        <h2 className="text-5xl md:text-7xl font-bold tracking-tight mb-10">
          AI Solutions
        </h2>

        <p className="text-lg md:text-2xl leading-relaxed max-w-4xl opacity-90 mb-16">
          Intelligent systems and AI-powered experiences designed
          to automate workflows, enhance decision-making, and create
          smarter digital interactions.
        </p>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-8">

          <div className="border border-black/10 rounded-[32px] p-8">
            <h3 className="text-2xl font-semibold mb-4">
              AI Automation
            </h3>

            <p className="text-lg leading-relaxed opacity-80">
              Streamlining repetitive processes with intelligent
              automation systems that improve efficiency and scale.
            </p>
          </div>

          <div className="border border-black/10 rounded-[32px] p-8">
            <h3 className="text-2xl font-semibold mb-4">
              Conversational AI
            </h3>

            <p className="text-lg leading-relaxed opacity-80">
              Creating human-centered AI interactions, assistants,
              and support systems with natural communication flows.
            </p>
          </div>

          <div className="border border-black/10 rounded-[32px] p-8">
            <h3 className="text-2xl font-semibold mb-4">
              Predictive Intelligence
            </h3>

            <p className="text-lg leading-relaxed opacity-80">
              Leveraging data-driven insights and machine learning
              models to improve decisions and uncover opportunities.
            </p>
          </div>

        </div>
      </div>
    </section>
  );
}