// Cờ nhỏ cho bảng tỷ giá (vẽ bằng SVG, không cần ảnh)
export default function Flag({ code }: { code: string }) {
  let body: React.ReactNode;
  if (code === "USD") {
    body = (
      <>
        <rect width="28" height="20" fill="#fff" />
        {[0, 4, 8, 12, 16].map((y) => (
          <rect key={y} y={y} width="28" height="2" fill="#B22234" />
        ))}
        <rect width="12" height="11" fill="#3C3B6E" />
      </>
    );
  } else if (code === "EUR") {
    body = (
      <>
        <rect width="28" height="20" fill="#039" />
        {Array.from({ length: 12 }, (_, i) => {
          const a = (i * Math.PI) / 6;
          return (
            <circle
              key={i}
              cx={(14 + 6 * Math.cos(a)).toFixed(1)}
              cy={(10 + 6 * Math.sin(a)).toFixed(1)}
              r="1"
              fill="#FC0"
            />
          );
        })}
      </>
    );
  } else if (code === "JPY") {
    body = (
      <>
        <rect width="28" height="20" fill="#fff" />
        <circle cx="14" cy="10" r="6" fill="#BC002D" />
      </>
    );
  } else if (code === "AUD") {
    body = (
      <>
        <rect width="28" height="20" fill="#012169" />
        <path d="M0 0L13 10M13 0L0 10" stroke="#fff" strokeWidth="2" />
        <path d="M6.5 0V10M0 5H13" stroke="#C8102E" strokeWidth="3" />
        <circle cx="7" cy="15" r="1.6" fill="#fff" />
        <circle cx="20" cy="6" r="1.2" fill="#fff" />
        <circle cx="23" cy="11" r="1.2" fill="#fff" />
        <circle cx="19" cy="15" r="1.2" fill="#fff" />
      </>
    );
  } else {
    body = (
      <>
        <rect width="28" height="10" fill="#ED2939" />
        <rect y="10" width="28" height="10" fill="#fff" />
        <circle cx="6" cy="5" r="3.6" fill="#fff" />
        <circle cx="7.4" cy="5" r="3" fill="#ED2939" />
      </>
    );
  }
  return (
    <svg viewBox="0 0 28 20" aria-hidden="true">
      {body}
    </svg>
  );
}
