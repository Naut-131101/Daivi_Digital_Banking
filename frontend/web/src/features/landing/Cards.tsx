"use client";
// Các mục dạng lưới thẻ: Cảnh báo lừa đảo (kèm câu đố), Ưu đãi, Dịch vụ, Tin tức
import { useState } from "react";
import Icon from "@/shared/ui/Icon";
import {
  NEWS,
  NEWS_CATS,
  PROMO_CATS,
  PROMOS,
  QUIZ_ANSWERS,
  SERVICE_ICONS,
  TIP_ICONS,
} from "./landing-data";
import { useT } from "@/shared/i18n";
import { Chips } from "./ui";

/** Component Quiz: câu đố nhận biết lừa đảo, trả lời từng câu, xem giải thích, cuối cùng xem điểm */
function Quiz() {
  const { t } = useT();
  const f = t.fraud;
  const N = QUIZ_ANSWERS.length;
  const [n, setN] = useState(0);
  const [score, setScore] = useState(0);
  const [ans, setAns] = useState<number | null>(null);

  if (n >= N) {
    return (
      <div className="qz">
        <small>{f.done}</small>
        <p>{f.score(score, N)}</p>
        <div className="qb">
          <button
            className="btn o"
            onClick={() => {
              setN(0);
              setScore(0);
            }}
          >
            {f.again}
          </button>
        </div>
      </div>
    );
  }
  const [q, why] = f.quiz[n],
    right = QUIZ_ANSWERS[n];
  const ok = ans === right;
  // Hàm answer: chọn đáp án, đúng thì cộng điểm
  const answer = (a: number) => {
    setAns(a);
    if (a === right) setScore((s) => s + 1);
  };
  const dim = ans !== null ? { opacity: 0.6 } : undefined;

  return (
    <div className="qz">
      <small>{f.quizHead(n + 1, N)}</small>
      <p>{q}</p>
      <div className="qb">
        <button
          className="btn"
          disabled={ans !== null}
          style={dim}
          onClick={() => answer(1)}
        >
          {f.scam}
        </button>
        <button
          className="btn o"
          disabled={ans !== null}
          style={dim}
          onClick={() => answer(0)}
        >
          {f.normal}
        </button>
      </div>
      {ans !== null && (
        <div>
          <div className={"qf " + (ok ? "ok" : "no")}>
            <b>{ok ? f.right : f.wrong}</b>
            {why}
          </div>
          <p style={{ margin: "12px 0 0" }}>
            <button
              className="btn"
              onClick={() => {
                setN(n + 1);
                setAns(null);
              }}
            >
              {n === N - 1 ? f.result : f.next}
            </button>
          </p>
        </div>
      )}
    </div>
  );
}

// Component Fraud: mục cảnh báo lừa đảo
export function Fraud() {
  const { t } = useT();
  const f = t.fraud;
  return (
    <section className="sec" id="alerts">
      <h2 className="rv2">{f.title}</h2>
      <div className="al">
        <span
          className="ic"
          style={{ background: "#F2A93B", color: "#fff", flex: "none" }}
        >
          <Icon n="bell" s={22} />
        </span>
        <b>{f.alert}</b>
      </div>
      <div className="g4">
        {f.tips.map(([title, d], i) => (
          <div key={i} className="tc" tabIndex={0}>
            <span className="ic">
              <Icon n={TIP_ICONS[i]} />
            </span>
            <h3>{title}</h3>
            <p>{d}</p>
          </div>
        ))}
      </div>
      <Quiz />
    </section>
  );
}

// Component Promos: mục ưu đãi
export function Promos() {
  const { t } = useT();
  const p = t.promos;
  const [cat, setCat] = useState(0);
  const list = PROMOS.map((x, i) => ({ ...x, ...p.items[i], i })).filter(
    (x) => cat === 0 || x.cat === PROMO_CATS[cat],
  );
  return (
    <section className="sec" id="offers">
      <h2 className="rv2">{p.title}</h2>
      <Chips
        items={PROMO_CATS.map((c) => p.cats[c])}
        value={cat}
        onChange={setCat}
        style={{ marginTop: 20 }}
      />
      <div className="g3">
        {list.map((x) => (
          <div key={x.i} className="tc" tabIndex={0}>
            <div
              className="pbn"
              style={{ "--a": x.a, "--b": x.b } as React.CSSProperties}
            >
              <span className="xp">{x.left}</span>
              <Icon n={x.icon} s={54} />
              {x.badge}
            </div>
            <span className="tg">{p.cats[x.cat as keyof typeof p.cats]}</span>
            <h3>{x.title}</h3>
            <p>{x.desc}</p>
            <span className="lk">{p.more}</span>
          </div>
        ))}
      </div>
    </section>
  );
}

// Component Services: mục dịch vụ
export function Services() {
  const { t } = useT();
  return (
    <section className="sec" id="services">
      <h2 className="rv2">{t.svc.title}</h2>
      <div className="g3">
        {t.svc.items.map(([title, d], i) => (
          <div key={i} className="tc" tabIndex={0}>
            <span className="ic">
              <Icon n={SERVICE_ICONS[i]} />
            </span>
            <h3>{title}</h3>
            <p>{d}</p>
            <span className="lk">{t.svc.more}</span>
          </div>
        ))}
      </div>
    </section>
  );
}

// Component NewsList: mục tin tức
export function NewsList() {
  const { t, locale } = useT();
  const w = t.news;
  const [cat, setCat] = useState(0);
  const [more, setMore] = useState(false);
  const all = NEWS.map((x, i) => ({ ...x, title: w.titles[i], i })).filter(
    (n) => cat === 0 || n.cat === NEWS_CATS[cat],
  );
  // Hàm date: đổi ngày sang dạng dd/mm/yyyy theo ngôn ngữ đang chọn
  const date = (iso: string) =>
    new Date(iso + "T00:00:00").toLocaleDateString(locale, {
      day: "2-digit",
      month: "2-digit",
      year: "numeric",
    });
  const list = more ? all : all.slice(0, 3);
  return (
    <section className="sec" id="news">
      <h2 className="rv2">{w.title}</h2>
      <Chips
        items={NEWS_CATS.map((c) => w.cats[c])}
        value={cat}
        onChange={(i) => {
          setCat(i);
          setMore(false);
        }}
        style={{ marginTop: 20 }}
      />
      <div className="g3">
        {list.map((n) => (
          <div key={n.i} className="tc" tabIndex={0}>
            <div
              className="cv"
              style={{ "--a": n.a, "--b": n.b } as React.CSSProperties}
            >
              <Icon n={n.icon} s={40} />
            </div>
            <span className="tg">{w.cats[n.cat as keyof typeof w.cats]}</span>
            <h3>{n.title}</h3>
            <p>{date(n.date)}</p>
            <span className="lk">{w.read}</span>
          </div>
        ))}
      </div>
      <div className="mt">
        {all.length > 3 && (
          <button className="btn o" onClick={() => setMore((m) => !m)}>
            {more ? w.less : w.more}
          </button>
        )}
      </div>
    </section>
  );
}
