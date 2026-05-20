"use client";

import React from "react";
import Link from "next/link";

const PRODUCTS = [
  {
    id: "prod-1",
    name: "Core Engine SDK",
    description:
      "A lightning-fast, lightweight state management tool designed for modern framework lifecycles.",
    tag: "Developer Tool",
    status: "Available",
  },
  {
    id: "prod-2",
    name: "Clarity Analytics",
    description:
      "Privacy-focused user behavior analytics that load in under 10ms without tracking cookies.",
    tag: "SaaS Platform",
    status: "Available",
  },
  {
    id: "prod-3",
    name: "Pulse Automations",
    description:
      "Design zero-latency custom workflows between backend services with visual mapping logic.",
    tag: "Infrastructure",
    status: "Beta",
  },
];

export default function AboutPage() {
  return (
    <div
      style={{
        minHeight: "100vh",
        backgroundColor: "#0a0a0a",
        color: "#ededed",
        fontFamily: "system-ui, -apple-system, sans-serif",
        padding: "60px 20px",
        lineHeight: "1.6",
      }}
    >
      <div style={{ maxWidth: "800px", margin: "0 auto" }}>
        
        {/* HEADER */}
        <header
          style={{
            display: "flex",
            justifyContent: "space-between",
            alignItems: "center",
            marginBottom: "60px",
            flexWrap: "wrap",
            gap: "20px",
          }}
        >
          {/* LOGO */}
          <Link href="/" style={{ textDecoration: "none" }}>
            <h1
              style={{
                margin: 0,
                fontSize: "1.8rem",
                fontWeight: "800",
                color: "#ffffff",
              }}
            >
              RadicalNow
            </h1>
          </Link>

          {/* NAVIGATION */}
          <nav
            style={{
              display: "flex",
              gap: "24px",
              flexWrap: "wrap",
            }}
          >
            <Link
              href="/work"
              style={{
                color: "#a0a0a0",
                textDecoration: "none",
              }}
            >
              WORK
            </Link>

            <Link
              href="/capabilities"
              style={{
                color: "#a0a0a0",
                textDecoration: "none",
              }}
            >
              CAPABILITIES
            </Link>

            <Link
              href="/ai-solutions"
              style={{
                color: "#a0a0a0",
                textDecoration: "none",
              }}
            >
              AI SOLUTIONS
            </Link>

            <Link
              href="/insights"
              style={{
                color: "#a0a0a0",
                textDecoration: "none",
              }}
            >
              INSIGHTS
            </Link>

            {/* ABOUT FIXED */}
            <Link
              href="/About"
              style={{
                color: "#ffffff",
                textDecoration: "none",
                fontWeight: "600",
              }}
            >
              ABOUT
            </Link>
          </nav>
        </header>

        {/* HERO */}
        <section style={{ marginBottom: "70px" }}>
          <h2
            style={{
              fontSize: "3rem",
              color: "#fff",
              fontWeight: "800",
              lineHeight: "1.1",
              marginBottom: "20px",
            }}
          >
            Our Story & Mission
          </h2>

          <p
            style={{
              fontSize: "1.2rem",
              color: "#a0a0a0",
              maxWidth: "700px",
            }}
          >
            We design and build intentional digital tools that replace
            complexity with clarity, speed, and meaningful experiences.
          </p>
        </section>

        <hr
          style={{
            border: "0",
            borderTop: "1px solid #222",
            margin: "40px 0",
          }}
        />

        {/* WHO WE ARE */}
        <section style={{ marginBottom: "60px" }}>
          <h3
            style={{
              fontSize: "1.8rem",
              color: "#fff",
              fontWeight: "700",
              marginBottom: "16px",
            }}
          >
            Who We Are
          </h3>

          <p
            style={{
              fontSize: "1.05rem",
              color: "#a0a0a0",
            }}
          >
            We are a team of developers, designers, and product thinkers
            focused on building high-performance digital experiences.
          </p>
        </section>

        {/* MISSION */}
        <section style={{ marginBottom: "60px" }}>
          <h3
            style={{
              fontSize: "1.8rem",
              color: "#fff",
              fontWeight: "700",
              marginBottom: "20px",
            }}
          >
            Our Mission
          </h3>

          <blockquote
            style={{
              margin: 0,
              padding: "24px",
              backgroundColor: "#111827",
              borderLeft: "4px solid #2563EB",
              borderRadius: "0 10px 10px 0",
              color: "#93c5fd",
              fontSize: "1.1rem",
              fontStyle: "italic",
            }}
          >
            "To eliminate digital friction and build intuitive, lightning-fast
            tools that help teams focus on meaningful work."
          </blockquote>
        </section>

        {/* VALUES */}
        <section style={{ marginBottom: "70px" }}>
          <h3
            style={{
              fontSize: "1.8rem",
              color: "#fff",
              fontWeight: "700",
              marginBottom: "24px",
            }}
          >
            What We Stand For
          </h3>

          <div
            style={{
              display: "grid",
              gridTemplateColumns: "repeat(auto-fit, minmax(220px, 1fr))",
              gap: "24px",
            }}
          >
            <div
              style={{
                padding: "24px",
                background: "#141414",
                borderRadius: "12px",
                border: "1px solid #222",
              }}
            >
              <div style={{ fontSize: "1.5rem", marginBottom: "12px" }}>
                ⚡
              </div>

              <h4
                style={{
                  margin: "0 0 8px 0",
                  color: "#fff",
                }}
              >
                Performance First
              </h4>

              <p style={{ margin: 0, color: "#a0a0a0" }}>
                Fast experiences, optimized systems, and lightweight products.
              </p>
            </div>

            <div
              style={{
                padding: "24px",
                background: "#141414",
                borderRadius: "12px",
                border: "1px solid #222",
              }}
            >
              <div style={{ fontSize: "1.5rem", marginBottom: "12px" }}>
                🎯
              </div>

              <h4
                style={{
                  margin: "0 0 8px 0",
                  color: "#fff",
                }}
              >
                Intentional Design
              </h4>

              <p style={{ margin: 0, color: "#a0a0a0" }}>
                Every interaction exists for a reason and delivers value.
              </p>
            </div>

            <div
              style={{
                padding: "24px",
                background: "#141414",
                borderRadius: "12px",
                border: "1px solid #222",
              }}
            >
              <div style={{ fontSize: "1.5rem", marginBottom: "12px" }}>
                🤝
              </div>

              <h4
                style={{
                  margin: "0 0 8px 0",
                  color: "#fff",
                }}
              >
                Radical Trust
              </h4>

              <p style={{ margin: 0, color: "#a0a0a0" }}>
                Transparent systems and honest work.
              </p>
            </div>
          </div>
        </section>

        {/* PRODUCTS */}
        <section style={{ marginBottom: "70px" }}>
          <h3
            style={{
              fontSize: "1.8rem",
              color: "#fff",
              fontWeight: "700",
              marginBottom: "12px",
            }}
          >
            Explore Our Products
          </h3>

          <div
            style={{
              display: "flex",
              flexDirection: "column",
              gap: "20px",
            }}
          >
            {PRODUCTS.map((product) => (
              <div
                key={product.id}
                style={{
                  padding: "24px",
                  border: "1px solid #222",
                  borderRadius: "12px",
                  backgroundColor: "#141414",
                }}
              >
                <div
                  style={{
                    display: "flex",
                    justifyContent: "space-between",
                    alignItems: "center",
                    flexWrap: "wrap",
                    gap: "10px",
                    marginBottom: "14px",
                  }}
                >
                  <h4
                    style={{
                      margin: 0,
                      fontSize: "1.2rem",
                      color: "#fff",
                    }}
                  >
                    {product.name}
                  </h4>

                  <div style={{ display: "flex", gap: "8px" }}>
                    <span
                      style={{
                        fontSize: "0.75rem",
                        padding: "4px 10px",
                        borderRadius: "999px",
                        background: "#262626",
                        color: "#a0a0a0",
                      }}
                    >
                      {product.tag}
                    </span>

                    <span
                      style={{
                        fontSize: "0.75rem",
                        padding: "4px 10px",
                        borderRadius: "999px",
                        background:
                          product.status === "Beta"
                            ? "#332b00"
                            : "#0c2411",
                        color:
                          product.status === "Beta"
                            ? "#ffdd33"
                            : "#4ade80",
                      }}
                    >
                      {product.status}
                    </span>
                  </div>
                </div>

                <p style={{ margin: 0, color: "#a0a0a0" }}>
                  {product.description}
                </p>
              </div>
            ))}
          </div>
        </section>

        {/* FOOTER */}
        <footer
          style={{
            textAlign: "center",
            marginTop: "50px",
          }}
        >
          <Link
            href="/"
            style={{
              padding: "12px 28px",
              background: "#fff",
              color: "#000",
              textDecoration: "none",
              borderRadius: "8px",
              fontWeight: "600",
              display: "inline-block",
            }}
          >
            Back to Home
          </Link>
        </footer>
      </div>
    </div>
  );
}