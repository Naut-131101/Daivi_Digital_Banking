// Bố cục chung cho các trang khách hàng: thêm nút trợ lý AI
import CustomerAi from "@/features/ai-assistant/CustomerAi";

// Hàm layout: bọc chung các trang bên trong (children là nội dung từng trang)
export default function CustomerLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <>
      {children}
      <CustomerAi />
    </>
  );
}
