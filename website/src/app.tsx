import { useEffect, useState } from "react";
import {
  loadLatestRelease,
  type LatestRelease,
} from "./lib/content/site";
import { BottomOverlays, ChapterNavigation, Header } from "./components/shared";
import { Hero } from "./components/hero";
import {
  Agents,
  AnalyticsConsent,
  Benchmarks,
  Downloads,
  Faq,
  FinalCta,
  Footer,
  Problem,
  Protocol,
  Workflow,
} from "./components/sections";

export function App() {
  const [release, setRelease] = useState<LatestRelease | null>(null);
  useEffect(() => {
    loadLatestRelease().then(setRelease);
  }, []);
  const version = release?.tag_name.replace(/^v/, "") || null;
  return (
    <>
      <Header />
      <main>
        <Hero version={version} />
        <Problem />
        <Protocol />
        <Agents version={version} />
        <Benchmarks version={version} />
        <Workflow />
        <Downloads />
        <Faq />
        <FinalCta />
      </main>
      <Footer />
      <BottomOverlays>
        <AnalyticsConsent />
        <ChapterNavigation />
      </BottomOverlays>
    </>
  );
}
