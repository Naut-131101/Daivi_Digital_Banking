"use client";
// Robot DAIVI AI dạng 3D thật (chốt 07/12): dựng bằng three.js theo đúng robot gốc
//   thân hình quả trứng trắng bóng, cổ viền xanh, đầu tròn, tấm kính mặt đen bóng, tai nghe xanh có quai và micro,
//   hai tay ngắn có cổ tay xanh, logo D trên bụng (dán theo mặt cong của bụng).
// Vì là mô hình 3D nên khi xoay, cả người, đầu, mặt kính, logo D đều quay đúng phối cảnh, không bị méo.
// Cử động:
//   - xoay cả người qua trái, qua phải (chu kỳ khoảng 4,2 giây)
//   - 10 giây một lần, khoảng 3 giây người xoay một bên còn đầu quay ngược bên kia rồi trở lại
//   - bay lên xuống, hai tay buông xuôi đung đưa; khoảng 5 giây tay phải giơ lên vẫy chào một lần rồi hạ xuống
//   - 2,5 giây đổi nét mặt (bình thường, cười híp mắt, ngạc nhiên, nháy mắt, mắt trái tim, cười tươi, suy nghĩ), xen kẽ chớp mắt
//   - rê chuột / chạm vào thì vẫy tay và nháy mắt; khung chat đang trả lời thì giữ mặt suy nghĩ, trả lời xong thì cười
// Người dùng bật "giảm chuyển động" thì robot đứng yên. Máy không chạy được 3D (WebGL) thì hiện ảnh robot tĩnh.
// Chỉ vẽ khi robot đang nằm trong màn hình để đỡ tốn pin.
import { useEffect, useRef, useState } from "react";
import * as THREE from "three";
import { RoomEnvironment } from "three/examples/jsm/environments/RoomEnvironment.js";
import { DecalGeometry } from "three/examples/jsm/geometries/DecalGeometry.js";
import { FACE_CYCLE, drawFace, type FaceName } from "./botFaces";

// Kiểu BotMood: nét mặt do khung chat yêu cầu; "binh-thuong" nghĩa là để robot tự đổi nét mặt
export type BotMood = "binh-thuong" | "vui" | "suy-nghi" | "nhay-mat";

// Đường dẫn viết rõ để bản landing một file (single HTML) nhúng được ảnh
const LOGO = "/images/logo-d.png";
const STILL = "/images/daivi-ai/binh-thuong.png";
const WAVE_EVERY = 5; // giây giữa hai lần bắt đầu vẫy tay
const WAVE_S = 2.2; // một lần vẫy tay dài 2,2 giây
const FACE_EVERY = 2.5; // giây đổi nét mặt
const YAW0 = 0.18; // tư thế nghỉ hơi quay sang phải giống ảnh gốc

// Hàm buildRobot: dựng mô hình, trả về các bộ phận cần cử động
function buildRobot(face: THREE.CanvasTexture, logo: THREE.Texture) {
  const white = new THREE.MeshPhysicalMaterial({
    color: 0xf6f8fb,
    roughness: 0.28,
    clearcoat: 1,
    clearcoatRoughness: 0.12,
  });
  const blue = new THREE.MeshPhysicalMaterial({
    color: 0x3f7fe6,
    roughness: 0.3,
    clearcoat: 0.8,
  });
  const sky = new THREE.MeshPhysicalMaterial({
    color: 0x86cdf6,
    roughness: 0.22,
    clearcoat: 1,
  });
  const glass = new THREE.MeshPhysicalMaterial({
    color: 0x10172f,
    roughness: 0.08,
    metalness: 0.25,
    clearcoat: 1,
    clearcoatRoughness: 0.04,
  });
  const dark = new THREE.MeshPhysicalMaterial({
    color: 0x1b2131,
    roughness: 0.35,
    clearcoat: 0.6,
  });

  const root = new THREE.Group();
  const body = new THREE.Group();
  root.add(body);

  // Thân hình quả trứng
  const belly = new THREE.Mesh(new THREE.SphereGeometry(0.62, 64, 48), white);
  belly.scale.set(1, 1.12, 0.95);
  belly.position.y = 0.75;
  body.add(belly);
  // Logo D dán theo mặt cong của bụng
  body.updateMatrixWorld(true);
  const decal = new THREE.Mesh(
    new DecalGeometry(
      belly,
      new THREE.Vector3(0, 0.84, 0.56),
      new THREE.Euler(0, 0, 0),
      new THREE.Vector3(0.46, 0.45, 0.6),
    ),
    new THREE.MeshPhysicalMaterial({
      map: logo,
      transparent: true,
      roughness: 0.3,
      clearcoat: 1,
      polygonOffset: true,
      polygonOffsetFactor: -4,
    }),
  );
  body.add(decal);
  // Viền cổ xanh
  const collar = new THREE.Mesh(
    new THREE.TorusGeometry(0.43, 0.032, 16, 64),
    blue,
  );
  collar.rotation.x = Math.PI / 2;
  collar.scale.set(1, 0.95, 1);
  collar.position.y = 1.25;
  body.add(collar);

  // Tay: nhóm đặt ở vai để xoay quanh vai
  const makeArm = () => {
    const g = new THREE.Group();
    const upper = new THREE.Mesh(
      new THREE.CapsuleGeometry(0.12, 0.26, 8, 24),
      white,
    );
    upper.position.y = -0.22;
    g.add(upper);
    const cuff = new THREE.Mesh(
      new THREE.TorusGeometry(0.125, 0.03, 12, 40),
      blue,
    );
    cuff.rotation.x = Math.PI / 2;
    cuff.position.y = -0.4;
    g.add(cuff);
    const hand = new THREE.Mesh(new THREE.SphereGeometry(0.15, 32, 24), white);
    hand.position.y = -0.52;
    g.add(hand);
    return g;
  };
  const armL = makeArm();
  armL.position.set(-0.5, 1.12, 0.05);
  body.add(armL);
  const armR = makeArm();
  armR.position.set(0.5, 1.12, 0.05);
  body.add(armR);

  // Đầu: nhóm đặt ở cổ để đầu quay riêng
  const head = new THREE.Group();
  head.position.y = 1.3;
  body.add(head);
  const skull = new THREE.Mesh(new THREE.SphereGeometry(0.8, 64, 48), white);
  skull.scale.set(1.08, 0.92, 1);
  skull.position.y = 0.65;
  head.add(skull);
  // Tấm kính mặt: khối bầu dục đen bóng nhô ra phía trước
  const visorGeo = new THREE.SphereGeometry(1, 64, 48);
  const visor = new THREE.Mesh(visorGeo, glass);
  visor.scale.set(0.6, 0.56, 0.4);
  visor.position.set(0, 0.62, 0.5);
  head.add(visor);
  // Nét mặt: cùng hình khối với tấm kính, lớn hơn một chút, ảnh chiếu thẳng từ phía trước
  const faceGeo = visorGeo.clone();
  const pos = faceGeo.attributes.position,
    uv = faceGeo.attributes.uv;
  for (let i = 0; i < pos.count; i++) {
    const front = pos.getZ(i) > 0;
    uv.setXY(
      i,
      front ? (pos.getX(i) + 1) / 2 : 0,
      front ? (pos.getY(i) + 1) / 2 : 0,
    );
  }
  const faceMesh = new THREE.Mesh(
    faceGeo,
    new THREE.MeshBasicMaterial({
      map: face,
      transparent: true,
      depthWrite: false,
      toneMapped: false,
    }),
  );
  faceMesh.scale.set(0.603, 0.563, 0.403);
  faceMesh.position.copy(visor.position);
  head.add(faceMesh);

  // Tai nghe: hai chụp tai xanh, đệm trắng, quai trên đầu, micro bên phải
  for (const s of [-1, 1]) {
    const pad = new THREE.Mesh(
      new THREE.CylinderGeometry(0.3, 0.3, 0.08, 48),
      white,
    );
    pad.rotation.z = Math.PI / 2;
    pad.position.set(s * 0.84, 0.64, 0);
    head.add(pad);
    const cup = new THREE.Mesh(
      new THREE.CylinderGeometry(0.27, 0.25, 0.18, 48),
      sky,
    );
    cup.rotation.z = Math.PI / 2;
    cup.position.set(s * 0.95, 0.64, 0);
    head.add(cup);
    const ring = new THREE.Mesh(
      new THREE.TorusGeometry(0.15, 0.03, 12, 40),
      white,
    );
    ring.rotation.y = Math.PI / 2;
    ring.position.set(s * 1.045, 0.64, 0);
    head.add(ring);
  }
  const band = new THREE.Mesh(
    new THREE.TorusGeometry(0.96, 0.05, 16, 80, Math.PI),
    sky,
  );
  band.position.y = 0.64;
  band.scale.set(1, 0.98, 1);
  head.add(band);
  const top = new THREE.Mesh(
    new THREE.CapsuleGeometry(0.075, 0.34, 8, 24),
    white,
  );
  top.rotation.z = Math.PI / 2;
  top.position.y = 0.64 + 0.95;
  head.add(top);
  const boom = new THREE.Mesh(
    new THREE.TubeGeometry(
      new THREE.CatmullRomCurve3([
        new THREE.Vector3(1.0, 0.55, 0.05),
        new THREE.Vector3(0.98, 0.3, 0.3),
        new THREE.Vector3(0.75, 0.12, 0.62),
        new THREE.Vector3(0.5, 0.08, 0.76),
      ]),
      40,
      0.022,
      10,
    ),
    sky,
  );
  head.add(boom);
  const mic = new THREE.Mesh(
    new THREE.CapsuleGeometry(0.055, 0.12, 8, 20),
    dark,
  );
  mic.rotation.z = Math.PI / 2;
  mic.rotation.y = -0.5;
  mic.position.set(0.45, 0.08, 0.78);
  head.add(mic);

  return {
    root,
    body,
    head,
    armL,
    armR,
    mats: [white, blue, sky, glass, dark],
  };
}

// Component DaiviBot: robot 3D vừa khung chứa
export default function DaiviBot({
  mood = "binh-thuong",
  className,
}: {
  mood?: BotMood;
  className?: string;
}) {
  const box = useRef<HTMLDivElement>(null);
  const moodRef = useRef(mood);
  moodRef.current = mood;
  const [noGl, setNoGl] = useState(false);

  useEffect(() => {
    const el = box.current;
    if (!el) return;
    let renderer: THREE.WebGLRenderer;
    try {
      renderer = new THREE.WebGLRenderer({
        alpha: true,
        antialias: true,
        powerPreference: "low-power",
      });
    } catch {
      setNoGl(true);
      return;
    }
    renderer.setPixelRatio(Math.min(devicePixelRatio, 2));
    renderer.outputColorSpace = THREE.SRGBColorSpace;
    renderer.toneMapping = THREE.NeutralToneMapping;
    renderer.domElement.className = "dbot-c";
    el.appendChild(renderer.domElement);

    const scene = new THREE.Scene();
    const pmrem = new THREE.PMREMGenerator(renderer);
    const env = pmrem.fromScene(new RoomEnvironment(), 0.04).texture;
    scene.environment = env;
    scene.add(new THREE.HemisphereLight(0xffffff, 0x8aa0c8, 0.6));
    const sun = new THREE.DirectionalLight(0xffffff, 1.6);
    sun.position.set(-2, 4, 5);
    scene.add(sun);

    // Nét mặt vẽ lên canvas rồi dán lên tấm kính
    const fc = document.createElement("canvas");
    fc.width = fc.height = 512;
    const ctx = fc.getContext("2d")!;
    const faceTex = new THREE.CanvasTexture(fc);
    faceTex.colorSpace = THREE.SRGBColorSpace;
    const logoTex = new THREE.TextureLoader().load(LOGO);
    logoTex.colorSpace = THREE.SRGBColorSpace;
    logoTex.anisotropy = faceTex.anisotropy =
      renderer.capabilities.getMaxAnisotropy();
    const bot = buildRobot(faceTex, logoTex);
    scene.add(bot.root);

    // Bóng dưới chân
    const sc = document.createElement("canvas");
    sc.width = sc.height = 128;
    const sx = sc.getContext("2d")!,
      gr = sx.createRadialGradient(64, 64, 0, 64, 64, 64);
    gr.addColorStop(0, "rgba(10,30,70,0.45)");
    gr.addColorStop(1, "rgba(10,30,70,0)");
    sx.fillStyle = gr;
    sx.fillRect(0, 0, 128, 128);
    const shadow = new THREE.Mesh(
      new THREE.PlaneGeometry(1.5, 0.5),
      new THREE.MeshBasicMaterial({
        map: new THREE.CanvasTexture(sc),
        transparent: true,
        depthWrite: false,
      }),
    );
    shadow.rotation.x = -Math.PI / 2;
    shadow.position.y = -0.12;
    scene.add(shadow);

    const camera = new THREE.PerspectiveCamera(26, 282 / 360, 0.1, 50);
    camera.position.set(0, 1.55, 7.4);
    camera.lookAt(0, 1.36, 0);
    const fit = () => {
      const w = el.clientWidth || 84,
        h = el.clientHeight || 104;
      renderer.setSize(w, h, false);
      camera.aspect = w / h;
      camera.updateProjectionMatrix();
    };
    fit();
    const ro = new ResizeObserver(fit);
    ro.observe(el);

    const still = matchMedia("(prefers-reduced-motion: reduce)");
    const t0 = performance.now();
    const st = {
      waveFrom: t0 + 600 - WAVE_EVERY * 1000,
      nextWave: t0 + 600,
      blinkAt: t0 + 1600,
      blinkEnd: 0,
      hover: false,
      face: "",
      blink: -1,
      visible: true,
    };
    const host = el.parentElement;
    const enter = () => {
      st.hover = true;
      const n = performance.now();
      if (n - st.waveFrom > WAVE_S * 1000) {
        st.waveFrom = n;
        st.nextWave = n + WAVE_EVERY * 1000;
      }
    };
    const leave = () => {
      st.hover = false;
    };
    host?.addEventListener("pointerenter", enter);
    host?.addEventListener("pointerleave", leave);
    const io = new IntersectionObserver(([e]) => {
      st.visible = e.isIntersecting;
    });
    io.observe(el);

    let raf = 0;
    // Hàm frame: tính tư thế, nét mặt rồi vẽ
    const frame = (now: number) => {
      raf = requestAnimationFrame(frame);
      if (!st.visible) return;
      const calm = still.matches;
      const t = Math.max(0, now - t0) / 1000; // khung hình đầu có thể mang mốc thời gian sớm hơn t0
      if (!calm && now > st.nextWave) {
        st.waveFrom = now;
        st.nextWave = now + WAVE_EVERY * 1000;
      }
      if (now > st.blinkAt) {
        st.blinkEnd = now + 160;
        st.blinkAt = now + 2200 + Math.random() * 2000;
      }
      const w = (now - st.waveFrom) / 1000,
        waving = !calm && w >= 0 && w < WAVE_S;
      const env = waving ? Math.sin((w / WAVE_S) * Math.PI) : 0;

      // Xoay người: b là hướng của người (-1 trái ... 1 phải); đầu bình thường quay cùng hướng,
      // 10 giây một lần quay ngược hướng người khoảng 3 giây
      const b = calm ? 0 : Math.sin(t * 1.5);
      const ph = t % 10;
      const ease = (x: number) =>
        0.5 - 0.5 * Math.cos(Math.PI * Math.min(Math.max(x, 0), 1));
      const c = calm
        ? 1
        : ph < 6
          ? 1
          : ph < 7
            ? 1 - 2 * ease(ph - 6)
            : ph < 9
              ? -1
              : -1 + 2 * ease(ph - 9);
      const h = b * c;
      const bob = calm ? 0 : Math.sin(t * 2.2) * 0.06;
      bot.root.rotation.y = YAW0 + b * 0.6;
      bot.body.position.y = bob;
      bot.body.rotation.z = calm ? 0 : -b * 0.04 + env * Math.sin(w * 7) * 0.02;
      bot.head.rotation.y = (h - b) * 0.6;
      bot.head.rotation.z = (h - b) * -0.05;
      shadow.scale.setScalar(1 - bob * 1.2);

      // Tay phải: lúc không vẫy thì hạ xuống đung đưa giống tay trái (ngược nhịp như đi bộ); đến lượt vẫy thì giơ lên vẫy rồi hạ xuống
      const rest = 0.3 + (calm ? 0 : Math.sin(t * 1.7 + 1.2 + Math.PI) * 0.08),
        wave = 2.45 + Math.sin(w * Math.PI * 2 * 1.8) * 0.4;
      bot.armR.rotation.z = rest * (1 - env) + wave * env;
      bot.armL.rotation.z =
        -0.3 +
        (calm
          ? 0
          : Math.sin(t * 1.7 + 1.2) * 0.08 + env * Math.sin(w * 9) * 0.06);

      // Nét mặt
      const m = moodRef.current;
      const f: FaceName = st.hover
        ? "nhay-mat"
        : m !== "binh-thuong"
          ? m
          : calm
            ? "binh-thuong"
            : FACE_CYCLE[Math.floor(t / FACE_EVERY) % FACE_CYCLE.length];
      const k = now < st.blinkEnd ? 0.12 : 1;
      if (f !== st.face || k !== st.blink) {
        st.face = f;
        st.blink = k;
        drawFace(ctx, f, k);
        faceTex.needsUpdate = true;
      }

      renderer.render(scene, camera);
    };
    raf = requestAnimationFrame(frame);

    return () => {
      cancelAnimationFrame(raf);
      ro.disconnect();
      io.disconnect();
      host?.removeEventListener("pointerenter", enter);
      host?.removeEventListener("pointerleave", leave);
      scene.traverse((o) => {
        if (o instanceof THREE.Mesh) {
          o.geometry.dispose();
          (o.material as THREE.Material).dispose();
        }
      });
      faceTex.dispose();
      logoTex.dispose();
      env.dispose();
      pmrem.dispose();
      renderer.dispose();
      renderer.forceContextLoss();
      renderer.domElement.remove();
    };
  }, []);

  return (
    <div
      ref={box}
      className={"dbot" + (className ? " " + className : "")}
      aria-hidden="true"
    >
      {noGl && <img src={STILL} alt="" />}
    </div>
  );
}
