# NHẬT KÝ CÔNG VIỆC GPT – PI NODE AGENT

> Tài liệu bàn giao tiến độ công việc giữa các phiên GPT.  
> File này ghi **tiến độ thực hiện, trạng thái bàn giao và việc cần làm tiếp theo**; không thay thế `NHAT_KY_TINH_NANG_BO_SUNG.md`, là nguồn chính thức ghi các quyết định/tính năng kiến trúc đã được người dùng xác nhận.

## 1. Quy tắc bắt buộc trước khi làm việc

1. **Trước mọi công việc có liên quan đến kiến trúc, thiết kế, chỉnh sửa hoặc triển khai Pi Node Agent, GPT phải đọc phiên bản mới nhất của `NHAT_KY_TINH_NANG_BO_SUNG.md`.**
2. Đối chiếu đề xuất/công việc mới với các mục đã có để tránh lặp lại, mâu thuẫn hoặc vô tình khôi phục quyết định cũ đã bị thay thế.
3. Nếu nội dung đã được ghi: dẫn chiếu mục hiện có, chỉ đề xuất làm rõ khi thật sự cần; không tạo mục trùng.
4. Nếu có quyết định kiến trúc/tính năng mới được người dùng chốt: cập nhật nhật ký tính năng bổ sung trước hoặc đồng thời theo đúng quy trình; fetch file mới nhất và dùng SHA hiện hành khi cập nhật.
5. File nhật ký công việc GPT này chỉ ghi công việc đã làm, kết quả kiểm tra, trạng thái kiểm thử, vấn đề còn mở và bước bàn giao. Không tự biến ý tưởng chưa được người dùng duyệt thành quyết định chính thức.
6. Không tuyên bố đã triển khai, build hoặc kiểm thử thành công nếu chưa thực sự thực hiện và có kết quả xác nhận.
7. Làm từng hạng mục độc lập: phân tích → thống nhất → triển khai → kiểm thử → người dùng xác nhận → mới chuyển hạng mục tiếp theo. Giữ các module có ranh giới và giao diện rõ ràng để ghép sau.
8. Không chỉnh sửa, di chuyển hoặc xóa mã nguồn cũ ngoài phạm vi được người dùng cho phép.
9. **Không tự ý bổ sung yêu cầu hoặc quyết định còn thiếu trong nhật ký:** Khi trong quá trình phân tích/triển khai gặp tình huống nghiệp vụ, phạm vi, hành vi sản phẩm, quyền truy cập, chính sách hoặc quyết định kiến trúc mà nhật ký hiện hành chưa quy định đủ để kết luận, GPT phải tạm dừng phần bị ảnh hưởng, mô tả rõ tình huống/vướng mắc bằng ngôn ngữ dễ hiểu, nêu các hệ quả hoặc phương án cần cân nhắc và hỏi người dùng để cùng thống nhất. Không tự suy diễn, tự thêm yêu cầu hay ghi một giả định thành quyết định đã chốt. Sau khi người dùng xác nhận, mới cập nhật nhật ký phù hợp và tiếp tục.
10. **Phân biệt quyết định kỹ thuật được ủy quyền:** Người dùng không rành mã nguồn và đã giao GPT tự quyết định chi tiết triển khai kỹ thuật, thuật toán và lựa chọn kỹ thuật bên trong phạm vi yêu cầu đã thống nhất. GPT được chủ động chọn giải pháp kỹ thuật an toàn, phù hợp, giải thích ngắn gọn; nhưng quyền này không cho phép tự quyết định thay người dùng các điểm còn thiếu về mục tiêu nghiệp vụ, hành vi sản phẩm, phạm vi, quyền hạn, chính sách hoặc đánh đổi có ảnh hưởng đến yêu cầu. Nếu ranh giới chưa rõ, phải hỏi.
11. Khi hỏi người dùng, tránh yêu cầu họ chọn tên thư viện, thuật toán mật mã hoặc chi tiết mã nguồn nếu đó là phần kỹ thuật đã được ủy quyền. Hãy trình bày vấn đề theo tình huống thực tế, tác động đến cách Agent hoạt động và điều cần người dùng xác nhận.


## 2. Repository và khu vực phát triển

- Repository: [levanbongame01-hub/Pi_Tracker_Node_Agent](https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent)
- Branch làm việc: `main`
- Workspace phát triển mới: `pi_tracker_node_agent/`
- Nhật ký quyết định/tính năng chính: [NHAT_KY_TINH_NANG_BO_SUNG.md](./NHAT_KY_TINH_NANG_BO_SUNG.md)
- README workspace: [pi_tracker_node_agent/README.md](./pi_tracker_node_agent/README.md)
- Phạm vi mã nguồn: chỉ workspace mới; mã nguồn cũ đã bị xóa theo xác nhận của người dùng và tuyệt đối không được tìm lại/kế thừa.

### Phạm vi phát triển hiện hành

- Chỉ phát triển mới trong `pi_tracker_node_agent/`.
- Người dùng xác nhận mã nguồn cũ đã được xóa khỏi repository ngày 2026-12-26.
- Tuyệt đối không tìm kiếm, khôi phục, tham chiếu hoặc kế thừa mã nguồn cũ.

## 3. Kết quả rà soát trước khi bắt đầu Project Foundation

Ngày ghi nhận: 2026-12-26.

- Đã đọc phiên bản mới nhất của `NHAT_KY_TINH_NANG_BO_SUNG.md` trước khi lập nhật ký bàn giao.
- SHA nội dung nhật ký tính năng tại thời điểm rà soát: `1ade89b1d99bf1db03565807b75c09048c8ec3d4`.
- Đã đọc `pi_tracker_node_agent/README.md`:
  - Workspace mới đã tồn tại và được tách khỏi mã nguồn cũ.
  - README yêu cầu xây dựng lại từ đầu, không vá/mở rộng kiến trúc Agent cũ.
  - Chưa có mã nguồn Agent, Dockerfile, Docker Compose hoặc script cài đặt trong workspace.
  - Mục tiêu ban đầu: người dùng phổ thông chạy Pi Node trên Windows 10/11 64-bit; định hướng cài đặt bằng một lệnh PowerShell.
  - Không có tính năng Remote Desktop; tuân thủ chính sách Pi Network và không truy cập trái phép.
- Đã rà cây thư mục workspace mới: hiện chỉ có `README.md`.
- Người dùng xác nhận đã xóa mã nguồn cũ khỏi repository; chỉ sử dụng workspace mới. Không tìm lại hoặc kế thừa.
- Tệp đặc tả lớn ở repository có nội dung lịch sử/đề xuất cũ. Khi sử dụng phải đối chiếu nhật ký tính năng mới nhất, không mặc nhiên coi mọi nội dung trong tài liệu cũ là quyết định hiện hành.

## 4. Hạng mục đang thực hiện

### Hạng mục 1 – Project Foundation

**Mục tiêu:** tạo nền móng độc lập, tối thiểu và có thể build/test; chưa triển khai chức năng Identity, P2P, Ring hoặc Pi Node Monitoring.

Định hướng kỹ thuật đã được triển khai thành bộ khung ban đầu trong workspace mới (các chức năng Identity/P2P/Ring/Monitoring vẫn nằm ngoài phạm vi Foundation):
- Ngôn ngữ chính: Go; module dùng Go language version 1.23 và chỉ dùng thư viện chuẩn.
- Entry point: `cmd/agent/main.go`; cấu hình: `internal/config`; logging JSON: `internal/logger`; lifecycle: `internal/app`.
- Đọc biến `PI_AGENT_LOG_LEVEL` (mặc định `info`, cho phép `debug`, `info`, `warn`, `error`); giá trị không hợp lệ khiến chương trình dừng với lỗi cấu hình.
- Nhận SIGINT/SIGTERM qua `signal.NotifyContext`; ứng dụng kết thúc khi context bị hủy.
- Dockerfile multi-stage, binary Linux tĩnh, runtime `scratch`, user không phải root; không mở port, không mount Docker socket.
- Unit tests đã được thêm cho cấu hình và lifecycle; GitHub Actions workflow được thêm để chạy gofmt check, `go test -race`, `go vet` và build.
- Tất cả mã mới nằm trong `pi_tracker_node_agent/`; workflow CI nằm ở `.github/workflows/pi-node-agent-ci.yml`. Mã nguồn cũ không thuộc phạm vi và không được tham chiếu.

Cấu trúc dự kiến để tiếp tục thiết kế (chưa được tạo trên GitHub):
```text
pi_tracker_node_agent/
├── README.md
├── go.mod
├── go.sum
├── Dockerfile
├── docker-compose.yml
├── .dockerignore
├── .gitignore
├── cmd/
│   └── agent/
│       └── main.go
├── internal/
│   ├── app/
│   ├── config/
│   ├── logger/
│   └── runtime/
├── pkg/
├── deployments/
├── scripts/
└── tests/
```

Lưu ý: đây là đề xuất cấu trúc ban đầu, không phải cấu trúc đã triển khai hoặc đã được chốt bất biến. GPT tiếp theo cần rà soát nhu cầu thực tế, giữ đơn giản và giải thích các quyết định quan trọng trước khi tạo file.

## 5. Tiêu chí hoàn thành Hạng mục 1

- [x] Cấu trúc thư mục và ranh giới module Foundation đã được tạo theo hướng tối giản.
- [x] Go module khởi tạo, chưa cần dependency bên ngoài.
- [x] Entry point và kiểm tra cấu hình đã được xác nhận qua CI.
- [x] Đã thêm structured JSON logger; chưa tích hợp dữ liệu nhạy cảm.
- [x] Đã thêm context cancellation và xử lý SIGINT/SIGTERM; cần kiểm thử runtime thực tế.
- [x] Unit tests cho cấu hình và lifecycle đã chạy thành công với `go test -race ./...` trong CI run `51908883054`.
- [x] Docker image build thành công trong CI run `51908883054`.
- [x] Smoke test container trong CI run `51909305498`: container khởi động và ở trạng thái running; nhận SIGTERM qua `docker stop`; thoát với exit code 0; log có `agent_started` và `agent_stopped`.
- [x] README đã cập nhật hướng dẫn build/test/run local và Docker.
- [x] Người dùng đã xác nhận tiếp tục sau khi được thông báo kết quả Foundation; xem đây là chấp thuận chuyển sang Hạng mục 2 ngày 2026-12-26. Kiểm thử Windows thực tế sẽ thực hiện ở giai đoạn triển khai/installer.

Chỉ đánh dấu hoàn thành khi có kết quả thực tế; không đánh dấu chỉ vì đã viết mã.

## 6. Hạng mục tiếp theo – Identity & Security (đang phân tích, chưa triển khai)

- Người dùng đã đồng ý chuyển tiếp sau khi được báo cáo Foundation và các kết quả CI.
- Trước khi viết mã, cần hoàn tất đặc tả kỹ thuật dựa trên #049–#050, #061–#062, #067–#072; không tự đặt thêm chính sách nghiệp vụ còn thiếu.
- Người dùng đã ủy quyền GPT quyết định thuật toán và chi tiết kỹ thuật mật mã trong phạm vi yêu cầu đã thống nhất. Các vấn đề nghiệp vụ/chính sách chưa được nhật ký quy định phải được hỏi người dùng.
- Chính sách mất dữ liệu đã được người dùng chốt và ghi tại #075: Agent tự chịu trách nhiệm dữ liệu; nếu mất dữ liệu, người dùng tự xóa Agent cũ và cài mới; Agent mới có Agent ID/Key Pair mới, không khôi phục danh tính cũ. Không triển khai Identity Key recovery cho trường hợp mất toàn bộ dữ liệu.

### Các hạng mục sau (chưa bắt đầu)

1. P2P Core.
2. Ring Engine.
3. Network Scale và truyền thông liên Ring.
4. Storage.
5. Pi Node Monitoring & Services.
6. Integration, kiểm thử liên module và kiểm thử tải.

Thứ tự chi tiết có thể được điều chỉnh khi phân tích phụ thuộc kỹ thuật, nhưng phải làm từng hạng mục có kiểm soát và duy trì khả năng ghép module.

## 7. Bàn giao cho GPT phiên tiếp theo

Khi tiếp tục, GPT phải thực hiện theo thứ tự:

1. Đọc file này để nắm tiến độ.
2. **Đọc lại bản mới nhất của `NHAT_KY_TINH_NANG_BO_SUNG.md` trước khi đề xuất hoặc sửa bất kỳ nội dung kiến trúc/mã nguồn nào.** Không chỉ dựa vào SHA được ghi trong bản bàn giao vì file có thể đã thay đổi.
3. Kiểm tra GitHub workspace `pi_tracker_node_agent/` và các commit mới nhất để xác định công việc nào đã thực sự được thực hiện.
4. Tiếp tục đúng phần còn dang dở của Hạng mục 1; không tạo lại file hoặc ghi đè thay đổi đã có.
5. Trước khi ghi mã, trình bày ngắn gọn file sẽ tạo/sửa và mục đích; triển khai theo phạm vi đã thống nhất.
6. Build/test thực tế, báo kết quả đạt/chưa đạt và lỗi còn tồn tại.
7. Cập nhật file nhật ký công việc này sau mỗi mốc đáng kể; nếu phát sinh quyết định/tính năng mới đã được người dùng chốt thì cập nhật riêng nhật ký tính năng bổ sung theo quy tắc tại Mục 1.

**Trạng thái bàn giao hiện tại (2026-12-26):** Người dùng đã chấp thuận chuyển khỏi Foundation sang Identity & Security; Foundation được chấp thuận dựa trên kiểm thử tự động GitHub, còn kiểm thử Windows thực tế để ở giai đoạn installer. GitHub Actions run `51908883054` đã xác nhận thành công format check, `go test -race ./...`, `go vet ./...`, `go build ./cmd/agent` và Docker image build. Workflow mới run `51909305498` cũng hoàn thành thành công; bước `Smoke test Docker container lifecycle` xác nhận container khởi động và running, nhận SIGTERM qua `docker stop`, thoát exit code 0, đồng thời log có `agent_started` và `agent_stopped`. Như vậy, kiểm thử tự động trên GitHub đã xác nhận toàn bộ Foundation cơ bản và vòng đời container. Chưa kiểm thử trên máy Windows thực tế; đây là bước cần thực hiện trước phát hành/installer. README và workflow đã cập nhật. Người dùng xác nhận mã nguồn cũ đã xóa; tuyệt đối không tìm lại hoặc kế thừa. Foundation đã được người dùng chấp thuận chuyển sang Identity & Security; kiểm thử Windows thực tế vẫn để ở giai đoạn installer.


### Cập nhật ngày 2026-12-26 – Chính sách mất dữ liệu Agent

- Người dùng xác nhận Agent tự chịu toàn bộ trách nhiệm đối với dữ liệu của mình.
- Khi mất dữ liệu Agent, người dùng tự xóa Agent cũ và cài đặt lại; bản cài mới tạo Agent ID và Agent Key Pair mới, không khôi phục danh tính cũ.
- Quyết định nghiệp vụ đã được ghi vào `NHAT_KY_TINH_NANG_BO_SUNG.md` tại #075.
- Không triển khai cơ chế khôi phục Identity Private Key cho trường hợp mất toàn bộ dữ liệu.
- Lưu ý: không tự coi việc Agent mất kết nối là đã rời Ring; vẫn phải tôn trọng quy tắc #047. Chưa tự bổ sung giao thức thông báo rời Ring khi xóa Agent.


### Cập nhật ngày 2026-12-26 – Chốt nơi tạo Agent ID (Identity & Security)

- Người dùng xác nhận phương án A: Agent tự tạo Agent ID và Agent Key Pair trên máy khi khởi tạo/cài đặt lần đầu; không chờ Cloud cấp ID.
- Agent ID độc lập với cặp khóa. Agent đăng ký Agent ID và Agent Public Key lên Cloud kèm bằng chứng mật mã chứng minh quyền kiểm soát Agent Private Key.
- Cloud xác minh và tạo/lưu hồ sơ Agent chính thức; Cloud không tạo hoặc nắm giữ Agent Private Key.
- Nếu phát hiện va chạm Agent ID lúc đăng ký, tạo ID mới để đăng ký lại. Cơ chế xử lý bản sao cùng danh tính chạy đồng thời vẫn phải được đặc tả; không coi UNIQUE ID hoặc fingerprint phần cứng đơn lẻ là đủ chống nhân bản.
- Quyết định đã được ghi vào `NHAT_KY_TINH_NANG_BO_SUNG.md` tại #076 (commit `a9a29a71b686203258aa78991825688840d4b5cc`).
- Chưa triển khai mã Identity; bước tiếp theo là đặc tả quy trình sinh ID/khóa, bảo vệ khóa cục bộ, đăng ký/proof-of-possession và giao thức xác minh, sau đó mới triển khai module nhỏ kèm kiểm thử.


### Làm rõ ngày 2026-12-26 – Private Key không rời khỏi Agent

- Người dùng nhấn mạnh mục tiêu hệ thống phân tán và bảo mật thực sự: Agent không gửi Agent Private Key lên Cloud hoặc cho bất kỳ Agent/máy chủ nào.
- Đã làm rõ tại #076: Agent chỉ công bố Agent ID và Agent Public Key; khi cần chứng minh quyền sở hữu khóa, Agent ký challenge ngẫu nhiên và gửi chữ ký. Chữ ký là bằng chứng kiểm tra được bằng Public Key, không phải Private Key.
- Cloud chỉ lưu hồ sơ và xác minh chữ ký; không tạo, nhận, lưu hoặc có khả năng ký thay bằng Agent Private Key.
- Mọi payload, log, telemetry và kênh truyền phải tuyệt đối loại trừ Agent Private Key.
- Cập nhật nhật ký tính năng đã được ghi trên GitHub; chưa triển khai mã Identity.
- Bước tiếp theo: đặc tả cơ chế sinh Agent ID/Key Pair, lưu khóa cục bộ, giao thức challenge-response chống replay và đăng ký hồ sơ; sau đó triển khai từng module nhỏ và kiểm thử.

### Cập nhật ngày 2026-12-26 – Thống nhất nguyên tắc giảm request Cloud

- Người dùng đồng ý định hướng **Local-first, P2P-first, Cloud-minimal**: Agent tự xác minh dữ liệu có đủ bằng chứng; lưu cache cục bộ; trao đổi P2P; Cloud không tham gia mọi thao tác thông thường.
- Đã ghi quyết định vào nhật ký tính năng #077. Cache phải có phiên bản, nguồn và bằng chứng xác minh; đồng bộ ưu tiên delta/batch.
- Chưa chốt chu kỳ polling, thời hạn cache hoặc độ trễ chấp nhận được khi có thu hồi chứng chỉ; không tự đặt các con số này vì ảnh hưởng đến chính sách an toàn và nghiệp vụ.
- Workspace hiện vẫn chỉ có Project Foundation; **chưa viết mã Identity/P2P**. Các file Foundation đã được rà soát ở phiên này; không thay đổi mã nguồn.
- Bước tiếp theo: đặc tả kỹ thuật Identity theo nguyên tắc #077, bao gồm mô hình dữ liệu công khai/cache, kiểm tra chữ ký tại chỗ, proof-of-possession chống replay, và thiết kế cập nhật trạng thái chứng chỉ/thu hồi có phiên bản; sau đó mới tạo module nhỏ và kiểm thử.


### Cập nhật ngày 2026-12-26 – Bản sao lưu mã hóa có thể phục hồi trên Agent mới

- Người dùng xác nhận bản sao lưu thủ công phải cho phép một bản cài đặt Agent mới đọc, xác minh và phục hồi danh tính Agent cũ.
- Nếu không có bản sao lưu hợp lệ, mất vùng dữ liệu cũ vẫn dẫn đến tạo danh tính mới theo #075. Nếu phục hồi backup hợp lệ, Agent mới tiếp tục dùng Agent ID, khóa và chứng chỉ cũ.
- Backup phải có tính di động, không phụ thuộc duy nhất vào khóa DPAPI/OS/hardware gắn với máy cũ; nội dung nhạy cảm được mã hóa và khóa riêng không hiển thị hoặc truyền lên Cloud.
- Định hướng kỹ thuật: định dạng backup có phiên bản, AEAD, dẫn xuất khóa từ mật khẩu sao lưu đủ mạnh, kiểm tra toàn vẹn và tương thích/di trú định dạng có kiểm soát.
- Quyết định được ghi tại #078 trong `NHAT_KY_TINH_NANG_BO_SUNG.md`.
- Chưa viết mã. Trước triển khai cần đặc tả xử lý bản sao cùng danh tính hoạt động đồng thời, định dạng backup/version migration, nhập và xác minh backup, lỗi mật khẩu hoặc dữ liệu hỏng.


### Cập nhật ngày 2026-12-26 – Thay đổi chính sách: gỡ cài đặt xóa toàn bộ dữ liệu, không sao lưu

- Người dùng thay đổi quyết định trước đó về backup: để đơn giản và tránh lạm dụng, Pi Node Agent **không có chức năng sao lưu hoặc khôi phục**.
- Khi gỡ cài đặt Agent, quy trình phải xóa toàn bộ vùng dữ liệu riêng của Agent, bao gồm danh tính/khóa riêng, chứng chỉ, dữ liệu Ring/membership, cache và trạng thái lưu cục bộ.
- Sau khi cài đặt lại, Agent tạo Agent ID và Agent Key Pair mới; không phục hồi danh tính cũ.
- Phân biệt gỡ cài đặt với restart/update/upgrade: các thao tác restart và cập nhật bình thường phải giữ nguyên dữ liệu và danh tính.
- Quyết định mới được ghi tại #079 trong `NHAT_KY_TINH_NANG_BO_SUNG.md`, commit `83e9758e9c3f467ce58d21406af49105617dd114`; mục #078 đã được đánh dấu hết hiệu lực và chỉ giữ lịch sử tối thiểu.
- Chưa triển khai hoặc kiểm thử quy trình gỡ cài đặt/xóa volume dữ liệu. Chưa thay đổi mã nguồn.
- Bước tiếp theo: tiếp tục đặc tả Identity & Security theo chính sách hiện hành; khi đến hạng mục installer/uninstaller, thiết kế thao tác xóa đúng tài nguyên thuộc Agent, không ảnh hưởng Docker/volume của Pi Core Team theo #011.


### Phân công trách nhiệm kỹ thuật ngày 2026-12-26 – Mật mã và bảo vệ dữ liệu

- Người dùng xác nhận giao ChatGPT toàn quyền quyết định các chi tiết kỹ thuật về mật mã, quản lý khóa và biện pháp bảo vệ trong phạm vi các yêu cầu nghiệp vụ đã thống nhất.
- ChatGPT chịu trách nhiệm lựa chọn thuật toán, thư viện, giao thức, cách lưu trữ khóa, mã hóa dữ liệu, xác minh và kiểm thử bảo mật; sẽ giải thích kết quả bằng ngôn ngữ dễ hiểu, không yêu cầu người dùng chọn các chi tiết kỹ thuật chuyên môn.
- Quyền quyết định này không cho phép tự ý thay đổi chính sách nghiệp vụ, quyền hạn, phạm vi dữ liệu, mô hình tin cậy hoặc đánh đổi bảo mật/riêng tư. Nếu phát sinh lựa chọn làm thay đổi các nội dung đó, phải trình bày rõ và xin người dùng xác nhận trước.
- Chính sách hiện hành tiếp tục theo #069–#079: private key không rời Agent; dữ liệu nhạy cảm được bảo vệ khi lưu; không có backup/restore; gỡ cài đặt xóa dữ liệu Agent; restart/update phải giữ nguyên danh tính.
- Chưa có thay đổi mã nguồn trong cập nhật này.


### Cập nhật ngày 2026-12-26 – Tách quyền tham gia P2P khỏi chứng chỉ gói dịch vụ

- Người dùng xác nhận: một Agent sau khi máy chủ công nhận danh tính hợp lệ đã có quyền tham gia mạng P2P và tự chọn Ring theo quy tắc chung, kể cả khi chưa đăng ký gói và chưa được cấp Service Certificate.
- Agent chưa có Service Certificate hoặc Service Certificate hết hạn vẫn được tham gia P2P/Ring, điểm danh, đồng bộ và hỗ trợ Agent khác. Service Certificate chỉ kiểm soát quyền cung cấp dịch vụ dành cho người sở hữu gói (ví dụ giám sát/trạng thái Pi Node).
- Khi người dùng đăng ký gói sau này, quyền dịch vụ được kích hoạt/cấp trên danh tính Agent hiện tại; không tạo lại Agent ID/key pair và không phải gia nhập lại mạng.
- Việc được công nhận danh tính không miễn trừ thủ tục admission/đồng thuận Ring. Agent vẫn phải tuân thủ quy tắc Ring hiện hành.
- Đã ghi quyết định nghiệp vụ tại #080 trong `NHAT_KY_TINH_NANG_BO_SUNG.md`.
- Chưa thay đổi mã nguồn; chưa triển khai/kiểm thử giao thức cho Agent chưa có Service Certificate.


### Cập nhật ngày 2026-12-26 – Chốt ranh giới Docker-only và trách nhiệm bảo vệ máy người dùng

- Người dùng xác nhận toàn bộ chương trình và dữ liệu thuộc Pi Node Agent phải nằm trong Docker; không chạy thêm bất kỳ chương trình, Windows Service, Security Broker hoặc tiến trình nền riêng nào bên ngoài Docker.
- Người dùng xác nhận việc bảo vệ máy tính, hệ điều hành, tài khoản và Docker khỏi bị tấn công là trách nhiệm của chính người dùng. Pi Node Agent không phát triển phần mềm bảo vệ host và không cam kết chống lại kẻ tấn công đã chiếm quyền quản trị host/Docker.
- Phân định trách nhiệm: Agent vẫn chịu trách nhiệm bảo mật ở cấp ứng dụng/giao thức (không làm lộ Agent Private Key, xác thực Agent/chữ ký, kiểm soát quyền và bảo vệ giao tiếp P2P); người dùng chịu trách nhiệm bảo vệ môi trường chạy.
- Đề xuất Windows Security Broker trước đó đã bị người dùng từ chối; không triển khai Broker, Windows Service phụ hoặc IPC host-container.
- Đã ghi quyết định thành mục #081 trong `NHAT_KY_TINH_NANG_BO_SUNG.md`. Không thay đổi mã nguồn trong lần cập nhật này.
- Đã làm mới kiểm tra các file Foundation trong `pi_tracker_node_agent/`; workspace vẫn chỉ có Project Foundation, chưa có module Identity/Storage. Các file hiện tại không bị chỉnh sửa.
- Trạng thái: ranh giới kiến trúc/trách nhiệm đã thống nhất; chi tiết lưu trữ khóa và dữ liệu trong Docker vẫn cần được đặc tả theo các yêu cầu hiện hành, đặc biệt đối chiếu #069 (bảo vệ dữ liệu nhạy cảm khi lưu), #076 (private key không rời Agent), #079 (gỡ cài đặt xóa dữ liệu, không backup/restore) và #081 (không có tiến trình ngoài Docker).
- Bước tiếp theo: thiết kế phương án lưu trữ Identity/Storage hoàn toàn trong Docker, không thêm thành phần host; trình bày ranh giới bảo vệ và giới hạn rõ ràng trước khi tạo module. Chưa có build/test mới vì chưa thay đổi mã nguồn.


### Cập nhật ngày 2026-12-26 – Khởi tạo module lưu trữ mã hóa hoàn toàn trong Docker

- Đã đọc lại bản mới nhất của nhật ký tính năng (#069, #075–#081) và nhật ký công việc trước khi triển khai. Đã kiểm tra Git tree hiện hành; workspace trước thay đổi chỉ có Foundation, không có Identity/Storage. Không truy cập hoặc kế thừa mã nguồn cũ.
- Theo #081, không tạo Windows Security Broker, Windows Service, tiến trình host hoặc IPC host-container. Dữ liệu/khóa do Agent quản lý được định hướng lưu trong các Docker volume riêng.
- Đã thêm `internal/securestore/store.go` và `store_test.go`:
  - AES-256-GCM từ thư viện chuẩn Go, nonce ngẫu nhiên 96-bit cho mỗi bản ghi, xác thực AEAD trước khi trả plaintext.
  - Khóa wrapping ngẫu nhiên 256-bit được lưu riêng trong thư mục khóa; dữ liệu mã hóa ở thư mục dữ liệu khác. API yêu cầu hai thư mục độc lập/không lồng nhau.
  - AAD ràng buộc Agent ID và tên bản ghi; kiểm tra phiên bản file, giới hạn tên tệp, từ chối symlink và quyền file quá rộng; ghi file tạm rồi rename nguyên tử.
  - Thêm test cho đọc sau khi mở lại Store, không lộ plaintext trên đĩa, ràng buộc Agent ID, chống sửa ciphertext và ngăn đường dẫn traversal/thư mục lưu trữ lồng nhau.
- Các commit thêm mã: `9d4bb9aaab344997972f7962867327140e68bf1b` và `f958a2dbc6596134f226e2212bbe1deafb7bb008`.
- GitHub Actions CI đã được kích hoạt cho cả hai commit nhưng tại thời điểm ghi nhận vẫn ở trạng thái queued; **chưa có kết quả test/build xác nhận**, không tuyên bố đã kiểm thử thành công.
- Phạm vi còn thiếu: Store chưa được nối vào App/Identity; chưa có Docker Compose khai báo hai named volumes, chưa có quy trình tạo Agent ID/Key Pair, chưa có tích hợp quản lý khóa định danh, và chưa kiểm thử restart/update/uninstall trên Docker/Windows thực tế.
- Giới hạn quan trọng: tách key volume khỏi data volume giảm việc vô tình đặt khóa cạnh ciphertext nhưng không tạo ranh giới chống lại host/Docker administrator; người có quyền quản trị Docker và đọc cả hai volume có thể lấy khóa và dữ liệu. Điều này phù hợp ranh giới trách nhiệm #081. Cơ chế hiện tại không dùng OS Broker/DPAPI/TPM, không có backup/restore và không hứa xóa vật lý forensic.
- Bước tiếp theo: chờ CI hoàn tất; sửa lỗi nếu có. Sau đó thiết kế cấu hình Docker named volumes và tích hợp Store có kiểm soát vào lifecycle, vẫn giữ dữ liệu tồn tại qua restart/update và chỉ xóa khi uninstall có chủ đích.


### Cập nhật ngày 2026-12-26 – Khai báo Docker named volumes và hardening container

- Trước khi làm tiếp đã đọc lại feature log hiện hành (SHA `e7f61dd0c0354f738e89a9c3b3276bc5ade89cf3`), work log hiện hành (SHA `30d6c9918c9f47b14294aec6e5ea8cfc034253be`) và kiểm tra Git tree. Xác nhận hai CI trước cho SecureStore đều completed/success:
  - `9d4bb9aaab344997972f7962867327140e68bf1b`: success.
  - `f958a2dbc6596134f226e2212bbe1deafb7bb008`: success.
- Đã thêm `pi_tracker_node_agent/compose.yaml`:
  - Hai named volumes riêng: `pi-node-agent-data` và `pi-node-agent-keys`.
  - Container chạy UID/GID 65532, read-only root filesystem, drop toàn bộ Linux capabilities, `no-new-privileges`, giới hạn PID, không publish port, không mount Docker socket/host filesystem.
  - Restart policy `unless-stopped`; `docker compose down` giữ volumes. Không dùng `down -v` nếu muốn giữ dữ liệu.
- Cập nhật Dockerfile tạo sẵn hai mount point và đặt quyền sở hữu cho UID/GID 65532 để Docker khởi tạo named volume theo quyền không-root.
- Cập nhật README hướng dẫn Compose và nói rõ storage chưa được nối vào App/lifecycle; không tuyên bố persistence đã được kiểm thử thực tế.
- Các commit:
  - Dockerfile: `5c7d623ace3839a191097e5b75565ae1f74b9a11`
  - Compose: `553a46d1f3a5e6535ca1a15b43a9c64767d42a91`
  - README: `f6eeb81817c03ff6860ab56af361bf63a5c7e225`
- CI cho ba commit này đã được tạo và lúc ghi nhận còn queued; chưa có kết quả xác nhận cho Compose/Dockerfile mới.
- Giới hạn: Compose chỉ khai báo volumes; App hiện vẫn là process nền chờ dừng, chưa gọi SecureStore và chưa sinh Agent identity. Chưa có installer/uninstaller chính thức. Uninstall phải được thiết kế riêng để xóa đúng volumes Agent, không xóa tài nguyên Pi Core Team. Không có backup/restore theo #079.
- Bước tiếp theo sau khi CI xanh: tích hợp SecureStore vào App với cấu hình đường dẫn cố định trong Docker; sau đó tạo Agent ID và Ed25519 identity key pair lần đầu khởi tạo, lưu private key trong SecureStore. Trước khi triển khai phần Identity cần thiết kế schema/version và kiểm thử tạo mới/restart, bảo đảm không tự tạo lại danh tính khi dữ liệu đã tồn tại.

### Cập nhật ngày 2026-12-26 – Tích hợp SecureStore và khởi tạo Agent Identity cục bộ

- Trước khi thay đổi đã đọc lại feature log #076–#081 và work log mới nhất; kiểm tra Git tree và các file App/Config/SecureStore/Docker hiện hành. Không truy cập, khôi phục hoặc kế thừa mã nguồn cũ.
- Đã xác nhận cả ba CI run của Dockerfile, Compose và README đều completed/success:
  - [Dockerfile CI](https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51927488261)
  - [Compose CI](https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51927491505)
  - [README CI](https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51927495442)
- Đã bổ sung module `internal/identity`:
  - Agent tự sinh Agent ID gồm 32 byte ngẫu nhiên CSPRNG, mã hóa hiển thị hex; ID được tạo độc lập với cặp khóa.
  - Agent tự tạo cặp khóa định danh Ed25519; private key được lưu trong SecureStore dưới dạng mã hóa AES-256-GCM. Public key được suy ra từ private key đã giải mã.
  - Agent ID là metadata công khai trong Docker data volume; không phải bí mật và không chứa private key.
  - Khi restart, Agent nạp lại đúng Agent ID/key pair. Nếu metadata bị thiếu trong khi thư mục dữ liệu còn nội dung, metadata sai định dạng, hoặc bản ghi khóa không xác thực được, quá trình khởi tạo dừng fail-closed, không âm thầm tạo danh tính thay thế.
- Đã nối App vào SecureStore/Identity; cấu hình đường dẫn qua `PI_AGENT_DATA_DIR` và `PI_AGENT_KEYS_DIR`, mặc định khớp hai mount point trong Compose. App giữ handle danh tính trong vòng đời tiến trình.
- Đã thêm unit tests cho tạo danh tính, chữ ký Ed25519, giữ nguyên Agent ID/public key sau lần mở lại, từ chối thay thế danh tính khi metadata bị mất và lỗi metadata không hợp lệ; cập nhật kiểm thử App/Config.
- Đã cập nhật README và trạng thái triển khai các mục #076, #081 trong feature log. Không phát sinh quyết định nghiệp vụ mới.
- Các commit chính của phần triển khai: `e5242a8e7d1da0b072534941acdea623cef2b911` (identity module), `8b40b07873f8d2a245e407ea694c96a1d624c25e` (identity tests), `db7a5d9325a6b58e075fd48202e359c850e05678` / `e5adc7af11e59351aa5f60703f98f32b6811d65b` (config), `aa3a27ab23d9f82df97f874898ad20cf8cca37ab` (App lifecycle), `5858ec9c57c31fc9f1cc7ca761411d30a7e90da6` (README), `fa7f24291f68c992934e8f7d642d85e4cdc8a94` (feature log).
- **Trạng thái kiểm thử phần Identity:** CI cuối cùng đã completed/success tại [run 51928616647](https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51928616647). Các bước Verify formatting, `go test -race ./...`, `go vet ./...`, `go build ./cmd/agent`, Docker image build và Docker lifecycle smoke test đều thành công. Trong quá trình kiểm tra, CI trước đó phát hiện lỗi gofmt và bài test shutdown chưa gửi cancel trước khi chờ; đã sửa cả hai, sau đó chạy lại toàn bộ pipeline và xác nhận xanh.
- Giới hạn/phạm vi chưa làm: chưa có Cloud registration, Identity Certificate, peer challenge-response/proof-of-possession, chống clone ở cấp mạng, Ring membership, P2P transport hoặc X25519/envelope encryption. Chưa kiểm thử Docker named-volume persistence qua restart/update thực tế; CI mới kiểm tra compile/unit tests và Docker smoke lifecycle.
- Bước kế tiếp: kiểm tra CI của các commit mới; sửa lỗi nếu có. Khi CI xanh, rà soát kỹ luồng khởi tạo và kiểm thử thực tế với hai Docker volume, đặc biệt trường hợp mất một volume/khóa, trước khi chuyển sang giao thức đăng ký và xác thực danh tính với Cloud.


- Cập nhật CI: bước kiểm tra định dạng hiện in rõ danh sách file chưa gofmt nếu có lỗi, giúp chẩn đoán nhanh hơn. Commit cấu hình CI: `e0eb6aaed0f78342e637b9d6edaaa6c4c3d345da`.
- Commit sửa căn chỉnh gofmt: `02d3836a63dd4aaf17f03668189f6ed347a6d030`; commit sửa thứ tự cancel trong test lifecycle: `07bcd2a329ba11120193dff19582494aff7208cd`.

### Bổ sung rà soát an toàn danh tính – không tự tạo lại khóa khi Agent ID đã tồn tại

- Sau khi CI run `51928616647` xanh, rà soát logic mất dữ liệu phát hiện một trường hợp cần siết chặt: nếu Agent ID còn nhưng bản ghi private key bị mất, phiên bản trước có thể tự sinh key mới dưới cùng Agent ID. Điều này không phù hợp chính sách mất khóa/dữ liệu tại #075 và có thể làm thay đổi chủ thể mật mã của một Agent đã tồn tại.
- Đã sửa `identity.Initialize`: chỉ được tạo cặp Ed25519 trong lần khởi tạo đầu tiên khi chính Agent ID vừa được tạo trong cùng lần chạy. Nếu Agent ID đã tồn tại mà bản ghi private key không còn, Agent dừng fail-closed và không tự thay khóa.
- Đã thêm unit test cho trường hợp xóa bản ghi private key trong khi Agent ID còn; cập nhật README và feature log #076 để phản ánh chính sách này.
- Các commit sửa: `9b4ae6a0243818bd17d76ad1807701b071f053b7` (logic), `8b619a0f9ea174adc279fd426093275331620d62` (test), `e454976f7227b265eb649452c34a4115ed3b06da` (README), `18b37496481db0d11ebfae665bf5aa2f89fea162` (feature log).
- **Trạng thái CI của phần siết chặt này:** đã completed/success tại [run 51928780063](https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51928780063). Verify formatting, `go test -race ./...` (bao gồm test không tự sinh lại private key), `go vet`, Go build, Docker image build và Docker lifecycle smoke test đều thành công.

### Kiểm thử Docker named-volume persistence – triển khai bài test tích hợp

- Đã đọc lại feature log, work log, Compose, Dockerfile, App, Config, Identity và SecureStore trước khi thay đổi; kiểm tra HEAD hiện hành. Không truy cập mã nguồn cũ.
- Đã điều chỉnh Compose để tên hai named volume có thể được override bằng `PI_AGENT_DATA_VOLUME` và `PI_AGENT_KEYS_VOLUME`; mặc định khi người dùng triển khai vẫn là `pi-node-agent-data` và `pi-node-agent-keys`. Bài kiểm thử dùng tên riêng biệt, tránh tác động tới volume triển khai thông thường.
- App log thêm Agent ID và SHA-256 fingerprint của Public Key khi Identity sẵn sàng. Đây là dữ liệu công khai; tuyệt đối không log Private Key hoặc secret.
- Thêm `scripts/test-docker-volumes.sh` để kiểm tra:
  1. Khởi tạo lần đầu và xác nhận hai volume mount vào đúng hai đường dẫn riêng.
  2. Restart container và so sánh Agent ID + Public Key fingerprint.
  3. Force recreate container và so sánh danh tính.
  4. `docker compose down` rồi `up` không có `-v`, xác nhận volume còn và danh tính không đổi.
  5. Xóa riêng key volume trong môi trường thử nghiệm, giữ data volume; xác nhận Agent không thể giải mã record và dừng fail-closed, không công bố Identity Ready/không tạo khóa định danh thay thế.
- Script có trap tự xóa đúng hai volume thử nghiệm mang tên riêng khi kết thúc; không mount hoặc thao tác bất kỳ tài nguyên Pi Core Team nào.
- Đã thêm bước chạy script vào GitHub Actions và cập nhật README cùng trạng thái #081 trong feature log. CI mới đang chờ kết quả; chưa tuyên bố kiểm thử named-volume đã thành công.
- Các commit chính: `b0f650e4d3bc94c04b000c716dce8c596ec8e281` (Compose volume names configurable), `16c13bd6d9772b57c950fe52d2296be53e7aa351` (public-key fingerprint), `b9702dfcf19bfa637182c903ac27ae2f07b11d9d` (App identity log), `15945e4795154fdd1f26bd1b02286b21273335c0` (integration test), `7e21bebf151aa4e2804c209ca5cd69c9a40aaf3e` (CI step), `f5e0a0e26e74569523902e102217df210d9e9a69` (README), `703f4dc00d0cc1e3c6907bbc6a5b939a1189bd6e` (feature log).
- **Kết quả CI cuối cùng:** completed/success tại [run 51930102163](https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51930102163). Verify formatting, `go test -race ./...`, `go vet`, Go build, Docker image build, Docker lifecycle smoke test và bài kiểm thử named-volume đều thành công.

### Kết quả kiểm thử named volumes – CI xác nhận thành công

- Run cuối cùng trên commit `e67f071e7e71ac4f0005fc3e3d4cf4e7b763d3c9`: [GitHub Actions 51930102163](https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51930102163), trạng thái completed/success.
- Log thực tế xác nhận:
  - Hai named volume riêng được mount đúng vào `/var/lib/pi-node-agent/data` và `/var/lib/pi-node-agent/keys`.
  - Agent ID và SHA-256 fingerprint Public Key giữ nguyên qua restart container.
  - Danh tính giữ nguyên qua force recreate container.
  - Danh tính và cả hai volume giữ nguyên qua `docker compose down` rồi `up` không dùng `-v`.
  - Sau khi xóa riêng wrapping-key volume trong môi trường thử nghiệm, Agent báo `encrypted record authentication failed`, dừng khởi tạo và không phát `agent_identity_ready`; không tạo khóa/danh tính thay thế.
  - Script dùng volume name riêng theo CI run và tự dọn volume thử nghiệm, không thao tác volume triển khai thật.
- Trong quá trình làm đã xử lý hai lỗi của bài test: (1) CI phát hiện import chưa theo gofmt, đã sửa; (2) Compose logs không cung cấp log theo cách script ban đầu giả định, chuyển sang đọc trực tiếp `docker logs`; đồng thời dùng `docker run` riêng cho kiểm thử mất key volume để tránh ảnh hưởng restart policy của service. Bản cuối đã chạy xanh.
- Đã cập nhật trạng thái #081 trong feature log: persistence qua các vòng đời container nêu trên đã được kiểm thử CI thành công.
- Giới hạn còn lại: đây là kiểm thử Docker Engine trên GitHub Actions Linux runner, chưa phải kiểm thử Docker Desktop/Windows trên máy người dùng. Chưa có installer/uninstaller chính thức. Không tuyên bố đã xác minh thao tác người dùng trên Windows.
- Commit cập nhật trạng thái feature log: `b739648306d8a0a3ce7a3ebf0793eca59a3fe8bf`.

### Chuẩn bị kiểm thử trực tiếp trên Windows Docker Desktop

- Vì GitHub Actions chạy Docker Engine trên Linux và không thể thay thế kiểm thử Docker Desktop trên máy Windows của người dùng, đã thêm script PowerShell `scripts/test-docker-volumes.ps1`.
- Script tự sinh project/container/image/tên volume duy nhất; do đó không dùng container `pi-node-agent`, image `pi-node-agent:local` hoặc hai volume mặc định của bản triển khai, tránh đụng tới Agent người dùng đang chạy.
- Script kiểm tra Docker Desktop đang hoạt động, tạo identity, xác minh mount data/key riêng, đối chiếu Agent ID + Public Key fingerprint qua restart/recreate/down-up, rồi kiểm tra mất riêng key volume phải fail-closed. Script tự dọn chỉ các tài nguyên thử nghiệm và khôi phục biến môi trường của PowerShell process.
- Compose được bổ sung biến override cho image/container name; mặc định triển khai người dùng không đổi (`pi-node-agent:local`, `pi-node-agent`). README có lệnh chạy script từ thư mục `pi_tracker_node_agent`: `powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\test-docker-volumes.ps1`.
- CI trên phiên bản gồm Compose override và script PowerShell vẫn completed/success tại [run 51930365545](https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51930365545). CI Linux đã chạy thành công bài test Bash named-volume; **CI không thực thi script PowerShell**.
- Các commit bổ sung: `cab60eece99de3e2a5eef5eca4a4c0eb136d2e2d` (Compose image/container override), `0723d342435393e9e2de5a0d09cc46311945bd8d` (PowerShell test script), `5de6ce04bfab362b56bf765b91fb84ad943dbd1c` (README command), `1aecd67ad171588370589da060bb86c9cc07688f` (feature log).
- **Trạng thái:** kiểm thử Linux CI thành công; script Windows đã chuẩn bị nhưng chưa được chạy trên Docker Desktop Windows. Cần người dùng chạy script trên máy Windows và gửi lại kết quả trước khi đánh dấu kiểm thử Windows hoàn tất.


### Cập nhật ngày 2026-12-26 – Chốt trạng thái bàn giao trước bước tiếp theo

- Đã đọc lại nhật ký tính năng mới nhất `NHAT_KY_TINH_NANG_BO_SUNG.md`, SHA nội dung: `ad072a56e4f7b525c42f41b2acee743dd29f8f8c`; đối chiếu mục #081 và xác nhận ranh giới Docker-only cùng trạng thái triển khai vẫn đúng như đã thống nhất.
- Đã đọc lại toàn bộ phần bàn giao gần nhất của nhật ký công việc. Hạng mục gần nhất đã hoàn tất trong môi trường CI Linux: SecureStore, Agent Identity cục bộ, hai Docker named volumes và bài kiểm tra persistence/fail-closed.
- GitHub Actions Linux đã xác nhận bài kiểm tra named-volume thành công; các lần restart, recreate và Compose down/up không xóa volume giữ nguyên Agent ID + Public Key fingerprint. Khi mất riêng key volume, Agent dừng fail-closed và không tự tạo danh tính thay thế.
- Script PowerShell `scripts/test-docker-volumes.ps1` đã được chuẩn bị để kiểm tra trên Windows/Docker Desktop, nhưng **chưa được chạy trên máy Windows của người dùng**. Không coi đây là kiểm thử Windows đã đạt.
- Bước đang chờ: người dùng chạy script PowerShell từ thư mục `pi_tracker_node_agent` khi Docker Desktop đang hoạt động và gửi lại toàn bộ kết quả. Chưa chuyển sang triển khai Cloud registration/Identity Certificate trước khi nhận phản hồi hoặc thống nhất hướng tiếp theo.
- Không có thay đổi mã nguồn trong lần cập nhật nhật ký này; không phát sinh quyết định kiến trúc/tính năng mới, vì vậy không cần thêm mục mới vào nhật ký tính năng.

### Cập nhật ngày 2026-12-26 – Chốt phạm vi Pi Node Adapter chỉ đọc

- Người dùng xác nhận Pi Node Agent **chỉ đọc thông số và trạng thái Pi Node**, không điều khiển hoặc can thiệp vào Pi Node.
- Đã ghi quyết định này thành mục #082 trong `NHAT_KY_TINH_NANG_BO_SUNG.md`, làm rõ rằng Agent chỉ lấy metric qua phương thức quan sát bên ngoài đã được xác minh và được người dùng cho phép.
- Phạm vi cấm gồm: gửi lệnh thay đổi trạng thái; start/stop/restart/update Pi Node; sửa cấu hình, dữ liệu, port, firewall; truy cập hoặc mount volume/database/tệp cấu hình nội bộ/secret; đọc Node Seed/private key; dùng `docker exec` hoặc Docker API để truy cập/quản trị container Pi Core Team.
- Metric không có nguồn đọc hợp lệ hoặc không thể lấy an toàn theo hướng chỉ đọc phải hiển thị không khả dụng/chưa có dữ liệu; không được lách quyền hoặc tạo số liệu giả.
- Quyết định #082 cụ thể hóa và giới hạn #002/#012, đồng thời phải tuân thủ #011 và #081. Không thay đổi mã nguồn trong lần này; Pi Node Adapter, endpoint cụ thể và kiểm thử thực tế vẫn chưa được triển khai.
- Feature log sau cập nhật có content SHA: `f4427346c21fceba1eb670d6c26b3751d53ee1c0`; commit: `553190d8bf5ebcbef15dbfc9f12bd11b7ca8fb56`.

### Cập nhật ngày 2026-12-26 – Chốt phương án kết nối giám sát Pi Node trong Docker độc lập

- Đã đọc lại feature log và work log mới nhất trước khi ghi nhận quyết định; không sửa mã nguồn.
- Theo ủy quyền của người dùng, ChatGPT chọn mô hình **Agent chạy độc lập trong Docker + kênh outbound chỉ đọc tùy chọn** để lấy trạng thái Pi Node.
- Agent không có Docker socket/API, không truy cập container/volume/database/filesystem/config/secret của Pi Core Team, không cài tiến trình trên host và không mở cổng inbound trên Agent.
- Chỉ khi một endpoint trạng thái bên ngoài được xác minh, được người dùng chủ động bật/cung cấp và truy cập được mà không sửa tài nguyên Pi Core Team, Agent mới được gửi HTTP(S) GET/HEAD tới các route đọc trạng thái đã allowlist. Không hỗ trợ phương thức ghi/điều khiển; không tự dò cổng, tự bật API, tự sửa firewall/port mapping hoặc theo redirect sang đích khác. Cần giới hạn timeout/phản hồi, xác minh TLS và tránh log bí mật.
- Làm rõ: HTTP request/response vẫn có dữ liệu đi-về ở tầng mạng; tính “chỉ đọc” được thực thi ở quyền/hành động ứng dụng, không phải một chiều vật lý. Không được coi mọi HTTP/JSON endpoint là read-only nếu chưa kiểm tra từng route và hành vi.
- Nếu không có endpoint đáp ứng điều kiện an toàn mà không can thiệp Pi Node, metric liên quan sẽ hiển thị “Chưa có dữ liệu/Không khả dụng”; không tìm cách lách giới hạn.
- Đã ghi quyết định thành mục #083 trong feature log. Chi tiết truy cập endpoint trên Docker Desktop/Windows vẫn phải kiểm tra ở giai đoạn Adapter; chưa xác minh endpoint thực tế, chưa triển khai hay kiểm thử kết nối.
- Feature log sau cập nhật: content SHA `24c7147aca23a3edbdc08d3fcad68771970d2fd4`; commit `b72532085d57e3c5727dcf3d913500c694bcf537`.

### Cập nhật ngày 2026-12-26 – Triển khai bộ khung Pi Node Adapter

- Đã đọc lại feature log/work log mới nhất và kiểm tra các tệp App, Config, Identity, SecureStore, Compose, Dockerfile và CI trước khi thêm mã.
- Tạo `pi_tracker_node_agent/internal/pinodeadapter/adapter.go`: interface Adapter, Snapshot và kiểu metric có trạng thái/nguồn/thời điểm/lý do; gồm Block local, Block mạng, Sync Lag, RAM, Uptime và cổng dịch vụ.
- Tạo `adapter_test.go` với kiểm thử adapter chưa cấu hình nguồn, hủy context, snapshot hợp lệ, dữ liệu available không có nguồn xác minh, metric unavailable mang giá trị, thời lượng âm và port trùng.
- Adapter mặc định không thực hiện I/O, không gọi mạng, không dò host/Pi Node; trả về tất cả metric là `source_not_configured`. Không có HTTP client hoặc endpoint thật.
- Cập nhật README để mô tả phạm vi và lệnh kiểm thử.
- Commit mã adapter gần nhất: `415d7ea64eba77f128b4be414bbe1ef5719f75cf`; commit unit tests gần nhất: `e04efa14c20a8b8096afc2955005428c7c60c24d`; commit README: `a740e956e02da8ad7b3229e0ae6dffd3e2402037`.
- Đã ghi mục #084 vào feature log; commit `b210fcb224e2ee43a11855dffc62d9e34e8ce922`, content SHA `45c395a94106b7c3cb342df01899aa4c15d7747d`.
- **Trạng thái kiểm thử:** Đã chạy cục bộ bằng Go 1.23: `go test -race ./...`, `go vet ./...` và `go build ./...` thành công trong package adapter độc lập. GitHub Actions run #54 hoàn tất thành công: gofmt, `go test -race ./...`, `go vet ./...`, build Go, build Docker image, smoke test container lifecycle và named-volume/fail-closed test đều đạt. Chưa kiểm thử trên Docker Desktop/Windows của người dùng hoặc Pi Node thực tế.
- **Bước kế tiếp:** sau khi hợp đồng ổn định, khảo sát tài liệu/API chính thức và xác minh endpoint chỉ đọc cụ thể. Không bật kết nối cho đến khi có căn cứ.


- GitHub Actions run #54: https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51935832644 (completed/success).


### Cập nhật 2026-12-26 – Khảo sát nguồn Horizon và triển khai HorizonAdapter

- Đọc lại nhật ký tính năng/công việc mới nhất trước khi tiếp tục; rà soát App, Config, Compose, README, CI và package `internal/pinodeadapter`. Không truy cập hoặc kế thừa mã nguồn cũ.
- Khảo sát repository/tài liệu chính thức `PiCoreTeam/pi-node-docker`:
  - Horizon lắng nghe cổng container `8000`; ví dụ chính thức ánh xạ host `31401:8000`.
  - Tài liệu phân biệt Horizon HTTP `8000` với Horizon Admin `6060`, Stellar Core HTTP `11626` và PostgreSQL `5432`; chỉ Horizon HTTP root được chọn làm nguồn quan sát.
  - Script `node-status` dùng GET `http://localhost:8000/` và đọc `core_latest_ledger`, `ingest_latest_ledger`, `history_latest_ledger`. Không dùng các phần script truy cập `/info`, `/peers`, Supervisor, logs hoặc filesystem.
- Tạo `internal/pinodeadapter/horizon.go` và `horizon_test.go`. Adapter giới hạn host `host.docker.internal`, port cấu hình tường minh, root path; chỉ GET, không body, không redirect, timeout 5 giây, response tối đa 1 MiB, kiểm tra status/Content-Type/JSON/field bắt buộc.
- Snapshot dùng Core Latest Ledger cho Local Block; Sync Lag là độ chênh ledger tuyệt đối (đơn vị ledgers). Network Block, RAM, Uptime và Service Ports được giữ unavailable vì Horizon root không cung cấp căn cứ phù hợp.
- Kiểm thử ban đầu phát hiện lỗi gofmt và một số lỗi biểu diễn kiểu Sync Lag/redirect test; đã sửa và chạy lại pipeline. Không che giấu các lần CI thất bại ban đầu; kết quả cuối cùng là GitHub Actions [run #60](https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51936860937), completed/success: formatting, race tests, vet, build, Docker image, lifecycle smoke test và named-volume/fail-closed test đều đạt.
- Các commit chính:
  - `2665d58adb4e76064efbff4f27f3d5bf2ac40b3f`: thêm HorizonAdapter.
  - `ff030ff7a68dbaa44e0600f6714f698d6e6bc0cc`: thêm kiểm thử HorizonAdapter.
  - `56078c4a75394ff238bddfa7aa6cfd0f9f04717c`, `07b6598d57e8c93528dd2d9c80071ca672a0f70e`, `90f72e3e1a67ef9a76d74faf60a93e86a79b67ae`: sửa kiểu Sync Lag và định dạng mã.
- Đã cập nhật mục #085 trong nhật ký tính năng; commit `2a6eb57ae6caf1dbea5385af545a1014515d41fa`.
- **Ranh giới chưa triển khai:** HorizonAdapter chưa được nối vào App lifecycle; chưa thêm biến môi trường, chu kỳ thu thập, cấu hình Compose hay port mapping. Chưa gửi request đến Pi Node thật, chưa xác nhận host port 31401 hoặc port nào khác đã được công khai trên máy người dùng, chưa kiểm thử Windows/Docker Desktop. Không thay đổi cấu hình Pi Node hoặc tài nguyên Pi Core Team.
- **Bước kế tiếp:** tích hợp tùy chọn qua cấu hình Agent (mặc định tắt), sau đó kiểm tra khả năng truy cập endpoint hiện có mà không tự mở port hoặc sửa cấu hình Pi Node. Chỉ bật sau khi xác nhận host port đã tồn tại; nếu không, để metric unavailable.


### Bổ sung hardening HorizonAdapter – loại bỏ HTTP proxy môi trường

- Rà soát đường kết nối host gateway phát hiện Go HTTP transport mặc định có thể sử dụng proxy môi trường. Đã đổi sang transport clone với `Proxy = nil`, để request tới `host.docker.internal` đi trực tiếp, không bị chuyển qua proxy.
- Thêm unit test kiểm tra cấu hình transport không có Proxy.
- CI cho commit cuối cùng [run #62](https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51937036551) completed/success: gofmt, `go test -race ./...`, vet, build, Docker image, lifecycle smoke test và named-volume/fail-closed đều đạt.
- Commit thay đổi transport: `76c0bf3bf48a07acb4a8a5f7f0e2d4fb2ca6f816`; commit unit test proxy: `b59d232aa388e889219c911b76c8c1d723660421`.


### Cập nhật 2026-12-26 – Tích hợp HorizonAdapter vào vòng đời App theo chế độ opt-in

- Đọc lại feature log/work log và các tệp App, Config, main, Compose, adapter, tests, README trước khi tích hợp.
- Thêm cấu hình:
  - `PI_AGENT_HORIZON_ENDPOINT`: mặc định rỗng; rỗng nghĩa là monitoring disabled và không request mạng.
  - `PI_AGENT_HORIZON_POLL_INTERVAL`: mặc định `60s`; từ chối dưới `30s`.
- Nối Config → main → `app.NewWithPiNodeMonitoring` → HorizonAdapter. Khi endpoint được cấu hình hợp lệ, App lấy snapshot ngay lần đầu rồi lặp theo chu kỳ; structured log snapshot hoặc cảnh báo lỗi. Context cancellation dừng vòng lặp. Khi endpoint không cấu hình, App log monitoring disabled và không tạo HTTP client/request tới Pi Node.
- Compose chỉ truyền hai biến môi trường; không có `ports`, host network, Docker socket hoặc mount Pi Core Team. `.env` đã được .gitignore loại trừ.
- README có hướng dẫn cấu hình tùy chọn, nhấn mạnh port `31401` chỉ là ví dụ theo tài liệu chính thức và chỉ dùng khi host mapping đã tồn tại; không tự mở port.
- CI cuối cùng [run #81](https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51937493300) completed/success trên commit `78ca7a933d482170902539f05eb97d657fe59813`: gofmt, `go test -race ./...`, `go vet ./...`, build Go, Docker image, lifecycle smoke test và named-volume/fail-closed đều đạt.
- Trong quá trình tích hợp, CI phát hiện lỗi helper test-only bị dùng trong production Horizon package; đã sửa bằng metric literal ở adapter. Các lần CI trước đó cũng phát hiện format chưa gofmt; đã chỉnh và chạy lại. Không coi các run thất bại trung gian là thành công.
- **Giới hạn hiện tại:** Chưa có port host được xác nhận trên máy người dùng; endpoint mặc định vẫn tắt. Chưa gửi request tới Pi Node thật, chưa kiểm thử Windows/Docker Desktop hoặc Pi Node thực tế. Snapshot mới ghi structured log, chưa có Dashboard/API hoặc lịch sử lưu trữ.
- Đã ghi mục #086 vào feature log; commit `2c5498a3a805009624a635f09e3a51517776cde5`.
- **Bước kế tiếp:** xác minh trên tài liệu và môi trường Windows Docker Desktop cách endpoint Horizon host port hiện có được truy cập từ container Agent mà không thay đổi Pi Node. Sau đó mới yêu cầu người dùng cung cấp/kiểm tra port đã có; nếu không có, giữ monitoring disabled.


### Cập nhật 2026-12-26 – Xác minh điều kiện kết nối host gateway trên Docker Desktop

- Đọc lại feature log/work log mới nhất (#086), HorizonAdapter, tests, Compose và README trước khi tiếp tục.
- Đối chiếu tài liệu Docker Desktop chính thức:
  - `host.docker.internal` là DNS name dành cho container truy cập dịch vụ trên host; nó không tự tạo port mapping.
  - Host chỉ có thể chuyển tiếp tới Horizon nếu Pi Node đã publish container port 8000 ra một host port.
  - Port mapping mặc định không chỉ định host IP có thể bind trên mọi giao diện (`0.0.0.0`/IPv6), do đó không thể gọi nó là loopback-only. Docker hỗ trợ bind `127.0.0.1` để giới hạn truy cập host-local; khả năng container khác truy cập mapping loopback cần được kiểm thử riêng, không suy đoán.
- Đối chiếu Pi Core Team repository hiện tại: Horizon HTTP ở container port 8000, ví dụ host mapping 31401:8000; Horizon Admin 6060, Stellar Core HTTP 11626 và PostgreSQL 5432 không thuộc phạm vi Agent. Pi Core Team mô tả Horizon HTTP là public-facing, nhưng Agent không thay đổi hay tạo thêm exposure.
- Không dùng Docker API, docker exec, volume, DB, logs, filesystem, secrets hoặc sửa Pi Node. Agent vẫn không tự dò cổng và không tự mở port.
- Cập nhật README với bước kiểm tra metadata port mapping bằng lệnh chỉ đọc `docker ps --format "table {{.Names}}\t{{.Ports}}"`; phân biệt bind all interfaces, loopback-only và không có mapping. Đây là lệnh người dùng tự chạy một lần trên host, không phải tiến trình/agent/helper được cài hoặc chạy nền.
- Tài liệu tham khảo: Docker Desktop networking/how-tos, Docker Engine port publishing, PiCoreTeam/pi-node-docker README và node-status docs.
- **Trạng thái:** Chưa biết port mapping trên máy người dùng; chưa kiểm thử host.docker.internal → Pi Node thực tế. Horizon endpoint vẫn mặc định rỗng và monitoring tắt. Không được bật endpoint chỉ dựa trên ví dụ 31401.
- README commit: `88f75dabcf3ad79a2b59952b21d8033b017eafc7`.
- **Bước kế tiếp:** nhờ người dùng chạy đúng một lệnh đọc metadata trong README và gửi riêng dòng Pi Node; sau đó đánh giá port mapping hiện hữu. Nếu không có mapping an toàn/phù hợp, giữ monitoring disabled, không sửa Pi Node.


## 2026-12-26 — Windows native CI: phân tích lỗi permission sau directory sync
- Run #89: Linux job hoàn tất thành công (gofmt, tests, vet, build, Docker build, lifecycle và volume/fail-closed tests). Windows job đã vượt qua lỗi `dir.Sync()` sau khi có build-tag implementation riêng, nhưng lộ ra khác biệt Unix mode bits/Windows ACL: `Mode().Perm()&0077` không phải phép kiểm tra ACL Windows; các test identity/securestore bị từ chối.
- Đã tách permission helpers theo nền tảng: Unix vẫn đặt và kiểm tra mode riêng tư; Windows native build dùng ACL kế thừa, không kiểm tra Unix mode bits và không tuyên bố tự harden ACL. Phạm vi triển khai vẫn là Linux Docker volumes theo #081; CI Windows chỉ kiểm tra tính tương thích native, không thay thế kiểm thử Docker Desktop của người dùng.
- Đã ghi nhận #087 trong feature log. Các thay đổi không chạm thuật toán AES-GCM, định dạng ciphertext, khóa Agent hay fail-closed.
- **Trạng thái:** Các commit sửa permission vừa được đẩy; cần chờ CI mới. Chưa xác nhận Windows tests/vet/exe build đạt. Run #89 Linux job xanh, Windows job thất bại trước thay đổi permission helpers.
- **Tiếp theo:** theo dõi CI mới; nếu Windows test vẫn fail, đọc log cụ thể và sửa đúng nguyên nhân. Sau khi CI hai nền tảng xanh, mới cân nhắc bước Docker Desktop; không bật Horizon endpoint khi chưa biết port mapping host hiện hữu.


## 2026-12-26 — Xác nhận CI Linux + Windows thành công
- GitHub Actions run #95, commit `3e875933e7356f727ce759daf499aa6f780ef3a7`, completed/success: https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51939096916
- Linux job: gofmt, `go test -race ./...`, `go vet ./...`, Go build, Docker image build, container start/stop smoke test, named-volume persistence/recreate và thử mất key volume để xác nhận fail-closed đều thành công.
- Windows job: `go test ./...`, `go vet ./...`, build `pi-node-agent.exe` đều thành công.
- Kết luận: native Windows Go compatibility và Linux Docker CI đã đạt trong runner CI. Điều này chưa chứng minh Docker Desktop trên máy người dùng hoặc kết nối Pi Node thực tế; PowerShell Docker-volume test trên máy người dùng vẫn chưa có kết quả. Không được bật Horizon endpoint khi chưa xác minh port mapping hiện có.
- Đã cập nhật trạng thái kiểm thử trong mục #087 của feature log.
- **Bước kế tiếp:** mở rộng kiểm thử Docker build đa kiến trúc Linux `amd64` + `arm64`, vì Dockerfile hiện mới build theo kiến trúc mặc định của builder. Sau đó mới quay lại Docker Desktop test; không thay đổi Pi Node hay host.


## 2026-12-26 — Mở rộng kiểm thử Docker đa kiến trúc
- Đã điều chỉnh Dockerfile dùng builder native của máy CI (`BUILDPLATFORM`) và cross-compile binary Linux theo `TARGETARCH`, tránh đóng gói nhầm binary amd64 vào image arm64.
- Đã thêm bước Docker Buildx xuất OCI image đa nền tảng `linux/amd64` + `linux/arm64` vào CI; vẫn giữ Docker image build/load hiện tại và lifecycle smoke test để kiểm tra runtime amd64.
- Đây là kiểm thử bổ sung cho khả năng triển khai trên máy chủ ARM64 (ví dụ máy chủ ARM), không thay đổi kiến trúc bảo mật, dữ liệu, mạng hoặc quyền truy cập Pi Node.
- **Trạng thái:** Commit Dockerfile `d710357605c0851951a18c417046d816c85ae273`; workflow `00ecd1d953b427fafd679b96c29d89d1f05710ee`. Cần chờ CI xác nhận build manifest OCI cho cả hai kiến trúc.


## 2026-12-26 — Kết quả CI #97 và kiểm thử runtime ARM64
- Run #97 (`00ecd1d953b427fafd679b96c29d89d1f05710ee`) completed/success: https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51939490617
- Linux: gofmt, race tests, vet, Go build, Docker image, Buildx OCI multi-platform build `linux/amd64` + `linux/arm64`, container lifecycle smoke, named-volume persistence và key-loss fail-closed đều đạt.
- Windows: unit tests, vet và build `.exe` đều đạt.
- **Giới hạn kết luận:** Build đa kiến trúc thành công chứng minh hai image target build được, chưa chứng minh runtime ARM64 thực tế; Windows native CI cũng không thay thế Docker Desktop/WSL2 trên máy người dùng. Việc build/test ARM64 ở CI không tự động mở rộng danh sách hệ điều hành/phần cứng được hỗ trợ chính thức (#010).
- Đã bổ sung QEMU vào workflow và thêm bước build + chạy thử container ARM64 dưới QEMU, kiểm tra log `agent_started`/`agent_stopped` và exit code sạch. Workflow commit `c8b3c66784df36a7838930cc4b621ccac81f99e7`.
- **Trạng thái:** Chờ CI mới xác nhận ARM64 emulated runtime; không tuyên bố đã đạt trước khi job kết thúc. Sau đó quay lại kiểm thử Docker Desktop của người dùng qua script PowerShell; chưa cấu hình Horizon endpoint khi chưa xác minh port mapping Pi Node hiện có.


## 2026-12-26 — Chẩn đoán CI #98 ARM64 QEMU
- Run #98 (51939822153, commit workflow c8b3c66784df36a7838930cc4b621ccac81f99e7) completed/failure.
- Linux formatting, race tests, vet, Go build, Docker build, QEMU setup, Buildx setup, multi-architecture OCI build và build image ARM64 đều thành công. Windows tests, vet và executable build cũng thành công.
- Chỉ bước smoke test runtime ARM64 dưới QEMU thất bại ở phần kiểm tra sau khi gửi lệnh dừng container; bước log kiểm tra/exit code chưa in chẩn đoán đủ rõ. Chưa có bằng chứng kết luận lỗi nằm ở Agent hay môi trường mô phỏng.
- Đã cập nhật workflow để in exit code và toàn bộ log container ARM64 trước khi assert, nhằm thu thập bằng chứng ở lần chạy kế tiếp. Workflow commit 3ae53a663a53a585fbab1d11d318fa61dff3c6ba.
- **Trạng thái:** Chờ CI mới. Không tuyên bố ARM64 runtime đã đạt; các kiểm thử Linux/Windows khác vẫn giữ kết quả đạt như trên. Chưa thay đổi mã nguồn ứng dụng, Dockerfile, dữ liệu hoặc cấu hình Pi Node.


## 2026-12-26 — Kết quả CI #99 và mở rộng chẩn đoán ARM64
- Run #99 (51940908045, commit `3ae53a663a53a585fbab1d11d318fa61dff3c6ba`) completed/failure.
- Linux formatting, `go test -race ./...`, vet, Go build, Docker image build, QEMU/Buildx setup, OCI multi-architecture build và build image ARM64 đều thành công. Windows tests, vet và executable build cũng thành công.
- Bước runtime ARM64 dưới QEMU thất bại: container thoát với exit code `2`, log container rỗng. Do đó chưa xác định được đây là lỗi khởi chạy binary, cấu hình image hay QEMU; không kết luận ARM64 runtime đạt.
- Đã cập nhật workflow để kiểm tra độc lập một image Alpine ARM64 bằng QEMU trước, đồng thời in metadata image, trạng thái/exit/error/OOM/entrypoint của Agent container và log cả trước/sau khi dừng. Mục tiêu là phân biệt lỗi môi trường mô phỏng với lỗi riêng của binary/entrypoint Agent.
- Workflow diagnostic mới được commit riêng sau run #99; chờ CI tiếp theo. Không thay đổi mã nguồn Agent, Dockerfile, dữ liệu hoặc cấu hình Pi Node.
- **Bước kế tiếp:** dùng kết quả control Alpine và metadata container để quyết định sửa QEMU workflow hay điều tra binary ARM64; chỉ sau khi xử lý rõ ràng mới quay lại bài kiểm thử Docker Desktop + WSL2 trên máy người dùng.


## 2026-12-26 — CI #100 xác nhận ARM64 runtime dưới QEMU
- GitHub Actions run #100 (ID `51941271258`, commit `b787d8bf7ade962dc7bdd06962217ef407776ad4`) completed/success: https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51941271258
- Bài kiểm tra Alpine ARM64 độc lập chạy thành công và trả về kiến trúc `aarch64`, xác nhận QEMU ARM64 trên runner hoạt động.
- Agent image được xác nhận metadata `OS=linux ARCH=arm64 ENTRYPOINT=/pi-node-agent`; container ở trạng thái running, không có lỗi khởi chạy, không OOM. Log có đủ `agent_started`, `agent_stopping`, `agent_stopped`; container dừng với exit code `0`.
- Toàn bộ Linux job thành công: formatting, race tests, vet, Go build, Docker build, multi-architecture OCI build, ARM64 image build, Alpine ARM64 control, Agent ARM64 lifecycle smoke, Docker lifecycle và named-volume/key-loss fail-closed test. Windows job cũng thành công: unit tests, vet và executable build.
- **Kết luận có giới hạn:** đã xác nhận Agent image ARM64 chạy được dưới QEMU/emulation trong GitHub Actions. Đây không phải kiểm thử trên phần cứng ARM64 vật lý và không tự động thay đổi ma trận nền tảng được hỗ trợ chính thức.
- **Bước tiếp theo:** chuyển sang kiểm thử Docker Desktop + WSL2 trên máy Windows thực tế bằng script PowerShell đã chuẩn bị. Script chỉ tạo/xóa tài nguyên test có tên riêng, không đụng tới container, volume, cấu hình hay dữ liệu Pi Node.


## 2026-12-26 — Siết fail-closed khi mất wrapping key
- Rà soát SecureStore phát hiện: khi key volume mất nhưng data volume còn encrypted record, phiên bản trước có thể tạo một wrapping key ngẫu nhiên mới rồi thất bại khi giải mã. App vẫn không tạo danh tính thay thế, nhưng việc tự tạo key mới làm thay đổi trạng thái một cài đặt đã hỏng.
- Đã sửa SecureStore: trước khi tạo wrapping key mới, kiểm tra data volume; nếu còn file `.enc` hoặc file ghi mã hóa dở dang `.record-*.tmp`, từ chối và không tạo key thay thế.
- Bổ sung unit tests cho cả encrypted record hiện hữu và interrupted write; xác nhận key không được tái tạo.
- Đây là thay đổi trong SecureStore của Pi Node Agent, không phải host-side security; không thêm backup/restore và không truy cập/chỉnh sửa Pi Node.
- **Trạng thái:** mã và test được cập nhật; cần CI Linux/Windows xác nhận trước khi tiếp tục thiết kế P2P.


## 2026-12-26 — Điều chỉnh Docker volume smoke test theo lỗi fail-closed mới
- CI #101 (run ID `51941877205`) xác nhận Linux formatting, race tests, vet, build, Docker image, ARM64 QEMU runtime và các bước vòng đời container đều đạt; Windows test/vet/build cũng đạt.
- Bước cuối của volume script thất bại không phải do Agent tạo lại danh tính: log thực tế cho thấy Agent đã từ chối khởi động với thông báo mới `wrapping key is missing while encrypted Agent data exists; refusing to create a replacement key`.
- Script cũ vẫn tìm thông báo xác thực AEAD cũ `encrypted record authentication failed`, nên assertion không còn khớp sau khi hành vi được siết chặt.
- Đã cập nhật assertion trong `scripts/test-docker-volumes.sh` để kiểm tra đúng thông báo fail-closed mới; vẫn kiểm tra Agent không phát `agent_identity_ready`.
- **Trạng thái:** chờ CI kế tiếp chạy lại toàn bộ Linux/Windows và volume test; chưa đánh dấu hạng mục này đạt.


## 2026-12-26 — CI #103 xác nhận hardening SecureStore
- Run #103 (ID `51942081238`, commit `703e799739e3fb3081811516322450f7ba1dc064`) completed/success: https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51942081238
- Linux: gofmt, `go test -race ./...` (bao gồm kiểm thử wrapping key bị mất khi data còn record mã hóa và khi có file ghi mã hóa dở dang), vet, build, Docker image, multi-architecture OCI, ARM64 QEMU runtime, lifecycle và Docker named-volume/fail-closed script đều thành công.
- Windows: `go test ./...`, vet và build executable đều thành công.
- CI #101/#102 có bước volume assertion dùng thông báo lỗi cũ nên thất bại ở assertion cuối; log chứng minh Agent đã fail-closed đúng. Script được cập nhật để kiểm tra thông báo mới. CI #103 chạy lại và tất cả bước đều xanh.
- **Kết luận:** hardening đã được CI Linux/Windows xác nhận. Không có bài test nào chạy trên máy người dùng; không thay đổi Pi Node.
- **Bước kế tiếp:** bắt đầu nền tảng xác thực Agent-to-Agent theo challenge-response đã được chốt trong #070–#072; trước hết rà soát lại đặc tả P2P và tạo package xác thực độc lập, chưa mở kết nối mạng hay tham gia Ring.


## 2026-12-26 — Khởi tạo package Agent challenge-response
- Đã đọc lại đặc tả #070–#072 và triển khai package độc lập `internal/agentauth`, dùng Ed25519 Identity hiện có.
- Manager tạo challenge có nonce/session ID CSPRNG 32 byte, ràng buộc hai Agent ID, hai key fingerprint, protocol version, purpose và Ring ID/Epoch tùy ngữ cảnh.
- Mỗi bên phát hành challenge riêng để đạt mutual authentication. Response được ký trên transcript domain-separated, encoding xác định; Manager kiểm tra public-key fingerprint/chữ ký, TTL, pending challenge và chỉ tiêu thụ nonce sau xác minh thành công.
- Giới hạn số challenge pending và TTL được truyền vào constructor, không hardcode policy mạng khi chưa tích hợp.
- Unit tests bao gồm mutual auth, replay, chữ ký sai, key sai, context tampering, expiry, capacity và Ring context.
- **Giới hạn:** Không có network I/O, libp2p, TLS exporter, chứng chỉ, issuer/revocation, membership hoặc Ring admission. Chưa định nghĩa wire format. Không gửi private key; package chỉ gọi phương thức Sign của Identity.
- Các file package đã được commit; đang cập nhật nhật ký và chờ CI.


## 2026-12-26 — Sửa lỗi định dạng package agentauth
- CI #104 dừng ở bước `gofmt` và chỉ ra `internal/agentauth/agentauth.go` chưa đúng thứ tự import; chưa chạy các bước test/build của Linux ở run đó.
- Đã sắp xếp lại import theo chuẩn gofmt. CI #105/#106 đang chạy trên các commit package/test; tiếp tục theo dõi CI mới nhất để xác nhận cả định dạng và kiểm thử.


## 2026-12-26 — Sửa định dạng khai báo hằng số agentauth
- CI #107 vẫn chỉ ra `internal/agentauth/agentauth.go` chưa qua `gofmt`, dù thứ tự import đã được sửa.
- Đã tách hằng protocol version khỏi nhóm hằng kích thước/giới hạn để loại bỏ căn chỉnh thủ công; chờ CI tiếp theo xác nhận formatter và chạy test.


## 2026-12-26 — Hoàn thiện khoảng trắng gofmt trong agentauth
- CI #108 tiếp tục dừng ở bước formatter và chỉ ra cùng tệp `internal/agentauth/agentauth.go`.
- Rà soát nội dung phát hiện thiếu dòng trống giữa nhóm hằng số và phần khai báo `Signer`; đã bổ sung đúng định dạng Go. Chờ CI kế tiếp xác nhận.


## 2026-12-26 — Sửa căn chỉnh struct theo gofmt
- CI #109 tiếp tục báo một tệp chưa định dạng. Chạy formatter trên bản sao chính xác của source cho thấy nguyên nhân là khoảng căn chỉnh thủ công trong các field của `Challenge`; Go formatter yêu cầu căn theo tên field thực tế.
- Đã cập nhật căn chỉnh theo kết quả `gofmt`. Chờ CI tiếp theo để xác nhận formatter và test.


## 2026-12-26 — CI #110 xác nhận package agentauth
- Run #110 (ID `51942853721`, commit `27df9dcf7792f444fd3b336e6d7c68425237de1c`) completed/success: https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51942853721
- Linux: gofmt, `go test -race ./...` (bao gồm tests package `agentauth`), vet, build, Docker image, multi-architecture OCI, ARM64 QEMU runtime, lifecycle và named-volume/fail-closed đều thành công.
- Windows: `go test ./...`, vet và build executable đều thành công.
- Các lần CI #104–#109 trước đó dừng ở formatter do căn chỉnh import/constant/struct chưa đúng gofmt; đã sửa theo kết quả formatter. CI #110 là lần đầu toàn bộ pipeline sau sửa đạt.
- **Kết luận có giới hạn:** package proof-of-possession độc lập đã qua kiểm thử tự động hai nền tảng. Chưa có wire schema, CBOR/COSE profile, certificate validation, TLS exporter binding, libp2p transport, Ring membership verification hoặc test giữa các Agent chạy thật.
- **Bước kế tiếp:** rà soát API và threat boundaries của package trước khi nối vào transport; đặc biệt xác nhận không biến proof-of-possession thành quyền membership, và bổ sung kiểm thử phản chiếu/cross-context trước khi tích hợp P2P.


## 2026-12-26 — Rà soát ranh giới tin cậy của challenge-response
- Review API sau CI #110 phát hiện cần bắt buộc xác thực Challenger trước khi Agent ký response; nếu không, hàm ký có thể trở thành signature oracle cho một challenge mang Agent ID tự khai.
- Bổ sung interface `ChallengeAuthorizer` bắt buộc trong `Respond`. Caller phải xác thực Identity Certificate/key binding và policy của Purpose/Ring context trước khi ký. Caller phát challenge cũng phải xác thực peer profile; public key dùng verify phải đến từ profile đã xác thực.
- Bổ sung test từ chối thiếu authorizer và challenger không được tin cậy. Membership/Consensus Proof vẫn độc lập, không tự cấp quyền.
- Sửa domain separator để byte kết thúc là NUL thực sự trong chuỗi signature preimage.
- Chờ CI mới xác nhận; không tích hợp transport/mạng trong thay đổi này.


## 2026-12-26 — Hoàn tất chỉnh sửa trust gate và domain separator
- Đã cập nhật mọi bài test gọi `Respond` để cung cấp authorizer hợp lệ; thêm test từ chối challenger không xác thực/không khớp và kiểm tra byte NUL thực trong domain separator.
- Rà soát lại signature preimage để domain separation dùng đúng byte NUL, không phải hai ký tự backslash-x.
- Chờ CI xác nhận phiên bản đã siết ranh giới; vẫn chưa có transport hoặc kết nối mạng.


## 2026-12-26 — CI #115 xác nhận challenge-response sau rà soát bảo mật
- Run #115 (ID `51943201496`, commit `59a6f42ccb078aa245f454667d463853311161b7`) completed/success: https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51943201496
- Linux: gofmt, `go test -race ./...`, vet, build, Docker image, multi-architecture OCI, ARM64 QEMU runtime, lifecycle và named-volume/fail-closed đều đạt.
- Windows: `go test ./...`, vet và build executable đều đạt.
- Test mới xác nhận responder không ký nếu thiếu authorizer hoặc Challenger không được xác thực; domain separator trong signature preimage là byte NUL thực.
- **Kết luận:** package proof-of-possession độc lập đã qua CI Linux/Windows sau khi bổ sung trust gate. Đây chưa phải P2P production-ready: chưa có wire schema CBOR/COSE, certificate issuer/revocation validator, transport binding TLS exporter, libp2p, Ring Membership Evidence/Consensus Proof integration hoặc interoperability tests.
- **Bước kế tiếp:** thiết kế/triển khai profile hồ sơ danh tính và xác minh Identity Certificate trước khi nối agentauth vào mạng; không được dùng raw public key tự khai làm trust anchor.


## 2026-12-26 — Xây dựng Agent Identity Profile và Identity Certificate validator
- Đọc lại feature log/work log trước khi triển khai; giữ nguyên quyết định #071–#072: Agent ID độc lập với khóa, Ed25519 cho danh tính/chữ ký, X25519 cho mã hóa, Identity Certificate tách khỏi Ring Membership Evidence.
- Tạo package internal/agentcert: public Profile versioned, SHA-256 Key IDs, deterministic CBOR; COSE_Sign1 EdDSA cho subkey binding và issuer certificate.
- Certificate ràng buộc Agent ID, Identity Public Key, X25519 Encryption Public Key, key IDs, profile revision, issuer ID/key ID, serial ngẫu nhiên 128-bit và validity window.
- Issuer bắt buộc xác minh proof-of-possession của Identity Key đối với Encryption Subkey trước khi ký. Validator yêu cầu cả IssuerResolver và RevocationChecker; thiếu một trong hai thì từ chối. Static resolver/checker chỉ nằm trong test, không nằm trong production package.
- Siết strict parsing: giới hạn kích thước, từ chối duplicate map keys/indefinite length/unknown fields/non-deterministic CBOR, chỉ cho EdDSA, key ID protected header khớp, không cho unprotected/extra headers; kiểm tra X25519 point để từ chối low-order point.
- Thêm test cho hợp lệ, issuer lạ, thiếu resolver/revocation state, thời hạn, revoked, signature tampering, subkey substitution, thiếu Agent proof, low-order X25519 và deterministic/malformed CBOR.
- CI run #144 (ID 51948288182, commit e6068d09b3065720a98e3df28f3b8a58f239bb0e) completed/success: Linux race tests, vet, build, Docker, multiarch OCI, ARM64 QEMU runtime, lifecycle và volume fail-closed đều đạt; Windows unit tests, vet và build đều đạt.
- **Giới hạn:** X25519 public key hiện do caller cung cấp; chưa tạo/lưu Encryption Private Key trong SecureStore. Chưa có concrete Master-signed Authorized Issuer delegation resolver, signed revocation checkpoint/delta, certificate lifecycle hoặc tích hợp với agentauth/libp2p. Chưa phải P2P production-ready.
- **Bước tiếp theo:** tích hợp Agent tự sinh và lưu X25519 subkey trong SecureStore theo fail-closed, sau đó xây xác minh Master-signed Issuer Delegation và signed revocation state trước khi kết nối certificate validator với challenge-response.


## 2026-12-26 — Tích hợp X25519 subkey vào Agent Identity và SecureStore
- Mở rộng Identity để tự sinh Ed25519 Identity Key và X25519 Encryption Subkey độc lập trong lần khởi tạo đầu tiên.
- X25519 private key được ghi vào encrypted record riêng identity-x25519 trong SecureStore; public key chỉ được trả qua accessor bản sao, không có accessor private key.
- Restart tải và xác thực cả hai private key. Thiếu/mất/hỏng X25519 record của Agent ID hiện hữu làm startup fail-closed, không tự sinh key mới.
- Chuyển agentcert.NewProfile sang lấy X25519 public key trực tiếp từ Identity; caller không thể truyền một encryption public key thay thế vào API tạo profile.
- Bổ sung tests xác nhận X25519 public key ổn định sau restart, accessor trả bản sao, và mất record không được tái tạo. Agentcert tests tiếp tục kiểm tra binding và low-order point.
- CI run #152 (ID 51948787333, commit 7aa35822eb46dc343e46acc925fe4a0183490b6e) completed/success: Linux race tests, vet, build, Docker, multiarch OCI, ARM64 QEMU runtime, lifecycle và volume fail-closed; Windows tests, vet, build đều đạt.
- **Giới hạn:** chưa có thao tác ECDH dùng subkey để mã hóa payload, chưa có HPKE/envelope encryption. Không tuyên bố data encryption protocol đã hoàn thành.


## 2026-12-26 — CI #152 xác nhận X25519 subkey được Agent quản lý
- Run #152 (ID 51948787333, commit 7aa35822eb46dc343e46acc925fe4a0183490b6e) completed/success.
- Linux: gofmt, race tests, vet, build, Docker image, multiarch OCI, ARM64 QEMU runtime, lifecycle và named-volume/key-loss fail-closed đều đạt.
- Windows: unit tests, vet và executable build đều đạt.
- Test xác nhận public X25519 subkey ổn định sau restart, accessor trả bản sao, missing X25519 encrypted record khiến startup fail-closed, không sinh khóa thay thế. agentcert.NewProfile lấy public key từ Identity.
- **Bước tiếp theo:** triển khai Master-signed Authorized Issuer Delegation và signed revocation checkpoint/delta. Không hard-code TTL/freshness; validator phải nhận policy freshness do cấu hình cấp và từ chối khi thiếu/stale state.



## 2026-12-26 — Bắt đầu nâng cấp nền tảng mật mã hậu lượng tử
- Người dùng đã chấp thuận triển khai lộ trình hybrid hậu lượng tử. Trước khi sửa đổi, đã đọc hai nhật ký hiện hành và kiểm tra nhánh main; baseline commit trước thay đổi là `69411bcfd2d7b0fb87397835a2386154ef37e07e`.
- Kiểm kê sơ bộ mã nguồn hiện có:
  - `internal/identity`: Agent ID độc lập; Ed25519 identity key và X25519 encryption subkey do Agent tự tạo/lưu.
  - `internal/agentcert`: COSE_Sign1 EdDSA, deterministic CBOR, certificate/profile đang ràng buộc Ed25519 và X25519.
  - `internal/agentauth`: challenge-response hiện ký và xác minh Ed25519.
  - `internal/securestore`: AES-256-GCM, key wrapping 256-bit; chưa cần thay thuật toán đối xứng chỉ vì chuyển PQC.
  - Chưa có TLS/libp2p/P2P transport trong source hiện tại; chưa có ECDH/HPKE hoặc mã hóa payload Agent-to-Agent.
- Đã nâng module directive lên Go 1.27.0 và pin toolchain Go 1.27.5; Docker build image chuyển sang `golang:1.27.5-alpine`; GitHub Actions Linux/Windows pin Go 1.27.5.
- Commit liên quan: go.mod `eb2a8cbc57643113d21d30c6dedbe56782d68c65`; Dockerfile `ad6d78e2b0e666399dd3a7a9cbd7c82b8d0842b3`; workflow `448c35525f33e6eea764f89d5f91ced771f7b34f`.
- CI run #154 (ID `51949638216`) và #155 (ID `51949650758`) được kích hoạt bởi các commit liên tiếp; #155 đang chạy khi ghi nhật ký. Chưa tuyên bố nâng cấp toolchain đã qua kiểm thử.
- Nghiên cứu tiêu chuẩn: Go 1.27 có `crypto/mldsa`, ML-DSA trong X.509/TLS; Go hỗ trợ TLS hybrid X25519MLKEM768 từ Go 1.24. RFC 9964 định nghĩa cách biểu diễn ML-DSA trong COSE/JOSE. NIST có planning note/errata cho FIPS 203 và FIPS 204 nên phải rà soát trước khi chốt profile.
- **Giới hạn và bước tiếp theo:** chưa thêm thuật toán mới vào danh tính/chứng chỉ/xác thực; chưa sửa COSE profile hoặc SecureStore; cần xác nhận CI Go 1.27.5, kiểm tra tương thích COSE RFC 9964 và thiết kế migration/profile hybrid có versioning, downgrade resistance, key lifecycle và interoperability tests trước khi triển khai.
- Không có kiểm thử nào chạy trên máy người dùng; không yêu cầu người dùng chạy PowerShell; không thay đổi hoặc truy cập Pi Node.


## 2026-12-26 — Tạo primitive chữ ký hậu lượng tử ML-DSA-65
- Tạo package độc lập `internal/pqsignature` dựa trên `crypto/mldsa` trong Go 1.27; không thêm dependency crypto bên ngoài.
- API: Generate, FromSeed, Seed, PublicKey, KeyID, Sign, Verify. Seed 32 byte được xem là vật liệu bí mật để lớp tích hợp tiếp theo ghi vào encrypted SecureStore; tuyệt đối không đưa seed ra ngoài Agent.
- Dùng ML-DSA-65 theo FIPS 204; Key ID SHA-256 được domain-separate theo thuật toán. Sign/Verify dùng context rỗng đồng nhất; caller chịu trách nhiệm cung cấp transcript domain-separated.
- Tests bao gồm khôi phục key từ seed, ký/xác minh, sửa message/chữ ký, key ID ổn định và dữ liệu đầu vào sai.
- Commit source: `77487d2bd706ae72f82374a234a30f0c3e893daf`; commit tests: `3c2e5add18057b0418db36edc2184209b019b971`.
- CI #156/#157 ban đầu thất bại ở gofmt; sau khi sửa, CI #159 (ID `51950196682`) completed/success xác nhận primitive ML-DSA-65.
- Các bước tích hợp Identity/SecureStore được hoàn tất ở #092; hybrid Profile/Identity Certificate hoàn tất ở #093. Agentauth và ML-KEM/TLS vẫn chưa triển khai.
- Không chạy test trên máy người dùng; không yêu cầu người dùng chạy PowerShell; không tác động Pi Node.


## 2026-12-26 — Tích hợp ML-DSA-65 vào Agent Identity và SecureStore (#092)
- Đã thêm ML-DSA-65 signing key vào Identity, đồng thời giữ nguyên Agent ID, Ed25519 identity key và X25519 encryption subkey hiện có.
- Seed ML-DSA-65 32 byte được lưu bằng encrypted SecureStore record riêng. Identity không cung cấp private-key accessor; chỉ cung cấp public key copy, Key ID và phương thức ký hậu lượng tử.
- Migration cho Agent đã có danh tính: khi PQ key và marker đều chưa tồn tại, tạo PQ key mới mà không đổi Agent ID/Ed25519 key. Ghi key trước marker để nếu tiến trình dừng giữa hai thao tác thì lần khởi động sau có thể hoàn tất marker. Khi marker đã tồn tại nhưng key bị mất, từ chối khởi động và không sinh khóa thay thế.
- Seed tạm trả về từ SecureStore/Seed() được xóa khỏi buffer caller sau khi khôi phục hoặc ghi encrypted record; không tuyên bố zeroization triệt để bộ nhớ Go.
- Bổ sung kiểm thử: ký/xác minh qua restart, ổn định public key và Key ID, public key accessor copy, migration Agent cũ không đổi danh tính, thiếu PQ key sau migration và seed sai đều fail-closed.
- CI #159 (ID `51950196682`, commit `96d5e7aedba0bdedb8967fd23bdf187c3d257443`) completed/success cho primitive độc lập.
- CI #160–#163 thất bại do các lỗi được log xác định: thiếu import test, gofmt; đã sửa. CI #164 (ID `51950592653`, commit `fea00c4a98c217d74aa4380313fbe29afe46a4b9`) completed/success. Linux race tests, vet, build, Docker image, multi-architecture OCI, ARM64 QEMU runtime, lifecycle và named-volume/key-loss fail-closed đều đạt; Windows unit tests, vet và executable build đều đạt.
- **Giới hạn tại thời điểm #092:** hybrid agentauth đã được hoàn tất ở #094. Production Master-signed Issuer delegation/resolver; ML-KEM-768; TLS hybrid; P2P transport vẫn chưa làm. Không đổi Agent ID, Ring, membership hoặc Pi Node.
- Không yêu cầu người dùng chạy kiểm thử máy cá nhân; không truy cập hoặc thay đổi Pi Node.


## 2026-12-26 — Profile/Identity Certificate bắt buộc chữ ký kép (#093)
- Nâng `ProfileVersion`, `CertificateVersion`, `BindingVersion` lên 2. Validator strict chỉ chấp nhận version 2, bắt buộc Ed25519 và ML-DSA-65; profile v1/classical-only bị từ chối, không fallback.
- Mỗi Agent ký cùng deterministic-CBOR subkey-binding payload bằng Ed25519 và ML-DSA-65; COSE_Sign1 dùng protected algorithm + Key ID, không chấp nhận unprotected headers.
- Issuer phải có cặp khóa Ed25519 + ML-DSA-65 và ký cùng certificate payload bằng cả hai thuật toán. IssuerResolver giờ trả cặp public key; kiểm tra cả key IDs, chữ ký và equality của payload hai certificate.
- COSE ML-DSA-65 sử dụng algorithm identifier `-49` theo RFC 9964 qua custom `cose.Signer`/`cose.Verifier` interface; không tự định nghĩa mã thuật toán.
- Agent ML-DSA public key và Key ID được đưa vào profile/certificate payload; tăng giới hạn encoded size phù hợp. Version 1 không được validator mới chấp nhận.
- Bổ sung tests chống tamper Ed/PQ, thiếu PQ signatures, thiếu trusted issuer PQ key, downgrade profile v1, certificate signatures ký payload khác nhau và deterministic CBOR round trip.
- Source cuối: `b184d43d028c74ed49facf83865a4a901c9ec92c`. CI #178 (ID `51951438324`) completed/success: Linux race tests, vet, build, Docker, multi-arch OCI, ARM64 QEMU runtime, lifecycle, named-volume/key-loss fail-closed; Windows tests, vet, executable build.
- **Giới hạn tại thời điểm #093:** agentauth challenge-response dual signature đã được hoàn tất ở #094. Production Master-signed Issuer delegation/resolver; ML-KEM-768 + X25519 hybrid key establishment; TLS hybrid; P2P transport vẫn chưa làm. Không thay đổi Ring/Pi Node.
- Không yêu cầu user chạy local tests; không tác động Pi Node.


## 2026-12-26 — Agent Authentication challenge-response chữ ký kép (#094)
- Protocol v2 bắt buộc Ed25519 + ML-DSA-65. Protocol v1/classical-only bị từ chối.
- Challenge chứa Agent ID, Ed25519 Key ID và ML-DSA-65 Key ID cho cả hai phía. Signature transcript domain-separated v2 và gắn purpose, Ring context, session ID, nonce, cả hai cặp Key ID.
- Response chứa hai chữ ký trên cùng transcript. Respond yêu cầu ChallengeAuthorizer xác thực challenger và kiểm tra signer đúng responder Agent ID/Ed/PQ Key IDs.
- VerifyResponse xác minh cả Ed25519 và ML-DSA-65, chỉ consume nonce khi cả hai đúng. Chữ ký sai không tiêu thụ challenge.
- Tối ưu replay protection: kiểm tra pending nonce trước khi thực hiện PQ verification; crypto chạy ngoài mutex; recheck pending dưới mutex trước khi consume. Bổ sung test hai request đồng thời chỉ một request thành công.
- Tests bổ sung: wrong PQ public key, tampered challenger/responder PQ Key ID, protocol v1 downgrade, PQ signature tamper/no-consume, transcript binds PQ Key IDs, concurrent replay exactly-once.
- Source anti-DoS/replay lock: `ee28bfb19ed93599dce25c92b198962f4478b0a9`; tests cuối: `d80992e8619e59d03b9a7912285de8dcb56974ea`.
- CI #190 (ID `51952010944`, commit `d80992e8619e59d03b9a7912285de8dcb56974ea`) completed/success. Linux race tests, vet, build, Docker, multi-arch OCI, ARM64 QEMU, lifecycle, named-volume/key-loss fail-closed; Windows unit tests, vet, executable build.
- **Chưa làm:** production Master-signed Issuer delegation/resolver; ML-KEM-768 + X25519 hybrid key establishment; TLS hybrid; P2P wire codec/transport. Caller vẫn phải validate cert/profile và authorization trước khi sử dụng peer keys. Không thay đổi Ring/Pi Node.
- Không yêu cầu user chạy local tests; không tác động Pi Node.


## 2026-12-26 — Phân tầng mật mã theo loại thông điệp (#096)
- Đọc nhật ký mới nhất trước khi sửa; rà soát TLS hybrid helper, Agent Identity, Agent Certificate và Agent Authentication.
- Bổ sung hai TLS 1.3 profile độc lập trong `internal/securetransport`: Hybrid chỉ X25519MLKEM768; Classical chỉ X25519.
- Bổ sung message classes: Identity Certificate, Service Certificate, Ring Consensus, Authorization luôn Hybrid; Heartbeat, Status Signal, Telemetry được phép Classical. Unknown/future message type mặc định Hybrid.
- Thêm `ValidateMessageProfile` để chặn critical/unknown message trên classical channel. Quy tắc bắt buộc caller phân loại từ protocol message type sau decode, không lấy class từ trường do peer tự khai báo.
- Không cho phép downgrade/fallback trong cùng TLS handshake; hai profile phải là các connection riêng. Classical TLS vẫn dùng TLS 1.3, X25519 và TLS peer authentication thông thường, nhưng không có hậu lượng tử cho key exchange.
- Bổ sung tests cho handshake X25519, từ chối classical client với hybrid-only server, mapping message class, critical/unknown reject, unknown class default hybrid.
- CI #198 (ID `51953234991`, commit `cef1c1780972b4d8bba945561b38942af42031e7`) completed/success: Linux formatting, unit tests, vet, build, Docker image, multi-arch OCI, ARM64 QEMU runtime, Docker lifecycle, named-volume/key-loss fail-closed; Windows unit tests, vet, executable build.
- **Giới hạn quan trọng:** chưa tích hợp vào QUIC/libp2p vì P2P transport/wire codec chưa được xây dựng. Đây là lớp chính sách và cấu hình TLS sẵn sàng để transport gọi; chưa tuyên bố mạng P2P đã áp dụng hai profile. Agent certificate và Agent Authentication vẫn yêu cầu Ed25519 + ML-DSA-65 cho các chức năng danh tính/ủy quyền. Không thay đổi Ring/Pi Node.
- Không yêu cầu user chạy local tests; không yêu cầu PowerShell; không tác động Pi Node.


## 2026-12-26 — Ghi nhận quyết định Master-rooted PQ verification (#097)
- Đọc phiên bản mới nhất của hai nhật ký và rà soát chính sách TLS hiện có trước khi cập nhật.
- Đã ghi vào Feature Log nguyên tắc: mọi chứng chỉ/bằng chứng có chữ ký trực tiếp từ Master hoặc qua chuỗi Issuer được Master ủy quyền phải được Agent xác minh bằng chữ ký hậu lượng tử; không fallback sang chữ ký cổ điển.
- Đã ghi rõ giao tiếp thông thường Agent–Agent và Agent–người dùng dùng mật mã cổ điển phù hợp; thông tin hoạt động tạm thời của Agent/Ring không bắt buộc PQ. Chữ ký PQ của đối tượng được xác minh độc lập với bảo vệ của kênh truyền.
- Đã đánh dấu cần rà soát chính sách phân loại TLS #096 và Agent Authentication dual-signature #094 vì không được đồng nhất yêu cầu PQ signature với PQ transport/key exchange.
- **Trạng thái:** Chỉ hoàn thành cập nhật quyết định vào nhật ký. Chưa thay đổi mã nguồn, chưa chạy tests/CI cho quyết định mới.
- Không yêu cầu người dùng chạy kiểm thử máy cá nhân; không tác động Pi Node.


## 2026-12-26 — Điều chỉnh TLS profile theo quyết định Master-rooted PQ (#098)
- Đã cập nhật `securetransport/tls.go`: mọi message class dùng TLS 1.3/X25519 làm profile mặc định; hybrid X25519MLKEM768 vẫn là lựa chọn tường minh, không tự động bắt buộc chỉ vì gói tin chứa chứng chỉ/bằng chứng Master.
- Đã cập nhật tests để xác nhận chứng chỉ dịch vụ và các message class khác có thể đi trên classical TLS; unknown transport profile vẫn bị từ chối.
- Quy tắc xác minh ML-DSA của chứng chỉ/bằng chứng Master là độc lập với TLS và vẫn bắt buộc ở tầng đối tượng. Production Master-signed Issuer resolver và tích hợp xác minh trước khi sử dụng chứng chỉ vẫn chưa được triển khai.
- **Trạng thái:** Code/tests đã cập nhật trên GitHub; CI chưa chạy/xác minh tại thời điểm ghi log.
- Không yêu cầu user chạy kiểm thử máy cá nhân; không tác động Pi Node.


## 2026-12-26 — Xây dựng Master-rooted Issuer resolver (#099)
- Đã xác nhận CI #201 (run 51962362492) hoàn tất thành công ở cả Linux và Windows: formatting, unit tests, vet, build, Docker, multi-architecture OCI, ARM64 QEMU emulation/runtime, container lifecycle, named-volume/key-loss checks và Windows build.
- Đã đọc lại agentcert.go, agentcert_test.go, hai nhật ký và các API PQ signature hiện có trước khi triển khai.
- Đã tạo internal/agentcert/masterissuer.go và masterissuer_test.go: Master trust anchor kép, Master ký kép Issuer delegation, resolver xác minh chuỗi Master → Issuer, scope, thời hạn, Key IDs và revocation fail-closed; thêm CBOR envelope và kiểm thử tích hợp qua ValidationPolicy.Issuers.
- Resolver hiện là thành phần thư viện có interface IssuerDelegationSource/IssuerDelegationRevocationChecker; chưa có adapter production đọc delegation/revocation từ Cloud hoặc cache, chưa tích hợp vào luồng mạng vì wire protocol/transport chưa có.
- Trạng thái: Code và tests đã được commit; CI cho các commit mới chưa được xác nhận tại thời điểm ghi. Nếu CI báo lỗi formatting/compile/test sẽ sửa trước khi coi hạng mục hoàn tất.
- Không yêu cầu user chạy kiểm thử máy cá nhân; không tác động Pi Node.

- CI #205 đã báo lỗi ở bước Verify formatting trước khi chạy tests; đã đọc log để xác định chính xác khác biệt gofmt và sửa cả hai file Go mới. CI #206 được khởi chạy sau thay đổi định dạng; chưa coi tests/build đã đạt cho #099 cho đến khi run hoàn tất.

- Rà soát thêm và siết chặt resolver: delegation chỉ được cấp đúng một scope identity-certificate; kiểm tra thời hạn sau khi chuẩn hóa Unix seconds. Không cho phép scope bổ sung hoặc khoảng thời gian không hợp lệ.
- CI #206 (run 51963188604) đã kết thúc: Windows tests/vet/build success; Linux formatting failed trên commit f2fa trước khi commit gofmt correction f597 và các cập nhật tiếp theo, nên unit tests/vet/build Linux bị skip. Chưa nhận được run CI mới cho commit sau sửa; không ghi nhận #099 là đã qua CI.
