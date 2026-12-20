"use client";
// Toàn bộ hiệu ứng cuộn trang của landing (GSAP + ScrollTrigger).
// - Máy tính (≥ 900px): ghim và chạy ngang mục Tính năng, mục Chuyển tiền, chồng thẻ, 7 bước mở tài khoản
// - Điện thoại: mục Tính năng và 7 bước vẫn chạy ngang; chồng thẻ trượt dọc; mục Chuyển tiền tự lặp
// - Ai bật "giảm chuyển động" trong hệ điều hành thì tắt hết hiệu ứng
// useGSAP tự dọn mọi hiệu ứng khi rời trang.
import { useEffect, useRef, type RefObject } from "react";
import gsap from "gsap";
import { ScrollTrigger } from "gsap/ScrollTrigger";
import { useGSAP } from "@gsap/react";
import { AUTO } from "./events";

gsap.registerPlugin(ScrollTrigger, useGSAP);

// lang: đổi ngôn ngữ thì chữ đổi độ dài. Không dựng lại hiệu ứng (dựng lại làm mất khoảng ghim, trang bị giật lên trên),
// chỉ tính lại vị trí và giữ nguyên chỗ đang xem.
export function useLandingAnimations(
  root: RefObject<HTMLDivElement | null>,
  lang: string,
) {
  useGSAP(
    () => {
      const el = root.current;
      if (!el || matchMedia("(prefers-reduced-motion: reduce)").matches) return;
      const $ = <T extends Element = HTMLElement>(s: string) =>
        el.querySelector<T>(s)!;
      const $$ = <T extends Element = HTMLElement>(s: string) =>
        Array.from(el.querySelectorAll<T>(s));

      const html = document.documentElement;
      const desktop = matchMedia("(min-width: 900px)").matches;

      // Chốt 07/12: cảnh ghim chỉ chạy khi cuộn XUỐNG; cuộn LÊN thì cảnh đứng yên, không tua ngược.
      // Cuộn xuống qua hết cảnh (cảnh đã ra khỏi màn hình phía trên) thì cảnh tự về trạng thái ban đầu,
      // nên lúc cuộn lên gặp lại cảnh sẽ thấy từ đầu (đứng yên), cuộn xuống lần nữa thì chạy lại.
      // Chốt 07/12 (sáng): cuộn LÊN gặp cảnh ghim thì lướt qua luôn, không bắt người dùng cuộn hết quãng ghim.
      //   Cách làm: vừa cuộn lên trong quãng ghim là nhảy thẳng về đầu quãng ghim. Lúc đang ghim, cảnh nằm yên một chỗ
      //   nên ở đầu hay cuối quãng ghim cảnh vẫn hiện y như nhau, người xem không thấy giật.
      //   Nếu sau đó cuộn xuống lại thì cảnh chạy tiếp từ chỗ đang dừng (không phải chờ).
      // Hàm forward: gắn timeline vào ScrollTrigger (có ghim), chỉ cho tiến độ tăng khi cuộn xuống, mượt theo "smooth" giây
      const forward = (
        tl: gsap.core.Timeline,
        st: ScrollTrigger.Vars,
        smooth = 0.6,
        onReset?: () => void,
      ) => {
        let max = 0,
          base = 0; // base: tiến độ cảnh lúc vừa nhảy về đầu quãng ghim; phần còn lại chạy theo quãng cuộn mới
        tl.pause(0);
        const main = ScrollTrigger.create({
          ...st,
          onUpdate: (s) => {
            if (s.direction === 1) {
              const p = base + (1 - base) * s.progress;
              if (p > max) {
                max = p;
                gsap.to(tl, {
                  progress: max,
                  duration: smooth,
                  ease: "none",
                  overwrite: true,
                });
              }
            } else if (st.pin && s.progress > 0.002 && !AUTO.on) {
              // cuộn lên: giữ cảnh đứng yên và nhảy về đầu quãng ghim
              base = max = Math.max(max, tl.progress());
              const top = s.start;
              requestAnimationFrame(() => {
                if (scrollY > top + 1) scrollTo({ top, behavior: "instant" });
              });
            }
            (st.onUpdate as ((x: ScrollTrigger) => void) | undefined)?.(s);
          },
          onLeave: (s) => {
            base = 0;
            (st.onLeave as ((x: ScrollTrigger) => void) | undefined)?.(s);
          },
        });
        // Về trạng thái ban đầu khi cảnh đã ra khỏi màn hình phía trên (hết ghim + thêm một màn hình) nên không bị giật
        ScrollTrigger.create({
          start: () => main.end + innerHeight,
          end: () => main.end + innerHeight + 1,
          onEnter: () => {
            max = 0;
            base = 0;
            gsap.killTweensOf(tl);
            tl.progress(0);
            onReset?.();
          },
        });
        return main;
      };
      // Lật thẻ ở mục Thẻ: cuộn qua khỏi mục rồi quay lại thì thẻ về mặt trước (BankCard nghe sự kiện "dv-card-reset")
      const unflip = () =>
        el
          .querySelectorAll(".sk .bc")
          .forEach((c) => c.dispatchEvent(new Event("dv-card-reset")));
      ScrollTrigger.create({
        trigger: ".sk",
        start: "top bottom",
        end: "bottom top",
        onLeave: unflip,
        onLeaveBack: unflip,
      });
      html.classList.add("anim", desktop ? "pin" : "pinm");

      // Phần đầu trang hiện dần
      gsap.from(".hero .rv", {
        y: 40,
        opacity: 0,
        duration: 0.9,
        stagger: 0.12,
        ease: "power3.out",
        delay: 0.1,
      });
      gsap.from(".hero .phone", {
        y: 80,
        opacity: 0,
        rotate: 4,
        duration: 1.1,
        delay: 0.3,
        ease: "power3.out",
      });
      gsap.to(".pw", {
        y: -60,
        ease: "none",
        scrollTrigger: {
          trigger: ".hero",
          start: "top top",
          end: "bottom top",
          scrub: true,
        },
      });
      // Tiêu đề mục Tính năng sáng dần từng chữ
      forward(
        gsap
          .timeline()
          .to(".lw .w", { opacity: 1, stagger: 0.12, ease: "none" }),
        { trigger: ".hs", start: "top 85%", end: "top 25%" },
        0.2,
      );

      // Mục Chuyển tiền: đổi màn hình điện thoại theo từng bước, tô bước đang xem ở danh sách bên trái
      const buildTransfer = (tl: gsap.core.Timeline) => {
        const sx = $$(".sx"),
          li = $$(".ts li"),
          tt = $$(".tt"),
          n = sx.length;
        for (let i = 1; i < n; i++) {
          tl.to(sx[i - 1], { opacity: 0, y: -20, duration: 0.45 }, "s" + i)
            .fromTo(
              sx[i],
              { opacity: 0, y: 20 },
              { opacity: 1, y: 0, duration: 0.55 },
              "s" + i + "+=.2",
            )
            .to({}, { duration: 0.5 });
        }
        tl.to(tt, { opacity: 1, x: 0, duration: 0.6, stagger: 0.3 }).to(
          {},
          { duration: 0.5 },
        );
        // Tô sáng bước ứng với màn đang hiện rõ nhất trên điện thoại
        tl.eventCallback("onUpdate", () => {
          let k = 0,
            best = -1;
          sx.forEach((s, i) => {
            const o = Number(gsap.getProperty(s, "opacity"));
            if (o > best + 0.01) {
              best = o;
              k = i;
            }
          });
          li.forEach((l, i) => l.classList.toggle("on", i === k));
        });
      };

      // Mục Tính năng: kéo dải thẻ sang ngang khi cuộn
      const track = $(".track");
      // Hàm trackDist: quãng đường cần kéo ngang (độ dài dải thẻ trừ bề ngang màn hình)
      const trackDist = () => track.scrollWidth - innerWidth;
      // Dải thẻ cũng chỉ chạy khi cuộn xuống; qua hết thì tự về thẻ đầu (chốt 07/12)
      const pb = $$(".pb i");
      const trackTl = gsap
        .timeline({
          defaults: { ease: "none" },
          onUpdate: () => gsap.set(pb, { scaleX: trackTl.progress() }),
        })
        .to(track, { x: () => -trackDist(), duration: 1 });
      forward(
        trackTl,
        {
          trigger: ".hs",
          start: "top top",
          pin: true,
          invalidateOnRefresh: true,
          end: () =>
            "+=" + (trackDist() + innerHeight * (desktop ? 0.3 : 0.25)),
          anticipatePin: desktop ? 0 : 1,
          onRefresh: () => trackTl.invalidate(),
        },
        desktop ? 0.6 : 0.4,
      );

      // Chồng thẻ: thẻ sau trượt lên che thẻ trước, chữ quyền lợi đổi theo (máy tính: chữ bên trái; điện thoại: chữ dưới thẻ)
      // lift / shrink: thẻ cũ bị đẩy lên bao nhiêu px và thu nhỏ bao nhiêu mỗi lần có thẻ mới che lên
      const cardStack = (lift: number, shrink: number) => {
        const cards = $$(".bc"),
          texts = $$(".sk .tx>div");
        gsap.set(cards.slice(1), { y: () => innerHeight * 0.9, rotate: 8 });
        gsap.set(texts.slice(1), { opacity: 0, y: 20 });
        const tl = gsap.timeline({ defaults: { ease: "power2.inOut" } });
        forward(
          tl,
          {
            trigger: ".sk",
            start: "top top",
            end: "+=220%",
            pin: true,
            anticipatePin: desktop ? 0 : 1,
          },
          0.6,
          unflip,
        );
        for (let i = 1; i < cards.length; i++) {
          tl.to(cards[i], { y: 0, rotate: 0, duration: 1 }, "p" + i)
            .to(
              cards.slice(0, i),
              { y: "-=" + lift, scale: "-=" + shrink, duration: 1 },
              "p" + i,
            )
            .to(texts[i - 1], { opacity: 0, y: -20, duration: 0.5 }, "p" + i)
            .to(texts[i], { opacity: 1, y: 0, duration: 0.5 }, "p" + i + "+=.5")
            .to({}, { duration: 0.3 });
        }
      };

      if (desktop) {
        const tf = gsap.timeline({ defaults: { ease: "power2.inOut" } });
        buildTransfer(tf);
        forward(tf, {
          trigger: ".tf",
          start: "top top",
          end: "+=280%",
          pin: true,
        });

        cardStack(26, 0.04);

        // 7 bước mở tài khoản: thanh ray chạy, từng bước sáng lên
        const steps = $$(".stp");
        gsap.set(steps, { y: 30 });
        const t2 = gsap.timeline({ defaults: { ease: "none" } });
        forward(
          t2,
          { trigger: ".st4", start: "top top", end: "+=180%", pin: true },
          0.6,
          () => steps.forEach((x) => x.classList.remove("on")),
        );
        t2.to(".rail i", { scaleX: 1, duration: steps.length * 0.6 + 0.6 });
        steps.forEach((s, i) =>
          t2.to(
            s,
            {
              opacity: 1,
              y: 0,
              duration: 0.6,
              ease: "power2.out",
              onStart: () => s.classList.add("on"),
            },
            i * 0.6,
          ),
        );
      } else {
        // Chồng thẻ trên điện thoại (thêm 10/12): thẻ cũ chỉ nhích lên ít vì màn hình thấp
        cardStack(14, 0.035);

        buildTransfer(
          gsap.timeline({
            repeat: -1,
            repeatDelay: 1.2,
            defaults: { ease: "power2.inOut" },
          }),
        );
        const sp = $(".sp"),
          steps = $$(".stp");
        // Hàm dist: quãng đường thanh 7 bước cần chạy ngang
        const dist = () => sp.scrollWidth - innerWidth;
        // Hàm end: điểm kết thúc ghim (quãng đường + một phần tư màn hình)
        const end = () => "+=" + (dist() + innerHeight * 0.25);
        const tm = gsap
          .timeline({ defaults: { ease: "none" } })
          .to(sp, { x: () => -dist(), duration: 1 }, 0)
          .to(".rail i", { scaleX: 1, duration: 1 }, 0);
        forward(
          tm,
          {
            trigger: ".st4",
            start: "top top",
            end,
            pin: true,
            anticipatePin: 1,
            invalidateOnRefresh: true,
            onRefresh: () => tm.invalidate(),
          },
          0.4,
          () => steps.forEach((x) => x.classList.remove("on")),
        );
        // bước đã sáng thì giữ sáng khi cuộn lên; qua hết cảnh thì tắt lại cùng lúc cảnh về đầu
        steps.forEach((s, i) =>
          ScrollTrigger.create({
            trigger: ".st4",
            start: "top top",
            end,
            onUpdate: (st) => {
              if (st.direction === 1 && st.progress >= (i / steps.length) * 0.9)
                s.classList.add("on");
            },
          }),
        );
      }

      // Các khối hiện dần khi cuộn tới
      const RV = ".tc,.bd2,.otpc,.bgs,.cp,.cr,.tb,.dc,.al,.ap,.qz,.sv7";
      const reveal = $$(RV);
      gsap.set(reveal, { opacity: 0, y: 36 });
      ScrollTrigger.batch(reveal, {
        start: "top 92%",
        once: true,
        onEnter: (els) =>
          gsap.to(els, {
            opacity: 1,
            y: 0,
            duration: 0.8,
            stagger: 0.1,
            ease: "power3.out",
            clearProps: "opacity,transform",
          }),
      });

      // Con số đếm từ 0
      $$("[data-n]").forEach((e) => {
        const o = { v: 0 },
          n = +(e.dataset.n ?? 0);
        gsap.to(o, {
          v: n,
          duration: 1.6,
          ease: "power2.out",
          scrollTrigger: { trigger: e, start: "top 88%", once: true },
          onUpdate: () => {
            e.textContent = String(Math.round(o.v));
          },
        });
      });
      $$(".bar i").forEach((i) =>
        gsap.from(i, {
          width: 0,
          duration: 1.4,
          ease: "power3.out",
          scrollTrigger: { trigger: i, start: "top 92%", once: true },
        }),
      );
      $$("#mbar i").forEach((e, i) =>
        gsap.from(e, {
          scaleY: 0,
          duration: 0.8,
          delay: i * 0.08,
          ease: "power3.out",
          scrollTrigger: { trigger: "#mbar", start: "top 90%", once: true },
        }),
      );
      $$(".rv2").forEach((e) =>
        gsap.from(e, {
          y: 40,
          opacity: 0,
          duration: 0.9,
          ease: "power3.out",
          clearProps: "opacity,transform",
          scrollTrigger: { trigger: e, start: "top 88%", once: true },
        }),
      );

      // Tính lại vị trí khi ảnh và phông chữ tải xong
      const refresh = () => {
        ScrollTrigger.sort();
        ScrollTrigger.refresh();
      };
      addEventListener("load", refresh);
      document.fonts?.ready.then(refresh);

      return () => {
        removeEventListener("load", refresh);
        html.classList.remove("anim", "pin", "pinm");
      };
    },
    { scope: root },
  );

  const first = useRef(true);
  useEffect(() => {
    if (first.current) {
      first.current = false;
      return;
    }
    const y = scrollY;
    const id = requestAnimationFrame(() => {
      ScrollTrigger.refresh();
      if (Math.abs(scrollY - y) > 2) scrollTo({ top: y, behavior: "instant" });
    });
    return () => cancelAnimationFrame(id);
  }, [lang]);
}
