# Pi Tracker Node Agent

Workspace duy nhất dùng để phát triển mới Pi Node Agent.

## Nguyên tắc

- Xây dựng mới hoàn toàn; không kế thừa, tìm lại, khôi phục hoặc tham chiếu mã nguồn cũ.
- Mã nguồn cũ đã được người dùng xóa khỏi repository và nằm ngoài phạm vi phát triển.
- Đối tượng mục tiêu ban đầu: người dùng phổ thông tự vận hành Pi Node trên Windows 10/11 64-bit.
- Mục tiêu triển khai sau này: một lệnh PowerShell kiểm tra điều kiện, tải và chạy Docker Agent; không giả định Docker Desktop đã được cài hoặc đang chạy.
- Tuân thủ chính sách Pi Network và yêu cầu bảo mật; không vượt cơ chế bảo vệ hoặc truy cập trái phép.
- Không bao gồm tính năng Remote Desktop.
- Phát triển theo từng hạng mục độc lập; chỉ triển khai chức năng sau khi đặc tả/phạm vi tương ứng được thống nhất.

## Trạng thái hiện tại – Project Foundation

Đã tạo bộ khung Go ban đầu gồm:

- Entry point tại `cmd/agent`.
- Đọc và kiểm tra cấu hình môi trường `PI_AGENT_LOG_LEVEL`.
- Logging JSON có cấu trúc bằng thư viện chuẩn `log/slog`.
- Vòng đời tiến trình có thể dừng qua SIGINT/SIGTERM hoặc context cancellation.
- Unit tests cho cấu hình và dừng ứng dụng.
- Dockerfile multi-stage, binary Linux tĩnh và chạy bằng user không phải root.
- GitHub Actions workflow chạy format check, test race, vet, build Go, build Docker image và smoke test vòng đời container (khởi động, nhận SIGTERM, thoát mã 0, log start/stop).

**Chưa triển khai:** Agent Identity/Key Management, P2P/libp2p, Ring, Storage, Pi Node Monitoring, subscription/service certificate, dashboard và PowerShell installer. Docker Compose chưa được thêm vì Foundation hiện chưa có dịch vụ phụ trợ cần phối hợp.

## Yêu cầu môi trường

- Go 1.23 trở lên để build/test local.
- Docker chỉ cần khi muốn build/chạy container.

## Build và kiểm thử local

Từ thư mục `pi_tracker_node_agent`:

```powershell
go test ./...
go vet ./...
go build ./cmd/agent
```

Chạy Agent:

```powershell
$env:PI_AGENT_LOG_LEVEL = "info"
go run ./cmd/agent
```

Dừng bằng Ctrl+C. Log được xuất dưới dạng JSON ra stdout.

## Build Docker image

Từ thư mục gốc repository:

```powershell
docker build -t pi-node-agent:dev -f pi_tracker_node_agent/Dockerfile pi_tracker_node_agent
```

Chạy container:

```powershell
docker run --rm pi-node-agent:dev
```

Container hiện chỉ chạy process nền tối thiểu và chờ tín hiệu dừng; chưa mở cổng mạng, không mount Docker socket và không truy cập dữ liệu Pi Node. CI kiểm tra container khởi động, nhận tín hiệu dừng, thoát với mã 0 và phát đủ log bắt đầu/kết thúc.

## Quy trình phát triển

1. Đọc `NHAT_KY_TINH_NANG_BO_SUNG.md` bản mới nhất trước khi thay đổi thiết kế/mã nguồn.
2. Đọc `NHAT_KY_CONG_VIEC_GPT.md` để tiếp tục đúng tiến độ.
3. Phân tích và thống nhất phạm vi hạng mục.
4. Triển khai riêng hạng mục đã duyệt.
5. Build, kiểm thử và báo kết quả thực tế.
6. Cập nhật nhật ký công việc; cập nhật nhật ký tính năng khi có quyết định mới được người dùng xác nhận.
