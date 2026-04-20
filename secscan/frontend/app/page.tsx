import { URLForm } from "@/components/url-form";

export default function HomePage() {
  return (
    <main className="min-h-screen px-4 py-10 sm:px-6 lg:px-10">
      <div className="mx-auto grid max-w-7xl gap-8 lg:grid-cols-[1.1fr_0.9fr]">
        <section className="panel bg-hero-glow p-8 sm:p-12">
          <p className="badge bg-white/80 text-ember">Production-ready web assessment</p>
          <h1 className="mt-6 max-w-3xl text-5xl font-bold tracking-tight text-ink sm:text-6xl">
            Scan a public URL with seven security modules in parallel.
          </h1>
          <p className="mt-6 max-w-2xl text-lg leading-8 text-ink/75">
            SecScan performs SSRF-safe target validation, live progress streaming, module scoring,
            vulnerability reporting, and PDF export from a single workflow.
          </p>
          <div className="mt-10">
            <URLForm />
          </div>
        </section>

        <section className="space-y-6">
          <div className="panel-dark p-8">
            <p className="badge bg-white/10 text-cloud">What runs</p>
            <ul className="mt-6 grid gap-3 text-sm text-white/80">
              <li>Ports scanner with goroutines and exposure analysis</li>
              <li>Security header inspection and hardening checks</li>
              <li>TLS version and certificate validation</li>
              <li>Directory fuzzing for sensitive paths</li>
              <li>Basic reflected XSS detection heuristics</li>
              <li>Behavioral and error-based SQLi detection</li>
              <li>Technology fingerprinting with CVE lookup</li>
            </ul>
          </div>

          <div className="panel p-8">
            <p className="text-sm uppercase tracking-[0.2em] text-pine/80">Scoring</p>
            <div className="mt-4 grid gap-4 sm:grid-cols-3">
              {[
                { label: "A-B", text: "strong hardening posture" },
                { label: "C-D", text: "action needed in several layers" },
                { label: "E-F", text: "high-risk exposure surface" }
              ].map((item) => (
                <div key={item.label} className="rounded-2xl border border-ink/10 bg-white/60 p-4">
                  <p className="text-2xl font-bold text-ink">{item.label}</p>
                  <p className="mt-1 text-sm text-ink/65">{item.text}</p>
                </div>
              ))}
            </div>
          </div>
        </section>
      </div>
    </main>
  );
}
