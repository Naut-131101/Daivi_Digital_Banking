// Khi một trang đang tải (lần đầu vào trang đó): hiện logo trống đồng ở giữa
import { DrumSpinner } from "@/shared/app/Loading";

// Hàm Loading: hiện vòng quay logo trống đồng ở giữa màn hình trong lúc chờ
export default function Loading() {
  return (
    <main className="dv-center">
      <DrumSpinner size={110} />
    </main>
  );
}
