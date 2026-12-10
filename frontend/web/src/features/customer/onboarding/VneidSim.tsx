"use client";
// VNeID giả lập cho đồ án, thay cho ứng dụng VNeID thật của Bộ Công an.
// Người dùng nhập dữ liệu công dân (đóng vai "VNeID trả về"), chọn mức định danh, rồi đồng ý hoặc từ chối chia sẻ cho DAIVI.
import { useEffect, useState, type FormEvent } from "react";
import { useSearchParams } from "next/navigation";
import { apiPost } from "@/shared/api/client";
import { useT } from "@/shared/i18n";
import Icon from "@/shared/ui/Icon";
import {
  Alert,
  Field,
  mmss,
  useCountdown,
  useErr,
  useErrToast,
} from "@/shared/ui/kit";
import Select from "@/shared/ui/Select";

// Kiểu Info: thông tin yêu cầu VNeID (ai xin, xin những gì, còn bao lâu)
type Info = {
  status: string;
  requester: string;
  fields: string[];
  expires_in: number;
};

// Component VneidSim: trang VNeID giả lập mở trên điện thoại
export default function VneidSim() {
  const { t } = useT();
  const V = t.ui.vneid;
  const O = t.ui.open;
  const token = useSearchParams().get("t") ?? "";
  const errText = useErr();
  const [info, setInfo] = useState<Info | null>(null);
  const [bad, setBad] = useState(false);
  const [res, setRes] = useState<"" | "ok" | "deny">("");
  const [err, setErr] = useErrToast();
  const [busy, setBusy] = useState(false);
  const [d, setD] = useState({
    id_number: "",
    full_name: "",
    dob: "",
    gender: "Nam",
    hometown: "",
    address: "",
    issue_date: "",
    expiry: "",
    level: 2,
  });
  const left = useCountdown(info?.expires_in ?? 0, info);

  useEffect(() => {
    apiPost<Info>("/api/v1/vneid-sim/request", { token })
      .then((i) => (i.status === "PENDING" ? setInfo(i) : setBad(true)))
      .catch(() => setBad(true));
  }, [token]);

  // Hàm set: tạo hàm cập nhật một ô trong form dữ liệu công dân
  const set = (k: keyof typeof d) => (e: { target: { value: string } }) =>
    setD({ ...d, [k]: k === "level" ? +e.target.value : e.target.value });
  // Hàm allow: đồng ý chia sẻ dữ liệu cho DAIVI
  const allow = async (e: FormEvent) => {
    e.preventDefault();
    setErr("");
    if (!d.id_number || !d.full_name || !d.dob || !d.address)
      return setErr(t.ui.f.required);
    setBusy(true);
    try {
      await apiPost("/api/v1/vneid-sim/approve", {
        token,
        ...d,
        nationality: "Việt Nam",
      });
      setRes("ok");
    } catch (e) {
      setErr(errText(e));
    } finally {
      setBusy(false);
    }
  };
  // Hàm deny: từ chối chia sẻ
  const deny = async () => {
    try {
      await apiPost("/api/v1/vneid-sim/deny", { token });
    } catch {
      /* bỏ qua */
    }
    setRes("deny");
  };

  return (
    <div className="ux vn">
      <header className="vh">
        <Icon n="shield" s={30} />
        <div>
          <b>{V.title}</b>
          <small>{V.sim}</small>
        </div>
      </header>
      <div className="vb">
        {bad && (
          <div className="vc">
            <Alert>{V.invalid}</Alert>
          </div>
        )}
        {res === "ok" && (
          <div className="vc tc">
            <div className="okc">
              <Icon n="check" s={30} />
            </div>
            <h3>{V.doneTitle}</h3>
            <p className="hint">{V.doneSub}</p>
          </div>
        )}
        {res === "deny" && (
          <div className="vc tc">
            <h3>{V.deniedTitle}</h3>
            <p className="hint">{V.doneSub}</p>
          </div>
        )}
        {info && !res && (
          <form
            onSubmit={allow}
            style={{ display: "grid", gap: 14, margin: 0 }}
          >
            <div className="vc">
              <h3>
                <b>{info.requester}</b> {V.ask}
              </h3>
              <p className="hint" style={{ marginBottom: 8 }}>
                {V.fields}:
              </p>
              <ul className="fs">
                {info.fields.map((f) => (
                  <li key={f}>{f}</li>
                ))}
              </ul>
              <p className="tm" style={{ marginTop: 10 }}>
                {V.exp} <b>{mmss(left)}</b>
              </p>
            </div>
            <div className="vc" style={{ display: "grid", gap: 12 }}>
              <h3>{V.data}</h3>
              <p className="note">{O.vnSim}</p>
              <Field
                label={O.fId}
                value={d.id_number}
                onChange={set("id_number")}
                inputMode="numeric"
                maxLength={12}
                placeholder="079200012345"
              />
              <Field
                label={O.fName}
                value={d.full_name}
                onChange={set("full_name")}
                placeholder="NGUYỄN VĂN AN"
              />
              <div className="g">
                <Field
                  label={O.fDob}
                  type="date"
                  value={d.dob}
                  onChange={set("dob")}
                />
                <label className="fl">
                  <span>{O.fGender}</span>
                  <div className="inp">
                    <Select value={d.gender} onChange={set("gender")}>
                      <option value="Nam">{V.male}</option>
                      <option value="Nữ">{V.female}</option>
                    </Select>
                  </div>
                </label>
              </div>
              <Field
                label={O.fHome}
                value={d.hometown}
                onChange={set("hometown")}
              />
              <Field
                label={O.fAddr}
                value={d.address}
                onChange={set("address")}
              />
              <div className="g">
                <Field
                  label={O.fIssue}
                  type="date"
                  value={d.issue_date}
                  onChange={set("issue_date")}
                />
                <Field
                  label={O.fExp}
                  type="date"
                  value={d.expiry}
                  onChange={set("expiry")}
                />
              </div>
              <label className="fl">
                <span>{V.level}</span>
                <div className="inp">
                  <Select value={d.level} onChange={set("level")}>
                    <option value={2}>{V.level2}</option>
                    <option value={1}>{V.level1}</option>
                  </Select>
                </div>
              </label>
            </div>
            <button className="b" disabled={busy || left === 0}>
              {V.allow}
            </button>
            <button type="button" className="b o" onClick={deny}>
              {V.deny}
            </button>
          </form>
        )}
      </div>
    </div>
  );
}
