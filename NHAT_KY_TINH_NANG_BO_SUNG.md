# NHẬT KÝ TÍNH NĂNG BỔ SUNG
## Dự án Pi Node P2P Network – Pi Node Agent

Tài liệu này ghi lại các tính năng được bổ sung, thay đổi thiết kế, điều chỉnh kiến trúc và sửa lỗi của dự án. Mỗi bản ghi phản ánh quyết định và trạng thái tại thời điểm ghi nhận; **đã thống nhất không có nghĩa là đã triển khai hoặc kiểm thử xong**.

### Quy ước
Mỗi bản ghi gồm:
- **Ngày:** Ngày ghi nhận.
- **Hạng mục:** Thành phần hoặc tính năng liên quan.
- **Nội dung thay đổi:** Mô tả cụ thể.
- **Lý do:** Mục tiêu hoặc vấn đề cần giải quyết.
- **Trạng thái:** Đề xuất / Đã thống nhất / Đang triển khai / Đã hoàn thành / Đã kiểm thử.

Không xóa lịch sử cũ. Nếu quyết định thay đổi, tạo bản ghi mới và dẫn chiếu bản ghi trước đó.

---

## 2026-12-24 — Bản ghi #001: Định hướng tích hợp SoloHost

- **Hạng mục:** Phương thức cài đặt và phân phối Pi Node Agent.
- **Nội dung thay đổi:**
  - Định hướng đóng gói Pi Node Agent để có thể phân phối và cài đặt thông qua SoloHost trong Pi Desktop, thay vì chỉ yêu cầu người dùng chạy lệnh Docker thủ công.
  - Mục tiêu trải nghiệm: người dùng tìm ứng dụng trong Pi Desktop, xem thông tin, cài đặt và khởi chạy theo quy trình được SoloHost hỗ trợ.
  - Thiết kế cần tính đến cấu hình tự động, kiểm tra trạng thái sẵn sàng, lưu dữ liệu bền vững và cập nhật ứng dụng.
- **Lý do:** Giảm thao tác kỹ thuật cho người vận hành Pi Node, giúp việc cài đặt và bảo trì Agent thuận tiện hơn.
- **Trạng thái:** **Đã thống nhất định hướng; chưa triển khai, chưa kiểm thử.**
- **Công việc cần thực hiện:**
  1. Đọc và đối chiếu SoloHost Developer Contract cùng tài liệu chính thức hiện hành.
  2. Xác định cấu trúc manifest/đóng gói và cấu hình Docker Compose phù hợp.
  3. Bổ sung readiness probe, health check và xử lý trạng thái khởi động/lỗi.
  4. Kiểm tra cách Agent truy cập Pi Node local và các cổng dịch vụ trong môi trường SoloHost; không giả định `localhost` trong container tự động trỏ tới Pi Node.
  5. Đảm bảo volume và danh tính Node được lưu bền vững qua cập nhật hoặc khởi động lại.
  6. Cô lập tài nguyên và quyền truy cập để Agent không làm ảnh hưởng container Pi Node hiện có.
  7. Lập quy trình kiểm thử cài đặt, nâng cấp, khôi phục và gỡ cài đặt an toàn.

---

## Quy trình cập nhật nhật ký

Mỗi khi có tính năng mới hoặc thay đổi thiết kế được thống nhất, bổ sung một bản ghi mới với số thứ tự tiếp theo. Khi triển khai hoặc kiểm thử xong, cập nhật trạng thái của bản ghi tương ứng và nêu rõ phạm vi kiểm thử/kết quả; không đánh dấu hoàn thành chỉ dựa trên kế hoạch.
