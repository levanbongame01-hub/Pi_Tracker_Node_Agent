# Pi Tracker Node Agent

Workspace duy nhất dùng để phát triển mới Pi Node Agent.

## Nguyên tắc

- Xây dựng mới hoàn toàn; không kế thừa, tìm lại, khôi phục hoặc tham chiếu mã nguồn cũ.
- Mã nguồn cũ đã được người dùng xóa khỏi repository và nằm ngoài phạm vi phát triển.
- Đối tượng mục tiêu ban đầu: người dùng phổ thông tự vận hành Pi Node trên Windows 10/11 64-bit.
- Mục tiêu triển khai sau này: một lệnh PowerShell kiểm tra điều kiện, tải và chạy Docker Agent; không giả định Docker Desktop đã được cài hoặc đang chạy.
- Toàn bộ tiến trình và dữ liệu thuộc Agent chạy/lưu trong Docker; không cài Windows Service, Security Broker hoặc tiến trình host phụ trợ.
- Người dùng chịu trách nhiệm bảo vệ máy tính, hệ điều hành và Docker. Agent vẫn bảo vệ danh tính, khóa riêng và giao thức ở cấp ứng dụng.
- Không bao gồm tính năng Remote Desktop.
- Phát triển theo từng hạng mục độc lập; chỉ triển khai chức năng sau khi đặc tả/phạm vi tương ứng được thống nhất.

## Trạng thái hiện tại

### Project Foundation

Đã tạo bộ khung Go gồm entry point, cấu hình log level, JSON logger, vòng đời tiến trình, unit tests, Dockerfile multi-stage và CI.

### Secure Storage và Agent Identity – đã tích hợp bước khởi tạo ban đầu

- App mở SecureStore từ hai đường dẫn Docker volume riêng: dữ liệu tại `/var/lib/pi-node-agent/data`, khóa wrapping tại `/var/lib/pi-node-agent/keys`.
- Lần chạy đầu, Agent tự tạo Agent ID bằng 32 byte ngẫu nhiên từ CSPRNG (hiển thị dạng hex 64 ký tự). Agent ID là định danh logic công khai, được lưu trong tệp metadata riêng.
- Agent tự tạo cặp khóa định danh Ed25519 độc lập với Agent ID. Private Key được mã hóa bằng AES-256-GCM và lưu trong SecureStore; public key được suy ra từ private key khi mở danh tính.
- Khi restart, Agent đọc lại Agent ID và khóa đã lưu, không tự tạo danh tính mới. Log khởi tạo chỉ công bố Agent ID và SHA-256 fingerprint của Public Key (đều là dữ liệu công khai), không ghi Private Key.
- Nếu metadata Agent ID bị mất trong khi thư mục dữ liệu còn file khác, metadata sai định dạng, khóa định danh bị thiếu đối với Agent ID đã tồn tại, hoặc dữ liệu mã hóa bị lỗi xác thực, Agent dừng khởi tạo thay vì âm thầm tạo danh tính/khóa thay thế.
- Cấu hình đường dẫn có thể đặt bằng `PI_AGENT_DATA_DIR` và `PI_AGENT_KEYS_DIR`; mặc định trỏ tới hai Docker volume đã khai báo.

Đây là bước khởi tạo và lưu trữ danh tính cục bộ; **chưa có đăng ký hồ sơ với Cloud, cấp Identity Certificate, xác minh peer hoặc tham gia Ring/P2P**. Khóa wrapping và dữ liệu mã hóa nằm ở hai volume riêng nhưng người có quyền quản trị Docker/host có thể đọc cả hai; Agent không cam kết chống lại môi trường host đã bị chiếm quyền.

### Docker volumes

Tệp `compose.yaml` khai báo hai named volumes riêng:

- `pi-node-agent-data`: vùng dữ liệu Agent.
- `pi-node-agent-keys`: vùng khóa lưu trữ Agent.

Container chạy bằng UID/GID không phải root (65532), filesystem gốc chỉ đọc, bỏ toàn bộ Linux capabilities và không mount Docker socket/host filesystem. Các thư mục volume được tạo sẵn trong image với quyền sở hữu phù hợp để Docker khởi tạo named volume.

Lệnh chạy từ thư mục này:

```powershell
docker compose up -d --build
```

Dừng container nhưng giữ dữ liệu:

```powershell
docker compose down
```

**Không dùng `docker compose down -v` nếu muốn giữ dữ liệu.** Lệnh đó xóa các named volumes do Compose quản lý. Quy trình uninstall chính thức sẽ được xây dựng riêng để chỉ xóa tài nguyên thuộc Pi Node Agent, không tác động Pi Core Team.

Kiểm thử named-volume persistence tự động trong CI được thực hiện bằng:

```bash
bash scripts/test-docker-volumes.sh
```

Bài kiểm thử dùng tên volume riêng biệt, không đụng tới volume triển khai thông thường; kiểm tra hai mount riêng, giữ nguyên Agent ID và Public Key fingerprint qua restart, tạo lại container, `docker compose down` rồi `up` không kèm `-v`. Bài kiểm thử còn xóa riêng volume khóa trong môi trường thử nghiệm để xác nhận Agent dừng do lỗi xác thực dữ liệu, không tự tạo khóa/danh tính thay thế. Script tự dọn các volume thử nghiệm của chính nó khi kết thúc.

Kết quả CI tự động không thay thế việc kiểm thử Docker Desktop trên máy Windows thực tế.

## Yêu cầu môi trường

- Go 1.23 trở lên để build/test local.
- Docker Engine/Desktop và Docker Compose v2 khi chạy bằng Compose.

## Build và kiểm thử local

Từ thư mục `pi_tracker_node_agent`:

```powershell
go test -race ./...
go vet ./...
go build ./cmd/agent
```

Trên Windows có Docker Desktop đang chạy, có thể kiểm tra named volumes bằng PowerShell (script tự tạo tên container/image/volume thử nghiệm riêng và tự dọn chúng):

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\test-docker-volumes.ps1
```

Script sẽ dừng nếu Docker Desktop chưa chạy; không cần quyền Administrator.
Build image từ thư mục này:

```powershell
docker build -t pi-node-agent:dev .
```

## Quy trình phát triển

1. Đọc `NHAT_KY_TINH_NANG_BO_SUNG.md` bản mới nhất trước khi thay đổi thiết kế/mã nguồn.
2. Đọc `NHAT_KY_CONG_VIEC_GPT.md` để tiếp tục đúng tiến độ.
3. Phân tích và thống nhất phạm vi hạng mục.
4. Triển khai riêng hạng mục đã duyệt.
5. Build, kiểm thử và báo kết quả thực tế.
6. Cập nhật nhật ký công việc; cập nhật nhật ký tính năng khi có quyết định mới được người dùng xác nhận.

### Pi Node Adapter – bộ khung hợp đồng dữ liệu nội bộ

Đã tạo package `internal/pinodeadapter` làm ranh giới nội bộ giữa nguồn trạng thái Pi Node đã được xác minh và phần còn lại của Agent.

- Hợp đồng `Adapter` nhận context và trả về một `Snapshot` có thời điểm thu thập, loại nguồn và các metric có kiểu dữ liệu rõ ràng: Block local, Block mạng, Sync Lag, RAM, Uptime và trạng thái cổng dịch vụ.
- Mỗi metric phải được đánh dấu `available` hoặc `unavailable`. Metric khả dụng bắt buộc có giá trị, thời điểm quan sát và nguồn `verified_read_only_api`; metric không khả dụng không được chứa giá trị, đồng thời phải nêu mã lý do cố định.
- Bộ kiểm tra snapshot từ chối dữ liệu mâu thuẫn, số thời lượng âm, giao thức/port không hợp lệ và bản ghi port trùng lặp.
- `UnavailableAdapter` hiện là adapter mặc định an toàn: không kết nối mạng, không dò host/Pi Node và không đọc bất kỳ tài nguyên bên ngoài nào; mọi metric được trả về là `source_not_configured`.
- Chưa có HTTP client, endpoint, cấu hình địa chỉ, port mapping hay tích hợp vào luồng chạy chính. Chỉ bổ sung nguồn thật sau khi xác minh tài liệu, route và hành vi chỉ đọc cụ thể.

Kiểm thử package bằng:

```powershell
go test -race ./internal/pinodeadapter
```

Đây mới là hợp đồng dữ liệu và bộ kiểm tra nội bộ; không phải chức năng giám sát Pi Node thực tế.

