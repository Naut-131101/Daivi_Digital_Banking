// Các nét mặt của robot DAIVI AI 3D (chốt 07/12): vẽ lên một tấm ảnh 512 x 512 phủ lên mặt kính.
// Tâm tấm ảnh (256, 256) là chính giữa mặt kính; tấm ảnh được chiếu thẳng từ phía trước lên mặt kính cong
// nên khi robot quay, mắt miệng nằm trên mặt kính và quay theo như vật thật.
//   eye   mắt hình bầu dục có chấm sáng          arc   nét cong (h > 0 cong xuống như miệng cười, h < 0 cong lên như mắt cười ^)
//   ring  miệng tròn chữ O                        heart mắt hình trái tim
//   open  miệng cười há (nửa hình bầu dục)        cheek má hồng
export type Part =
  | { k: "eye"; x: number; y: number; rx: number; ry: number }
  | { k: "arc"; x: number; y: number; w: number; h: number }
  | { k: "ring"; x: number; y: number; r: number }
  | { k: "heart"; x: number; y: number; s: number }
  | { k: "open"; x: number; y: number; w: number; h: number }
  | { k: "cheek"; x: number; y: number; rx: number; ry: number };

const cheeks: Part[] = [
  { k: "cheek", x: 118, y: 306, rx: 34, ry: 17 },
  { k: "cheek", x: 394, y: 306, rx: 34, ry: 17 },
];
const eyeL: Part = { k: "eye", x: 178, y: 222, rx: 40, ry: 66 };
const eyeR: Part = { k: "eye", x: 334, y: 222, rx: 40, ry: 66 };
const happyL: Part = { k: "arc", x: 178, y: 234, w: 92, h: -34 };
const happyR: Part = { k: "arc", x: 334, y: 234, w: 92, h: -34 };
const smile: Part = { k: "arc", x: 256, y: 326, w: 96, h: 24 };

export const FACE_PARTS = {
  "binh-thuong": [eyeL, eyeR, smile, ...cheeks], // bình thường
  vui: [happyL, happyR, { k: "arc", x: 256, y: 322, w: 110, h: 32 }, ...cheeks], // cười híp mắt
  "ngac-nhien": [
    { ...eyeL, rx: 47, ry: 76 },
    { ...eyeR, rx: 47, ry: 76 },
    { k: "ring", x: 256, y: 350, r: 22 },
    ...cheeks,
  ], // ngạc nhiên
  "nhay-mat": [
    eyeL,
    happyR,
    { k: "arc", x: 256, y: 326, w: 104, h: 26 },
    ...cheeks,
  ], // nháy mắt
  tim: [
    { k: "heart", x: 178, y: 228, s: 54 },
    { k: "heart", x: 334, y: 228, s: 54 },
    { k: "arc", x: 256, y: 334, w: 96, h: 26 },
    ...cheeks,
  ], // mắt trái tim
  "cuoi-to": [
    happyL,
    happyR,
    { k: "open", x: 256, y: 312, w: 120, h: 64 },
    ...cheeks,
  ], // cười tươi há miệng
  "suy-nghi": [
    { ...eyeL, x: 190, y: 196, rx: 36, ry: 58 },
    { ...eyeR, x: 346, y: 196, rx: 36, ry: 58 },
    { k: "arc", x: 264, y: 340, w: 60, h: -5 },
    ...cheeks,
  ], // suy nghĩ, mắt nhìn lên
} satisfies Record<string, Part[]>;

export type FaceName = keyof typeof FACE_PARTS;
// Thứ tự đổi nét mặt, 2,5 giây một lần
export const FACE_CYCLE: FaceName[] = [
  "binh-thuong",
  "vui",
  "ngac-nhien",
  "nhay-mat",
  "tim",
  "cuoi-to",
  "suy-nghi",
];

export const EYE = "#B4EEF3"; // màu xanh ngọc phát sáng như mắt gốc
export const CHEEK = "rgba(214,140,180,0.8)";

// Hàm drawFace: vẽ một nét mặt lên canvas 512 x 512 (nền trong suốt); blink từ 1 (mở) tới gần 0 (nhắm)
export function drawFace(
  ctx: CanvasRenderingContext2D,
  face: FaceName,
  blink = 1,
) {
  ctx.clearRect(0, 0, 512, 512);
  ctx.lineCap = "round";
  for (const p of FACE_PARTS[face]) {
    ctx.save();
    if (p.k === "cheek") {
      ctx.filter = "blur(4px)";
      ctx.fillStyle = CHEEK;
      ctx.beginPath();
      ctx.ellipse(p.x, p.y, p.rx, p.ry, 0, 0, Math.PI * 2);
      ctx.fill();
      ctx.restore();
      continue;
    }
    ctx.shadowColor = "rgba(150,240,250,0.95)";
    ctx.shadowBlur = 28;
    ctx.fillStyle = EYE;
    ctx.strokeStyle = EYE;
    ctx.lineWidth = 19;
    ctx.beginPath();
    switch (p.k) {
      case "eye": {
        const ry = Math.max(p.ry * blink, 4);
        ctx.ellipse(p.x, p.y, p.rx, ry, 0, 0, Math.PI * 2);
        ctx.fill();
        if (blink > 0.5) {
          ctx.shadowBlur = 0;
          ctx.fillStyle = "rgba(255,255,255,0.9)";
          ctx.beginPath();
          ctx.ellipse(
            p.x - p.rx * 0.32,
            p.y - ry * 0.42,
            p.rx * 0.28,
            ry * 0.2,
            0,
            0,
            Math.PI * 2,
          );
          ctx.fill();
        }
        break;
      }
      case "arc":
        ctx.moveTo(p.x - p.w / 2, p.y);
        ctx.quadraticCurveTo(p.x, p.y + p.h * 2, p.x + p.w / 2, p.y);
        ctx.stroke();
        break;
      case "ring":
        ctx.lineWidth = 15;
        ctx.ellipse(p.x, p.y, p.r, p.r * 1.15, 0, 0, Math.PI * 2);
        ctx.stroke();
        break;
      case "heart": {
        const { x, y, s } = p;
        ctx.moveTo(x, y + s * 0.9);
        ctx.bezierCurveTo(
          x - s * 1.4,
          y,
          x - s * 0.9,
          y - s * 1.1,
          x,
          y - s * 0.45,
        );
        ctx.bezierCurveTo(
          x + s * 0.9,
          y - s * 1.1,
          x + s * 1.4,
          y,
          x,
          y + s * 0.9,
        );
        ctx.fill();
        break;
      }
      case "open":
        ctx.moveTo(p.x - p.w / 2, p.y);
        ctx.ellipse(p.x, p.y, p.w / 2, p.h, 0, 0, Math.PI);
        ctx.closePath();
        ctx.fill();
        break;
    }
    ctx.restore();
  }
}
