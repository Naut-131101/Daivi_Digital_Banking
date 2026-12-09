"use client";
// Trang landing DAIVI: ghép các mục theo thứ tự từ trên xuống.
// Mọi CSS của landing nằm trong landing.css và chỉ áp dụng bên trong <div className="lp">.
import { useEffect, useRef } from "react";
import "./landing.css";
import { useLandingAnimations } from "./useLandingAnimations";
import { LandingStateProvider } from "./LandingState";
import { useT } from "@/shared/i18n";
import { scrollToHash } from "./events";
import Nav from "./Nav";
import Hero from "./Hero";
import FeatureScroll from "./FeatureScroll";
import TransferSteps from "./TransferSteps";
import CardSection from "./CardSection";
import OpenSteps from "./OpenSteps";
import Calculator from "./Calculator";
import Rates from "./Rates";
import SavingsPots from "./SavingsPots";
import Security from "./Security";
import { Fraud, NewsList, Promos, Services } from "./Cards";
import AtmFinder from "./AtmFinder";
import AppDownload from "./AppDownload";
import Faq from "./Faq";
import Cta from "./Cta";
import Footer from "./Footer";
import QuickLookup from "./QuickLookup";
import { ScrollTop } from "./Floating";

/** Hook useSharedBehaviors: hai hành vi chung cho cả trang, liên kết "#section" cuộn mượt và gợn sóng khi bấm nút .btn */
function useSharedBehaviors(root: React.RefObject<HTMLDivElement | null>) {
  useEffect(() => {
    const el = root.current;
    if (!el) return;
    // Hàm onClick: bấm liên kết "#section" thì cuộn mượt tới mục đó
    const onClick = (e: MouseEvent) => {
      const a = (e.target as Element).closest?.('a[href^="#"]');
      if (a && scrollToHash(a.getAttribute("href")!)) e.preventDefault();
    };
    // Hàm onDown: bấm nút .btn thì tạo hiệu ứng gợn sóng
    const onDown = (e: PointerEvent) => {
      const b = (e.target as Element).closest?.<HTMLElement>(".btn");
      if (!b) return;
      const r = b.getBoundingClientRect(),
        z = Math.max(r.width, r.height) * 2,
        s = document.createElement("span");
      s.className = "rp";
      s.style.cssText = `width:${z}px;height:${z}px;left:${e.clientX - r.left - z / 2}px;top:${e.clientY - r.top - z / 2}px`;
      b.appendChild(s);
      setTimeout(() => s.remove(), 700);
    };
    el.addEventListener("click", onClick);
    el.addEventListener("pointerdown", onDown);
    return () => {
      el.removeEventListener("click", onClick);
      el.removeEventListener("pointerdown", onDown);
    };
  }, [root]);
}

// Component Landing: trang landing
export default function Landing() {
  const root = useRef<HTMLDivElement>(null);
  const { lang } = useT();
  useLandingAnimations(root, lang);
  useSharedBehaviors(root);

  return (
    <LandingStateProvider>
      <div className="lp" ref={root} id="top">
        <Nav />
        <Hero />
        <FeatureScroll />
        <TransferSteps />
        <CardSection />
        <OpenSteps />
        <Calculator />
        <Rates />
        <SavingsPots />
        <Security />
        <Fraud />
        <Promos />
        <Services />
        <AtmFinder />
        <NewsList />
        <AppDownload />
        <Faq />
        <Cta />
        <Footer />
        <QuickLookup />
        <ScrollTop />
      </div>
    </LandingStateProvider>
  );
}
