# Pi Tracker Node Agent

Đây là khu vực phát triển mới, được tách biệt với mã nguồn cũ trong repository.

## Nguyên tắc

- Xây dựng lại từ đầu; không vá hoặc mở rộng kiến trúc Agent cũ.
- Mã nguồn cũ chỉ dùng để tham khảo hành vi, giao thức và bài học kỹ thuật khi cần.
- Không chỉnh sửa, di chuyển hoặc xóa mã nguồn cũ trong quá trình khởi tạo khu vực mới.
- Đối tượng mục tiêu ban đầu: người dùng phổ thông tự vận hành Pi Node trên máy tính cá nhân Windows 10/11 64-bit.
- Phương thức cài đặt mục tiêu: một lệnh PowerShell duy nhất để kiểm tra điều kiện, tải và chạy Docker Agent.
- Tuân thủ chính sách Pi Network và các yêu cầu bảo mật; không vượt cơ chế bảo vệ hoặc truy cập trái phép.
- Không bao gồm tính năng Remote Desktop.
- Chưa triển khai mã nguồn sản phẩm cho đến khi đặc tả và kiến trúc từng hạng mục được thống nhất.

## Trạng thái

**Workspace mới đã được tạo.** Chưa có mã nguồn Agent, Dockerfile, Docker Compose hoặc script cài đặt. Các nội dung này sẽ được thiết kế và thống nhất trước khi triển khai.

## Quy trình phát triển

1. Phân tích yêu cầu.
2. Thống nhất đặc tả và thiết kế.
3. Triển khai hạng mục đã được duyệt.
4. Kiểm thử và xác nhận.
