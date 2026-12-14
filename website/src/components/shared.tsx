import { useCallback, useEffect, useLayoutEffect, useRef, useState, type MouseEvent, type ReactNode } from "react";
import { githubUrl, navItems } from "../lib/content/site";
import {
  applyTheme,
  getThemePreference,
  watchSystemTheme,
  type ThemePreference,
} from "../lib/theme";

export const pageChapters = [
  { label: "The failure mode", href: "#problem" },
  { label: "The protocol", href: "#protocol" },
  { label: "Agents", href: "#agents" },
  { label: "Benchmarks", href: "#benchmarks" },
  { label: "How it fits", href: "#workflow" },
  { label: "Latest release", href: "#downloads" },
  { label: "FAQ", href: "#faq" },
] as const;

const mobileChapters = pageChapters;

export function BottomOverlays({ children }: { children: ReactNode }) {
  const container = useRef<HTMLDivElement>(null);

  useLayoutEffect(() => {
    const element = container.current;
    const root = document.querySelector<HTMLElement>("#root");
    if (!element || !root) return;
    const updateSize = () => {
      root.style.setProperty("--hawp-overlays-height", `${Math.ceil(element.getBoundingClientRect().height)}px`);
    };
    updateSize();
    const observer = new ResizeObserver(updateSize);
    observer.observe(element);
    window.addEventListener("resize", updateSize);
    return () => {
      observer.disconnect();
      window.removeEventListener("resize", updateSize);
      root.style.removeProperty("--hawp-overlays-height");
    };
  }, []);

  return <div ref={container} className="hawp-bottom-overlays">{children}</div>;
}

export function ReleaseVersion({
  version,
  loading = false,
  badge = false,
}: {
  version: string;
  loading?: boolean;
  badge?: boolean;
}) {
  return (
    <span
      className={`release-version${loading ? " release-version-loading" : ""}${badge ? " release-version-badge" : ""}`}
    >
      <span className="release-version-text">v{version}</span>
      {loading && (
        <span className="release-skeleton-sheen" aria-hidden="true" />
      )}
    </span>
  );
}

export function ThemeToggle() {
  const [preference, setPreference] = useState<ThemePreference>("system");
  useEffect(() => {
    const initial = getThemePreference();
    setPreference(initial);
    applyTheme(initial);
    return watchSystemTheme(() => {
      if (getThemePreference() === "system") applyTheme("system");
    });
  }, []);
  const options: ThemePreference[] = ["light", "dark", "system"];
  return (
    <div
      className="flex items-center rounded-full border border-[var(--hawp-line)] bg-[var(--hawp-raised)]/90 p-1 shadow-sm backdrop-blur"
      aria-label="Theme preference"
    >
      {options.map((option) => (
        <button
          key={option}
          type="button"
          className={`flex min-h-8 items-center gap-1.5 rounded-full px-2.5 text-xs font-semibold transition sm:px-3 ${preference === option ? "bg-[var(--hawp-panel-soft)] text-[var(--hawp-ink)] shadow-sm" : "text-[var(--hawp-muted-2)] hover:text-[var(--hawp-ink)]"}`}
          aria-pressed={preference === option}
          aria-label={`Use ${option} theme`}
          title={`${option[0].toUpperCase()}${option.slice(1)} theme`}
          onClick={() => {
            setPreference(option);
            applyTheme(option);
          }}
        >
          <span aria-hidden="true">
            {option === "light" ? "☼" : option === "dark" ? "◐" : "▣"}
          </span>
          <span className="hidden lg:inline">
            {option[0].toUpperCase()}
            {option.slice(1)}
          </span>
        </button>
      ))}
    </div>
  );
}

export function Header() {
  const header = useRef<HTMLElement>(null);
  const items = [...navItems, { label: "Downloads", href: "#downloads" }];
  const [activeChapter, setActiveChapter] = useState(0);
  const navigateToSection = (event: MouseEvent<HTMLAnchorElement>) => {
    const link = event.currentTarget;
    const details = link.closest("details");
    window.setTimeout(() => details?.removeAttribute("open"), 0);
    if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    const target = link.hash ? document.getElementById(decodeURIComponent(link.hash.slice(1))) : null;
    const main = document.querySelector<HTMLElement>("#root > main");
    if (!target || !main?.contains(target)) return;
    event.preventDefault();
    window.history.pushState(null, "", link.hash);
    target.scrollIntoView({
      behavior: window.matchMedia("(prefers-reduced-motion: reduce)").matches ? "instant" : "smooth",
      block: "start",
    });
  };
  useEffect(() => {
    let frame = 0;
    const updateActiveChapter = () => {
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(() => {
        if (!window.matchMedia("(max-width: 1023px)").matches) return;
        const viewportTop = document.querySelector<HTMLElement>("#root > main")?.getBoundingClientRect().top ?? 0;
        const marker = viewportTop + Math.max(6 * 16, window.innerHeight * 0.28);
        let current = 0;
        mobileChapters.forEach((chapter, index) => {
          const section = document.querySelector<HTMLElement>(chapter.href);
          if (section && section.getBoundingClientRect().top <= marker) current = index;
        });
        setActiveChapter(current);
      });
    };
    updateActiveChapter();
    const scrollRegion = document.querySelector<HTMLElement>("#root > main");
    scrollRegion?.addEventListener("scroll", updateActiveChapter, { passive: true });
    window.addEventListener("resize", updateActiveChapter);
    return () => {
      cancelAnimationFrame(frame);
      scrollRegion?.removeEventListener("scroll", updateActiveChapter);
      window.removeEventListener("resize", updateActiveChapter);
    };
  }, []);
  useEffect(() => {
    const restoreHash = () => {
      const target = window.location.hash ? document.getElementById(decodeURIComponent(window.location.hash.slice(1))) : null;
      const main = document.querySelector<HTMLElement>("#root > main");
      if (target && main?.contains(target)) target.scrollIntoView({ block: "start" });
    };
    restoreHash();
    window.addEventListener("popstate", restoreHash);
    window.addEventListener("hashchange", restoreHash);
    return () => {
      window.removeEventListener("popstate", restoreHash);
      window.removeEventListener("hashchange", restoreHash);
    };
  }, []);
  useLayoutEffect(() => {
    const element = header.current;
    const root = document.querySelector<HTMLElement>("#root");
    if (!element || !root) return;
    const updateSize = () => {
      root.style.setProperty("--hawp-header-height", `${Math.ceil(element.getBoundingClientRect().height)}px`);
    };
    updateSize();
    const observer = new ResizeObserver(updateSize);
    observer.observe(element);
    window.addEventListener("resize", updateSize);
    return () => {
      observer.disconnect();
      window.removeEventListener("resize", updateSize);
      root.style.removeProperty("--hawp-header-height");
    };
  }, []);
  return (
    <header ref={header} className="sticky top-0 z-50 border-b border-[var(--hawp-line)] bg-[var(--hawp-bg)]/92 backdrop-blur-xl">
      <div className="hawp-header-inner mx-auto flex h-[88px] max-w-[1280px] items-center justify-between px-4 sm:px-8 lg:px-10">
        <a
          href="#top"
          className="flex items-center gap-2.5"
          aria-label="HAWP home"
        >
          <svg
            className="size-9 shrink-0"
            viewBox="0 0 100 100"
            aria-hidden="true"
          >
            <path
              d="M50 7 90.9 36.7 75.3 84.8 24.7 84.8 9.1 36.7Z"
              fill="none"
              stroke="var(--hawp-peach)"
              strokeWidth="8"
              strokeLinejoin="round"
            />
          </svg>
          <span className="text-xl font-bold tracking-tight text-[var(--hawp-ink)]">
            HAWP
          </span>
        </a>
        <nav
          className="hidden items-center gap-8 lg:flex"
          aria-label="Main navigation"
        >
          {items.map((item) => (
            <a
              key={item.label}
              href={item.href}
              onClick={navigateToSection}
              className="text-sm text-[var(--hawp-muted)] transition hover:text-[var(--hawp-ink)]"
            >
              {item.label}
            </a>
          ))}
        </nav>
        <div className="flex items-center gap-1.5 sm:gap-3">
          <ThemeToggle />
          <details className="group relative lg:hidden">
            <summary aria-label={`Mobile menu, chapter ${activeChapter + 1} of ${mobileChapters.length}`} className="flex min-h-10 shrink-0 cursor-pointer list-none items-center justify-center gap-1 whitespace-nowrap rounded-full border border-[var(--hawp-line-strong)] bg-[var(--hawp-raised)] px-2 text-sm font-semibold text-[var(--hawp-ink)] marker:content-none sm:gap-2 sm:px-3">
              Menu
              <span aria-hidden="true" className="font-mono text-[9px] text-[var(--hawp-red)] sm:text-[10px]">
                {String(activeChapter + 1).padStart(2, "0")}/{String(mobileChapters.length).padStart(2, "0")}
              </span>
            </summary>
            <nav
              className="absolute right-0 top-12 max-h-[min(70dvh,24rem)] min-w-56 overflow-y-auto rounded-2xl border border-[var(--hawp-line)] bg-[var(--hawp-raised)] p-2 shadow-2xl shadow-black/10"
              aria-label="Mobile navigation"
            >
              <p className="px-3 pb-1 pt-2 font-mono text-[10px] font-bold tracking-[0.08em] text-[var(--hawp-red)]" aria-hidden="true">
                CHAPTERS · {String(activeChapter + 1).padStart(2, "0")} / {String(mobileChapters.length).padStart(2, "0")}
              </p>
      {mobileChapters.map((item, index) => (
                <a
                  key={item.label}
                  href={item.href}
                  aria-current={activeChapter === index ? "location" : undefined}
                  className={`block rounded-xl px-3 py-2.5 text-sm font-semibold transition hover:bg-[var(--hawp-panel)] hover:text-[var(--hawp-ink)] ${activeChapter === index ? "bg-[var(--hawp-panel-soft)] text-[var(--hawp-ink)]" : "text-[var(--hawp-muted)]"}`}
                  onClick={navigateToSection}
                >
                  <span className="mr-2 font-mono text-[10px] text-[var(--hawp-red)]">{String(index + 1).padStart(2, "0")}</span>
                  {" "}{item.label}
                </a>
              ))}
              <a
                href={githubUrl}
                className="mt-1 block rounded-xl border-t border-[var(--hawp-line)] px-3 py-2.5 text-sm font-semibold text-[var(--hawp-ink)]"
                onClick={navigateToSection}
              >
                GitHub ↗
              </a>
            </nav>
          </details>
          <a
            href={githubUrl}
            className="hidden rounded-full border border-[var(--hawp-line-strong)] bg-[var(--hawp-raised)] px-4 py-2.5 text-sm font-semibold text-[var(--hawp-ink)] transition hover:border-[var(--hawp-red)] hover:bg-[var(--hawp-panel)] lg:inline-flex"
          >
            GitHub
          </a>
        </div>
      </div>
    </header>
  );
}

export function ChapterNavigation() {
  const navigation = useRef<HTMLElement>(null);
  const frame = useRef<number | undefined>(undefined);
  const [activeChapter, setActiveChapter] = useState(0);

  const updatePosition = useCallback(() => {
    if (frame.current !== undefined) cancelAnimationFrame(frame.current);
    frame.current = requestAnimationFrame(() => {
      const viewportTop = document.querySelector<HTMLElement>("#root > main")?.getBoundingClientRect().top ?? 0;
      const marker = viewportTop + Math.max(6 * 16, window.innerHeight * 0.3);
      let current = 0;
      pageChapters.forEach((chapter, index) => {
        const section = document.querySelector<HTMLElement>(chapter.href);
        if (section && section.getBoundingClientRect().top <= marker) current = index;
      });
      setActiveChapter(current);

    });
  }, []);

  useEffect(() => {
    updatePosition();
    const scrollRegion = document.querySelector<HTMLElement>("#root > main");
    scrollRegion?.addEventListener("scroll", updatePosition, { passive: true });
    window.addEventListener("resize", updatePosition);
    return () => {
      if (frame.current !== undefined) cancelAnimationFrame(frame.current);
      scrollRegion?.removeEventListener("scroll", updatePosition);
      window.removeEventListener("resize", updatePosition);
    };
  }, [updatePosition]);

  const move = (direction: -1 | 1) => {
    const index = Math.max(0, Math.min(pageChapters.length - 1, activeChapter + direction));
    const chapter = pageChapters[index];
    const target = document.querySelector<HTMLElement>(chapter.href);
    if (!target || index === activeChapter) return;
    setActiveChapter(index);
    target.scrollIntoView({
      behavior: window.matchMedia("(prefers-reduced-motion: reduce)").matches
        ? "instant"
        : "smooth",
      block: "start",
    });
  };

  return (
    <nav
      ref={navigation}
      className="chapter-navigation"
      aria-label="Chapter navigation"
      onFocusCapture={updatePosition}
      onBlurCapture={updatePosition}
      onKeyDown={(event) => {
        if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
        if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
        event.preventDefault();
        move(event.key === "ArrowLeft" ? -1 : 1);
      }}
    >
      <button
        type="button"
        aria-label={activeChapter === 0 ? "No previous chapter" : `Previous chapter: ${pageChapters[activeChapter - 1].label}`}
        aria-controls={activeChapter > 0 ? pageChapters[activeChapter - 1].href.slice(1) : undefined}
        disabled={activeChapter === 0}
        onClick={() => move(-1)}
      >
        <span aria-hidden="true">←</span>
      </button>
      <div className="chapter-navigation-status" aria-live="polite" aria-atomic="true">
        <span className="chapter-navigation-count">
          {String(activeChapter + 1).padStart(2, "0")} / {String(pageChapters.length).padStart(2, "0")}
        </span>
        <span className="chapter-navigation-label">{pageChapters[activeChapter].label}</span>
      </div>
      <button
        type="button"
        aria-label={activeChapter === pageChapters.length - 1 ? "No next chapter" : `Next chapter: ${pageChapters[activeChapter + 1].label}`}
        aria-controls={activeChapter < pageChapters.length - 1 ? pageChapters[activeChapter + 1].href.slice(1) : undefined}
        disabled={activeChapter === pageChapters.length - 1}
        onClick={() => move(1)}
      >
        <span aria-hidden="true">→</span>
      </button>
    </nav>
  );
}
