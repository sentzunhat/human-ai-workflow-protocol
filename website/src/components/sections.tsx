import { useEffect, useLayoutEffect, useRef, useState, type ReactNode } from "react";
import {
  benchmarkMetrics,
  resolveDownload,
  faqs,
  githubUrl,
  loadLatestRelease,
  platformDownloads,
  problemItems,
  protocolFields,
  providers,
  workflowSteps,
  type LatestRelease,
} from "../lib/content/site";
import { ReleaseVersion } from "./shared";

export function Problem() {
  return (
    <section id="problem" className="border-b border-[var(--hawp-line)] py-24 sm:py-28">
      <div className="mx-auto grid max-w-[1280px] gap-14 px-5 sm:px-8 lg:grid-cols-[.92fr_1.08fr] lg:px-10">
        <div>
          <ChapterEyebrow number="01">The failure mode</ChapterEyebrow>
          <h2 className="mt-5 max-w-xl text-4xl font-bold leading-[1.08] tracking-[-0.035em] text-[var(--hawp-ink)] sm:text-5xl">
            AI work often loses shape between the idea and execution.
          </h2>
          <p className="mt-6 max-w-xl text-lg leading-8 text-[var(--hawp-muted)]">
            The expensive part is not always generation. It is re-explaining
            intent, rediscovering constraints, recovering decisions, and
            correcting drift across sessions and tools.
          </p>
        </div>
        <div className="divide-y divide-[var(--hawp-line)] overflow-hidden rounded-2xl border border-[var(--hawp-line)] bg-[var(--hawp-raised)]">
          {problemItems.map((item) => (
            <article
              key={item[0]}
              className="grid grid-cols-[46px_1fr] gap-4 p-6 sm:p-7"
            >
              <span className="font-mono text-sm text-[var(--hawp-clay)]">
                {item[0]}
              </span>
              <div>
                <h3 className="text-xl font-semibold text-[var(--hawp-ink)]">
                  {item[1]}
                </h3>
                <p className="mt-2 text-sm leading-6 text-[var(--hawp-muted-2)]">
                  {item[2]}
                </p>
              </div>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}
export function Eyebrow({ children }: { children: ReactNode }) {
  return (
    <p className="text-xs font-bold tracking-[0.08em] text-[var(--hawp-clay)] uppercase">
      {children}
    </p>
  );
}

function ChapterEyebrow({
  number,
  children,
}: {
  number: string;
  children: ReactNode;
}) {
  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
      <span className="font-mono text-[10px] font-bold tracking-[0.08em] text-[var(--hawp-red)]">
        {number} / 07
      </span>
      <Eyebrow>{children}</Eyebrow>
    </div>
  );
}

export function Protocol() {
  return (
    <section
      id="protocol"
      className="border-b border-[var(--hawp-line)] bg-[var(--hawp-alt)] py-24 sm:py-28"
    >
      <div className="mx-auto max-w-[1280px] px-5 sm:px-8 lg:px-10">
        <ChapterEyebrow number="02">The protocol</ChapterEyebrow>
        <h2 className="mt-5 max-w-3xl text-4xl font-bold tracking-[-0.035em] text-[var(--hawp-ink)] sm:text-5xl">
          Five fields. One portable shape for the work.
        </h2>
        <p className="mt-5 max-w-3xl text-lg leading-8 text-[var(--hawp-muted)]">
          HAWP keeps the protocol intentionally small. The artifact remains
          readable by humans, useful to agents, and portable across tools.
        </p>
        <aside
          aria-labelledby="behind-the-name-title"
          className="mt-10 grid gap-5 border-y border-[var(--hawp-line)] py-7 sm:grid-cols-[.85fr_1.15fr] sm:items-start sm:gap-10 sm:py-8"
        >
          <div className="border-l-2 border-[var(--hawp-red)] pl-5 sm:pl-6">
            <Eyebrow>Behind the name</Eyebrow>
            <h3
              id="behind-the-name-title"
              className="mt-3 max-w-[18ch] text-2xl font-semibold tracking-[-0.03em] text-[var(--hawp-ink)] sm:text-3xl"
            >
              Human-AI Workflow Protocol
            </h3>
          </div>
          <p className="max-w-2xl text-base leading-7 text-[var(--hawp-muted)]">
            “Human-AI” names the collaboration; “Workflow Protocol” names the
            shared shape of the work. HAWP keeps the request, context, mission,
            constraints, and expected output with the project, so intent can
            carry into the next agent or session.
          </p>
        </aside>
        <div className="mt-12 grid gap-3 md:grid-cols-2 lg:grid-cols-5">
          {protocolFields.map((f) => (
            <article
              key={f[0]}
              className="min-h-56 rounded-2xl border border-[var(--hawp-line)] bg-[var(--hawp-raised)] p-6"
            >
              <span className="font-mono text-xs text-[var(--hawp-clay)]">
                {f[0]}
              </span>
              <h3 className="mt-8 text-xl font-semibold text-[var(--hawp-ink)]">
                {f[1]}
              </h3>
              <p className="mt-3 text-sm leading-6 text-[var(--hawp-muted-2)]">
                {f[2]}
              </p>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}
export function Agents({
  version,
}: {
  version: string | null;
}) {
  return (
    <section
      id="agents"
      className="border-b border-[var(--hawp-line)] py-24 sm:py-28"
    >
      <div className="mx-auto grid max-w-[1280px] items-center gap-14 px-5 sm:px-8 lg:grid-cols-2 lg:px-10">
        <div className="overflow-hidden rounded-2xl border border-[var(--hawp-line)] bg-[var(--hawp-alt)] shadow-2xl shadow-black/20">
          <div className="flex gap-2 border-b border-[var(--hawp-line)] px-5 py-4">
            {[0, 1, 2].map((n) => (
              <i
                key={n}
                className="size-2.5 rounded-full bg-[var(--hawp-red)]"
              />
            ))}
          </div>
          <div className="p-6 font-mono text-sm leading-7 text-[var(--hawp-muted)] sm:p-8">
            <div>
              <span className="text-[var(--hawp-clay)]">$</span> hawp work new
            </div>
            <div className="text-[var(--hawp-clay)]">
              ✓ work item scaffolded
            </div>
            {[
              "input       → captured",
              "context     → bounded",
              "mission     → explicit",
              "constraints → preserved",
              "output      → verifiable",
            ].map((line) => (
              <div key={line} className="text-[var(--hawp-muted-2)]">
                &nbsp;&nbsp;{line}
              </div>
            ))}
            <div className="mt-5">
              <span className="text-[var(--hawp-clay)]">$</span> hawp mcp
            </div>
            <div className="text-[var(--hawp-clay)]">
              ✓ hawp_work_intake · compound shaping
            </div>
            <div className="text-[var(--hawp-clay)]">
              ✓ hawp_work_doc · canonical work paths
            </div>
          </div>
        </div>
        <div>
          <ChapterEyebrow number="03">Tool-independent by design</ChapterEyebrow>
          <h2 className="mt-5 text-4xl font-bold tracking-[-0.035em] text-[var(--hawp-ink)] sm:text-5xl">
            The work survives the agent.
          </h2>
          <p className="mt-5 text-lg leading-8 text-[var(--hawp-muted)]">
            HAWP uses Markdown artifacts and exposes search and workflows
            through MCP, so the same project shape can move across coding agents
            without getting trapped in one vendor&apos;s memory or chat history.
          </p>
          <p className="mt-4 text-sm leading-6 text-[var(--hawp-muted-2)]">
            {version ? <>In <ReleaseVersion version={version} />, compound</> : "Compound"}
            {" "}intake can retrieve relevant context, reshape the request through a
            local LLM, and return structured mission, constraints, output
            specification, and done signal states without creating a work item
            automatically.
          </p>
          <div className="mt-7 flex flex-wrap gap-2">
            {providers.map((provider) => (
              <span
                key={provider}
                className="rounded-full border border-[var(--hawp-line-strong)] bg-[var(--hawp-raised)] px-3 py-1.5 text-xs text-[var(--hawp-muted)]"
              >
                {provider}
              </span>
            ))}
          </div>
        </div>
      </div>
    </section>
  );
}
export function Benchmarks({
  version,
}: {
  version: string | null;
}) {
  return (
    <section
      id="benchmarks"
      className="border-b border-[var(--hawp-line)] bg-[var(--hawp-alt)] py-24 sm:py-28"
    >
      <div className="mx-auto max-w-[1280px] px-5 sm:px-8 lg:px-10">
        <ChapterEyebrow number="04">
          {version && <><ReleaseVersion version={version} />{" "}</>}
          Repository evidence
        </ChapterEyebrow>
        <h2 className="mt-5 text-4xl font-bold tracking-[-0.035em] text-[var(--hawp-ink)] sm:text-5xl">
          Less context. Faster retrieval. Explicit uncertainty.
        </h2>
        <p className="mt-5 max-w-3xl text-lg leading-8 text-[var(--hawp-muted)]">
          Current repository evidence covers search retrieval, context shaping,
          and structured intake shaping. These are HAWP-local measurements
          intended to make workflow claims inspectable.
        </p>
        <div className="mt-12 grid gap-3 md:grid-cols-3">
          {benchmarkMetrics.map((metric) => (
            <article
              key={metric[0]}
              className="rounded-2xl border border-[var(--hawp-line)] bg-[var(--hawp-raised)] p-7"
            >
              <strong className="block text-4xl font-bold tracking-[-0.04em] text-[var(--hawp-peach)]">
                {metric[0]}
              </strong>
              <span className="mt-4 block text-sm leading-6 text-[var(--hawp-muted-2)]">
                {metric[1]}
              </span>
            </article>
          ))}
        </div>
        <p className="mt-5 text-xs text-[var(--hawp-muted-2)]">
          Benchmarks are project-local measurements, not universal model
          performance claims.
        </p>
        <div className="mt-3 flex flex-wrap gap-x-4 gap-y-2 text-xs text-[var(--hawp-muted-2)]">
          <span>Source records:</span>
          <a
            className="underline decoration-[var(--hawp-line-strong)] underline-offset-4 hover:text-[var(--hawp-ink)]"
            href={`${githubUrl}/blob/main/librarian/CHANGELOG.md`}
          >
            search benchmark (v0.0.7)
          </a>
          <a
            className="underline decoration-[var(--hawp-line-strong)] underline-offset-4 hover:text-[var(--hawp-ink)]"
            href={`${githubUrl}/blob/main/benchmark/runs/2026-09-11-search-token-savings.md`}
          >
            context-shaping run (2026-09-11)
          </a>
          <a
            className="underline decoration-[var(--hawp-line-strong)] underline-offset-4 hover:text-[var(--hawp-ink)]"
            href={`${githubUrl}/blob/main/benchmark/runs/2026-09-12-downstream-token-savings-ollama.md`}
          >
            downstream run (2026-09-12)
          </a>
        </div>
      </div>
    </section>
  );
}
export function Workflow() {
  return (
    <section id="workflow" className="border-b border-[var(--hawp-line)] py-24 sm:py-28">
      <div className="mx-auto max-w-[1280px] px-5 sm:px-8 lg:px-10">
        <ChapterEyebrow number="05">How it fits</ChapterEyebrow>
        <h2 className="mt-5 text-4xl font-bold tracking-[-0.035em] text-[var(--hawp-ink)] sm:text-5xl">
          Shape, execute, and hand off.
        </h2>
        <div className="mt-12 grid gap-8 md:grid-cols-3">
          {workflowSteps.map((step) => (
            <article
              key={step[0]}
              className="border-l border-[var(--hawp-line-strong)] pl-5"
            >
              <span className="font-mono text-xs text-[var(--hawp-clay)]">
                {step[0]}
              </span>
              <h3 className="mt-5 text-xl font-semibold text-[var(--hawp-ink)]">
                {step[1]}
              </h3>
              <p className="mt-3 text-sm leading-6 text-[var(--hawp-muted-2)]">
                {step[2]}
              </p>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}
export function Downloads() {
  const [release, setRelease] = useState<LatestRelease | null>(null);
  const [loading, setLoading] = useState(true);
  useEffect(() => {
    loadLatestRelease()
      .then(setRelease)
      .finally(() => setLoading(false));
  }, []);
  const version = release?.tag_name.replace(/^v/, "") || null;
  return (
    <section
      id="downloads"
      className="border-b border-[var(--hawp-line)] bg-[var(--hawp-alt)] py-24 sm:py-28"
    >
      <div className="mx-auto max-w-[1280px] px-5 sm:px-8 lg:px-10">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
          <div>
            <ChapterEyebrow number="06">Latest release</ChapterEyebrow>
            <h2 className="mt-5 text-4xl font-bold tracking-[-0.035em] text-[var(--hawp-ink)] sm:text-5xl">
              Get HAWP for your platform.
            </h2>
            <p className="mt-5 max-w-2xl text-lg leading-8 text-[var(--hawp-muted)]">
              Download the HAWP CLI from the latest GitHub release. The version
              and asset links update from the release feed when a new build is
              published.
            </p>
          </div>
          <a
            className="shrink-0 text-sm font-semibold text-[var(--hawp-clay)] underline decoration-[var(--hawp-line-strong)] underline-offset-4 hover:text-[var(--hawp-ink)]"
            href={release?.html_url ?? `${githubUrl}/releases`}
          >
            View release notes ↗
          </a>
        </div>
        <p className="sr-only" aria-live="polite">
          {loading
            ? "Checking GitHub for the latest HAWP release."
            : version ? `Showing HAWP version ${version}.` : "Check GitHub for current release information."}
        </p>
        <div className="mt-10 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {platformDownloads.map((platform) => {
            const download = resolveDownload(release, platform.asset);
            return (
            <a
              key={platform.asset}
              className="flex items-center justify-between rounded-2xl border border-[var(--hawp-line)] bg-[var(--hawp-raised)] p-5 transition hover:border-[var(--hawp-red)] hover:bg-[var(--hawp-panel)]"
              href={download.href}
            >
              <span className="flex items-center gap-3">
                <span
                  className="grid size-9 place-items-center rounded-xl border border-[var(--hawp-line-strong)] bg-[var(--hawp-panel-soft)] text-sm text-[var(--hawp-clay)]"
                  aria-hidden="true"
                >
                  {platform.icon}
                </span>
                <span>
                  <strong className="block text-sm text-[var(--hawp-ink)]">
                    {platform.label}
                  </strong>
                  <span className="mt-1 block text-xs text-[var(--hawp-muted-2)]">
                    {download.direct && version ? <ReleaseVersion version={version} /> : "View releases on GitHub"}
                  </span>
                </span>
              </span>
              <span
                className="text-lg text-[var(--hawp-clay)]"
                aria-hidden="true"
              >
                {download.direct ? "↓" : "↗"}
              </span>
            </a>
            );
          })}
        </div>
      </div>
    </section>
  );
}
export function Faq() {
  return (
    <section
      id="faq"
      className="border-b border-[var(--hawp-line)] bg-[var(--hawp-alt)] py-24 sm:py-28"
    >
      <div className="mx-auto max-w-4xl px-5 sm:px-8">
        <ChapterEyebrow number="07">FAQ</ChapterEyebrow>
        <h2 className="mt-5 text-4xl font-bold tracking-[-0.035em] text-[var(--hawp-ink)] sm:text-5xl">
          Small protocol, deliberate boundaries.
        </h2>
        <div className="mt-10 divide-y divide-[var(--hawp-line)] border-y border-[var(--hawp-line)]">
          {faqs.map((faq) => (
            <article key={faq[0]} className="py-6">
              <h3 className="text-lg font-semibold text-[var(--hawp-ink)]">
                {faq[0]}
              </h3>
              <p className="mt-2 text-sm leading-6 text-[var(--hawp-muted-2)]">
                {faq[1]}
              </p>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}
export function FinalCta() {
  return (
    <section className="py-24 sm:py-28">
      <div className="mx-auto max-w-[1180px] px-5 sm:px-8">
        <div className="site-grid overflow-hidden rounded-[2rem] border border-[var(--hawp-line-strong)] bg-[var(--hawp-raised)] px-6 py-12 text-center shadow-2xl shadow-black/20 sm:px-12 sm:py-16">
          <h2 className="mx-auto max-w-3xl text-4xl font-bold tracking-[-0.04em] text-[var(--hawp-ink)] sm:text-5xl">
            Give AI agent work a shape that survives the session.
          </h2>
          <p className="mx-auto mt-5 max-w-2xl text-lg leading-8 text-[var(--hawp-muted)]">
            HAWP is open source, Apache-2.0 licensed, and designed to stay
            readable even when the agent changes.
          </p>
          <div className="mt-8 flex flex-wrap justify-center gap-3">
            <a
              href={githubUrl}
              className="rounded-xl border border-[var(--hawp-red)] bg-[var(--hawp-red-deep)] px-6 py-3.5 text-sm font-semibold text-white transition hover:bg-[var(--hawp-red)]"
            >
              Read the repository ↗
            </a>
            <a
              href={`${githubUrl}#install--pick-your-agent`}
              className="rounded-xl border border-[var(--hawp-line-strong)] bg-[var(--hawp-panel-soft)] px-6 py-3.5 text-sm font-semibold text-[var(--hawp-ink)]"
            >
              Get started
            </a>
          </div>
        </div>
      </div>
    </section>
  );
}
export function Footer() {
  const footer = useRef<HTMLElement>(null);
  const [analyticsLabel, setAnalyticsLabel] = useState("Analytics settings");
  useEffect(() => {
    const syncAnalyticsLabel = () => {
      const choice = localStorage.getItem("hawp-analytics-consent-v1");
      setAnalyticsLabel(
        choice === "accepted"
          ? "Analytics on · settings"
          : choice === "declined"
            ? "Analytics off · settings"
            : "Analytics settings",
      );
    };
    syncAnalyticsLabel();
    window.addEventListener("hawp:analytics-choice", syncAnalyticsLabel);
    return () => window.removeEventListener("hawp:analytics-choice", syncAnalyticsLabel);
  }, []);
  useLayoutEffect(() => {
    const element = footer.current;
    const root = document.querySelector<HTMLElement>("#root");
    if (!element || !root) return;
    const updateSize = () => {
      root.style.setProperty("--hawp-footer-height", `${Math.ceil(element.getBoundingClientRect().height)}px`);
    };
    updateSize();
    const observer = new ResizeObserver(updateSize);
    observer.observe(element);
    window.addEventListener("resize", updateSize);
    return () => {
      observer.disconnect();
      window.removeEventListener("resize", updateSize);
      root.style.removeProperty("--hawp-footer-height");
    };
  }, []);
  const footerLinks = (
    <>
      <a className="hover:text-[var(--hawp-ink)]" href={githubUrl}>GitHub</a>
      <a className="hover:text-[var(--hawp-ink)]" href={`${githubUrl}/blob/main/LICENSE`}>Apache-2.0</a>
      <a className="hover:text-[var(--hawp-ink)]" href={`${githubUrl}/discussions`}>Discussions</a>
      <button
        className="analytics-settings"
        type="button"
        aria-label="Analytics settings"
        onClick={() => window.dispatchEvent(new Event("hawp:analytics-settings"))}
      >
        {analyticsLabel}
      </button>
    </>
  );
  return (
    <footer ref={footer} className="hawp-sticky-footer border-t border-[var(--hawp-line)]">
      <div className="hawp-footer-content mx-auto flex max-w-[1280px] flex-col gap-5 px-5 text-sm text-[var(--hawp-muted-2)] sm:px-8 md:flex-row md:items-center md:justify-between lg:px-10">
        <div className="flex flex-col gap-1">
          <span>HAWP · Human-AI Workflow Protocol</span>
          <div className="flex items-center gap-2 text-xs text-[var(--hawp-muted)]">
            <img className="size-6 shrink-0 object-contain" src="./sentzunhat-mark.svg" width="24" height="24" alt="" />
            <span>By Sentzunhat Corp. · © 2026 HAWP Contributors</span>
          </div>
        </div>
        <div className="hawp-footer-links">{footerLinks}</div>
        <details className="hawp-footer-more">
          <summary aria-label="More footer links">More</summary>
          <nav
            className="hawp-footer-menu"
            aria-label="Footer links"
            onClick={(event) => {
              if (event.target instanceof Element && event.target.closest("a, button")) {
                const menu = event.currentTarget.closest("details");
                window.setTimeout(() => menu?.removeAttribute("open"), 0);
              }
            }}
          >
            {footerLinks}
          </nav>
        </details>
      </div>
    </footer>
  );
}
export function AnalyticsConsent() {
  const [choice, setChoice] = useState<"unknown" | "accepted" | "declined">(
    "unknown",
  );
  const [visible, setVisible] = useState(false);
  const measurementId = "G-1FHPSYNPBS";
  const setMeasurementDisabled = (disabled: boolean) => {
    (window as unknown as Record<string, unknown>)[`ga-disable-${measurementId}`] = disabled;
  };
  const updateConsent = (analytics: "granted" | "denied") => {
    setMeasurementDisabled(analytics === "denied");
    const w = window as Window & { gtag?: (...args: unknown[]) => void };
    w.gtag?.("consent", "update", {
      analytics_storage: analytics,
      ad_storage: "denied",
      ad_user_data: "denied",
      ad_personalization: "denied",
    });
  };
  const load = () => {
    updateConsent("granted");
    if (document.querySelector(`script[data-hawp-analytics="${measurementId}"]`)) return;
    const w = window as Window & {
      dataLayer?: unknown[][];
      gtag?: (...args: unknown[]) => void;
    };
    w.dataLayer = w.dataLayer ?? [];
    w.gtag = (...args) => w.dataLayer?.push(args);
    w.gtag("js", new Date());
    w.gtag("config", measurementId);
    const script = document.createElement("script");
    script.async = true;
    script.dataset.hawpAnalytics = measurementId;
    script.src = `https://www.googletagmanager.com/gtag/js?id=${measurementId}`;
    document.head.append(script);
  };
  useEffect(() => {
    const saved = localStorage.getItem("hawp-analytics-consent-v1");
    setMeasurementDisabled(saved !== "accepted");
    if (saved === "accepted" || saved === "declined") {
      setChoice(saved);
      if (saved === "accepted") load();
    } else setVisible(true);
    const open = () => {
      setVisible(true);
      window.requestAnimationFrame(() => {
        const panel = document.querySelector<HTMLElement>("#analytics-consent");
        panel?.querySelector<HTMLButtonElement>("button")?.focus();
      });
    };
    window.addEventListener("hawp:analytics-settings", open);
    return () => window.removeEventListener("hawp:analytics-settings", open);
  }, []);
  const choose = (value: "accepted" | "declined") => {
    if (value === "declined") updateConsent("denied");
    setChoice(value);
    localStorage.setItem("hawp-analytics-consent-v1", value);
    window.dispatchEvent(new Event("hawp:analytics-choice"));
    setVisible(false);
    if (value === "accepted") load();
  };
  return (
    <>
      {visible && (
        <section
          id="analytics-consent"
          className="analytics-consent"
          aria-label={`Analytics preference: ${choice}`}
        >
          <div className="analytics-consent__copy">
            <strong>Help improve HAWP</strong>
            <p>
              Optional analytics help us improve HAWP. They stay off unless you
              allow them.
            </p>
          </div>
          <div className="analytics-consent__actions">
            <button
              type="button"
              className="analytics-consent__allow"
              onClick={() => choose("accepted")}
            >
              Allow analytics
            </button>
            <button
              type="button"
              className="analytics-consent__decline"
              onClick={() => choose("declined")}
            >
              No thanks
            </button>
          </div>
        </section>
      )}
    </>
  );
}
