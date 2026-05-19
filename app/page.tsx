"use client";

import TheDifferenceWeBring from "@/components/DifferenceSection";
import PassionToPurpose from "@/components/PassionToPurpose";
import Sucess from "@/components/Sucess";
import SectionMetrics from "@/components/SectionMetrics";
import Section5 from "@/components/Section5";
import Innovation from "@/components/Innovation"; 
import Customers from "@/components/Customers"; 
import Faqs from "@/components/Faqs"; 
import Brand from "@/components/Brand";
import Enquiry from "@/components/Enquiry";
import LastPage from "@/components/LastPage"; // Added missing import

export default function Home() {
  return (
    <main className="min-h-screen bg-white overflow-hidden flex flex-col w-full">
      {/* Section 1: The Difference We Bring (Figma Three Empty Cards Section) */}
      <TheDifferenceWeBring />
      
      {/* Section 2: Passion to Purpose */}
      <PassionToPurpose />
      
      {/* Section 3: Success Overview */}
      <Sucess />
      
      {/* Section 4: Success Metrics & Hero Banner */}
      <SectionMetrics /> 

      {/* Section 5: Core Metrics Breakdown Layout */}
      <Section5 />

      {/* Section 6: Innovation Component */}
      <Innovation />

      {/* Section 7: Customers Component / Trust Block */}
      <Customers />

      {/* Section 8: FAQ Accordion Component */}
      <Faqs />

      {/* Section 9: Brand/Insights Section */}
      <Brand />

      {/* Section 10: Enquiry/Audit Form Section */}
      <Enquiry /> 

      {/* Section 11: Last Page/Footer Section */}
      <LastPage />
    </main>
  );
}

