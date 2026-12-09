"use client";
// Mục "Mở tài khoản trong 7 bước" (trượt ngang khi cuộn)
import Icon from "@/shared/ui/Icon";
import { useT } from "@/shared/i18n";

// Component OpenSteps: mục mở tài khoản trong 7 bước
export default function OpenSteps() {
  const { t } = useT();
  return (
    <section className="st4" id="open-account">
      <h2 className="rv2">{t.open.title}</h2>
      <div className="rail">
        <i></i>
      </div>
      <div className="sp">
        <div className="stp">
          <span className="ic">
            <Icon n="phone" s={24} />
          </span>
          <h3>{t.open.steps[0][0]}</h3>
          <p>{t.open.steps[0][1]}</p>
        </div>
        <div className="stp">
          <span className="ic">
            <Icon n="call" s={24} />
          </span>
          <h3>{t.open.steps[1][0]}</h3>
          <p>{t.open.steps[1][1]}</p>
        </div>
        <div className="stp">
          <span className="ic">
            <Icon n="lock" s={24} />
          </span>
          <h3>{t.open.steps[2][0]}</h3>
          <p>{t.open.steps[2][1]}</p>
        </div>
        <div className="stp">
          <span className="ic">
            <Icon n="card" s={24} />
          </span>
          <h3>{t.open.steps[3][0]}</h3>
          <p>{t.open.steps[3][1]}</p>
        </div>
        <div className="stp">
          <span className="ic">
            <Icon n="chart" s={24} />
          </span>
          <h3>{t.open.steps[4][0]}</h3>
          <p>{t.open.steps[4][1]}</p>
        </div>
        <div className="stp">
          <span className="ic">
            <Icon n="face" s={24} />
          </span>
          <h3>{t.open.steps[5][0]}</h3>
          <p>{t.open.steps[5][1]}</p>
        </div>
        <div className="stp">
          <span className="ic">
            <Icon n="shield" s={24} />
          </span>
          <h3>{t.open.steps[6][0]}</h3>
          <p>{t.open.steps[6][1]}</p>
        </div>
      </div>
    </section>
  );
}
