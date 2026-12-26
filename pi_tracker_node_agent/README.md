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

### Pi Node Adapter – hợp đồng dữ liệu và Horizon monitoring tùy chọn

Package `internal/pinodeadapter` là ranh giới nội bộ giữa nguồn trạng thái Pi Node đã xác minh và phần còn lại của Agent.

- Hợp đồng `Adapter` nhận context và trả về `Snapshot` gồm Local Block, Network Block, Sync Lag (đơn vị ledgers), RAM, Uptime và trạng thái cổng dịch vụ.
- Mỗi metric có trạng thái `available` hoặc `unavailable`, thời điểm quan sát, đơn vị và mã lý do. Snapshot được kiểm tra tính nhất quán trước khi sử dụng.
- `UnavailableAdapter` vẫn là chế độ mặc định an toàn khi chưa cấu hình nguồn: không I/O, không dò host/Pi Node và không tạo số liệu giả.
- `HorizonAdapter` đã được triển khai ở cấp package. Adapter chỉ GET root `/` của `host.docker.internal` với port tường minh; từ chối URL chứa credentials/query/fragment, đường dẫn khác root và redirect. Timeout 5 giây, giới hạn response 1 MiB, yêu cầu HTTP 200 + JSON hợp lệ.
- Adapter đọc `core_latest_ledger` và `ingest_latest_ledger`; các metric không được Horizon root cung cấp (Network Block, RAM, Uptime, Service Ports) vẫn unavailable.
- HorizonAdapter đã được tích hợp vào App theo chế độ opt-in qua `PI_AGENT_HORIZON_ENDPOINT` và `PI_AGENT_HORIZON_POLL_INTERVAL`. Endpoint rỗng là mặc định, khi đó Agent không gửi request tới Pi Node. Khi được cấu hình, App lấy snapshot ngay lúc khởi động monitor rồi lặp theo chu kỳ; mặc định 60 giây, tối thiểu 30 giây.
- Compose chỉ chuyển tiếp biến môi trường; không publish port, không thêm host network, không sửa cấu hình Pi Node. Chỉ cấu hình endpoint khi host port Horizon đã được công khai/ánh xạ từ trước; Agent không tự mở port hoặc sửa firewall.
- Snapshot hiện được ghi structured log; chưa có Dashboard/API hoặc lưu lịch sử metrics. Chưa thử kết nối Pi Node thật hay Docker Desktop/Windows.
- Không sử dụng Horizon Admin `6060`, Stellar Core HTTP `11626`, PostgreSQL `5432`, Docker API, `docker exec`, volume, database, logs, filesystem hoặc secrets của Pi Core Team.

Kiểm thử package:

```powershell
go test -race ./internal/pinodeadapter
```

GitHub Actions run [#81](https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51937493300) completed/success: gofmt, `go test -race ./...`, vet, Go build, Docker image build, lifecycle smoke test và named-volume/fail-closed test đều đạt. Chưa kiểm thử Docker Desktop/Windows hoặc Pi Node thật.



### Cấu hình giám sát Horizon tùy chọn

Horizon monitoring **mặc định tắt**. Agent không tự tìm port, không tự bật Horizon, không thêm port mapping và không sửa firewall/cấu hình Pi Node.

Chỉ bật khi máy đã có sẵn host port mapping cho Horizon từ trước và bạn biết chính xác port đó. Ví dụ tài liệu Pi Core Team có cấu hình ánh xạ host `31401` tới cổng Horizon container `8000`; đây chỉ là ví dụ, không có nghĩa máy của bạn chắc chắn đang dùng port này.

Tạo file `.env` trong thư mục `pi_tracker_node_agent` (chỉ khi đã xác minh port host hiện có):

```dotenv
PI_AGENT_HORIZON_ENDPOINT=http://host.docker.internal:31401/
PI_AGENT_HORIZON_POLL_INTERVAL=60s
```

- Bỏ trống hoặc không khai báo `PI_AGENT_HORIZON_ENDPOINT`: không có request mạng nào tới Pi Node.
- Chu kỳ mặc định là 60 giây; không cho phép đặt thấp hơn 30 giây.
- Agent chỉ GET root Horizon, không đi qua HTTP proxy môi trường và không theo redirect.
- Nếu endpoint không truy cập được hoặc dữ liệu không hợp lệ, Agent ghi nhận lỗi thu thập; không tìm cổng khác và không thay đổi Pi Node.
- Hiện snapshot được ghi vào structured log của Agent; Dashboard/lưu lịch sử metrics chưa được triển khai.
- Việc cấu hình endpoint chỉ có ý nghĩa khi Pi Node đã công khai host port đó từ trước. Không chạy lệnh để mở port chỉ nhằm làm tính năng này hoạt động.

Khởi động/cập nhật Agent bằng Compose:

```powershell
docker compose up -d --build
```


### Kiểm tra cổng Horizon đã công khai (chỉ đọc, không thay đổi Pi Node)

Trước khi điền `PI_AGENT_HORIZON_ENDPOINT`, cần xác minh port mapping hiện có. Trên Windows PowerShell, chạy lệnh chỉ đọc sau:

```powershell
docker ps --format "table {{.Names}}\t{{.Ports}}"
```

Tìm dòng container Pi Node và xem cột `PORTS`:

- `0.0.0.0:31401->8000/tcp` hoặc `[::]:31401->8000/tcp`: host port 31401 đang bind trên các giao diện mạng; đây là mapping hiện có, không phải do Agent tạo. Cần hiểu rằng cổng này có thể truy cập từ máy khác tùy firewall/mạng.
- `127.0.0.1:31401->8000/tcp`: chỉ bind loopback của host. Chưa được giả định container Agent có thể truy cập qua `host.docker.internal`; cần kiểm thử riêng trước khi bật.
- Không có mapping host tới container port 8000: không cấu hình endpoint, giữ Horizon monitoring tắt.

Lệnh trên chỉ liệt kê metadata tên container và port mapping; không chạy lệnh bên trong Pi Node, không đọc volume/database/log/secret, không thay đổi hay khởi động lại container. Chỉ gửi lại dòng Pi Node (có thể che tên container nếu muốn); không gửi biến môi trường hoặc nội dung file cấu hình.

**Lưu ý:** Docker Desktop quy định `host.docker.internal` là tên truy cập dịch vụ trên host. Việc tên này phân giải được không tự tạo ra port mapping; một host port đang lắng nghe vẫn là điều kiện cần. Không dùng `docker exec`, không thêm `-p`, không sửa Compose Pi Node và không mở firewall để phục vụ Agent.
