// Mã QR trang trí cho mục tải ứng dụng (sinh giả ngẫu nhiên với hạt giống cố định để lần nào cũng giống nhau).
// Khi có link tải app thật, thay bằng mã QR thật.
// Component QrCode: vẽ mã QR trang trí
export default function QrCode({ label }: { label: string }) {
  let seed = 7;
  // Hàm rnd: sinh số giả ngẫu nhiên từ hạt giống
  const rnd = () => {
    seed = (seed * 9301 + 49297) % 233280;
    return seed / 233280;
  };
  const cells: [number, number][] = [];
  for (let i = 0; i < 25; i++)
    for (let j = 0; j < 25; j++) {
      if ((i < 8 && j < 8) || (i > 16 && j < 8) || (i < 8 && j > 16)) continue;
      if (rnd() < 0.48) cells.push([i, j]);
    }
  // Hàm finder: vẽ ô vuông định vị ở góc mã QR
  const finder = (x: number, y: number) => (
    <g key={x + "-" + y}>
      <rect x={x} y={y} width="7" height="7" fill="#0B1A3D" />
      <rect x={x + 1} y={y + 1} width="5" height="5" fill="#fff" />
      <rect x={x + 2} y={y + 2} width="3" height="3" fill="#0B1A3D" />
    </g>
  );
  return (
    <svg
      viewBox="0 0 25 25"
      shapeRendering="crispEdges"
      role="img"
      aria-label={label}
    >
      <rect width="25" height="25" fill="#fff" />
      {cells.map(([x, y]) => (
        <rect
          key={x + "-" + y}
          x={x}
          y={y}
          width="1"
          height="1"
          fill="#0B1A3D"
        />
      ))}
      {finder(0, 0)}
      {finder(18, 0)}
      {finder(0, 18)}
    </svg>
  );
}
