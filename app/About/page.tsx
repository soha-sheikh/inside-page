"use client";

import React from 'react';
import Link from 'next/link';

const PRODUCTS = [
  {
    id: 'prod-1',
    name: 'Core Engine SDK',
    description: 'A lightning-fast, lightweight state management tool designed for modern framework lifecycles.',
    tag: 'Developer Tool',
    status: 'Available',
  },
  {
    id: 'prod-2',
    name: 'Clarity Analytics',
    description: 'Privacy-focused user behavior analytics that load in under 10ms without tracking cookies.',
    tag: 'SaaS Platform',
    status: 'Available',
  },
  {
    id: 'prod-3',
    name: 'Pulse Automations',
    description: 'Design zero-latency custom workflows between backend services with visual mapping logic.',
    tag: 'Infrastructure',
    status: 'Beta',
  },
];

export default function AboutPage() {
  return (
    <div style={{ 
      minHeight: '100vh', 
      backgroundColor: '#0a0a0a', 
      color: '#ededed', 
      fontFamily: 'system-ui, -apple-system, sans-serif',
      padding: '60px 20px',
      lineHeight: '1.6'
    }}>
      <div style={{ maxWidth: '800px', margin: '0 auto' }}>
        
        {/* Header Section */}
        <header style={{ textAlign: 'center', marginBottom: '50px' }}>
          <h1 style={{ fontSize: '2.8rem', color: '#fff', fontWeight: '800', letterSpacing: '-0.025em', marginBottom: '12px' }}>
            Our Story & Mission
          </h1>
          <p style={{ fontSize: '1.25rem', color: '#a0a0a0', maxWidth: '600px', margin: '0 auto' }}>
            We design and build intentional digital tools that replace complexity with absolute clarity.
          </p>
        </header>

        <hr style={{ border: '0', borderTop: '1px solid #222', margin: '40px 0' }} />

        {/* Who We Are Section */}
        <section style={{ marginBottom: '50px' }}>
          <h2 style={{ fontSize: '1.8rem', color: '#fff', fontWeight: '700', marginBottom: '16px' }}>Who We Are</h2>
          <p style={{ fontSize: '1.05rem', color: '#a0a0a0', marginBottom: '16px' }}>
            We are a tight-knit team of developers, designers, and creative problem solvers working remotely across the globe. Frustrated by bloated software, endless distraction, and counter-intuitive digital ecosystems, we set out to build something better.
          </p>
        </section>

        {/* Our Mission Section */}
        <section style={{ marginBottom: '50px' }}>
          <h2 style={{ fontSize: '1.8rem', color: '#fff', fontWeight: '700', marginBottom: '16px' }}>Our Mission</h2>
          <blockquote style={{ margin: '0', padding: '20px', backgroundColor: '#001a3a', borderLeft: '4px solid #0070f3', borderRadius: '0 8px 8px 0', fontStyle: 'italic', color: '#6baaff', fontSize: '1.1rem' }}>
            "To eliminate digital friction and build intuitive, lightning-fast tools that empower teams and individuals to focus entirely on their best work."
          </blockquote>
        </section>

        {/* Core Values Section */}
        <section style={{ marginBottom: '60px' }}>
          <h2 style={{ fontSize: '1.8rem', color: '#fff', fontWeight: '700', marginBottom: '24px' }}>What We Stand For</h2>
          
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(220px, 1fr))', gap: '24px' }}>
            <div style={{ padding: '24px', background: '#141414', borderRadius: '12px', border: '1px solid #222' }}>
              <div style={{ fontSize: '1.5rem', marginBottom: '12px' }}>⚡</div>
              <h3 style={{ margin: '0 0 8px 0', color: '#fff', fontSize: '1.2rem', fontWeight: '600' }}>Performance First</h3>
              <p style={{ margin: 0, fontSize: '0.95rem', color: '#a0a0a0' }}>We obsess over speed, lightweight bundles, and clean architecture so your experience is instantaneous.</p>
            </div>
            
            <div style={{ padding: '24px', background: '#141414', borderRadius: '12px', border: '1px solid #222' }}>
              <div style={{ fontSize: '1.5rem', marginBottom: '12px' }}>🎯</div>
              <h3 style={{ margin: '0 0 8px 0', color: '#fff', fontSize: '1.2rem', fontWeight: '600' }}>Intentional Design</h3>
              <p style={{ margin: 0, fontSize: '0.95rem', color: '#a0a0a0' }}>No dark patterns, no unnecessary clicks. Every feature we build serves a clear, practical purpose.</p>
            </div>
            
            <div style={{ padding: '24px', background: '#141414', borderRadius: '12px', border: '1px solid #222' }}>
              <div style={{ fontSize: '1.5rem', marginBottom: '12px' }}>🤝</div>
              <h3 style={{ margin: '0 0 8px 0', color: '#fff', fontSize: '1.2rem', fontWeight: '600' }}>Radical Trust</h3>
              <p style={{ margin: 0, fontSize: '0.95rem', color: '#a0a0a0' }}>We respect your privacy, your data, and your intelligence. We keep our infrastructure fully transparent.</p>
            </div>
          </div>
        </section>

        <hr style={{ border: '0', borderTop: '1px solid #222', margin: '40px 0' }} />

        {/* Explore Products Section */}
        <section id="products" style={{ marginBottom: '60px', scrollMarginTop: '40px' }}>
          <h2 style={{ fontSize: '1.8rem', color: '#fff', fontWeight: '700', marginBottom: '8px' }}>Explore Our Products</h2>
          <p style={{ color: '#a0a0a0', marginBottom: '24px' }}>Purpose-built utility toolkits designed to work seamlessly together.</p>
          
          <div style={{ display: 'flex', flexDirection: 'column', gap: '20px' }}>
            {PRODUCTS.map((product) => (
              <div key={product.id} style={{ padding: '24px', border: '1px solid #222', borderRadius: '12px', display: 'flex', flexDirection: 'column', gap: '12px', backgroundColor: '#141414' }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: '10px' }}>
                  <h3 style={{ margin: 0, fontSize: '1.3rem', fontWeight: '700', color: '#fff' }}>{product.name}</h3>
                  
                  <div style={{ display: 'flex', gap: '8px' }}>
                    <span style={{ fontSize: '0.75rem', fontWeight: '600', padding: '4px 10px', borderRadius: '20px', background: '#262626', color: '#a0a0a0' }}>
                      {product.tag}
                    </span>
                    <span style={{ 
                      fontSize: '0.75rem', 
                      fontWeight: '600', 
                      padding: '4px 10px', 
                      borderRadius: '20px', 
                      background: product.status === 'Beta' ? '#332b00' : '#0c2411', 
                      color: product.status === 'Beta' ? '#ffdd33' : '#4ade80' 
                    }}>
                      {product.status}
                    </span>
                  </div>
                </div>
                
                <p style={{ margin: 0, color: '#a0a0a0', fontSize: '1rem' }}>{product.description}</p>
              </div>
            ))}
          </div>
        </section>

        <hr style={{ border: '0', borderTop: '1px solid #222', margin: '40px 0' }} />

        {/* Call to Action Footer */}
        <footer style={{ textAlign: 'center', marginTop: '40px', display: 'flex', gap: '15px', justifyContent: 'center' }}>
          <Link href="/" style={{ padding: '12px 28px', background: '#fff', color: '#000', textDecoration: 'none', borderRadius: '8px', fontWeight: '600' }}>
            Back to Home
          </Link>
          <Link href="/about" style={{ padding: '12px 28px', background: '#222', color: '#fff', textDecoration: 'none', borderRadius: '8px', fontWeight: '600', border: '1px solid #333' }}>
            About Page
          </Link>
        </footer>

      </div>
    </div>
  );
}