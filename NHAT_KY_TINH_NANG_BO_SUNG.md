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

Không để một quy định đã bị thay thế tiếp tục xuất hiện như yêu cầu hiện hành ở nhiều nơi. Khi quyết định thay đổi, cập nhật phần quy tắc hiện hành tại mục liên quan và dẫn chiếu bản ghi thay đổi; đánh dấu rõ nội dung cũ đã hết hiệu lực/thay thế. Chỉ giữ phần lịch sử tối thiểu cần thiết để truy vết lý do thay đổi, không lặp lại nguyên văn các yêu cầu đã được cập nhật. Khi tra cứu hoặc triển khai, luôn áp dụng phiên bản hiện hành mới nhất.

---

## 2026-12-24 — Bản ghi #001: Định hướng SoloHost (đã thay thế)

- **Hạng mục:** Lịch sử định hướng phân phối Pi Node Agent.
- **Nội dung lịch sử:** Ban đầu dự án từng xem xét phân phối Agent thông qua SoloHost trong Pi Desktop.
- **Trạng thái hiện hành:** **ĐÃ HẾT HIỆU LỰC.** Không triển khai Agent qua SoloHost. Quyết định này đã được thay thế hoàn toàn bởi #007: Agent chạy trong Docker riêng, độc lập với SoloHost.
- **Ghi chú:** Chỉ giữ bản ghi ngắn này để truy vết lịch sử quyết định; không sử dụng nội dung cũ làm yêu cầu hoặc ràng buộc thiết kế hiện tại.

## 2026-12-24 — Bản ghi #002: Bảo toàn khả năng giám sát Pi Node local

- **Hạng mục:** Pi Node Adapter, thu thập metrics và kết nối giữa Agent với Pi Node.
- **Nội dung / yêu cầu còn hiệu lực:**
  - Pi Node Agent cần hướng tới khả năng giám sát Pi Node đang chạy trên cùng máy tính người dùng.
  - Các chỉ số mục tiêu gồm Block cục bộ, Block mạng, độ trễ đồng bộ (Lag), RAM, Uptime và trạng thái các cổng dịch vụ Pi Node.
  - Dashboard hiển thị dữ liệu trạng thái thực tế; không tạo dữ liệu giả hoặc nhầm dữ liệu Horizon thành dữ liệu Pi Node local.
- **Kiến trúc triển khai hiện hành:** Agent chạy trong Docker riêng, độc lập với SoloHost theo #007. Mọi kết nối từ container Agent tới Pi Node/host phải được khảo sát và thiết kế riêng, có quyền tối thiểu, minh bạch và được người dùng chấp thuận; không mặc định container có thể truy cập host hoặc Pi Node.
- **Trạng thái:** **Đã thống nhất yêu cầu giám sát local; chưa chốt phương thức kết nối, chưa triển khai và chưa kiểm thử.**
- **Ghi chú thay thế:** Cách diễn đạt cũ gắn yêu cầu giám sát với môi trường SoloHost đã hết hiệu lực. Chỉ giữ mục tiêu giám sát local; phương thức thực hiện phải theo Docker độc lập tại #007.

## 2026-12-24 — Bản ghi #003: Xây dựng lại Pi Node Agent từ đầu

- **Hạng mục:** Định hướng kiến trúc và phát triển toàn bộ Pi Node Agent.
- **Nội dung / quyết định còn hiệu lực:**
  - Xây dựng lại Pi Node Agent từ đầu; không vá hoặc mặc định kế thừa kiến trúc/mã nguồn cũ.
  - Mã nguồn cũ chỉ dùng làm tài liệu tham khảo về chức năng, giao thức và kinh nghiệm.
  - Phát triển theo từng hạng mục: phân tích yêu cầu → thống nhất đặc tả/thiết kế → triển khai → kiểm thử và xác nhận.
  - Bảo toàn các yêu cầu sản phẩm đã thống nhất, trong đó có giám sát Pi Node local theo #002.
- **Kiến trúc triển khai hiện hành:** Docker Agent độc lập, không phụ thuộc SoloHost theo #007.
- **Trạng thái:** **Đã thống nhất xây dựng lại từ đầu; chưa hoàn tất kiến trúc mới, chưa triển khai và chưa kiểm thử.**
- **Ghi chú:** Các tham chiếu cũ đến SoloHost Developer Contract và việc thiết kế cho SoloHost không còn áp dụng.

## 2026-12-24 — Bản ghi #004: Ưu tiên nguyên tắc và quy định của Pi Network

- **Hạng mục:** Nguyên tắc nền tảng, tuân thủ và quản trị rủi ro của Pi Node Agent.
- **Nội dung / quyết định còn hiệu lực:**
  - Ưu tiên chính sách, tài liệu dành cho nhà phát triển và yêu cầu chính thức hiện hành của Pi Network.
  - Không đánh đổi tuân thủ để lấy tính năng, hiệu năng hoặc sự tiện lợi.
  - Không truy cập trái phép Pi Node, dữ liệu, dịch vụ hoặc tài nguyên của ứng dụng khác; không né tránh cơ chế bảo vệ và giới hạn truy cập hợp pháp.
  - Không yêu cầu hoặc thu thập passphrase, private key hay thông tin xác thực bí mật của ví người dùng; không giả mạo danh tính, giao dịch, trạng thái Node hoặc dữ liệu giám sát.
  - Chỉ sử dụng API, endpoint, quyền và phương thức tích hợp được phép. Nếu chưa xác minh được tính hợp lệ, phải khảo sát và làm rõ trước khi triển khai.
  - Tính năng có rủi ro ảnh hưởng Node, mạng, tài sản hoặc dữ liệu phải được đánh giá rủi ro, giới hạn quyền và có sự chấp thuận cần thiết.
  - Duy trì nguồn tham chiếu chính thức, ngày kiểm tra và kết quả đánh giá tuân thủ; rà soát khi chính sách Pi Network thay đổi.
- **Trạng thái:** **Đã thống nhất nguyên tắc định hướng; từng tích hợp cụ thể vẫn phải được rà soát theo chính sách hiện hành.**
- **Ghi chú:** Các tham chiếu riêng tới sandbox/contract của SoloHost đã bị loại bỏ vì Agent hiện triển khai độc lập theo #007.

## 2026-12-24 — Bản ghi #005: Loại bỏ tính năng Remote Desktop khỏi Pi Node Agent

- **Hạng mục:** Phạm vi sản phẩm, giao diện và kiến trúc Pi Node Agent.
- **Nội dung / quyết định còn hiệu lực:**
  - Loại bỏ hoàn toàn tính năng Remote Desktop khỏi phạm vi Pi Node Agent.
  - Không đưa giao diện điều khiển máy tính từ xa, dịch vụ truyền màn hình/điều khiển từ xa hoặc thành phần chỉ phục vụ chức năng này vào kiến trúc mới.
  - Không phát triển lại placeholder Remote Desktop từ mã nguồn cũ.
- **Lý do:** Thu hẹp phạm vi Agent và tránh phát sinh quyền truy cập/rủi ro bảo mật không cần thiết.
- **Trạng thái:** **Đã thống nhất loại bỏ; chưa triển khai và chưa kiểm thử.**
- **Ghi chú:** Quyết định này độc lập với phương thức triển khai Docker Agent tại #007.

## 2026-12-24 — Bản ghi #006: Người dùng phổ thông tự vận hành Pi Node trên máy tính cá nhân

- **Hạng mục:** Đối tượng người dùng mục tiêu và định hướng sản phẩm.
- **Nội dung / quyết định còn hiệu lực:**
  - Pi Node Agent hướng tới người dùng phổ thông tự cài đặt và vận hành Pi Node trên máy tính cá nhân.
  - Không định vị Agent là công cụ dành cho máy chủ/VPS chuyên chạy Pi Node.
  - Ưu tiên cài đặt/cấu hình đơn giản, hướng dẫn dễ hiểu, thông báo rõ ràng và giám sát Pi Node local trong phạm vi quyền truy cập được phép.
  - Hệ điều hành và cấu hình phần cứng hỗ trợ cụ thể phải được xác định bằng khảo sát và kiểm thử thực tế.
- **Kiến trúc triển khai hiện hành:** Docker Agent độc lập, không phụ thuộc SoloHost theo #007.
- **Trạng thái:** **Đã thống nhất định hướng người dùng; chưa hoàn tất ma trận hệ điều hành/phần cứng và kiểm thử tương thích.**
- **Ghi chú:** Các giới hạn và điều kiện triển khai gắn riêng với SoloHost trong bản ghi cũ không còn áp dụng.

## 2026-12-24 — Bản ghi #007: Chuyển định hướng triển khai sang Docker Agent độc lập, không phụ thuộc SoloHost

- **Hạng mục:** Nền tảng triển khai, phân phối và kiến trúc vận hành Pi Node Agent.
- **Nội dung thay đổi / quyết định đã thống nhất:**
  - Chuyển định hướng triển khai Pi Node Agent sang một ứng dụng Docker độc lập, được cài đặt và vận hành riêng trên máy tính cá nhân của người dùng.
  - Agent không còn được thiết kế phụ thuộc vào SoloHost hoặc quy trình đóng gói ứng dụng SoloHost.
  - Đối tượng chính vẫn là người dùng phổ thông tự cài đặt và vận hành Pi Node trên máy tính cá nhân; không định vị sản phẩm cho các máy chủ/VPS chuyên chạy Pi Node.
  - Agent độc lập cần có hướng dẫn cài đặt đơn giản, cấu hình dễ hiểu, tự kiểm tra trạng thái hoạt động và có cơ chế cập nhật/khôi phục phù hợp.
  - Tiếp tục xem xét khả năng giám sát Pi Node local và tham gia mạng P2P điểm danh. Việc Agent chạy Docker riêng không tự động đồng nghĩa container có quyền truy cập host, Pi Node hoặc mọi cổng/dịch vụ trên máy tính.
  - Mọi phương thức kết nối tới Pi Node local, tài nguyên hệ điều hành và mạng P2P phải được thiết kế theo quyền truy cập minh bạch, tối thiểu cần thiết, có sự đồng ý của người dùng và phù hợp với các quy định/chính sách Pi Network hiện hành. Không sử dụng Docker như cách né tránh sandbox, cơ chế bảo vệ hoặc hạn chế truy cập của Pi Network/Pi Desktop.
  - Không yêu cầu người dùng bật `privileged`, host networking hoặc mount toàn bộ hệ thống host một cách mặc định. Chỉ xem xét quyền/cấu hình bổ sung nếu có căn cứ kỹ thuật và chính sách cho phép, đánh giá rủi ro, giải thích rõ và được người dùng chấp thuận.
- **Lý do:** SoloHost có thể giới hạn khả năng Agent tiếp cận Pi Node local và tài nguyên máy tính, trong khi khả năng giám sát Node và mở rộng mạng lưới P2P điểm danh là mục tiêu cốt lõi. Docker độc lập cho phép thiết kế phương thức cài đặt và vận hành phù hợp hơn với mục tiêu này mà không phụ thuộc vào nền tảng phân phối SoloHost.
- **Trạng thái:** **Đã thống nhất chuyển định hướng sang Docker Agent độc lập; chưa chốt kiến trúc kết nối host/Pi Node, chưa triển khai, chưa kiểm thử.**
- **Ghi chú và quan hệ với bản ghi trước:**
  - Bản ghi này **thay thế định hướng phân phối qua SoloHost tại #001**. #001 được giữ lại như lịch sử quyết định trước đây, không còn là mục tiêu triển khai hiện tại.
  - Các yêu cầu giám sát Pi Node local tại #002 vẫn là yêu cầu sản phẩm cần xem xét; phương thức thực hiện phải được thiết kế lại cho Docker độc lập và kiểm chứng trên máy tính thực tế.
  - Quyết định xây dựng lại từ đầu tại #003, nguyên tắc tuân thủ tại #004, loại bỏ Remote Desktop tại #005 và đối tượng người dùng tại #006 vẫn có hiệu lực.


## 2026-12-24 — Bản ghi #008: Cài đặt Pi Node Agent bằng một lệnh PowerShell

- **Hạng mục:** Trải nghiệm cài đặt và khởi chạy Docker Agent trên Windows.
- **Nội dung thay đổi / quyết định đã thống nhất:**
  - Ưu tiên quy trình cài đặt đơn giản: người dùng chỉ cần sao chép một lệnh do dự án cung cấp, dán vào Windows PowerShell và chạy.
  - Lệnh cài đặt sẽ đóng vai trò bootstrap: kiểm tra điều kiện hệ thống, kiểm tra Docker Desktop đã được cài đặt và đang hoạt động, sau đó tải cấu hình/image chính thức của Agent, tạo dữ liệu lưu trữ cần thiết và khởi chạy Agent.
  - Nếu Docker Desktop chưa được cài đặt hoặc chưa chạy, trình cài đặt phải thông báo rõ ràng và hướng dẫn người dùng xử lý; không giả vờ cài đặt thành công hoặc tự ý cài phần mềm có quyền hệ thống nếu chưa có sự đồng ý rõ ràng.
  - Cần phân biệt quy trình cài Docker Desktop lần đầu với quy trình cài đặt/cập nhật Pi Node Agent. Mục tiêu một lệnh áp dụng cho việc triển khai Agent khi máy đã đáp ứng điều kiện Docker; khả năng tự động hóa cài Docker Desktop sẽ được đánh giá riêng theo quyền, giấy phép và trải nghiệm Windows.
  - Lệnh phải tải script/configuration từ nguồn phát hành chính thức của dự án qua kết nối HTTPS, kiểm tra lỗi và phiên bản; tránh yêu cầu người dùng sao chép nhiều lệnh hoặc chỉnh sửa thủ công file cấu hình.
  - Cần có hướng dẫn gỡ cài đặt, cập nhật và bảo toàn dữ liệu/danh tính Agent; không xóa dữ liệu bền vững khi cập nhật hoặc khởi động lại.
  - Không yêu cầu người dùng chạy PowerShell với quyền Administrator nếu không thực sự cần; nếu một bước bắt buộc quyền cao, phải giải thích rõ lý do và chỉ yêu cầu đúng phạm vi quyền tối thiểu.
- **Lý do:** Đối tượng chính là người dùng phổ thông tự vận hành Pi Node trên máy tính cá nhân; quy trình cài đặt nhiều bước hoặc đòi hỏi kiến thức Docker sẽ tạo rào cản lớn cho việc mở rộng mạng lưới.
- **Trạng thái:** **Đã thống nhất yêu cầu trải nghiệm một lệnh PowerShell; chưa thiết kế script bootstrap, chưa triển khai, chưa kiểm thử trên Windows thực tế.**
- **Ghi chú:** Bản ghi này bổ sung yêu cầu trải nghiệm cài đặt cho định hướng Docker Agent độc lập tại #007; không thay đổi các nguyên tắc tuân thủ và bảo mật tại #004.


## 2026-12-24 — Bản ghi #009: Phạm vi hệ điều hành mục tiêu ban đầu

- **Hạng mục:** Nền tảng hệ điều hành hỗ trợ Pi Node Agent.
- **Nội dung thay đổi / quyết định đã thống nhất:**
  - Phạm vi mục tiêu ban đầu gồm Windows 10 64-bit và Windows 11 64-bit.
  - Không hỗ trợ Windows 32-bit trong phạm vi ban đầu.
  - Phiên bản/build Windows tối thiểu và các điều kiện tương thích cụ thể sẽ được xác định theo yêu cầu Docker Desktop và tình trạng hỗ trợ bảo mật của Microsoft.
- **Lý do:** Tập trung phát triển và kiểm thử trên nền tảng máy tính cá nhân phổ biến, tránh mở rộng ma trận tương thích quá sớm.
- **Trạng thái:** **Đã thống nhất phạm vi mục tiêu; chưa hoàn tất kiểm thử tương thích trên máy thực tế.**

## 2026-12-24 — Bản ghi #010: Ưu tiên Windows 11, hỗ trợ Windows 10 có điều kiện

- **Hạng mục:** Hệ điều hành, yêu cầu phần cứng và môi trường Docker cho bộ cài Pi Node Agent.
- **Nội dung thay đổi / quyết định đã thống nhất:**
  - Lấy Windows 11 64-bit còn trong thời gian được Microsoft hỗ trợ làm nền tảng ưu tiên.
  - Tiếp tục hỗ trợ Windows 10 64-bit có điều kiện nếu phiên bản/build đáp ứng yêu cầu Docker Desktop và các điều kiện bảo mật cần thiết; phải thông báo rõ tình trạng hỗ trợ bảo mật của hệ điều hành.
  - Môi trường chạy dự kiến là Docker Desktop với Linux containers thông qua WSL 2.
  - Yêu cầu phần cứng mục tiêu ban đầu: CPU Intel/AMD x86-64 có hỗ trợ ảo hóa phù hợp; RAM tối thiểu 8 GB, khuyến nghị 16 GB; bật ảo hóa phần cứng trong BIOS/UEFI; khuyến nghị còn ít nhất 10 GB dung lượng trống cho Agent và môi trường Docker.
  - Không đưa Windows 32-bit hoặc ARM64 vào phạm vi hỗ trợ ban đầu; ARM64 chỉ được xem xét sau khi có đánh giá và kiểm thử tương thích riêng.
  - Bộ cài một lệnh PowerShell phải kiểm tra hệ điều hành/build, kiến trúc CPU, RAM, trạng thái ảo hóa/WSL 2 và Docker Desktop trước khi triển khai. Nếu thiếu điều kiện, phải dừng an toàn và hướng dẫn cụ thể, không tự ý thay đổi thiết lập hệ thống hoặc cài phần mềm quyền cao.
  - Các con số và điều kiện trên là tiêu chí thiết kế ban đầu; trước khi phát hành phải đối chiếu lại tài liệu Docker Desktop, Microsoft và kiểm thử trên thiết bị thật.
- **Lý do:** Ưu tiên nền tảng Windows hiện đại, an toàn và có hỗ trợ chính thức, đồng thời không loại bỏ ngay người dùng Windows 10 nếu máy vẫn đáp ứng điều kiện kỹ thuật.
- **Trạng thái:** **Đã thống nhất định hướng và tiêu chí mục tiêu ban đầu; chưa chốt ma trận phiên bản/build cuối cùng, chưa triển khai bộ kiểm tra, chưa kiểm thử.**
- **Ghi chú:** Bản ghi này cụ thể hóa phạm vi hệ điều hành tại #009 và bổ sung tiêu chí môi trường cho yêu cầu cài đặt một lệnh PowerShell tại #008.


## 2026-12-24 — Bản ghi #011: Cách ly tuyệt đối dữ liệu và vòng đời Docker của Pi Core Team

- **Hạng mục:** Pi Node Adapter, tích hợp Pi Node local và an toàn dữ liệu Docker.
- **Nội dung thay đổi / yêu cầu đã thống nhất:**
  - Pi Node Agent phải hoạt động độc lập và không can thiệp vào dữ liệu, cấu hình, volume, container hoặc vòng đời Docker của Pi Core Team.
  - Không mount, đọc, ghi, sao chép, di chuyển, đổi tên hoặc xóa thư mục/volume dữ liệu của Pi Node; không truy cập trực tiếp cơ sở dữ liệu PostgreSQL, tệp cấu hình nhạy cảm, biến môi trường chứa bí mật, node seed/private key hoặc thông tin xác thực.
  - Không chạy lệnh docker exec vào container Pi Node; không dừng, khởi động lại, tạo lại, cập nhật, xóa container Pi Node; không chạy docker compose down, prune, migration hoặc lệnh quản trị tác động đến tài nguyên Pi Node.
  - Không sửa Docker Compose, Docker network, port mapping, firewall hoặc cấu hình Pi Node hiện hữu. Agent chỉ được quản lý container, image, network và volume do chính Agent tạo, với tên và vùng lưu trữ riêng biệt.
  - Nếu cần thu thập trạng thái Pi Node, chỉ nghiên cứu phương thức quan sát bên ngoài theo hướng chỉ đọc, chẳng hạn endpoint HTTP được người dùng chủ động bật và công khai trên loopback/local host, sau khi xác minh API, quyền truy cập và rủi ro. Không mặc định endpoint là an toàn hoặc được phép; không truy cập endpoint quản trị.
  - Nếu không thể thu thập metric mà không cần quyền can thiệp nêu trên, Agent phải bỏ qua metric đó và giải thích rõ; không tìm cách lách giới hạn.
  - Bộ cài đặt và cập nhật phải nhận diện, tránh trùng tên tài nguyên và không đụng chạm các container/volume/network hiện hữu của Pi Core Team. Gỡ Agent chỉ được xóa tài nguyên riêng của Agent sau khi xác nhận đúng danh tính tài nguyên; tuyệt đối không dùng lệnh dọn dẹp diện rộng.
- **Lý do:** Bảo vệ dữ liệu Node, tránh làm gián đoạn Pi Node đang vận hành và duy trì ranh giới trách nhiệm rõ ràng giữa Agent độc lập với phần mềm/container do Pi Core Team cung cấp.
- **Trạng thái:** **Đã thống nhất nguyên tắc không can thiệp; phương thức giám sát chỉ đọc vẫn cần khảo sát và xác minh trước khi thiết kế/triển khai.**
- **Nguồn tham khảo kỹ thuật ban đầu:** README và hướng dẫn node-status của repository PiCoreTeam/pi-node-docker mô tả volume dữ liệu bền vững tại /opt/stellar, các dịch vụ Horizon/Core/PostgreSQL và cách đọc trạng thái từ bên trong container. Đây là tài liệu kỹ thuật tham khảo, không được hiểu là cấp quyền cho Agent truy cập các thành phần đó.
- **Liên hệ:** Bản ghi này bổ sung ràng buộc bắt buộc cho các yêu cầu giám sát local tại #002 và kiến trúc Docker Agent độc lập tại #007; mọi thiết kế phải tuân thủ #004.


## 2026-12-24 — Bản ghi #012: Phạm vi dữ liệu giám sát trên Dashboard Pi Node Agent
- **Hạng mục:** Dashboard, thu thập metrics máy tính, Pi Node local và kết nối mạng.
- **Nội dung thay đổi / yêu cầu đã thống nhất:**
  - Dashboard được chia thành ba nhóm dữ liệu độc lập:
    1. **Giám sát máy tính và Agent:** mức sử dụng CPU/RAM, dung lượng ổ đĩa, thời gian hoạt động của máy tính, trạng thái Docker Desktop, trạng thái và uptime của chính Agent.
    2. **Giám sát Pi Node:** khả năng phản hồi của Horizon, ledger/block mới nhất mà Horizon cung cấp, thời điểm cập nhật dữ liệu gần nhất, tình trạng phản hồi API; độ trễ đồng bộ và số lượng Peer chỉ hiển thị khi xác minh được nguồn dữ liệu và phương thức thu thập hợp lệ.
    3. **Giám sát mạng:** trạng thái Internet, độ trễ kết nối, khả năng kiểm tra cổng P2P và khả năng liên lạc giữa các Agent; chỉ triển khai phép kiểm tra phù hợp, không tự ý thay đổi firewall hoặc cấu hình mạng của Pi Node.
  - Phân biệt rõ nguồn dữ liệu: chỉ số của máy tính/Agent không được trình bày như chỉ số Pi Node; dữ liệu Horizon không được gọi hoặc suy diễn thành dữ liệu trạng thái Stellar Core local.
  - Ưu tiên API HTTP chỉ đọc được người dùng chủ động cho phép và đã xác minh. Không truy cập endpoint quản trị, cơ sở dữ liệu, volume, tệp cấu hình nội bộ hoặc container Pi Core Team.
  - Mỗi metric phải có nguồn, phương thức, quyền cần thiết, tần suất lấy và giới hạn độ tin cậy được xác định trước khi triển khai.
  - Khi không có nguồn dữ liệu hợp lệ hoặc phép đo không đủ căn cứ, Dashboard phải hiển thị rõ “Chưa có dữ liệu”/“Không khả dụng”, không tạo số liệu giả hoặc suy đoán.
  - Có thể thiết kế giao diện chứa đủ ba nhóm ngay từ đầu, nhưng từng chỉ số chỉ được bật sau khi xác minh kỹ thuật, an toàn và tuân thủ.
- **Lý do:** Cung cấp cái nhìn tổng quan hữu ích về máy tính, Pi Node và mạng P2P mà vẫn bảo vệ dữ liệu/vòng đời Docker của Pi Core Team và tránh nhầm lẫn giữa các nguồn metrics.
- **Trạng thái:** **Đã thống nhất phạm vi và nguyên tắc hiển thị; chưa chốt thiết kế UI chi tiết, chưa xác minh toàn bộ endpoint/metric, chưa triển khai và chưa kiểm thử.**
- **Liên hệ:** Bản ghi này triển khai chi tiết yêu cầu giám sát tại #002 theo kiến trúc Docker Agent độc lập tại #007 và tuân thủ nguyên tắc cách ly tại #011.


## 2026-12-24 — Bản ghi #013: Dashboard có bốn khu vực chính, P2P là khu vực ngang hàng

- **Hạng mục:** Kiến trúc thông tin và bố cục Dashboard Pi Node Agent.
- **Nội dung thay đổi / yêu cầu đã thống nhất:**
  - Dashboard được tổ chức thành bốn khu vực chính:
    1. **Tổng quan hệ thống:** trạng thái Agent và các chỉ số tổng quan có nguồn dữ liệu hợp lệ.    2. **Pi Node Monitoring:** các chỉ số Pi Node/Horizon đã xác minh, kèm trạng thái chưa có dữ liệu khi chưa có nguồn hợp lệ.
    3. **P2P Network:** khu vực chính độc lập, có vị trí ngang hàng với Pi Node Monitoring; hiển thị trạng thái mạng, Agent/peer kết nối và hoạt động điểm danh khi các tính năng tương ứng đã được triển khai và xác minh.
    4. **System Information:** thông tin Windows, Docker, CPU, RAM, dung lượng lưu trữ và trạng thái Agent.
  - P2P Network không phải tiện ích phụ hoặc mục con của Pi Node Monitoring; đây là một phần cốt lõi của sản phẩm.
  - Bố cục cụ thể, biểu đồ, cách điều hướng và mức độ chi tiết sẽ được thiết kế ở bước UI riêng; không hiển thị số liệu giả trong bản phác thảo hoặc Dashboard thực tế.
- **Lý do:** Thể hiện đúng hai mục tiêu cốt lõi của sản phẩm: quan sát Pi Node local trong phạm vi cho phép và xây dựng mạng lưới Agent P2P điểm danh có khả năng mở rộng.
- **Trạng thái:** **Đã thống nhất cấu trúc bốn khu vực; chưa thiết kế UI chi tiết, chưa triển khai, chưa kiểm thử.**
- **Liên hệ:** Bổ sung cách trình bày cho phạm vi metrics tại #012; tiếp tục tuân thủ ranh giới dữ liệu và Docker tại #011.

## 2026-12-24 — Bản ghi #014: Lưu trữ lịch sử điểm danh — quy tắc hiện hành được cập nhật tại #040

- **Quy tắc hiện hành:** Mỗi Agent duy trì bản sao sổ cái theo phạm vi được phép đồng bộ. Đối với Ring Ledger, áp dụng chính sách theo #040: mỗi chu kỳ 100 vòng điểm danh, cắt bỏ 90 vòng cũ và giữ 10 vòng mới nhất, sau khi checkpoint và điều kiện xác minh đã đạt.
- Các mô tả lưu trữ cũ theo cửa sổ 6 giờ hoặc các biến thể trước đây không còn hiệu lực; không dùng chúng khi thiết kế hoặc triển khai.
- **Trạng thái:** #040 là nguồn quy tắc hiện hành về lưu trữ Ring Ledger. Global Ledger có chính sách lưu trữ riêng, không tự động áp dụng quy tắc 100/90/10.

## 2026-12-24 — Bản ghi #015: Vòng đầu tiên là vòng chuyển tiếp khi mạng mới khởi chạy

- **Hạng mục:** P2P Network, khởi tạo mạng và chu kỳ điểm danh.
- **Nội dung / yêu cầu người dùng đã nêu:**
  - Khi ứng dụng mới bắt đầu được đưa vào sử dụng, số lượng Agent/Node tham gia mạng dự kiến còn rất ít.
  - Vì vậy, vòng đầu tiên được thiết kế riêng là **vòng chuyển tiếp** (transition round), thay vì mặc định áp dụng ngay cơ chế vận hành ổn định như khi mạng đã có quy mô lớn.
  - Vòng chuyển tiếp cần được xem là giai đoạn khởi tạo mạng trong thiết kế thứ tự vòng điểm danh và phải được đối chiếu với cơ chế lưu lịch sử phân tán, chữ ký điểm danh và chu kỳ rút gọn dữ liệu tại #014.
- **Lý do:** Phù hợp với thực tế mạng P2P ở giai đoạn đầu có ít Agent/Node; tránh áp dụng cứng các giả định về quy mô hoặc phân phối dữ liệu vốn chỉ phù hợp khi mạng đã phát triển.
- **Trạng thái:** **Đã ghi nhận định hướng; ý nghĩa giao thức, điều kiện kết thúc vòng chuyển tiếp, cách xác định vòng kế tiếp và tác động đến lưu trữ/đồng thuận chưa được đặc tả; chưa triển khai, chưa kiểm thử.**
- **Điểm cần làm rõ ở bước thiết kế:** Xác định chính xác vai trò của vòng chuyển tiếp, tiêu chí chuyển sang vòng vận hành thường lệ, cách xử lý khi số Agent còn ít hoặc biến động, và cách mọi Agent xác minh thống nhất thứ tự vòng mà không phụ thuộc máy chủ trung tâm.
- **Liên hệ:** Bổ sung cho yêu cầu lưu trữ lịch sử điểm danh phân tán tại #014; không tự ý thay đổi quy tắc 100 vòng/giữ 10 vòng gần nhất khi chưa có quyết định riêng.

## 2026-12-24 — Bản ghi #016: Quy tắc vòng chuyển tiếp 56 Node và phân chia 50 + 6

- **Hạng mục:** P2P Network, tổ chức vòng điểm danh, tiếp nhận Agent/Node mới.
- **Nội dung / quy tắc người dùng đã mô tả:**
  - Ở giai đoạn khởi động, mạng sử dụng **vòng chuyển tiếp**. Khi vòng chuyển tiếp đạt **56 Agent/Node**, thực hiện cắt vòng và phân chia thành hai nhóm: **50 Agent/Node** và **6 Agent/Node**.
  - Sau khi phân chia, các Agent/Node tham gia mạng tiếp theo được nối vào nhóm/vòng **6 Agent/Node**, tiếp tục bổ sung cho đến khi nhóm này đạt **100 Agent/Node**.
  - Khi nhóm 6 đã phát triển lên đủ 100 Agent/Node, các Agent/Node tham gia sau đó sẽ được đưa vào một **vòng chuyển tiếp mới gồm 50 Agent/Node**, rồi tiếp tục chu trình theo quy tắc đã mô tả.
  - Đây là quy tắc tổ chức và tiếp nhận Node theo từng giai đoạn của mạng P2P; cần giữ đúng các mốc 56, 50, 6 và 100 khi đối chiếu đặc tả gốc.
- **Lý do:** Cho phép mạng khởi động với số Node ít, chuyển dần sang cấu trúc phân nhóm khi đạt ngưỡng, đồng thời tạo cơ chế tiếp nhận Node mới theo từng đợt để mở rộng mạng.
- **Trạng thái:** **Đã ghi nhận quy tắc và các ngưỡng do người dùng xác định; chưa đặc tả đầy đủ thuật toán cắt/nối vòng, quan hệ giữa các nhóm sau khi đạt 100, điều kiện đồng bộ/đồng thuận và xử lý Node rời mạng; chưa triển khai, chưa kiểm thử.**
- **Điểm cần đối chiếu/đặc tả tiếp:**
  1. Làm rõ cách chọn chính xác 50 Node ở nhóm thứ nhất và 6 Node ở nhóm tiếp nhận, bảo đảm mọi Agent xác minh được kết quả.
  2. Xác định “nhóm 6 đạt 100” là mở rộng nhóm đó thành 100 Node hay hình thành một vòng/nhóm mới có 100 Node; giữ nguyên cách diễn đạt của đặc tả gốc khi đối chiếu.
  3. Xác định sau khi đủ 100, “vòng chuyển tiếp mới gồm 50” được tạo từ những Node nào và cách các Node mới tiếp tục được nối vào.
  4. Quy định xử lý Node offline, rời mạng, quay lại, trùng đăng ký và các trường hợp hai Agent nhìn thấy trạng thái vòng khác nhau.
  5. Liên kết quy tắc tổ chức vòng này với chữ ký điểm danh, lịch sử phân tán và cơ chế checkpoint tại #014.
- **Liên hệ:** Cụ thể hóa định hướng vòng chuyển tiếp tại #015 và tiếp nối cấu trúc 56 → 50 + 6 đã được nhắc đến trong phạm vi P2P trước đó. Bản ghi này không tự ý thay thế giao thức gốc; cần đối chiếu đặc tả P2P trước khi triển khai.

## 2026-12-24 — Bản ghi #017: Tiếp nhận Agent ở nhờ trong vòng chuyển tiếp khi các vòng chính đã đủ 100 chỗ

- **Hạng mục:** P2P Network, phân bổ chỗ đăng ký, vòng chuyển tiếp và mở rộng mạng.
- **Nội dung / quy tắc người dùng đã mô tả:**
  - Khi các vòng/nhóm chính đã đăng ký đủ **100 vị trí**, Agent mới chưa có vị trí trong các vòng chính sẽ được đưa vào **vòng chuyển tiếp 50** để ở nhờ/tạm trú, thay vì bị từ chối tham gia mạng.
  - Vòng chuyển tiếp tiếp tục tiếp nhận Agent mới. Khi số Agent trong vòng chuyển tiếp đạt **56**, vòng được cắt và phân chia theo quy tắc **50 + 6** đã ghi tại #016.
  - Nhóm **6 Agent** sau khi tách trở thành vòng/nhóm mới có sức chứa tối đa **100 vị trí**; do hiện có 6 Agent nên còn **94 vị trí trống** để tiếp nhận Agent tiếp theo.
  - Các Agent đến sau tiếp tục được tiếp nhận theo quy tắc phân bổ giữa các vòng chính và vòng chuyển tiếp; không được hiểu nhóm 50 ở nhánh này là vòng mới 100 chỗ.
  - Cần giữ rõ sự khác biệt giữa Agent có vị trí chính thức trong vòng 100 và Agent đang ở nhờ trong vòng chuyển tiếp; trạng thái tạm trú và việc chuyển tiếp sau khi cắt vòng phải được thể hiện nhất quán trong giao thức.
- **Lý do:** Cho phép mạng tiếp tục tiếp nhận Agent khi các vòng chính đã đầy, tận dụng sức chứa còn trống của vòng mới được hình thành từ nhóm 6, đồng thời duy trì cơ chế mở rộng theo các ngưỡng 56 → 50 + 6 → 100.
- **Trạng thái:** **Đã ghi nhận quy tắc tiếp nhận ở nhờ theo mô tả của người dùng; chưa đặc tả cách phân biệt chỗ chính thức/tạm trú, cách chuyển Agent từ vòng chuyển tiếp sang vòng mới, thuật toán lựa chọn và đồng bộ trạng thái giữa các Agent; chưa triển khai, chưa kiểm thử.**
- **Điểm cần đặc tả tiếp:**
  1. Xác định chính xác “các vòng đủ 100 chỗ” áp dụng cho những vòng nào và cách Agent nhận biết toàn mạng đã hết chỗ chính thức.
  2. Xác định Agent ở nhờ trong vòng chuyển tiếp có quyền/đặc tính điểm danh và lưu trữ giống Agent có chỗ chính thức hay có giới hạn riêng.
  3. Khi vòng chuyển tiếp đạt 56 và tách thành 50 + 6, quy định cụ thể nhóm 50 tiếp tục làm vùng tiếp nhận tạm trú như thế nào, nhóm 6 bắt đầu vòng 100 chỗ mới ra sao.
  4. Làm rõ cách tiếp nhận Agent mới vào 94 vị trí còn trống của vòng mới, và thời điểm vòng này được coi là đủ 100.
  5. Quy định chống đăng ký trùng, xử lý Agent offline/rời mạng/quay lại và bảo đảm mọi Agent xác minh được cùng một trạng thái phân bổ mà không cần máy chủ trung tâm quyết định.
- **Liên hệ:** Bổ sung và làm rõ quy tắc 56 → 50 + 6 → 100 tại #016, đồng thời cụ thể hóa vai trò vòng chuyển tiếp đầu tiên tại #015. Phải đối chiếu với đặc tả P2P gốc trước khi chốt giao thức hoặc triển khai.

## 2026-12-24 — Bản ghi #018: Xác định vòng chuyển tiếp là vòng đầu tiên được sinh ra của mạng

- **Hạng mục:** P2P Network, khởi tạo mạng và định danh vai trò vòng chuyển tiếp.
- **Nội dung / làm rõ theo xác nhận của người dùng:**
  - **Vòng chuyển tiếp chính là vòng đầu tiên được sinh ra khi mạng P2P bắt đầu hình thành.** Đây không phải một vòng phụ được tạo ra về sau chỉ để chứa Agent dư thừa.
  - Ở giai đoạn khởi tạo, các Agent đầu tiên tham gia vào vòng chuyển tiếp này. Khi đạt ngưỡng 56 Agent, vòng được cắt thành hai nhóm 50 và 6 theo quy tắc tại #016.
  - Sau khi mạng đã có các vòng chính đủ 100 vị trí, vòng chuyển tiếp tiếp tục giữ vai trò vùng tiếp nhận Agent mới ở trạng thái ở nhờ/tạm trú theo quy tắc tại #017; khi đạt 56 Agent thì tiếp tục tách 50 + 6 để hình thành vòng mới có sức chứa 100.
  - Cần phân biệt rõ vai trò lịch sử của vòng chuyển tiếp đầu tiên (vòng khởi sinh mạng) với vai trò tiếp nhận tạm trú mà cơ chế chuyển tiếp đảm nhiệm trong các chu kỳ mở rộng sau này; không diễn giải rằng vòng chuyển tiếp chỉ xuất hiện sau khi các vòng chính đã đầy.
- **Lý do:** Bảo toàn đúng trình tự hình thành mạng từ giai đoạn ban đầu và tránh hiểu sai vòng chuyển tiếp thành một vùng đệm chỉ được tạo ra khi mạng đã có các vòng chính.
- **Trạng thái:** **Đã xác nhận và ghi nhận làm rõ khái niệm; thuật toán chi tiết về vòng, phân bổ Agent và chuyển trạng thái vẫn cần đối chiếu đặc tả P2P gốc; chưa triển khai, chưa kiểm thử.**
- **Liên hệ:** Làm rõ #015 (vòng đầu tiên là vòng chuyển tiếp), bổ sung cách diễn giải cho #016 (56 → 50 + 6) và #017 (tiếp nhận Agent ở nhờ khi các vòng chính đủ 100). Không thay thế các ngưỡng đã nêu và không tự ý thay đổi giao thức gốc.

## 2026-12-24 — Bản ghi #019: Đồng thuận phân tán khi tách vòng P2P

- **Hạng mục:** P2P Network, chuyển đổi cấu trúc vòng và xử lý gián đoạn trong quá trình tách vòng.
- **Nội dung / nguyên tắc người dùng đã thống nhất:**
  - Việc tách vòng, bao gồm chuyển đổi từ vòng chuyển tiếp 56 Agent thành hai nhóm 50 + 6, phải tuân theo **cơ chế đồng thuận phân tán**; không một Agent đơn lẻ được tự quyết định và áp đặt cấu trúc vòng mới cho toàn mạng.
  - Các Agent tham gia quá trình chuyển đổi phải xác minh thông tin tách vòng và xác nhận bằng chữ ký được tạo từ khóa riêng tương ứng với danh tính Agent.
  - Cấu trúc mới chỉ được công nhận có hiệu lực khi đạt điều kiện đồng thuận được giao thức quy định.
  - Giao thức phải xử lý được trường hợp mất kết nối hoặc khởi động lại giữa các bước chuyển đổi, bảo đảm các Agent không tự hình thành hoặc duy trì các cấu trúc vòng mâu thuẫn (split-brain).
  - Mỗi lần cấu trúc vòng thay đổi cần gắn với **Ring Epoch** mới để nhận diện phiên bản cấu trúc, phát hiện thông tin thành viên cũ và ngăn việc áp dụng lại trạng thái chuyển đổi lỗi thời.
- **Lý do:** Loại bỏ điểm quyết định đơn lẻ, tăng khả năng chịu lỗi và bảo đảm các Agent trong mạng P2P phi tập trung có thể xác minh thống nhất việc thay đổi cấu trúc vòng ngay cả khi một số Agent mất kết nối.
- **Các quyết định đã thống nhất bổ sung:**
  - **Tập hợp biểu quyết:** Danh sách Agent có quyền biểu quyết được xác định và khóa tại thời điểm bắt đầu phiên tách vòng. Agent tham gia sau không được tự động có quyền biểu quyết trong phiên đang diễn ra; Agent mất kết nối cũng không làm thay đổi mẫu số giữa phiên.
  - **Ngưỡng đồng thuận:** Cần tối thiểu **2/3 tổng số Agent có quyền biểu quyết trong danh sách đã khóa**. Số phiếu tối thiểu được làm tròn lên theo công thức ceil(2N/3); với 56 Agent cần ít nhất 38 phiếu đồng ý. Không hạ mẫu số theo số Agent đang trực tuyến hoặc số phiếu đã gửi.
  - **Thời hạn biểu quyết:** Mỗi phiên có thời hạn **5 phút**, tính từ thời điểm phiên được khởi tạo.
  - **Tiếp tục sau gián đoạn:** Nếu Agent khởi động lại khi phiên vẫn còn hiệu lực, Agent có thể khôi phục phiên và xác minh lại các phiếu đã lưu; phiếu hợp lệ được giữ nguyên và không được tính trùng.
  - **Hết thời hạn:** Nếu chưa đạt ngưỡng 2/3 sau 5 phút, phiên được đánh dấu hết hạn/hủy, không được công nhận tách vòng. Muốn thử lại phải tạo mã phiên mới và xác minh lại điều kiện cùng danh sách thành viên có quyền biểu quyết; phiếu của phiên cũ không được chuyển sang phiên mới.
  - **Điều kiện hiệu lực:** Chỉ khi đạt ngưỡng trong thời hạn và các dữ liệu/chữ ký được xác minh hợp lệ thì quá trình mới được chuyển sang bước cam kết cấu trúc mới. Trước khi cam kết hợp lệ, các Agent tiếp tục coi cấu trúc cũ là cấu trúc có hiệu lực.
- **Trạng thái:** **Đã thống nhất cơ chế đồng thuận phân tán, danh sách biểu quyết được khóa, ngưỡng 2/3 và thời hạn 5 phút; thuật toán đồng thuận cụ thể, cấu trúc thông điệp/chứng chỉ và kiểm chứng an toàn Byzantine vẫn cần đặc tả; chưa triển khai, chưa kiểm thử.**
- **Các điểm cần đặc tả tiếp:**
  1. Xác định tập hợp thành viên có quyền tham gia biểu quyết cho từng lần tách vòng và cách xác định tập hợp này một cách xác minh được.
  2. Chọn thuật toán đồng thuận và ngưỡng xác nhận phù hợp với mô hình mạng, khả năng chịu lỗi Byzantine và điều kiện Agent offline; không tự mặc định một ngưỡng phần trăm khi chưa phân tích.
  3. Định nghĩa các giai đoạn chuyển đổi (ví dụ chuẩn bị, xác nhận và cam kết), thông điệp, chữ ký, định danh phiên và điều kiện chuyển trạng thái.
  4. Quy định timeout, xử lý phiếu trùng, phiếu xung đột, Agent khởi động lại và cách tiếp tục hoặc hủy một phiên chưa được cam kết.
  5. Định nghĩa Ring Epoch, cách tăng phiên bản, liên kết với membership/transition certificate và cách từ chối thông điệp cũ hoặc phát lại.
  6. Kiểm tra tương thích với đặc tả P2P gốc, cơ chế ký điểm danh bằng khóa riêng và yêu cầu lưu trữ lịch sử phân tán tại #014 trước khi triển khai.
- **Liên hệ:** Bổ sung cho các quy tắc tổ chức vòng tại #015–#018 và yêu cầu xác thực/lưu lịch sử tại #014. Bản ghi này chỉ chốt nguyên tắc đồng thuận phân tán; không tự ý thay thế chi tiết giao thức gốc hoặc chốt các tham số kỹ thuật còn bỏ ngỏ.

## 2026-12-24 — Bản ghi #020: Điều chỉnh ngưỡng biểu quyết và quy tắc tách vòng 56 → 50 + 6

- **Hạng mục:** P2P Network, biểu quyết tách vòng chuyển tiếp và tiếp nhận Agent vào vòng mới.
- **Nội dung / quyết định người dùng đã thống nhất (bản ghi này thay đổi các tham số tương ứng tại #019):**
  - **Ngưỡng đồng ý:** Thay thế ngưỡng 2/3 đã ghi tại #019 bằng ngưỡng tối thiểu **1/3 tổng số Agent trong danh sách biểu quyết đã khóa**. Số phiếu tối thiểu được làm tròn lên theo công thức ceil(N/3). Với vòng có 56 Agent, cần ít nhất **19 phiếu đồng ý hợp lệ**.
  - **Thời hạn:** Giữ thời hạn biểu quyết **5 phút** như đã thống nhất trước đó. Nếu hết thời hạn mà chưa đạt ngưỡng 1/3, không thực hiện tách vòng; cấu trúc hiện tại tiếp tục có hiệu lực. Phiên thử lại phải có mã phiên mới; không chuyển phiếu của phiên cũ sang phiên mới.
  - **Ưu tiên chuyển vòng:** Khi đạt ngưỡng đồng ý, **6 Agent có phiếu đồng ý hợp lệ được ghi nhận sớm nhất** sẽ chuyển sang vòng mới. Không chọn ngẫu nhiên và không yêu cầu toàn bộ Agent phải đồng ý.
  - **Phân chia:** Từ vòng chuyển tiếp 56 Agent, 6 Agent đủ điều kiện nêu trên tạo vòng mới; **50 Agent còn lại tiếp tục ở vòng cũ**, bao gồm các Agent đã đồng ý nhưng không nằm trong 6 người chuyển trước, cùng Agent không đồng ý/không biểu quyết/mất kết nối.
  - **Sức chứa vòng mới:** Vòng mới khởi tạo với 6 Agent, có sức chứa tối đa 100 Agent và còn **94 vị trí** để tiếp nhận Agent mới. Các Agent đăng ký vào những vị trí còn trống được xét theo thứ tự đăng ký trước nhận trước.
  - **Xác thực và chống tranh chấp:** Phiếu đồng ý phải được ký bằng khóa riêng của Agent, gắn với mã phiên và Ring Epoch. Thứ tự phiếu phải được ghi nhận theo dữ liệu giao thức có thể xác minh, không dựa đơn thuần vào đồng hồ máy cá nhân. Mỗi Agent chỉ có một phiếu hợp lệ trong một phiên.
  - **Đồng thuận và Ring Epoch:** Tiếp tục giữ nguyên nguyên tắc tại #019 rằng việc thay đổi cấu trúc phải được xác minh bằng cơ chế phân tán, không do một Agent đơn lẻ tự quyết; cấu trúc mới phải gắn với Ring Epoch mới. Các chi tiết thuật toán bảo đảm thứ tự ghi nhận và an toàn khi mạng bị phân vùng vẫn cần được đặc tả trước khi triển khai.
- **Lý do:** Giảm ngưỡng biểu quyết để phù hợp hơn với mạng P2P có Agent thường xuyên offline; ưu tiên các Agent đã đồng ý sớm chuyển sang vòng mới; duy trì đúng cấu trúc 50 + 6 và tạo 94 vị trí tiếp nhận thành viên tiếp theo.
- **Trạng thái:** **Đã thống nhất các quy tắc nghiệp vụ nêu trên; chưa đặc tả đầy đủ cách ghi nhận thứ tự phiếu một cách phi tập trung, thuật toán đồng thuận, xử lý xung đột/mất kết nối và chưa triển khai, chưa kiểm thử.**
- **Liên hệ và thay đổi so với bản ghi trước:**
  - Bản ghi #020 **thay thế ngưỡng 2/3 tại #019 bằng ngưỡng 1/3**. #019 vẫn được giữ lại làm lịch sử quyết định trước đó.
  - Giữ thời hạn 5 phút đã thống nhất tại #019.
  - Cụ thể hóa cách tách 56 thành 50 + 6 theo thứ tự đồng ý; 6 Agent chuyển sang vòng mới, 50 Agent còn lại ở vòng cũ.
  - Bổ sung quy tắc vòng mới 6 Agent có 94 vị trí trống và tiếp nhận Agent mới theo thứ tự đăng ký.

## 2026-12-24 — Bản ghi #021: Duy trì vòng 6 Agent khi còn ít nhất 3 Agent hoạt động

- **Hạng mục:** P2P Network, khả năng chịu lỗi và duy trì hoạt động của vòng mới hình thành.
- **Nội dung / quy tắc người dùng đã thống nhất:**
  - Đối với vòng mới được hình thành ban đầu từ 6 Agent, việc một hoặc nhiều Agent mất kết nối không tự động kích hoạt thay thế thành viên hoặc làm thay đổi cấu trúc vòng.
  - Vòng tiếp tục hoạt động bình thường theo giao thức hiện hành miễn là còn **ít nhất 3 Agent hoạt động** trong vòng.
  - Các Agent mất kết nối được tạm thời bỏ qua trong vận hành; không vì sự vắng mặt của họ mà tự động đưa Agent khác vào thay thế.
- **Lý do:** Giữ cơ chế đơn giản, tránh thay đổi thành viên vòng liên tục khi có sự cố mạng hoặc máy tính tạm thời offline; vẫn duy trì vòng khi còn đủ số Agent hoạt động tối thiểu do người dùng xác định.
- **Trạng thái:** **Đã thống nhất ngưỡng duy trì tối thiểu 3 Agent hoạt động. Khi thấp hơn ngưỡng này, áp dụng quy trình Agent tự rời đi và thời gian xác minh 10 phút tại #022 và #047.**
- **Liên hệ:** Bổ sung cho quy tắc tách vòng 56 → 50 + 6 và vòng mới có sức chứa 100 tại #016, #017, #018 và #020. Không thay đổi ngưỡng biểu quyết 1/3 hoặc thời hạn 5 phút tại #020.

## 2026-12-24 — Bản ghi #022: Agent tự rời đi khi vòng không còn đủ thành viên

- **Ngưỡng duy trì:** Vòng cần ít nhất 3 Agent hoạt động để tiếp tục vận hành bình thường. Khi số Agent hoạt động có thể xác minh thấp hơn 3, từng Agent còn giữ tư cách thành viên bắt đầu quy trình xác minh trước khi tự rời đi.
- **Thời gian xác minh hiện hành: 10 phút.** Trong khoảng này, Agent kiểm tra heartbeat có chữ ký hợp lệ, khả năng liên lạc, Ring ID, Ring Epoch và trạng thái thành viên được ghi nhận trong Ring Ledger. Nếu xác minh lại được ít nhất 3 Agent hoạt động hợp lệ, hủy quy trình tự rời đi.
- Hết 10 phút mà vẫn dưới ngưỡng, xử lý theo số thành viên có thể xác minh:
  - Còn 2 Agent: cần cả hai đồng ý/ký xác nhận tự rời đi. Nếu một Agent mất kết nối trong quá trình quyết định, Agent còn lại có quyền quyết định cuối cùng theo quy tắc đã thống nhất.
  - Chỉ còn 1 Agent: Agent đó tự quyết định rời vòng sau khi hoàn tất xác minh.
- **Không có lệnh rời đi tập trung:** Agent tự xác minh và tự rời đi; không cần máy chủ hoặc Global Ledger cho phép, ghi nhận hay phát lệnh. Không tạo sự kiện tự rời đi trên Global Ledger.
- Agent thức dậy sau phải đọc Ring Ledger cũ đang lưu trên thiết bị, kiểm tra các bản ghi tự rời đi có chữ ký hợp lệ của thành viên trước đó và xác minh đúng Ring ID/Ring Epoch. Nếu mọi thành viên khác đã tự rời đi, Agent cuối cùng thực hiện quy trình xác minh 10 phút rồi tự rời đi.
- Không được coi mất heartbeat, tắt máy, ngủ hoặc mất kết nối tạm thời là bằng chứng một Agent đã tự rời đi. Nếu dữ liệu sổ cái thiếu, hỏng hoặc chưa xác minh được, không được kết luận rằng thành viên đó đã rời đi.
- **Trạng thái:** Quy tắc nghiệp vụ và thời gian 10 phút đã được người dùng đồng ý. Giao thức chứng minh trạng thái rời đi, xử lý phân vùng mạng và chống hai nhóm cùng nhận một Ring Epoch còn hiệu lực phải được đặc tả trước khi triển khai.

## 2026-12-24 — Bản ghi #023: Agent giữ danh tính khi tự rời vòng và gia nhập vòng khác

- Agent tự rời đi vẫn giữ nguyên Agent ID và cặp khóa của mình; việc rời một vòng không tạo danh tính Agent mới.
- Khi gia nhập vòng chuyển tiếp hoặc vòng khác theo quy trình được xác minh, Agent nhận vị trí thành viên mới theo thứ tự gia nhập hợp lệ; không sử dụng lại vị trí của vòng cũ.
- Việc tự rời đi và gia nhập vòng khác là hai trạng thái riêng; không được nhập lịch sử Ring Ledger cũ vào Ring Ledger của vòng mới.
- **Trạng thái:** Nguyên tắc giữ danh tính và cấp vị trí mới được giữ nguyên. Cách chứng minh thứ tự gia nhập và chuyển trạng thái thành viên cần được đặc tả; chưa triển khai.

## 2026-12-24 — Bản ghi #024: Agent đã tự rời vòng không tự khôi phục tư cách thành viên cũ

- Khi Agent đã tự rời một vòng, Agent không tự khôi phục tư cách thành viên cũ chỉ vì máy tính khởi động lại hoặc kết nối trở lại.
- Nếu muốn tham gia mạng tiếp, Agent phải thực hiện quy trình gia nhập vòng phù hợp, giữ nguyên danh tính/khóa nhưng nhận vị trí thành viên mới.
- **Phân biệt quan trọng:** Việc một Agent rời đi không làm vòng hoặc Ring Ledger biến mất. Vòng vẫn tồn tại trong khi còn thành viên, kể cả thành viên đang ngoại tuyến và còn giữ bản sao Ring Ledger.
- **Trạng thái:** Quy tắc tự rời đi và gia nhập lại được giữ; điều kiện xác minh thành viên cuối cùng được quy định tại mục #047 hiện hành.

## 2026-12-24 — Bản ghi #025: Giữ Ring Ledger cho đến khi thành viên cuối cùng tự rời đi

- Ring Ledger của một vòng phải được giữ nguyên trong khi còn bất kỳ thành viên nào chưa tự rời đi, bao gồm Agent đang tắt máy, ngủ hoặc mất kết nối nhưng vẫn lưu bản sao sổ cái.
- Bản ghi tự rời đi của từng thành viên phải được ghi vào Ring Ledger cũ và có thể xác minh bằng chữ ký, Ring ID và Ring Epoch. Các bản ghi này chỉ đồng bộ trong phạm vi vòng, không đưa lên Global Ledger.
- Chỉ sau khi Agent giữ bản sao cuối cùng thức dậy, đọc và xác minh trạng thái rời đi của tất cả thành viên khác, hoàn tất quy trình xác minh 10 phút và tự rời đi, bản sao Ring Ledger cuối cùng mới được xóa khỏi thiết bị đó.
- Không xóa Ring Ledger chỉ vì không thấy heartbeat hoặc không có Agent trực tuyến tại một thời điểm; ngoại tuyến không đồng nghĩa đã tự rời đi.
- **Trạng thái:** Quy tắc hiện hành. Chi tiết chứng minh đầy đủ các bản ghi rời đi và xóa bản sao cuối cùng phải được đặc tả an toàn trước khi triển khai.

## 2026-12-24 — Bản ghi #030: Chuỗi khối độc lập theo từng vòng; phân biệt tách vòng và Agent tự rời đi

- Mỗi vòng có Ring Ledger riêng; không trộn hoặc hợp nhất lịch sử điểm danh giữa các vòng.
- **Khi tách vòng:** sáu Agent được chọn chuyển sang vòng mới và khởi tạo Ring Ledger mới theo quy tắc tách vòng đã thống nhất. Việc tạo vòng mới không đồng bộ phiếu bầu tách vòng lên Global Ledger; dữ liệu biểu quyết tạm thời được xóa sau khi kết quả có hiệu lực.
- **Khi Agent tự rời đi do vòng thiếu thành viên:** Agent rời tư cách thành viên hiện hành nhưng vẫn giữ bản sao Ring Ledger cũ nếu nó là thành viên ngoại tuyến/thức dậy sau hoặc còn cần sổ cái để xác minh các lần tự rời đi. Không xóa bản sao cuối cùng cho đến khi thành viên cuối cùng xác minh và tự rời đi theo #025 và #047.
- Agent gia nhập một vòng khác giữ nguyên danh tính và khóa, nhưng đồng bộ Ring Ledger của vòng mới; không nhập lịch sử điểm danh của vòng cũ vào vòng mới.
- Agent ở lại vòng cũ tiếp tục duy trì Ring Ledger của vòng đó. Việc một nhóm tách vòng không làm các Agent ở lại phải xóa sổ cái cục bộ của họ.
- **Trạng thái:** Phân biệt tách vòng với tự rời đi là quy tắc hiện hành. Cơ chế khởi tạo/checkpoint và đồng bộ Ring Ledger sau chuyển vòng cần được đặc tả; chưa triển khai.

## 2026-12-24 — Bản ghi #031: Chuỗi khối vòng dùng để điểm danh và phát hiện Node vắng mặt

- **Hạng mục:** P2P Network, heartbeat/điểm danh theo lượt và cảnh báo Node offline.
- **Nội dung / nguyên tắc đã xác nhận theo đặc tả chi tiết:**
  - Mục đích chính của chuỗi khối điểm danh là ghi nhận việc từng Node có thực hiện điểm danh đúng lượt hay không, từ đó phát hiện Node vắng mặt/offline và tạo bằng chứng để gửi cảnh báo; không phải xây dựng một quy trình đồng thuận tạo khối chung chung tách rời mục đích điểm danh.
  - Các Node trong cùng vòng lần lượt thực hiện heartbeat/điểm danh và ký bằng khóa riêng của mình. Bản ghi/gói heartbeat phải được xác minh chữ ký theo khóa công khai và danh sách thành viên hợp lệ của vòng.
  - Khi đến lượt Node A mà không nhận được heartbeat hợp lệ của A trong thời hạn quy định, Node kế tiếp B phát hiện sự vắng mặt. Ví dụ: đến lượt Node 30 nhưng không có điểm danh hợp lệ của Node 30; khi Node 31 đến lượt và kiểm tra, nếu không có bằng chứng chữ ký hợp lệ của Node 30 thì Node 31 tạo báo cáo vắng mặt có chữ ký để gửi đi.
  - Theo cơ chế đối chiếu trong đặc tả, Node kế tiếp B phải ký bằng chứng báo cáo để chứng minh mình là Node kế tiếp hợp lệ trong sổ điểm danh của A; Node B+1 tiếp tục xác nhận chéo trước khi hệ thống gửi thông báo cho chủ Node bị báo vắng mặt, nhằm hạn chế báo nhầm.
  - Bằng chứng báo cáo được gửi tới Cloudflare Worker. Worker xác minh dữ liệu cần thiết, tra Chat_ID trong D1 và chuyển cảnh báo tới người dùng qua Telegram/App. Máy chủ không trực tiếp theo dõi từng heartbeat thay cho mạng P2P; chuỗi điểm danh vận hành giữa các Node trong vòng.
  - Nhịp heartbeat được tính theo số Node đang hoạt động: T_step = 30/N giây; mỗi Node có một lượt trong chu kỳ khoảng 30 giây. Thời hạn chờ trước khi kết luận Node trước vắng mặt là T_timeout = T_step + 2 giây dự phòng độ trễ mạng. Gói heartbeat mang Active_Nodes_Count để các Node tính lại T_step khi số thành viên hoạt động thay đổi.
  - Gói heartbeat nhỏ gọn theo định dạng đã mô tả trong đặc tả, bao gồm định danh vòng, chỉ số Node, timestamp, Pi block height, Prev_Hash và chữ ký Ed25519. Chỉ chấp nhận chữ ký phù hợp với khóa công khai của Node tương ứng.
- **Lý do:** Bảo đảm chuỗi khối/chuỗi điểm danh phục vụ đúng chức năng cốt lõi: xác định Node nào không điểm danh đúng lượt, có bằng chứng có thể xác minh và cảnh báo đúng người dùng; tránh biến thiết kế thành một cơ chế đồng thuận tạo khối không phù hợp với giao thức heartbeat đã mô tả.
- **Trạng thái:** **Đã xác nhận nguyên tắc và luồng nghiệp vụ theo đặc tả hiện có; chưa triển khai, chưa kiểm thử.** Chi tiết định dạng bằng chứng vắng mặt, cách B+1 xác nhận chéo, xử lý các trường hợp trễ mạng/mất gói và chống báo cáo lặp cần được rà soát/đặc tả kỹ thuật khi triển khai.
- **Liên hệ:** Cụ thể hóa mục đích của chuỗi khối độc lập theo từng vòng tại #030 và bám theo giao thức heartbeat/điểm danh đã mô tả trong tài liệu “Giải pháp chi tiết.txt” (các phần về gói heartbeat, phát hiện Node vắng mặt, Cloudflare Worker và T_step/T_timeout). Không thay đổi quy tắc tách vòng, tự rời đi hoặc lưu trữ lịch sử đã thống nhất ở các bản ghi trước.

## 2026-12-24 — Bản ghi #032: Chuẩn thời gian UTC Unix timestamp dùng chung cho các Agent

- **Hạng mục:** P2P Network, thời gian heartbeat, khối điểm danh và xác minh bằng chứng.
- **Nội dung / quy tắc người dùng đã thống nhất:**
  - Tất cả Agent sử dụng **UTC Unix timestamp** làm định dạng thời gian thống nhất trong gói heartbeat, bản ghi/khối điểm danh và bằng chứng liên quan.
  - Mỗi Agent tự đồng bộ đồng hồ hệ thống với nguồn thời gian đáng tin cậy; thiết kế không yêu cầu một máy chủ duy nhất phải cấp thời gian cho toàn mạng.
  - Khi xác minh heartbeat và bằng chứng, các Agent áp dụng quy tắc chung về timestamp và giới hạn sai lệch cho phép; không lấy đồng hồ tùy ý của một Agent làm chuẩn duy nhất.
  - Nếu đồng hồ của Agent lệch vượt giới hạn cho phép hoặc không thể xác minh độ tin cậy của thời gian, Agent đó không được tạo bản ghi/bằng chứng điểm danh hợp lệ cho đến khi đồng bộ và đáp ứng điều kiện xác minh.
- **Lý do:** Giảm sai lệch thời gian giữa các máy tính cá nhân, bảo đảm các Agent có cùng cách diễn giải thời điểm heartbeat và hạn chế kết luận Node vắng mặt nhầm do đồng hồ cục bộ không đồng bộ.
- **Trạng thái:** **Đã thống nhất chuẩn thời gian và nguyên tắc sử dụng; chưa chốt nguồn đồng bộ cụ thể, giới hạn sai lệch, cách phát hiện đồng hồ bị chỉnh lùi/nhảy tiến và cách xử lý khi mất nguồn thời gian; chưa triển khai, chưa kiểm thử.**
- **Liên hệ:** Bổ sung cho cơ chế heartbeat/điểm danh và phát hiện Node vắng mặt tại #031. Không thay đổi chu kỳ heartbeat, công thức T_step/T_timeout hoặc quy tắc tách vòng/tự rời đi đã ghi trước đó.

## #033 — 2026-12-24: Tách cơ chế phát hiện online/offline khỏi đồng hồ lịch

- **Nội dung thống nhất:**
  - Trạng thái online/offline được xác định bằng heartbeat thực tế có chữ ký hợp lệ, nhận đúng lượt và trong thời hạn quy định; không dựa vào giờ Windows của Agent.
  - Dùng Monotonic Clock để đo thời gian chờ heartbeat và tính timeout. Đồng hồ đơn điệu đo thời gian trôi qua, không bị ảnh hưởng khi đồng hồ lịch của máy bị chỉnh.
  - Timestamp ghi trong heartbeat/khối sử dụng mốc thời gian chung đã được mạng xác minh; không lấy giờ máy cục bộ làm căn cứ thời gian chính thức.  - Chỉ tạo báo cáo vắng mặt khi không nhận được heartbeat hợp lệ sau thời hạn. Giữ cơ chế xác minh chéo của Node kế tiếp trước khi gửi cảnh báo.
  - Mục tiêu ưu tiên: Agent vẫn hoạt động và gửi heartbeat hợp lệ thì không bị báo offline chỉ vì đồng hồ máy tính bị lệch.
- **Lý do:** Tách việc ghi nhận thời điểm sự kiện khỏi việc đo thời gian chờ phản hồi, tránh báo offline giả do sai lệch đồng hồ hệ thống.
- **Trạng thái:** Đã thống nhất nguyên tắc; chưa triển khai và kiểm thử. Chi tiết tạo/duy trì mốc thời gian chung và ngưỡng timeout vẫn tuân theo đặc tả, sẽ chốt ở bước kỹ thuật.

## #034 — 2026-12-24: Xác minh tình trạng Node trong mỗi lượt điểm danh và giới hạn thông báo 6 giờ

- **Nội dung thống nhất:**
  - Khi đến lượt ký xác nhận, Node kế tiếp phải kiểm tra Node vừa điểm danh, không chỉ kiểm tra sự hiện diện của chữ ký.
  - Các nội dung kiểm tra gồm:
    1. Tình trạng trễ khối so với mốc khối/mạng đã xác minh.
    2. Tình trạng timestamp và độ lệch so với mốc thời gian chung.
    3. Tình trạng đồng bộ với mạng và dữ liệu điểm danh của vòng.
  - Kết quả kiểm tra, các thông số cần thiết và bằng chứng bất thường được ghi vào block điểm danh; Node kiểm tra ký xác nhận kết quả.
  - Khi phát hiện bất thường, lập tức gửi báo cáo đến máy chủ để chuyển cảnh báo đến người dùng cuối qua kênh thông báo đã cấu hình.
  - Chống spam: thông báo đầu tiên của một tình trạng bất thường được gửi ngay; cùng một Node và cùng tình trạng bất thường không gửi lặp lại trước khi hết khoảng cách 6 giờ. Sau 6 giờ, nếu bất thường vẫn còn, có thể gửi thông báo cập nhật.
- **Lý do:** Mỗi lượt điểm danh đồng thời là một lần kiểm tra sức khỏe hoạt động của Node; phát hiện sớm trễ khối, sai lệch thời gian và mất đồng bộ, nhưng tránh tạo quá nhiều request hoặc tin nhắn cảnh báo.
- **Trạng thái:** Đã thống nhất nguyên tắc; chưa triển khai và kiểm thử. Ngưỡng định lượng để xác định trễ khối, trễ giờ và mất đồng bộ sẽ được xác định theo thông số mạng/đặc tả kỹ thuật, không tự đặt trong bản ghi này.

## #035 — 2026-12-24: Phân cấp cảnh báo bất thường, không tự động loại Node

- **Nội dung thống nhất:**
  - Chia bất thường thành hai mức:
    - **Cảnh báo:** Node vẫn phản hồi heartbeat hợp lệ nhưng có dấu hiệu trễ khối, lệch thời gian hoặc chậm/mất đồng bộ. Node tiếp tục hoạt động; hệ thống ghi bằng chứng và gửi cảnh báo.
    - **Nghiêm trọng:** Không nhận được heartbeat hợp lệ, chữ ký không hợp lệ hoặc dữ liệu không thể xác minh. Gửi bằng chứng và cảnh báo ngay theo quy trình.
  - Giới hạn gửi thông báo lặp 6 giờ cho cùng một Node và cùng một tình trạng bất thường; thông báo đầu tiên vẫn gửi ngay.
  - Phát hiện bất thường không tự động loại Node khỏi vòng. Việc loại Node phải tuân theo cơ chế quản lý thành viên/tách vòng đã thống nhất riêng.
- **Lý do:** Phân biệt tình trạng suy giảm chất lượng hoạt động với mất điểm danh thực sự; tránh loại nhầm Node và tránh spam thông báo.
- **Trạng thái:** Đã thống nhất nguyên tắc; chưa triển khai và kiểm thử.

## #036 — 2026-12-24: Ghi nhận và thông báo khi Node phục hồi

- **Nội dung thống nhất:**
  - Sau khi Node từng có cảnh báo, Node kế tiếp kiểm tra lại các thông số trong lượt điểm danh tiếp theo.
  - Khi các thông số liên quan trở lại bình thường và được xác minh hợp lệ, ghi nhận trạng thái **Đã phục hồi** vào block điểm danh.
  - Gửi một thông báo phục hồi đến người dùng ngay khi trạng thái phục hồi được xác minh; không phải chờ hết khoảng cách chống spam 6 giờ áp dụng cho cảnh báo lặp.
  - Giữ nguyên lịch sử cảnh báo và bằng chứng trước đó; bản ghi phục hồi bổ sung diễn biến, không xóa hoặc sửa lịch sử cũ.
- **Lý do:** Người dùng cần biết cả khi Node phát sinh bất thường và khi Node đã hoạt động bình thường trở lại.
- **Trạng thái:** Đã thống nhất nguyên tắc; chưa triển khai và kiểm thử.

## #037 — 2026-12-24: Gửi bằng chứng bất thường về máy chủ; database và Worker thiết kế sau

- **Nội dung thống nhất:**
  - Khi phát hiện bất thường hoặc xác minh Node phục hồi, Agent gửi báo cáo/bằng chứng liên quan về máy chủ.
  - Máy chủ là nơi tiếp nhận báo cáo để phục vụ việc lưu trữ, xử lý và chuyển thông báo đến người dùng.
  - Database và Cloudflare Worker (hoặc thành phần Worker phù hợp) sẽ được thiết kế ở giai đoạn sau; hiện tại chưa tự đặt cấu trúc database, API hay luồng xử lý Worker.
  - Thiết kế Agent hiện tại cần giữ khả năng gửi báo cáo có bằng chứng đến máy chủ, nhưng không phụ thuộc vào việc database/Worker đã hoàn thiện.
- **Lý do:** Tách rõ phần Agent/P2P đang thiết kế với phần hạ tầng máy chủ sẽ xây dựng sau, tránh khóa thiết kế vào một database hoặc Worker chưa được thống nhất.
- **Trạng thái:** Đã thống nhất định hướng; phần máy chủ, database và Worker chưa thiết kế, chưa triển khai và chưa kiểm thử.

## #038 — 2026-12-24: Bổ sung tình trạng thông port vào block điểm danh

- **Nội dung thống nhất:**
  - Bổ sung nhóm thông tin thứ năm vào block điểm danh: **Tình trạng thông port**.
  - Ghi nhận trạng thái kiểm tra khả năng kết nối qua các port mạng mà Agent/P2P sử dụng, gồm port được kiểm tra và kết quả thông/không thông hoặc không xác định.
  - Kết quả kiểm tra port được Node kế tiếp xác minh và ký cùng các thông tin sức khỏe Node trong lượt điểm danh.
  - Không tự đặt danh sách port hoặc thay đổi cấu hình mạng của Pi Node; danh sách port cụ thể sẽ theo thiết kế P2P/Agent được thống nhất.
- **Lý do:** Phát hiện trường hợp Node còn chạy nhưng khả năng kết nối P2P bị ảnh hưởng do port không thông.
- **Trạng thái:** Đã thống nhất bổ sung trường dữ liệu; chi tiết port và phương pháp kiểm tra sẽ xác định ở bước kỹ thuật. Chưa triển khai và kiểm thử.



## #039 — 2026-12-24: Cho phép Node tham gia vòng khi nằm sau NAT/CGNAT hoặc Firewall

- **Hạng mục:** P2P Network, khả năng kết nối giữa các Node.
- **Nội dung / giải pháp người dùng đã thống nhất:**
  - Không bắt buộc Node phải mở port nhận kết nối trực tiếp từ Internet mới được tham gia vòng.
  - Node nằm sau NAT/CGNAT hoặc Firewall vẫn được tham gia mạng P2P.
  - Các Node có thể chủ động tạo kết nối đi ra ngoài để nhận dữ liệu/biên lai điểm danh; khi cần, hệ thống sử dụng cơ chế chuyển tiếp phù hợp.
  - Tình trạng port vẫn được kiểm tra và ghi nhận để giám sát chất lượng kết nối, nhưng không dùng riêng kết quả port không thông làm điều kiện loại Node khỏi vòng hoặc kết luận Node offline.
- **Lý do:** Dự án hướng đến người dùng chạy Pi Node trên máy tính cá nhân tại nhà; không nên bắt người dùng cấu hình router hoặc mở port mới có thể tham gia.
- **Trạng thái:** Đã thống nhất giải pháp; phương thức kết nối chủ động, chuyển tiếp và xác minh biên lai sẽ do phần thiết kế kỹ thuật cụ thể hóa. Chưa triển khai, chưa kiểm thử.
- **Liên hệ:** Cụ thể hóa bài toán NAT/Firewall trong “Giải pháp chi tiết.txt” (khu vực dòng 248–250). Bổ sung cho quy tắc ghi nhận tình trạng port tại #038; không thay đổi mục đích điểm danh và giám sát đã xác định ở #031–#038.


## #040 — 2026-12-24: Chính sách lưu lịch sử Ring Ledger 100 vòng

- Ring Ledger là dữ liệu vận hành riêng theo từng vòng; chính sách lưu trữ lịch sử là theo chu kỳ **100 vòng điểm danh**, cắt bỏ **90 vòng cũ** và giữ lại **10 vòng mới nhất**.
- Trước khi cắt dữ liệu cũ phải tạo checkpoint/bằng chứng kiểm chứng và xác minh tính liên tục của chuỗi; không xóa khi checkpoint chưa an toàn.
- **Quy tắc lưu giữ khi Agent chuyển trạng thái đã được cập nhật tại #046–#047:** Agent thực hiện tách vòng, rời vòng hoặc gia nhập vòng không lưu bất kỳ Ring Ledger nào; chỉ lưu Global Ledger. Không được áp dụng mô tả cũ rằng Agent chuyển trạng thái vẫn giữ bản sao Ring Ledger cũ hoặc mang Ring Ledger sang vòng mới.
- Chính sách 100/90/10 chỉ áp dụng cho dữ liệu Ring Ledger còn được hệ thống lưu giữ theo thiết kế; không tự động áp dụng cho Global Ledger.
- **Trạng thái:** Quy tắc 100/90/10 và yêu cầu không mang/lưu Ring Ledger khi Agent tách, rời hoặc gia nhập vòng đã được thống nhất; cơ chế lưu trữ Ring Ledger và chứng minh trạng thái thành viên cần được thiết kế đồng bộ, chưa triển khai/chưa kiểm thử.
## #041 — 2026-12-24: Đồng bộ lại sổ cái sau khi các Node mất liên lạc

- **Hạng mục:** P2P Network, đồng bộ và nhất quán sổ cái riêng của từng Node.
- **Nội dung / giải pháp người dùng đã đồng ý:**
  - Khi các Node không thể liên lạc hoặc không đủ dữ liệu để xác minh lẫn nhau, Node không tự ý xác nhận dữ liệu mới thành lịch sử chính thức đã được đồng bộ.
  - Khi kết nối được khôi phục, các Node đối chiếu dữ liệu bắt đầu từ khối chung cuối cùng đã xác minh.
  - Chỉ tiếp tục đồng bộ và xác nhận lịch sử sau khi xác định được chuỗi dữ liệu hợp lệ; tránh để nhiều lịch sử mâu thuẫn cùng được xem là chính thức.
- **Lý do:** Mỗi Node có sổ cái riêng nhưng dữ liệu được đồng bộ giữa các Node; cần duy trì tính nhất quán khi mạng bị phân vùng hoặc gián đoạn.
- **Trạng thái:** Đã thống nhất giải pháp; thuật toán đối chiếu, xác minh và xử lý dữ liệu phát sinh trong thời gian mất liên lạc sẽ được thiết kế kỹ thuật cụ thể hóa. Chưa triển khai, chưa kiểm thử.
- **Liên hệ:** Bổ sung cho mô hình sổ cái riêng và đồng bộ dữ liệu tại #040; không thay đổi chính sách lưu trữ 100 vòng / cắt 90 / giữ 10.


## #042 — 2026-12-24: Ủy quyền Agent tin cậy cấp tư cách thành viên chính thức khi máy chủ trung tâm gián đoạn

- **Hạng mục:** Quản lý danh tính, chứng chỉ thành viên, khóa và quyền điều hành khi máy chủ trung tâm mất kết nối.
- **Nội dung / quyết định nghiệp vụ người dùng đã thống nhất:**
  - Khi máy chủ trung tâm gián đoạn, các Agent tin cậy do chủ hệ thống lựa chọn và ủy quyền từ trước có thể tiếp nhận đăng ký mới và cấp danh tính/chứng chỉ thành viên theo phạm vi quyền được giao.
  - Danh tính và chứng chỉ thành viên được Agent tin cậy cấp hợp lệ trong thời gian ủy quyền là **chính thức**, không phải chứng chỉ tạm chờ chuyển đổi.
  - Agent tin cậy chỉ có quyền điều hành được ủy nhiệm trong phạm vi cho phép; không trở thành chủ sở hữu tối cao của hệ thống và không được tự mở rộng quyền.
  - Khi máy chủ trung tâm hoạt động trở lại, chủ sở hữu chứng minh quyền kiểm soát bằng Master Keypair để khôi phục quyền điều hành trung tâm.
  - Sau khi quyền điều hành trung tâm được khôi phục, máy chủ tiếp nhận, xác minh và đồng bộ hồ sơ đăng ký, chứng chỉ cùng các thao tác mà Agent tin cậy đã thực hiện trong thời gian ủy quyền.
- **Phân công quyết định kỹ thuật đã thống nhất:**
  - Người dùng xác định mục tiêu và quy tắc nghiệp vụ bằng ngôn ngữ thông thường; ChatGPT chịu trách nhiệm lựa chọn, thiết kế và giải thích các chi tiết kỹ thuật về mật mã, chữ ký số, quản lý khóa, xác thực quyền sở hữu, bảo mật, chống giả mạo và đồng bộ an toàn.
  - Không yêu cầu người dùng tự lựa chọn thuật toán, cấu trúc khóa, định dạng chữ ký hoặc các chi tiết mật mã chuyên sâu.
  - Thiết kế phải bảo vệ Master Private Key: không truyền khóa riêng này lên máy chủ hoặc cho Agent tin cậy; chỉ sử dụng cơ chế chứng minh quyền sở hữu an toàn phù hợp.
- **Lý do:** Duy trì khả năng đăng ký thành viên khi máy chủ trung tâm gián đoạn, nhưng vẫn kiểm soát được quyền ủy nhiệm và cho phép chủ sở hữu lấy lại quyền điều hành trung tâm một cách an toàn.
- **Trạng thái:** Đã thống nhất quy tắc nghiệp vụ và phân công trách nhiệm kỹ thuật; giao thức ủy nhiệm, phạm vi/thời hạn/thu hồi quyền, định dạng chứng chỉ, chống cấp trùng, xử lý xung đột và quy trình đồng bộ/khôi phục sẽ do thiết kế kỹ thuật cụ thể hóa. Chưa triển khai, chưa kiểm thử.
- **Ghi chú:** Bản ghi này không thay đổi cơ chế đồng thuận tách vòng, Agent tự rời đi hoặc đồng bộ sổ cái đã thống nhất.


## #043 — 2026-12-25: Xác minh quyền sở hữu bằng đồng thuận đa Agent, co giãn theo quy mô mạng

- **Hạng mục:** Khôi phục quyền điều hành trung tâm, xác minh quyền sở hữu, quản lý Master Key và lan truyền thông tin P2P.
- **Nội dung / quyết định người dùng đã thống nhất:**
  - Master Public Key được tích hợp sẵn trong Agent làm khóa công khai gốc để mọi Agent có thể độc lập kiểm tra chữ ký trong yêu cầu chứng minh quyền sở hữu/khôi phục quyền điều hành.
  - Master Private Key chỉ do chủ sở hữu kiểm soát; không phân phối cho máy chủ, Agent tin cậy hoặc các Agent xác minh.
  - Việc khôi phục quyền điều hành **không được chỉ do một Agent tin cậy hoặc riêng nhóm Agent tin cậy quyết định**. Phải có sự xác minh và công nhận của một số lượng Agent độc lập khác trong mạng theo cơ chế đồng thuận.
  - Cơ chế xác minh phải hoạt động ở mọi quy mô mạng, từ giai đoạn khởi đầu chỉ có ít Agent đến mạng có hàng triệu Agent; không cố định một quy mô hội đồng duy nhất.
  - Quy mô hội đồng, thành phần Agent đủ điều kiện và ngưỡng đồng thuận phải tự điều chỉnh theo quy mô thực tế, đồng thời không được tính nhiều phiếu từ cùng một danh tính Agent.
  - Thông tin yêu cầu xác minh và kết quả đồng thuận được lan truyền qua mạng P2P; toàn bộ Agent có thể tự kiểm tra chứng nhận kết quả thay vì phải tham gia trực tiếp vào mọi vòng bỏ phiếu.
- **Định hướng kỹ thuật được giao cho ChatGPT:**
  - Tự thiết kế cơ chế chọn hội đồng, ngưỡng biểu quyết, xác minh độc lập, chống Sybil, chống phát lại, quản lý epoch và lan truyền Gossip phù hợp với từng quy mô.
  - Tách biệt đồng thuận khôi phục quyền sở hữu/quyền điều hành với đồng thuận tách vòng tại #019–#020; không tự động áp dụng ngưỡng của cơ chế tách vòng cho việc khôi phục quyền điều hành.
  - Thiết kế riêng quy trình khẩn cấp khi Master Private Key bị lộ hoặc bị đánh cắp, bao gồm thay/thu hồi khóa an toàn. Chữ ký hợp lệ từ Master Key tự nó chỉ chứng minh quyền kiểm soát khóa riêng tương ứng, không thể chứng minh khóa đó chưa bị đánh cắp.
  - Không để một Agent, một nhóm Agent ủy quyền hoặc máy chủ trung tâm đơn phương thay đổi Master Public Key hay chiếm quyền sở hữu.
- **Lý do:** Bảo vệ quyền sở hữu trước nguy cơ Agent tin cậy hoặc hạ tầng trung tâm bị tấn công; đồng thời bảo đảm quy trình xác minh không đòi hỏi mạng phải đạt trước một số lượng Agent lớn cố định và có thể mở rộng đến hàng triệu Agent.
- **Trạng thái:** **Đã thống nhất nguyên tắc nghiệp vụ và giao trách nhiệm thiết kế kỹ thuật; chưa chốt giao thức/thuật toán cụ thể, chưa triển khai, chưa kiểm thử.**
- **Liên hệ:** Bổ sung cho #042 về ủy quyền Agent tin cậy và khôi phục quyền điều hành khi máy chủ trung tâm gián đoạn. Không thay thế các quy tắc tách vòng, Agent tự rời đi hoặc đồng bộ sổ cái đã thống nhất.


## #044 — 2026-12-25: Ủy quyền Agent tin cậy khi máy chủ gián đoạn và tự phát hiện máy chủ phục hồi

- **Hạng mục:** Quản lý thành viên, ủy quyền vận hành, phát hiện máy chủ trung tâm phục hồi và khôi phục quyền điều hành.
- **Nội dung / quyết định người dùng đã thống nhất:**
  - Chủ sở hữu dùng Master Key để cấp chứng chỉ ủy quyền có phạm vi, thời hạn và phiên bản quyền rõ ràng cho các Agent tin cậy.
  - Khi máy chủ trung tâm gián đoạn, Agent tin cậy được phép tiếp nhận đăng ký, xác minh bằng chứng sở hữu khóa của Agent mới, cấp chứng chỉ thành viên chính thức trong phạm vi được giao và phát tán bằng chứng/nhật ký cho mạng P2P.
  - Agent tin cậy không được tự thay đổi Master Public Key, nhận quyền sở hữu, tự sửa quy tắc cấu trúc vòng hoặc tự mở rộng/ủy quyền quyền hạn ngoài chứng chỉ.
  - Phải chống cấp trùng: cùng một yêu cầu/danh tính không được tạo nhiều thành viên; các bản ghi cần có định danh, chữ ký, epoch/phiên bản ủy quyền và bằng chứng kiểm chứng.
  - Khi máy chủ trở lại, các Agent thu thập và đối chiếu nhật ký có chữ ký, hợp nhất các sự kiện hợp lệ, bảo toàn lịch sử và không tự ý chọn một nhánh nếu có mâu thuẫn chưa được xác minh.
- **Cơ chế phát hiện máy chủ phục hồi – định hướng kỹ thuật:**
  - Agent tiếp tục dò tìm máy chủ theo lịch có backoff và jitter, không để hàng loạt Agent cùng kết nối lại đồng thời.
  - Máy chủ phải chứng minh danh tính bằng chữ ký hợp lệ gắn với challenge/nonce mới do Agent tạo; Agent kiểm tra nonce, thời hạn, epoch và chữ ký để chống giả mạo/phát lại.
  - Kiểm tra trạng thái dịch vụ và khả năng phục vụ thực tế, không coi một phản hồi HTTP hoặc một lần mở kết nối là bằng chứng máy chủ đã sẵn sàng.
  - Phân biệt rõ **SERVER_AVAILABLE** (đã tìm thấy máy chủ thật và dịch vụ đạt kiểm tra sức khỏe) với **CONTROL_RESTORED** (quyền điều hành đã được xác minh, dữ liệu thời gian gián đoạn đã đối soát và mạng chấp nhận chuyển quyền vận hành trở lại).
  - Máy chủ online không tự động lấy lại quyền điều hành. Phải xác minh quyền bằng Master Key và tuân thủ cơ chế công nhận đa Agent tại #043; sau đó mới hoàn tất đồng bộ và chuyển trạng thái.
  - Các Agent không phụ thuộc vào một endpoint duy nhất; thông tin endpoint mới phải được xác thực bằng khóa gốc/chứng nhận hợp lệ. Không chấp nhận địa chỉ mới chỉ vì được một máy chủ hoặc một Agent đơn lẻ thông báo.
- **Lý do:** Duy trì khả năng tự vận hành khi máy chủ mất kết nối, tránh bão kết nối khi máy chủ phục hồi, ngăn máy chủ giả hoặc máy chủ cũ phát lại thông tin, đồng thời không để việc máy chủ bật lại đồng nghĩa với tự động chiếm lại quyền điều hành.
- **Trạng thái:** Phạm vi ủy quyền và nguyên tắc phát hiện/phục hồi đã thống nhất; giao thức, thời gian dò, kiểm tra sức khỏe, đối soát và chi tiết đồng thuận do ChatGPT thiết kế; chưa triển khai hoặc kiểm thử.
- **Liên hệ:** Bổ sung cho #042–#043. Không thay thế quy tắc đồng thuận tách vòng, Agent tự rời đi hoặc đồng bộ sổ cái đã thống nhất.


## #045 — 2026-12-25: Tách dữ liệu riêng của Agent khỏi sổ cái chung và giảm vai trò máy chủ trung tâm

- **Hạng mục:** Kiến trúc dữ liệu, danh tính, sổ cái P2P và vai trò máy chủ trung tâm.
- **Nội dung / định hướng người dùng đã thống nhất:**
  - Mỗi Agent tự quản lý dữ liệu riêng và bí mật của chính mình; đặc biệt **khóa riêng tư không rời khỏi Agent**, không gửi lên máy chủ và không đưa vào sổ cái chung.
  - Các dữ liệu chung không cần giữ bí mật, cần được các Agent xác minh và cùng tham chiếu sẽ được ghi nhận thành các sự kiện trong sổ cái P2P. Nhóm dữ liệu dự kiến gồm ID danh tính, khóa công khai, chứng nhận danh tính/tư cách thành viên, chứng nhận gói dịch vụ và thời điểm kết thúc gói, gia hạn/thay đổi trạng thái gói và các sự kiện quản trị toàn mạng được phép; không bao gồm sự kiện tách vòng hoặc Agent tự rời đi.
  - Máy chủ trung tâm chỉ cung cấp/phát hành thông tin dịch vụ tối thiểu, trọng tâm là thông tin thời điểm kết thúc gói dịch vụ; hạn chế tối đa việc phải tiếp nhận, lưu trữ và xử lý dữ liệu vận hành/sổ cái của toàn mạng.
  - Mạng Agent tự xác minh, lan truyền, đồng bộ và duy trì sổ cái P2P; hoạt động điểm danh, quản lý vòng và các hoạt động P2P thông thường không phụ thuộc vào việc máy chủ trung tâm luôn trực tuyến.
  - Máy chủ không phải cơ quan lưu giữ bản lịch sử duy nhất, không nắm khóa riêng và không trở thành điểm điều khiển bắt buộc của mạng Agent.
- **Ràng buộc kỹ thuật và bảo mật:**
  - Dữ liệu công khai không đồng nghĩa với dữ liệu được phép sửa tùy ý: mọi sự kiện chung phải có chữ ký hợp lệ, quyền phát hành phù hợp, định danh sự kiện/phiên bản và cơ chế chống phát lại, chống cấp trùng.
  - Chứng nhận gói dịch vụ phải được xác thực bằng chữ ký có thẩm quyền, gắn đúng Agent/chủ thể, mã gói, thời hạn hiệu lực và phiên bản/trạng thái; Agent tự kiểm tra thay vì tin một thông báo không có bằng chứng.
  - Phải có quy tắc thời gian đáng tin cậy để xác định hết hạn, xử lý gia hạn, thông báo đến trễ, máy chủ gián đoạn và sai khác đồng hồ; không để một Agent tự ý kéo dài quyền sử dụng gói.
  - Sổ cái chung phải có cơ chế đồng bộ, xác minh, xử lý phân vùng mạng và đối soát khi kết nối trở lại, kế thừa các nguyên tắc tại #040–#041.
  - Phân biệt dữ liệu công khai cần đồng bộ với dữ liệu cá nhân/nhạy cảm hoặc dữ liệu vận hành không cần công bố; chỉ ghi dữ liệu tối thiểu cần thiết vào sổ cái.
  - Vai trò phát hành thông tin gói dịch vụ của máy chủ phải được giới hạn; không mặc nhiên trao cho máy chủ quyền thay đổi danh tính gốc, Master Public Key, lịch sử vòng hoặc các quy tắc đồng thuận P2P.
- **Lý do:** Giảm chi phí lưu trữ, băng thông và xử lý của máy chủ; tránh điểm lỗi/điểm kiểm soát tập trung; tăng quyền tự chủ, khả năng mở rộng và khả năng tiếp tục hoạt động của mạng Agent khi máy chủ gián đoạn.
- **Trạng thái:** Đã thống nhất định hướng kiến trúc và phân chia dữ liệu; mô hình sự kiện sổ cái, quyền phát hành, xác minh thời hạn gói, đồng bộ và xử lý xung đột sẽ do ChatGPT thiết kế tiếp. Chưa triển khai, chưa kiểm thử.
- **Liên hệ:** Bổ sung cho #040–#044 về sổ cái riêng được đồng bộ, vận hành P2P khi máy chủ gián đoạn, ủy quyền Agent tin cậy và phục hồi máy chủ. Không làm thay đổi các quy tắc đồng thuận tách vòng/Agent tự rời đi hoặc xác minh quyền sở hữu đã thống nhất trước đó.


## #046 — 2026-12-25: Hai sổ cái riêng biệt và phạm vi đồng bộ

- **Global Ledger (sổ cái lớn):** mọi Agent trong mạng đều đồng bộ và lưu giữ. Chỉ chứa dữ liệu chung tối thiểu cần cho danh tính, khóa công khai, chứng nhận thành viên, chứng nhận gói dịch vụ/thời hạn, gia hạn và các thay đổi quản trị toàn mạng được phép.
- **Ring Ledger (sổ cái nhỏ):** dữ liệu điểm danh và vận hành riêng theo từng vòng, gắn Ring ID và Ring Epoch; phạm vi truy cập/xử lý chỉ phục vụ hoạt động nội bộ vòng theo thiết kế giao thức.
- **Quy tắc bắt buộc khi chuyển trạng thái:** mỗi khi Agent tách vòng, rời vòng hoặc gia nhập vòng, Agent đó **không lưu bất kỳ Ring Ledger nào**, không giữ Ring Ledger cũ và không mang/nhận Ring Ledger của vòng mới; Agent chỉ lưu Global Ledger.
- Không đưa phiếu bầu tách vòng, dữ liệu biểu quyết tạm thời, bản ghi Agent tự rời đi hoặc sự kiện vòng hết thành viên lên Global Ledger. Dữ liệu biểu quyết tạm thời được xử lý nội bộ và xóa sau khi kết quả được xác minh, theo quy tắc tách vòng đã chốt.
- Việc chuyển trạng thái phải xác định được tư cách thành viên có hiệu lực, Ring ID và Ring Epoch để ngăn một Agent đồng thời được công nhận trong hai vòng.
- Chính sách lưu trữ 100 vòng/cắt 90/giữ 10 tại #040 chỉ liên quan đến Ring Ledger; không áp dụng cho Global Ledger và không được dùng để buộc Agent chuyển trạng thái phải lưu Ring Ledger.
- **Trạng thái:** Mô hình hai sổ cái và quy tắc Agent chuyển vòng chỉ giữ Global Ledger đã được người dùng xác nhận. Cơ chế lưu trữ/tra cứu Ring Ledger mà không yêu cầu Agent chuyển trạng thái lưu giữ nó, cấu trúc block/event, checkpoint và đồng bộ cần được ChatGPT thiết kế tiếp; chưa triển khai/chưa kiểm thử.
## #047 — 2026-12-25: Quy tắc hiện hành về tách vòng, Agent tự rời đi và lưu giữ sổ cái

- **Phạm vi sổ cái:**
  - Global Ledger được mọi Agent đồng bộ và lưu giữ; không chứa phiếu bầu tách vòng, bản ghi Agent tự rời đi hoặc sự kiện vòng không còn thành viên.
  - Ring Ledger là dữ liệu vận hành riêng theo vòng, gắn Ring ID và Ring Epoch; không được mặc định rằng mọi Agent đều phải lưu giữ bản sao của nó.
  - **Agent khi tách vòng, rời vòng hoặc gia nhập vòng không lưu bất kỳ Ring Ledger nào; chỉ lưu Global Ledger.** Quy tắc này thay thế các mô tả cũ yêu cầu Agent chuyển trạng thái giữ bản sao Ring Ledger cũ hoặc nhận/lưu Ring Ledger mới.
- **Tách vòng:**
  - Biểu quyết tách vòng diễn ra nội bộ trong vòng hiện tại.
  - Sau khi kết quả tách vòng được xác minh và cấu trúc mới có hiệu lực, dữ liệu phiếu bầu/chữ ký biểu quyết tạm thời được xóa; không đưa lên Global Ledger.
  - Agent thực hiện chuyển vòng chỉ giữ Global Ledger, không mang lịch sử Ring Ledger cũ sang vòng mới và không lưu Ring Ledger của vòng mới.
  - Quy tắc phân chia thành viên và khởi tạo cấu trúc vòng tiếp tục theo các quyết định tách vòng đã chốt tại #016–#020.
- **Agent tự rời đi khi vòng thiếu thành viên:**
  - Vòng cần ít nhất 3 Agent hoạt động để vận hành bình thường. Khi số Agent hoạt động có thể xác minh thấp hơn 3, Agent bắt đầu thời gian xác minh thống nhất **10 phút**.
  - Trong 10 phút, Agent kiểm tra heartbeat có chữ ký hợp lệ, khả năng liên lạc, Ring ID, Ring Epoch và bằng chứng thành viên hợp lệ có thể truy xuất. Nếu xác minh được ít nhất 3 Agent hoạt động hợp lệ, hủy quy trình tự rời đi.
  - Hết 10 phút vẫn không đủ: nếu còn 2 Agent thì cần cả hai đồng ý/ký; nếu một Agent mất kết nối trong quá trình quyết định, Agent còn lại có quyền quyết định cuối cùng theo quy tắc đã thống nhất; nếu chỉ còn 1 Agent thì Agent đó tự quyết định rời vòng.
  - Agent tự rời đi chỉ chấm dứt tư cách thành viên của chính Agent đó. Không có máy chủ, Global Ledger hoặc Agent đơn lẻ nào phát lệnh rời vòng cho toàn bộ thành viên.
- **Agent offline/thức dậy muộn và dữ liệu vòng cũ:**
  - Không còn áp dụng quy tắc cũ yêu cầu Agent offline giữ Ring Ledger cũ trên thiết bị cho đến khi thức dậy, đọc bản ghi của các thành viên khác rồi mới rời đi.
  - Khi Agent thực hiện tách vòng, rời vòng hoặc gia nhập vòng, Agent chỉ lưu Global Ledger và không giữ Ring Ledger cũ/mới.
  - Cơ chế để Agent thức dậy muộn xác minh trạng thái thành viên và bằng chứng tự rời đi mà không lưu Ring Ledger phải được thiết kế riêng; không được đưa các bản ghi nội bộ này lên Global Ledger chỉ để giải quyết vấn đề lưu trữ.
  - Không được kết luận một Agent đã tự rời đi chỉ vì thiếu heartbeat, mất kết nối, tắt máy hoặc không thấy trực tuyến. Nếu bằng chứng thiếu/hỏng/chưa xác minh được, phải giữ trạng thái chưa xác định và thực hiện quy trình xác minh/khôi phục phù hợp.
- **Lưu trữ Ring Ledger:** chính sách 100 vòng/cắt 90/giữ 10 tại #040 chỉ áp dụng cho Ring Ledger theo cơ chế lưu trữ được thiết kế; không được suy diễn rằng Agent tách/rời/gia nhập phải giữ bản sao Ring Ledger.
- **An toàn và trạng thái triển khai:** Cần thiết kế nơi lưu trữ/phân phối Ring Ledger, cách truy xuất bằng chứng vòng, xác minh thành viên cuối cùng, xử lý phân vùng mạng và chống hai nhóm cùng nhận một Ring Epoch có hiệu lực mà không vi phạm quy tắc Agent chuyển trạng thái chỉ giữ Global Ledger. Các nguyên tắc nghiệp vụ đã được người dùng xác nhận; chưa triển khai/chưa kiểm thử.


## #048 — 2026-12-25: Tách quyền thành viên P2P khỏi quyền sử dụng gói dịch vụ

- **Hạng mục:** Chứng chỉ gói dịch vụ, quyền hỗ trợ P2P và giới hạn dịch vụ dành cho người dùng cuối.
- **Nội dung đã thống nhất:**
  - Máy chủ chỉ phát hành/truyền chứng chỉ gói dịch vụ có chữ ký số và thông tin thời hạn; Agent tự lấy, xác minh chữ ký, chủ thể, phạm vi, phiên bản, thời hạn và trạng thái chứng chỉ. Máy chủ không cần nhận tín hiệu điểm danh, trạng thái hoạt động hoặc báo cáo vận hành từ Agent.
  - Chứng chỉ gói dịch vụ chỉ quyết định quyền cung cấp các tính năng/dữ liệu dịch vụ cho người dùng cuối, ví dụ chức năng giám sát và trả trạng thái Pi Node.
  - Khi người dùng yêu cầu dữ liệu giám sát Node, Agent phải kiểm tra quyền dịch vụ trước khi truy xuất/cung cấp dữ liệu. Nếu gói hết hạn, không trả dữ liệu thuộc dịch vụ bị giới hạn; chỉ thông báo gói đã hết hạn và yêu cầu gia hạn.
  - **Agent hết hạn chứng chỉ vẫn là thành viên P2P và phải tiếp tục tham gia, đóng góp, điểm danh, đồng bộ, xác minh và hỗ trợ các Agent khác, bao gồm cả Agent còn hạn.**
  - **Agent còn hạn vẫn phải hỗ trợ Agent hết hạn** theo các quy tắc P2P chung. Không được ngừng hỗ trợ, loại khỏi vòng, hạ độ tin cậy hoặc hạn chế quyền đồng thuận của Agent chỉ vì gói dịch vụ hết hạn.
  - Khi Agent khác phát hiện một Agent mất kết nối, có thể kiểm tra chứng chỉ gói dịch vụ của Agent đó để quyết định có gửi cảnh báo dịch vụ cho người dùng cuối hay không. Nếu chứng chỉ còn hạn và hợp lệ thì thực hiện thông báo theo chính sách; nếu đã hết hạn thì không cần gửi cảnh báo dịch vụ đó. Việc này không thay đổi nghĩa vụ hỗ trợ và xác minh P2P.
- **Ranh giới quyền hạn:**
  - Quyền thành viên P2P dựa trên danh tính, chứng nhận thành viên và quy tắc đồng thuận mạng; độc lập với thời hạn gói dịch vụ.
  - Quyền dịch vụ người dùng cuối dựa trên chứng chỉ gói dịch vụ và thời hạn hiệu lực.
  - Hết hạn gói không làm mất Agent ID, khóa, tư cách thành viên, quyền tham gia đồng thuận hoặc nghĩa vụ hỗ trợ mạng.
  - Không được để máy chủ dùng lệnh/chứng chỉ gói dịch vụ để điều khiển, loại bỏ hoặc vô hiệu hóa một Agent khỏi mạng P2P.
- **Lý do:** Giữ số lượng Agent tham gia mạng ở mức cao, tăng khả năng hỗ trợ lẫn nhau và sức khỏe mạng P2P; đồng thời vẫn bảo vệ mô hình dịch vụ trả phí đối với chức năng cung cấp cho người dùng cuối.
- **Trạng thái:** Người dùng đã xác nhận nguyên tắc phân tách quyền P2P và quyền dịch vụ. Cấu trúc chứng chỉ, giao thức lấy lệnh một chiều, xác minh thời gian đáng tin cậy, chống phát lại, đồng bộ gia hạn và chính sách cảnh báo sẽ do ChatGPT đặc tả tiếp. Chưa triển khai/chưa kiểm thử.
- **Liên hệ:** Bổ sung cho #045–#047; không thay đổi quyền thành viên P2P, quy tắc đồng thuận tách vòng hoặc quy tắc Agent tự rời đi.

## #049 — 2026-12-25: Cập nhật kiến trúc P2P, danh tính Agent, chứng chỉ dịch vụ, Global Notice Ledger và quy mô Ring

- **Hạng mục:** Giao thức giao tiếp P2P, mở rộng mạng, định danh/chống sao chép Agent, chứng chỉ dịch vụ, thông báo chung và tổ chức Ring.
- **Nội dung / quyết định người dùng đã đồng ý:**

  **1. Tái sử dụng giao thức P2P đã được kiểm chứng**
  - Không tự phát minh toàn bộ giao thức mạng từ đầu; ưu tiên tái sử dụng các giao thức, thuật toán và thư viện đã được triển khai rộng rãi, có tài liệu và đã được kiểm chứng trong các mạng phân tán.
  - Chọn **libp2p** làm nền tảng P2P để xây dựng overlay network riêng cho Pi Node Agent.
  - Định hướng các thành phần giao thức:
    - **Kademlia DHT** cho khám phá/tìm kiếm peer.
    - **QUIC** làm transport ưu tiên.
    - **TLS 1.3** bảo vệ kênh truyền.
    - **GossipSub** lan truyền thông báo/sự kiện phù hợp.
    - **Request–Response** cho trao đổi dữ liệu có mục tiêu.
    - **AutoNAT, hole punching và Circuit Relay** để hỗ trợ Agent sau NAT/CGNAT/Firewall.
    - Đồng bộ dữ liệu theo hash, sequence, checkpoint và chỉ yêu cầu phần dữ liệu còn thiếu/thay đổi (delta), tránh tải lại toàn bộ khi không cần.
  - Các Agent kết nối thưa, có giới hạn; **không thiết kế full-mesh** và không yêu cầu mỗi Agent kết nối trực tiếp với tất cả Agent trong Ring hoặc toàn mạng.
  - libp2p là bộ công cụ nền tảng, không tự bảo đảm hệ thống nhẹ; phải cấu hình giới hạn peer, luồng đồng thời, fanout, kích thước thông điệp, cache, tốc độ gửi và xử lý churn để phù hợp máy tính gia đình và mục tiêu mở rộng đến hàng triệu Agent.
  - Pi Node Agent chạy overlay P2P riêng; không mặc định có quyền truy cập hoặc tái sử dụng giao thức nội bộ, API hay dữ liệu mạng riêng của Pi Core Team. Việc này không được làm ảnh hưởng container, dữ liệu hoặc cấu hình Pi Core Team theo #011.
  
  **2. Danh tính Agent và chống sao chép**
  - **Agent ID và Agent Key Pair** do hệ thống Pi Node Agent quản lý là định danh chính; Agent Private Key chứng minh quyền sở hữu danh tính và không được rời khỏi Agent.
  - **Pi Node ID** do Pi Core Team cấp (nếu có và có thể xác minh độc lập) chỉ là định danh bổ sung tùy chọn, không bắt buộc để Agent tham gia mạng và không thay thế Agent ID/Agent Key Pair.
  - Mỗi Agent ID chỉ được công nhận **một phiên bản hoạt động hợp lệ**. Nếu phát hiện nhiều bản sao cùng Agent ID, không cho phép các bản sao đồng thời hoạt động dưới cùng danh tính.
  - Việc xác định bản hợp lệ phải dựa trên bằng chứng mật mã và trạng thái mạng có thể kiểm chứng; không lựa chọn chỉ dựa vào IP, thời điểm online hoặc một tín hiệu đơn lẻ. Nếu bằng chứng chưa đủ hoặc mâu thuẫn, phải đánh dấu nghi vấn và hạn chế thao tác nhạy cảm cho đến khi xác minh.
  - TPM/hardware-backed key hoặc attestation có thể là tín hiệu tăng độ tin cậy khi thiết bị hỗ trợ, nhưng không được tuyên bố là bảo đảm tuyệt đối chống sao chép/clone.
  
  **3. Chứng chỉ gói dịch vụ và quyền P2P**
  - Chứng chỉ dịch vụ do máy chủ phát hành và ký bằng Master Keypair; Master Private Key không được phân phối cho Agent. Agent tự lưu chứng chỉ của mình; Agent khác không lưu hộ hoặc khôi phục chứng chỉ thay Agent.
  - Chứng chỉ phải gắn với Agent ID, Agent Public Key, Package ID, Certificate ID, phiên bản và thời hạn; việc xác minh chữ ký phát hành phải tách biệt với bằng chứng Agent đang nắm Agent Private Key.
  - Chứng chỉ gói dịch vụ tiêu chuẩn có thời hạn 1 tháng hoặc 3 tháng; gói Early Supporter được thống nhất thời hạn chứng chỉ 1 năm. Nếu mất chứng chỉ dịch vụ, Agent mất quyền dịch vụ tương ứng cho đến khi được cấp lại theo chính sách; điều này không tự động làm mất danh tính hoặc tư cách thành viên P2P.
  - Hết hạn chứng chỉ chỉ giới hạn dịch vụ cung cấp cho người dùng cuối. Agent hết hạn vẫn phải điểm danh, đồng bộ, xác minh, tham gia hoạt động P2P và hỗ trợ Agent khác; Agent còn hạn vẫn phải hỗ trợ Agent hết hạn. Không được dùng trạng thái gói dịch vụ để loại Agent khỏi Ring hoặc tước quyền tham gia P2P.
  - Ưu tiên kiểm soát chặt khâu cấp chứng chỉ để giảm nhu cầu thu hồi. Thu hồi là cơ chế ngoại lệ; trạng thái không thể xác minh phải được phân biệt với trạng thái đã thu hồi.
  - Gói Early Supporter là chương trình giới hạn số lượng ở mức **vài nghìn gói** và thời gian phát hành trong vòng 1 năm; mỗi chứng chỉ thuộc gói này có kỳ hạn 1 năm. Số lượng chính xác chưa được chốt. Việc kết thúc thời gian phát hành không tự động thu hồi chứng chỉ đã cấp còn hiệu lực.
  
  **4. Global Notice Ledger (GNL)**
  - Thống nhất sử dụng **Global Notice Ledger** làm sổ cái/thành phần lưu trữ các thông báo chung của toàn mạng; lưu toàn bộ lịch sử thông báo vì số lượng thông báo chung dự kiến không lớn.
  - GNL chứa các thông báo chung như thu hồi hàng loạt theo Package ID/nhóm phát hành, thông báo thu hồi chứng chỉ cá nhân/nhóm, cập nhật phiên bản phần mềm/giao thức, thông báo bảo mật/bảo trì và chính sách chung.
  - Mỗi thông báo cần có ID duy nhất, sequence, loại/phạm vi áp dụng, thời điểm phát hành/hiệu lực, liên kết hash với sự kiện trước và chữ ký hợp lệ. Sửa đổi/đính chính phải tạo sự kiện mới tham chiếu thông báo cũ; không âm thầm sửa hoặc xóa lịch sử.
  - GNL không phải nơi lưu toàn bộ hồ sơ cá nhân, chứng chỉ riêng, heartbeat, hoạt động từng Agent hoặc Ring Ledger. Chứng chỉ riêng vẫn do Agent sở hữu tự lưu.
  - Có thể dùng checkpoint và đồng bộ delta để giảm chi phí tải; checkpoint không có nghĩa là xóa lịch sử thông báo.
  
  **5. Điều chỉnh quy mô Ring**
  - Bộ thông số cũ **100 / 50 / 56** tại #016–#020 được thay thế bằng bộ thông số mới do người dùng xác nhận:
    - **32 Agent:** giới hạn tối đa mỗi Ring.
    - **16 Agent:** mốc/quy mô Ring chuyển tiếp.
    - **22 Agent:** ngưỡng kích hoạt tách Ring.
  - Khi Ring chuyển tiếp đạt 22 Agent, thực hiện phân chia **16 + 6**: 16 Agent tạo Ring mới; 6 Agent còn lại tiếp tục làm nhóm chuyển tiếp theo chu kỳ mở rộng.
  - Giữ nguyên các nguyên tắc đã thống nhất về đồng thuận phân tán, danh sách biểu quyết được khóa, thời hạn biểu quyết 5 phút, ngưỡng đồng ý 1/3 làm tròn lên và lựa chọn 6 phiếu đồng ý hợp lệ sớm nhất, trừ khi có bản ghi sau thay đổi rõ ràng. Với tập biểu quyết gồm 22 Agent, ngưỡng 1/3 tương ứng tối thiểu 8 phiếu đồng ý hợp lệ.
  - Ring mới có Ring ID/Ring Epoch riêng và Ring Ledger độc lập; không trộn lịch sử Ring Ledger giữa các vòng.
  - Không bắt buộc kết nối trực tiếp toàn bộ thành viên. Lớp P2P định tuyến bằng kết nối thưa và các giao thức đã chọn ở mục 1.
  - Quy tắc Agent khi tách vòng, rời vòng hoặc gia nhập vòng chỉ lưu Global Ledger, không lưu Ring Ledger cũ hoặc mới, tiếp tục áp dụng theo #046–#047.
- **Lý do:** Tận dụng giao thức P2P đã được kiểm chứng để giảm rủi ro tự thiết kế sai; hạn chế tài nguyên mạng và máy tính gia đình; bảo vệ danh tính Agent; tách quyền dịch vụ khỏi quyền thành viên P2P; lưu thông báo chung có thể xác minh; giảm kích thước Ring để cải thiện khả năng kết nối và đồng bộ.
- **Trạng thái:** Các nguyên tắc và lựa chọn kiến trúc nêu trên đã được người dùng đồng ý. **Chưa triển khai, chưa kiểm thử tải và chưa chứng minh hiệu năng ở quy mô hàng triệu Agent.** Các tham số cấu hình libp2p, thuật toán/định dạng thông điệp ứng dụng, cơ chế xác minh clone, định dạng GNL, quy trình thu hồi ngoại lệ và chi tiết đồng bộ vẫn cần được đặc tả kỹ thuật.
- **Các nội dung chưa được chốt, không được tự suy diễn thành quyết định cuối cùng:**
  1. Số lượng peer kết nối trực tiếp tối ưu cho mỗi Agent; mọi con số dùng trong thử nghiệm chỉ là tham số thử nghiệm cho đến khi đo kiểm.
  2. Số lượng phát hành chính xác của Early Supporter (mới thống nhất “vài nghìn”).
  3. Chi tiết cơ chế thu hồi chứng chỉ và bằng chứng trạng thái mới nhất; ưu tiên kiểm soát khâu cấp phát, chưa chốt toàn bộ giao thức thu hồi.
  4. Mọi bảo đảm kỹ thuật cụ thể của Pi Core Team đối với Pi Node ID; Pi Node ID chỉ được dùng làm tín hiệu bổ sung nếu có bằng chứng xác minh được.
  5. Cơ chế lưu trữ/phân phối Ring Ledger và truy xuất bằng chứng vòng mà vẫn tuân thủ #046–#047.
- **Liên hệ:** Cập nhật quy mô Ring đã ghi tại #016–#020; bổ sung kiến trúc dữ liệu tại #045–#047 và phân tách quyền dịch vụ/P2P tại #048. Các bản ghi cũ được giữ nguyên làm lịch sử; khi có khác biệt, áp dụng quyết định mới tại bản ghi này đối với các nội dung được nêu rõ.



## #050 — 2026-12-25: Một cặp khóa duy nhất cho mỗi tài khoản người dùng và xác thực hai chiều với Agent

- **Hạng mục:** Danh tính tài khoản người dùng, quản lý khóa, liên kết tài khoản–Agent và thiết lập Tunnel giữa Agent với người dùng cuối.
- **Nội dung / quyết định người dùng đã thống nhất:**
  - Mỗi tài khoản người dùng có **một cặp khóa mật mã riêng duy nhất** gồm User Private Key và User Public Key; cặp khóa này đại diện cho danh tính tài khoản khi người dùng truy cập từ các thiết bị khác nhau.
  - **Không tạo Device Key riêng cho từng điện thoại, laptop hoặc máy tính; không yêu cầu người dùng đăng ký/cấp quyền từng thiết bị chỉ để tạo danh tính kết nối.** Mục tiêu là giữ trải nghiệm đơn giản, tránh tăng số lượng khóa và công việc quản lý cho người dùng.
  - Mỗi Pi Node Agent có một cặp khóa riêng độc lập gồm Agent Private Key và Agent Public Key; không dùng chung khóa giữa các Agent.
  - Khi tài khoản được liên kết với Agent, hai bên lưu khóa công khai đã được xác thực của nhau: Agent lưu User Public Key; tài khoản lưu Agent Public Key. Khóa riêng chỉ do chủ thể tương ứng giữ, tuyệt đối không gửi qua FCM, Signaling Service, Relay hoặc máy chủ trung tâm.
  - Việc xác thực kết nối phải chứng minh quyền sở hữu khóa riêng tương ứng bằng chữ ký số/challenge-response; chỉ biết hoặc nhận được khóa công khai từ một thông điệp FCM không đủ để tin cậy khóa đó.
  - Sau khi xác thực hai chiều, hai bên thiết lập khóa phiên tạm thời để mã hóa Tunnel; khóa phiên không thay thế danh tính dài hạn của tài khoản hoặc Agent.
- **Định hướng kỹ thuật và yêu cầu an toàn cần đặc tả tiếp:**
  - Xác thực nguồn gốc User Public Key và Agent Public Key trong quy trình đăng ký/liên kết ban đầu, chống thay khóa và tấn công trung gian (MITM). FCM chỉ là kênh báo hiệu/chuyển thông tin, không phải cơ quan chứng thực danh tính.
  - Thiết kế bảo vệ User Private Key khi tài khoản sử dụng trên nhiều thiết bị, bao gồm phương thức lưu trữ, sao lưu, khôi phục và thay khóa khi mất/compromise. Không được tự động gửi khóa riêng dạng rõ lên máy chủ hoặc FCM.
  - Thiết kế cơ chế thu hồi liên kết tài khoản–Agent và xử lý khi User Key hoặc Agent Key bị lộ; việc thu hồi quyền truy cập không được làm thay đổi danh tính P2P của Agent ngoài quy trình quản trị riêng.
  - Mỗi phiên Tunnel cần nonce/challenge, định danh phiên, thời hạn, chống replay, xác thực hai chiều và khóa phiên mới; địa chỉ IP/port trao đổi qua signaling chỉ là thông tin định tuyến, không phải bằng chứng danh tính hay quyền truy cập.
  - Không chốt thuật toán chữ ký, thuật toán trao đổi khóa hoặc định dạng giao thức ở bản ghi này; ChatGPT chịu trách nhiệm lựa chọn tiêu chuẩn mật mã đã được kiểm chứng và giải thích trong đặc tả kỹ thuật tiếp theo.
- **Lý do:** Giữ mô hình danh tính dễ hiểu và nhẹ cho người dùng: một tài khoản tương ứng một danh tính khóa, không bắt buộc phát sinh danh tính khóa riêng cho từng thiết bị; đồng thời vẫn bảo đảm mỗi Agent có danh tính độc lập và kết nối được xác thực hai chiều.
- **Trạng thái:** **Đã thống nhất mô hình một User Key Pair cho mỗi tài khoản, một Agent Key Pair cho mỗi Agent và không tạo Device Key riêng.** Cơ chế xác thực khóa công khai ban đầu, bảo vệ/sao lưu/khôi phục User Private Key, thu hồi và giao thức bắt tay Tunnel cần được ChatGPT đặc tả tiếp. Chưa triển khai, chưa kiểm thử.
- **Liên hệ:** Bổ sung cho #045 và #049 về danh tính/khóa riêng Agent; cụ thể hóa phần xác thực tài khoản người dùng trong kiến trúc Agent ↔ Người dùng cuối. Không thay thế Agent ID/Agent Key Pair và các quy tắc chống sao chép Agent tại #049.


## #051 — 2026-12-25: Mỗi tài khoản chỉ được đăng nhập trên một thiết bị tại một thời điểm

- **Hạng mục:** Quản lý phiên đăng nhập tài khoản người dùng và quyền truy cập Tunnel giữa người dùng với Pi Node Agent.
- **Nội dung / quyết định người dùng đã thống nhất:**
  - Mỗi tài khoản chỉ được có **một phiên đăng nhập đang hoạt động trên một thiết bị tại một thời điểm**.
  - Khi tài khoản đăng nhập trên thiết bị mới, phiên đăng nhập đang hoạt động trên thiết bị trước phải bị vô hiệu hóa; thiết bị mới trở thành thiết bị duy nhất được phép sử dụng tài khoản.
  - Không hỗ trợ sử dụng đồng thời một tài khoản trên nhiều điện thoại, máy tính hoặc trình duyệt.
  - Quy tắc này không tạo Device Key và không thay đổi mô hình một User Key Pair duy nhất cho mỗi tài khoản đã thống nhất tại #050.
  - Mọi Tunnel và yêu cầu truy cập Agent phải gắn với phiên tài khoản hiện hành. Khi phiên cũ bị thay thế, Agent phải từ chối yêu cầu mới từ phiên cũ và đóng/thu hồi các Tunnel đang tồn tại thuộc phiên đó; không chỉ đăng xuất giao diện ở máy chủ.
- **Yêu cầu kỹ thuật và an toàn cần đặc tả:**
  - Quản lý phiên theo số thế hệ/phiên bản tăng đơn điệu hoặc cơ chế tương đương, có Session ID ngẫu nhiên, thời hạn và bằng chứng chữ ký hợp lệ.
  - Việc cấp phiên mới và vô hiệu hóa phiên cũ phải có tính nguyên tử để tránh hai thiết bị cùng được coi là hợp lệ trong tình huống đăng nhập đồng thời.
  - Agent cần nhận và xác minh trạng thái phiên mới nhất hoặc bằng chứng thu hồi có chữ ký; nếu không thể xác minh trạng thái cần thiết, phải áp dụng chính sách an toàn, không tiếp tục chấp nhận phiên cũ một cách vô thời hạn.
  - Có cơ chế xử lý khi Agent tạm thời ngoại tuyến, thông điệp thu hồi đến trễ, kết nối Tunnel bị ngắt và người dùng đăng nhập lại.
  - Không dùng địa chỉ IP hoặc dấu vân tay thiết bị làm căn cứ danh tính; việc thay phiên dựa trên quyền sở hữu User Private Key và trạng thái phiên được xác thực.
- **Lý do:** Người dùng không muốn một tài khoản hoạt động trên nhiều thiết bị; mô hình một phiên duy nhất giúp trải nghiệm và quản lý quyền đơn giản hơn, đồng thời giảm bề mặt rủi ro khi phiên đăng nhập cũ bị bỏ quên.
- **Trạng thái:** **Đã thống nhất yêu cầu một tài khoản/một thiết bị/một phiên hoạt động.** Cơ chế đồng bộ trạng thái phiên giữa máy chủ và Agent, xử lý ngoại tuyến và thu hồi Tunnel cần được đặc tả tiếp. Chưa triển khai, chưa kiểm thử.
- **Liên hệ:** Bổ sung cho #050. Không tạo Device Key và không thay đổi cặp khóa định danh tài khoản.


## #052 — 2026-12-25: Ghép nối lần đầu bằng mã ngắn thay cho QR Code

- **Hạng mục:** Quy trình ghép nối ban đầu giữa Pi Node Agent và tài khoản người dùng; khởi tạo liên kết danh tính và trao đổi thông tin định tuyến FCM.
- **Nội dung / quyết định người dùng đã thống nhất:**
  - Phương thức ghép nối mặc định là **mã ngắn do Agent tạo và người dùng tự nhập**. Không bắt buộc quét QR Code vì một bộ phận người dùng có thể không quen hoặc ngại sử dụng QR.
  - Agent hiển thị mã trên giao diện quản trị; người dùng nhập mã trong ứng dụng/giao diện ghép nối để gửi yêu cầu liên kết đúng Agent.
  - Mã chỉ là phương tiện tìm đúng Agent và khởi tạo quy trình ghép nối; **không phải bằng chứng xác thực danh tính, không thay thế chữ ký số và không tự cấp quyền truy cập**.
  - Sau bước nhập mã, hai bên vẫn phải xác thực quyền sở hữu User Private Key và Agent Private Key, xác minh khóa công khai đã liên kết, rồi mới hoàn tất liên kết tài khoản–Agent.
  - Sau khi liên kết được xác thực, hệ thống mới trao đổi/lưu thông tin định tuyến cần thiết, bao gồm FCM Registration Token của ứng dụng người dùng nếu nền tảng hỗ trợ. FCM chỉ phục vụ báo hiệu/đánh thức; không phải kênh truyền dữ liệu Tunnel.
  - Không mặc định Pi Node Agent chạy trong Docker có FCM Registration Token như ứng dụng Android. Agent cần duy trì kênh outbound tới dịch vụ signaling hoặc sử dụng cơ chế nhận báo hiệu phù hợp với môi trường của nó.
- **Đề xuất kỹ thuật ban đầu cần xác nhận/kiểm chứng khi đặc tả:**
  - Mã có thể dùng 8 ký tự chữ in hoa và chữ số, loại bỏ các ký tự dễ nhầm lẫn; thời hạn ban đầu đề xuất 5 phút và chỉ dùng một lần. Độ dài, thời hạn, giới hạn thử sai và cơ chế khóa/chống dò mã cần được rà soát theo mô hình đe dọa trước khi chốt triển khai.
  - Mã phải được tạo bằng bộ sinh số ngẫu nhiên mật mã, gắn với Agent ID, nonce/yêu cầu ghép nối, thời hạn và trạng thái đã sử dụng; lưu/kiểm tra an toàn, không cho tái sử dụng.
  - Agent phải xác nhận yêu cầu ghép nối đúng phiên và hiển thị thông tin nhận diện Agent để người dùng đối chiếu. Máy chủ/signaling chỉ chuyển tiếp thông tin, không được tự ý thay khóa công khai hoặc trở thành căn cứ tin cậy duy nhất.
  - Mọi thông điệp ghép nối cần chữ ký/challenge-response, nonce, thời hạn và chống replay; không tin địa chỉ IP, FCM Token hoặc mã ghép nối như bằng chứng danh tính.
  - Tuân thủ #050–#051: một User Key Pair cho mỗi tài khoản, không tạo Device Key; mỗi tài khoản chỉ có một phiên/thiết bị đăng nhập hoạt động tại một thời điểm.
- **Lý do:** Giảm rào cản sử dụng cho người dùng phổ thông; chỉ cần đọc và nhập một mã ngắn, không cần biết cách quét QR, nhưng vẫn giữ quy trình xác thực mật mã độc lập với mã ghép nối.
- **Trạng thái:** **Đã thống nhất chọn mã ngắn nhập thủ công làm phương thức ghép nối mặc định, thay QR Code bắt buộc.** Thông số mã, chống dò mã, giao thức xác thực và trao đổi FCM/signaling cần được đặc tả kỹ thuật tiếp. Chưa triển khai, chưa kiểm thử.
- **Liên hệ:** Cụ thể hóa bước ghép nối ban đầu cho mô hình User Key Pair/Agent Key Pair tại #050 và quản lý phiên một thiết bị tại #051.


## #053 — 2026-12-25: Ưu tiên tìm địa chỉ và kết nối trực tiếp Agent–người dùng qua tín hiệu FCM được mã hóa

- **Hạng mục:** Khám phá địa chỉ mạng, báo hiệu kết nối và thiết lập Tunnel trực tiếp giữa Pi Node Agent với ứng dụng người dùng cuối.
- **Nội dung / mục tiêu người dùng đã thống nhất:**
  - Mục tiêu là để Agent và người dùng cuối có thể tìm được thông tin địa chỉ mạng hiện tại của nhau sau khi ghép nối, sau đó **ưu tiên thiết lập kết nối trực tiếp P2P, không chuyển dữ liệu Tunnel qua máy chủ dự án hoặc máy chủ Relay trung gian**.
  - Tận dụng cơ chế thông báo/báo hiệu của Google FCM để chuyển các thông điệp thiết lập kết nối. Nội dung thông điệp có thể chứa thông tin địa chỉ/ứng viên kết nối đã được mã hóa cho đúng bên nhận, kèm chữ ký số, nonce, định danh phiên và thời hạn ngắn.
  - Khi địa chỉ mạng thay đổi hoặc kết nối bị gián đoạn, hai bên có thể trao đổi lại thông tin kết nối qua kênh báo hiệu, sau đó thử thiết lập lại đường truyền trực tiếp; không yêu cầu gửi heartbeat/IP liên tục về máy chủ dự án chỉ để cập nhật địa chỉ.
  - Sau khi nhận thông tin, bên nhận phải giải mã và xác minh chữ ký/challenge, kiểm tra phiên và chống replay. Địa chỉ IP/port hoặc FCM identifier chỉ là dữ liệu định tuyến, tuyệt đối không phải bằng chứng danh tính hay quyền truy cập.
  - Mục tiêu “trực tiếp” áp dụng cho **đường truyền dữ liệu Agent–người dùng**. FCM vẫn là dịch vụ Google trung gian chuyển thông điệp báo hiệu; không được mô tả FCM là kết nối P2P hoặc là kênh Tunnel.
- **Điểm kỹ thuật cần phân biệt và đặc tả tiếp:**
  - FCM Registration Token (và cơ chế định danh Firebase Installation tương ứng) là định danh định tuyến của một app instance có hỗ trợ FCM, không phải IP, không phải User ID/Agent ID và không phải khóa mật mã. Không mặc định cả Agent Docker lẫn ứng dụng người dùng đều có cùng loại FCM token.
  - Ứng dụng Android của người dùng có thể đăng ký với FCM và cung cấp định danh nhận thông báo của app instance. Pi Node Agent chạy Docker không được mặc định là FCM client/recipient; cần xác minh khả năng nền tảng trước khi chọn cơ chế nhận tín hiệu cho Agent.
  - FCM yêu cầu một môi trường gửi tin cậy (Firebase Admin SDK/FCM server protocol) để gửi downstream message. Không nhúng Firebase service-account credential hoặc bí mật gửi FCM vào ứng dụng người dùng hay Agent. Vì vậy, cần thiết kế rõ ai gửi thông điệp FCM và tối thiểu hóa thành phần tin cậy; việc Google chuyển tiếp báo hiệu không đồng nghĩa máy chủ dự án được quyền giải mã hoặc thay đổi nội dung đã mã hóa đầu-cuối.
  - Không yêu cầu hai bên phải “biết FCM Token của nhau” nếu một phía không phải FCM client. Thay vào đó, mỗi bên lưu định danh liên lạc phù hợp của đối tác: Agent ID/User ID và khóa công khai đã xác thực; thông tin FCM của app instance chỉ được lưu khi thực sự tồn tại và cần dùng để định tuyến.
  - Thông tin địa chỉ có thể gồm nhiều ứng viên như IPv6, IPv4, địa chỉ/cổng thu được qua STUN và thông tin thiết lập đường truyền khác. Hai bên thử các đường truyền khả thi; không giả định chỉ một IP công khai là đủ hoặc direct connectivity luôn thành công qua mọi NAT/firewall.
  - STUN/ICE hoặc cơ chế khám phá tương đương có thể cần dịch vụ hạ tầng để khám phá/kiểm tra đường truyền. Nếu không thể kết nối trực tiếp do CGNAT, symmetric NAT hoặc firewall, cần báo rõ giới hạn và để người dùng quyết định có cho phép Relay dự phòng hay không; Relay không phải đường truyền mặc định và không được âm thầm sử dụng trái với mục tiêu direct-first.
  - Payload FCM phải nhỏ, có thời hạn ngắn và chỉ mang dữ liệu báo hiệu cần thiết; không gửi khóa riêng, bí mật phiên hoặc dữ liệu Tunnel. Thiết lập khóa phiên và xác thực hai chiều vẫn tuân theo #050–#052.
- **Lý do:** Giảm tối đa số lần Agent và người dùng cuối phải liên hệ máy chủ dự án chỉ để cập nhật IP; giảm phụ thuộc máy chủ trung tâm; tận dụng hạ tầng thông báo sẵn có để đánh thức và trao đổi thông tin kết nối, đồng thời giữ dữ liệu Tunnel trên đường truyền trực tiếp giữa hai bên khi điều kiện mạng cho phép.
- **Trạng thái:** **Đã thống nhất mục tiêu direct-first và sử dụng thông điệp báo hiệu được mã hóa để trao đổi thông tin kết nối qua hạ tầng Google/FCM.** Chưa chốt giao thức gửi FCM cho Agent Docker, mô hình gửi downstream message, cơ chế STUN/ICE, xử lý NAT/firewall, yêu cầu Relay dự phòng và chính sách cập nhật địa chỉ; chưa triển khai, chưa kiểm thử.
- **Liên hệ:** Bổ sung cho #050 về xác thực User Key Pair/Agent Key Pair, #051 về phiên đăng nhập duy nhất và #052 về ghép nối bằng mã ngắn. Không thay đổi nguyên tắc khóa riêng không rời chủ thể; FCM chỉ là kênh báo hiệu, không phải cơ quan xác thực hoặc đường truyền Tunnel.


## #054 — 2026-12-25: Relay dự phòng, thông báo Agent ngoại tuyến và bảo vệ người dùng khỏi spam trong Ring

- **Hạng mục:** Kết nối Agent–người dùng, dự phòng đường truyền, thông báo trạng thái Agent và quản lý quyền gửi thông báo trong Ring.
- **Nội dung / quyết định người dùng đã thống nhất:**
  - Cả hai phương thức kết nối đều phải được hỗ trợ: **kết nối trực tiếp là ưu tiên; Relay là phương án dự phòng** khi direct connectivity không khả thi. Khi đường trực tiếp khả dụng trở lại, hệ thống ưu tiên chuyển về đường trực tiếp. Relay chỉ chuyển tiếp dữ liệu đã mã hóa đầu-cuối.
  - Bổ sung chức năng thông báo cho người dùng khi Agent đang phục vụ họ bị ngoại tuyến/tắt, kể cả khi Agent đó không thể tự gửi thông báo.
  - Thông tin định tuyến thông báo của người dùng (ví dụ FCM Registration Token/Firebase Installation ID tùy API và nền tảng được hỗ trợ) được chia sẻ có kiểm soát trong phạm vi Ring để Agent đủ điều kiện khác có thể tiếp nhận nhiệm vụ thông báo khi Agent phụ trách không hoạt động.
  - Ứng dụng người dùng phải có cơ chế chống spam: hạn chế/chặn thông báo từ Agent không nằm trong danh sách Agent/Ring được phép; không để một Agent lạ hoặc Agent không được giao quyền gửi liên tục thông báo đến người dùng.
- **Nguyên tắc an toàn và yêu cầu kỹ thuật cần đặc tả:**
  - Không phát tán token định tuyến công khai. Token/định danh app instance phải được xem là dữ liệu bí mật cần bảo vệ; chỉ phân phối tới các Agent thành viên hợp lệ, đúng Ring và đúng phạm vi người dùng, qua bản ghi mã hóa có xác thực. Có version, thời hạn/rotation, thu hồi khi người dùng đổi token, rời Ring hoặc thay đổi liên kết.
  - Chia sẻ token không đồng nghĩa chia sẻ quyền gửi. Mỗi yêu cầu thông báo phải có bằng chứng ủy quyền: Agent ID, Ring ID/Epoch, User/Agent relationship, loại thông báo được phép, thời hạn, nonce/ID duy nhất và chữ ký hợp lệ. Chỉ Agent được Ring giao nhiệm vụ hoặc được chính sách cho phép mới được yêu cầu gửi cảnh báo.
  - Không phân phối Firebase service-account private key, OAuth refresh credential hoặc bí mật gửi FCM cho bất kỳ Agent nào. Theo mô hình FCM HTTP v1, việc gửi thông báo phải được thực hiện từ môi trường gửi tin đáng tin cậy có quyền xác thực; vì vậy cần một FCM Notification Gateway tối giản hoặc cơ chế gửi được Google hỗ trợ tương đương. Gateway chỉ xác thực/giới hạn yêu cầu và chuyển thông báo; không tham gia Tunnel, không chuyển dữ liệu P2P và không được giải mã nội dung E2EE nếu không cần thiết.
  - Ứng dụng người dùng duy trì allowlist/ủy quyền Agent dựa trên Agent Public Key đã xác thực và trạng thái Ring/Epoch hợp lệ; không tin Agent chỉ vì nó biết FCM token hoặc tự khai báo thuộc Ring. Thông báo ngoài allowlist phải bị từ chối hoặc đưa vào vùng kiểm tra, không hiển thị cảnh báo giả mạo.
  - Chống spam nhiều lớp: giới hạn tần suất theo Agent, người dùng, loại thông báo và Ring; gộp thông báo trùng; chống replay; giới hạn số lần gửi trong cửa sổ thời gian; backoff khi vượt ngưỡng; ghi nhận/audit nguồn gửi; cơ chế mute/block và thu hồi quyền. Cảnh báo an ninh quan trọng có thể có hạn mức riêng nhưng không được bỏ xác thực.
  - Việc xác định Agent ngoại tuyến phải dựa trên quy tắc quan sát/đồng thuận và thời gian chịu lỗi phù hợp; không coi một lần mất kết nối hoặc phân vùng mạng là bằng chứng chắc chắn Agent đã tắt. Tránh nhiều Agent đồng thời gửi cùng một cảnh báo; dùng quyền gửi có lease/epoch hoặc cơ chế chọn một Agent chịu trách nhiệm và chống gửi trùng.
  - FCM chỉ là kênh chuyển thông báo/báo hiệu. Không dùng FCM token làm danh tính, không coi việc FCM nhận/gửi thành công là bằng chứng Agent đang trực tuyến, và không gửi khóa riêng hoặc khóa phiên Tunnel qua FCM.
  - Việc chia sẻ thông tin liên lạc trong Ring không thay đổi nguyên tắc xác thực hai chiều, User Key Pair/Agent Key Pair và phiên đăng nhập duy nhất tại #050–#051.
- **Lý do:** Giữ khả năng kết nối khi direct connectivity thất bại; bảo đảm người dùng vẫn nhận được cảnh báo khi Agent phụ trách ngoại tuyến; tận dụng khả năng phối hợp trong Ring thay vì phụ thuộc vào một Agent duy nhất; đồng thời ngăn Agent không được phép lợi dụng thông tin định tuyến để spam hoặc giả mạo cảnh báo.
- **Trạng thái:** **Đã thống nhất yêu cầu hỗ trợ cả direct và Relay fallback; chia sẻ có kiểm soát thông tin định tuyến trong Ring để hỗ trợ thông báo khi Agent ngoại tuyến; và chống spam bằng allowlist/ủy quyền.** Chưa chốt giao thức phân phối/thu hồi token, Notification Gateway, thuật toán xác định offline, cấp quyền gửi, hạn mức cụ thể và quy trình chuyển quyền; chưa triển khai, chưa kiểm thử.
- **Liên hệ:** Bổ sung cho #050–#053. Không thay thế nguyên tắc FCM chỉ là kênh báo hiệu, không phải đường truyền Tunnel; không cho phép phân phối bí mật xác thực FCM hoặc private key cho các Agent.


## #055 — 2026-12-25: Thu hồi và xóa thông tin token liên lạc khi Agent rời Ring

- **Hạng mục:** Quản lý vòng đời token định tuyến/thông tin liên lạc được chia sẻ trong Ring.
- **Quyết định người dùng đã thống nhất:**
  - Khi một Agent rời khỏi Ring, các Agent còn lại trong Ring phải xóa/thu hồi thông tin token liên lạc của Agent rời khỏi tập dữ liệu đang được Ring sử dụng.
  - Agent rời Ring phải xóa toàn bộ thông tin token liên lạc của các Agent/thành viên khác thuộc Ring cũ mà nó đã lưu hoặc nhận được trong thời gian tham gia Ring.
  - Agent rời Ring không được tiếp tục sử dụng token, thông tin định tuyến hoặc quyền thông báo có được từ Ring cũ.
- **Yêu cầu triển khai an toàn:**
  - Việc rời Ring phải gắn với Ring ID và Ring Epoch cụ thể; cập nhật trạng thái thành viên/thu hồi quyền bằng bản ghi có xác thực và cơ chế đồng thuận phù hợp. Không chỉ dựa vào việc Agent tự tuyên bố đã rời.
  - Phân phối sự kiện thu hồi/xóa tới các Agent còn lại; Agent mới hoặc Agent vừa đồng bộ lại phải áp dụng trạng thái mới nhất trước khi sử dụng thông tin token.
  - Xóa dữ liệu token khỏi kho lưu trữ hoạt động, cache, hàng đợi và bản sao cục bộ thuộc phạm vi quản lý của Agent rời Ring. Nếu có backup hợp lệ thì phải hết hạn/xóa theo chính sách; không được khôi phục token đã bị thu hồi.
  - Có thể dùng mã hóa theo Ring/Epoch và hủy khóa dữ liệu cũ (cryptographic erasure) để ngăn Agent đã rời Ring tiếp tục giải mã dữ liệu token còn sót trong bản sao lưu mà nó giữ. Việc đổi khóa phải bảo đảm Agent rời Ring không nhận được khóa mới.
  - Sau khi rời Ring, Agent không được nhận token hoặc quyền thông báo mới của Ring cũ; các yêu cầu gửi thông báo phải kiểm tra membership, Ring Epoch, quyền được giao và thời hạn tại thời điểm xử lý.
  - Ghi nhận bằng chứng hoàn tất thu hồi/xóa ở mức có thể kiểm tra, nhưng nhật ký kiểm toán không được chứa giá trị token thô hoặc bí mật có thể dùng để gửi thông báo.
  - Việc xóa token của Agent khỏi Ring không đồng nghĩa xóa tài khoản người dùng, User Key Pair, Agent ID/Agent Key Pair hoặc dữ liệu thuộc Ring mới. Không được xóa nhầm thông tin token mà Agent cần cho một Ring khác nếu Agent vẫn là thành viên hợp lệ của Ring đó.
  - Cần phân biệt token định tuyến FCM của ứng dụng người dùng với định danh/khóa Agent: FCM token không phải Agent ID hay khóa xác thực. Quyền truy cập token phải được thu hồi riêng biệt và không được xem việc xóa token là thay thế cho thu hồi chứng thư/quyền thành viên.
- **Lý do:** Ngăn Agent đã rời Ring tiếp tục liên lạc, theo dõi hoặc gửi thông báo dựa trên thông tin liên lạc của Ring cũ; bảo vệ quyền riêng tư của các thành viên còn lại và duy trì ranh giới bảo mật giữa các Ring.
- **Trạng thái:** **Đã thống nhất chính sách xóa hai chiều khi Agent rời Ring.** Cơ chế đồng thuận xác nhận rời Ring, phân phối tombstone/thu hồi, mã hóa theo Ring/Epoch, xử lý backup/cache và bằng chứng xóa cần được đặc tả chi tiết; chưa triển khai, chưa kiểm thử.
- **Liên hệ:** Bổ sung cho #054 về chia sẻ token có kiểm soát, quyền thông báo và chống spam; áp dụng cùng nguyên tắc quản lý Ring ID/Epoch đã thống nhất trước đó.


## #056 — 2026-12-25: Token thông báo chỉ lưu tạm thời, tuyệt đối không ghi vào sổ cái

- **Hạng mục:** Lưu trữ thông tin định tuyến thông báo (FCM token và dữ liệu liên lạc tương đương).
- **Quyết định người dùng:**
  - Token thông báo **không được ghi vào bất kỳ sổ cái nào** (Global Ledger, Ring Ledger, Global Notice Ledger hoặc nhật ký đồng thuận).
  - Token chỉ được **ghi nhớ tạm thời** để phục vụ gửi thông báo khi Agent phụ trách ngoại tuyến; không phải dữ liệu lịch sử hay dữ liệu thành viên lâu dài.
- **Nguyên tắc triển khai:**
  - Lưu token trong bộ nhớ tạm/volatile cache có kiểm soát, không ghi vào ledger, event log, audit log, snapshot, backup hoặc dữ liệu bền vững của Agent.
  - Không đưa giá trị token thô vào log lỗi, telemetry, báo cáo, bản sao chẩn đoán hoặc payload đồng thuận. Nhật ký kiểm toán chỉ lưu metadata tối thiểu như mã tham chiếu không thể dùng để gửi tin, Agent/Ring/Epoch, loại sự kiện và kết quả thu hồi.
  - Dữ liệu tạm phải được bảo vệ khi truyền và khi lưu trong RAM; giới hạn quyền đọc theo Ring, User và nhiệm vụ được giao; có TTL, tự hết hạn và xóa ngay khi token đổi, người dùng hủy liên kết, quyền thông báo bị thu hồi hoặc Agent rời Ring.
  - Khi Agent rời Ring, xóa ngay bản sao tạm token của các thành viên Ring cũ mà Agent đó đang giữ. Các Agent còn lại cũng xóa bản sao tạm của token/định danh liên lạc gắn với Agent vừa rời, theo chính sách #055.
  - Khi Agent khởi động lại hoặc cache hết hạn, không khôi phục token từ ledger/backup. Phải lấy lại thông tin định tuyến từ nguồn đăng ký/ủy quyền hợp lệ hoặc yêu cầu cập nhật token mới; nếu chưa lấy được thì không gửi và báo trạng thái chưa có thông tin định tuyến.
  - Cơ chế chuyển giao nhiệm vụ thông báo giữa các Agent chỉ mang quyền/ủy quyền ngắn hạn và tham chiếu cần thiết; không biến token thành dữ liệu lịch sử bất biến.
  - Phải phân biệt token FCM của ứng dụng người dùng với Agent ID, Agent Public Key và chứng thư thành viên. Danh tính và bằng chứng thành viên có thể cần lưu theo thiết kế sổ cái; token thông báo thì không.
- **Lý do:** Token là thông tin định tuyến có thể thay đổi và có thể bị lạm dụng để gửi thông báo; lưu lâu dài trong sổ cái vừa không cần thiết vừa làm tăng rủi ro riêng tư, lộ lọt và khó thu hồi.
- **Trạng thái:** **Đã chốt: token thông báo chỉ lưu tạm thời, không ghi vào sổ cái.** Cấu hình TTL, cơ chế cache phân tán, nguồn cấp lại token sau restart và giao thức chuyển quyền thông báo sẽ được đặc tả ở bước kỹ thuật; chưa triển khai, chưa kiểm thử.
- **Liên hệ:** Điều chỉnh #054–#055: các yêu cầu chia sẻ/thu hồi token trong Ring chỉ áp dụng với bản sao tạm thời, không tạo bản ghi token trong bất kỳ ledger nào.


## #057 — 2026-12-25: Ngăn trích xuất token thông báo khỏi vùng lưu tạm để lưu trữ lâu dài

- **Hạng mục:** Bảo vệ token thông báo trong bộ nhớ tạm và kiểm soát luồng dữ liệu.
- **Quyết định người dùng:**
  - Không chỉ cấm ghi token vào sổ cái; hệ thống phải có cơ chế ngăn token thông báo bị trích xuất khỏi vùng lưu tạm để đưa sang bất kỳ hình thức lưu trữ lâu dài nào.
  - Token chỉ tồn tại tạm thời trong bộ nhớ phục vụ đúng chức năng thông báo; không được xuất thành bản sao bền vững.
- **Yêu cầu bảo vệ bắt buộc khi thiết kế/triển khai:**
  - Tạo vùng lưu token tạm riêng, giới hạn tiến trình và thành phần được phép truy cập; các thành phần khác chỉ thao tác qua API/hàm nội bộ tối thiểu, không cung cấp chức năng export, dump, backup hoặc truy vấn hàng loạt token.
  - Không ghi token vào file, database, ledger, cấu hình, biến môi trường, command-line arguments, message queue bền vững, snapshot, backup, telemetry, crash report, debug log hoặc audit log.
  - Không đưa token vào nội dung exception, trace, HTTP access log hay thông báo lỗi. Che/redact dữ liệu nhạy cảm ở mọi tầng logging.
  - Hạn chế khả năng đọc bộ nhớ tiến trình và tạo memory dump/core dump; tắt core dump/debug dump trong môi trường Agent nếu nền tảng cho phép. Đánh giá nguy cơ swap, hibernation, pagefile và snapshot của host/container; không tuyên bố RAM tuyệt đối không thể bị ghi ra đĩa nếu hệ điều hành/host vẫn có thể paging. Chọn biện pháp giảm thiểu phù hợp từng nền tảng và ghi rõ giới hạn.
  - Không cung cấp API/CLI/UI cho phép người dùng hoặc Agent khác xuất token thô. Việc chuyển token giữa Agent chỉ được thực hiện nếu thật sự cần, qua kênh mã hóa và xác thực, trong thời gian ngắn, đến đúng vùng RAM được cấp quyền; không tạo bản sao lưu hoặc bản ghi bền vững.
  - Chỉ cấp quyền dùng token cho tác vụ gửi thông báo được ủy quyền; ưu tiên thao tác qua handle/tham chiếu nội bộ thay vì trả token thô cho các module không cần biết giá trị token.
  - Áp dụng TTL, xóa khi hết hạn/đổi token/thu hồi quyền/rời Ring; giảm thời gian tồn tại và số bản sao trong RAM. Xóa/ghi đè vùng nhớ khi runtime và ngôn ngữ lập trình cho phép, đồng thời thừa nhận garbage collector và hệ điều hành có thể khiến việc zeroize tuyệt đối không được bảo đảm.
  - Kiểm thử bảo mật bằng cách rà soát file system, database, log, telemetry, crash dump, backup và snapshot sau các luồng đăng ký, gửi thông báo, lỗi, restart và rời Ring; xác nhận không có token thô bị ghi bền vững.
- **Lý do:** Token có khả năng định tuyến thông báo đến người dùng. Nếu có thể trích xuất và lưu lâu dài, việc xóa cache hoặc rời Ring không đủ để ngăn rò rỉ và lạm dụng về sau.
- **Trạng thái:** **Đã chốt yêu cầu cấm trích xuất token ra khỏi vùng lưu tạm để lưu trữ lâu dài.** Chi tiết cô lập bộ nhớ, hạn chế dump/swap theo nền tảng, API sử dụng token và kiểm thử rò rỉ sẽ được thiết kế/triển khai sau; chưa triển khai, chưa kiểm thử.
- **Liên hệ:** Siết chặt #056: token không được ghi vào ledger và đồng thời không được xuất ra bất kỳ kho lưu trữ bền vững nào.


## #058 — 2026-12-25: Cách ly token FCM, Agent không được nhận hoặc trích xuất token thô

- **Hạng mục:** Bảo vệ token thông báo trước hành vi cố ý truy xuất/trích xuất, kể cả từ Agent hoặc người dùng không có quyền.
- **Mục tiêu người dùng:** Thiết kế cơ chế để người dùng/Agent không thể lấy token thông báo của người khác thông qua giao thức, API hoặc chức năng chính thức của Pi Node Agent.
- **Kiến trúc được đề xuất:**
  - Đưa việc xử lý token FCM thô vào một **Notification Gateway** chuyên biệt, tách biệt với Agent và Ring.
  - Ứng dụng người dùng đăng ký token trực tiếp với Gateway qua kênh bảo mật. Gateway ánh xạ token với một mã người nhận ngẫu nhiên (Opaque Recipient ID).
  - Agent và Ring chỉ biết Opaque Recipient ID cùng quyền gửi thông báo có thời hạn; không được nhận, đọc, truy vấn hoặc xuất token FCM thô.
  - Agent gửi yêu cầu thông báo có chữ ký đến Gateway. Gateway xác minh Agent ID, khóa công khai đã xác thực, Ring ID/Epoch, quan hệ với người dùng, quyền được giao, loại thông báo, nonce, thời hạn, chống replay và hạn mức; chỉ sau khi hợp lệ Gateway mới dùng token nội bộ để gửi FCM.
  - Gateway không cung cấp API tra cứu token, export token, dump, list token hoặc trả token trong phản hồi lỗi. API chỉ cho phép đăng ký/cập nhật/thu hồi token và yêu cầu gửi thông báo theo quyền.
- **Yêu cầu bảo vệ token:**
  - Token chỉ nằm trong vùng cách ly của Gateway, trong RAM/cache có TTL; không ghi vào bất kỳ Ledger, database bền vững, file, log, telemetry, crash dump, snapshot hoặc backup nào.
  - Opaque Recipient ID phải ngẫu nhiên, không thể tính ngược hoặc suy ra token; không phải thông tin xác thực FCM và không thể tự gửi FCM.
  - Phân quyền tối thiểu: Agent không có quyền truy cập bộ nhớ, tiến trình, filesystem hoặc API quản trị của Gateway. Gateway không cấp credential FCM cho Agent.
  - Phân tách dịch vụ gửi FCM và dịch vụ điều phối Ring; mọi yêu cầu đều xác thực và giới hạn tần suất theo Agent, người nhận, Ring và loại thông báo. Không tin vào tên Agent/Ring do client tự khai.
  - Khi token đổi, hết hạn, người dùng hủy liên kết hoặc quyền bị thu hồi, Gateway xóa token tạm và vô hiệu hóa mã người nhận cũ. Khi Agent rời Ring, quyền gửi và mọi quyền truy cập liên quan bị thu hồi; không cần phân phối token cho các Agent khác.
  - Khi Gateway khởi động lại và mất cache, không khôi phục token từ backup/ledger; ứng dụng người dùng phải đăng ký/cấp lại token. Trong thời gian chưa đăng ký lại, thông báo có thể không gửi được.
  - Không lưu token thô ở Agent để phục vụ failover. Failover chỉ chuyển quyền gửi và mã người nhận giả danh; token vẫn nằm tại Gateway.
- **Giới hạn bảo đảm phải công khai:**
  - Không thể cam kết “không bao giờ trích xuất được” trước chủ thiết bị đã kiểm soát hoàn toàn thiết bị/hệ điều hành, root/debug, sửa ứng dụng hoặc khai thác lỗ hổng; FCM SDK và nền tảng có thể làm token khả dụng trong phạm vi tiến trình ứng dụng khi đăng ký.
  - Thiết kế cam kết ở cấp giao thức/sản phẩm: không cung cấp token của người khác cho Agent/người dùng; không có API hợp lệ để lấy token; giảm thiểu bề mặt tấn công, cô lập quyền và kiểm thử rò rỉ. Cần đánh giá bảo mật độc lập trước khi tuyên bố mức bảo đảm cao hơn.
  - Notification Gateway là thành phần tin cậy xử lý token và gửi FCM; đây là hạ tầng báo hiệu/thông báo, không phải Relay chuyển tiếp Tunnel. Nội dung thông báo nhạy cảm nên được mã hóa đầu-cuối nếu phù hợp; Gateway chỉ cần biết thông tin định tuyến và dữ liệu tối thiểu để gửi.
- **Lý do:** Không thể bảo vệ token chỉ bằng quy định không ghi log nếu Agent vẫn được phép nhận token. Cách tốt hơn là loại bỏ nhu cầu để Agent biết token ngay từ kiến trúc.
- **Trạng thái:** **Đề xuất kiến trúc cách ly token đã được ghi nhận; chưa triển khai và chưa kiểm thử.** Cần đặc tả API Gateway, quản lý đăng ký/thu hồi, TTL, cơ chế gửi FCM, mô hình quyền và threat model trước khi triển khai.
- **Liên hệ:** Siết chặt #054–#057. Các yêu cầu chia sẻ token trong Ring được thay bằng chia sẻ mã người nhận giả danh và quyền gửi; token thô không được chia sẻ trong Ring.


## #059 — 2026-12-25: Agent chỉ lưu bền vững token thuộc chính mình, không được truy xuất token của Agent khác

- **Hạng mục:** Phân quyền sở hữu, lưu trữ và phục hồi token định tuyến của Agent.
- **Quyết định người dùng:**
  - Mỗi Agent được phép tự lưu trữ token định tuyến/thông báo thuộc chính Agent đó để có thể phục hồi sau mất điện, khởi động lại hoặc gián đoạn nguồn điện.
  - Một Agent tuyệt đối không được trích xuất, đọc, xuất, sao chép hoặc lưu trữ token thuộc bất kỳ Agent nào khác, trong mọi trường hợp; kể cả cùng Ring, được giao nhiệm vụ hỗ trợ, quản trị hoặc failover.
- **Thiết kế bắt buộc:**
  - Token riêng của Agent được lưu trong kho bền vững riêng của Agent, mã hóa khi lưu. Khóa giải mã phải được bảo vệ tách biệt (ví dụ OS keystore/TPM khi khả dụng hoặc cơ chế bảo vệ khóa tương đương), không lưu khóa giải mã dạng rõ cạnh token.
  - Khi khởi động lại, Agent chỉ khôi phục token của chính nó sau khi xác minh quyền sở hữu và tính toàn vẹn. Nếu không thể mở khóa an toàn, không ghi token ra dạng rõ hoặc hạ cấp bảo mật; yêu cầu đăng ký/cấp lại token.
  - Phân tách quyền ở cấp API, tiến trình, kho lưu trữ và giao thức: không có API trả token Agent khác; không có lệnh dump/export/list; không truyền token thô qua P2P, Ring, ledger, log hoặc thông điệp đồng thuận.
  - Agent khác chỉ có thể tương tác thông qua mã định danh giả danh hoặc API gửi thông báo có kiểm tra quyền; không có quyền truy cập token gốc. Không có cơ chế ngoại lệ cho phép Agent A đọc token của Agent B.
  - Việc Agent rời Ring vẫn phải thu hồi quyền thành viên và xóa dữ liệu tạm liên quan Ring cũ theo #055–#058. Token riêng của chính Agent rời Ring không bị xóa chỉ vì rời Ring, trừ khi token đó đã hết hạn, bị thu hồi hoặc chủ sở hữu yêu cầu thay đổi.
  - Cần kiểm thử bằng các tình huống Agent độc hại, Agent cùng Ring, Agent quản trị, API giả mạo, truy cập filesystem/process, log/debug và khởi động lại sau mất điện; xác minh Agent chỉ phục hồi token của chính nó và không thể lấy token của Agent khác qua các giao diện được dự án kiểm soát.
- **Phân biệt nền tảng:** Không giả định Docker/Linux Agent mặc nhiên có FCM Registration Token như ứng dụng Android. Chỉ áp dụng quy tắc lưu bền vững cho token/credential định tuyến thực sự thuộc Agent và do Agent sở hữu theo cơ chế nhận thông báo được lựa chọn. Token FCM của ứng dụng người dùng vẫn thuộc vùng cách ly Notification Gateway theo #058, không được chuyển cho Agent.
- **Lý do:** Agent cần khả năng tự phục hồi danh tính/kênh nhận thông báo sau sự cố nguồn điện, nhưng không được biến thành nơi lưu trữ hoặc nguồn trích xuất token của các Agent khác.
- **Trạng thái:** **Đã thống nhất chính sách: Agent lưu bền vững token của chính mình; tuyệt đối không truy xuất token của Agent khác.** Cơ chế nền tảng lưu khóa, khôi phục và loại token cụ thể sẽ được xác định khi triển khai; chưa triển khai, chưa kiểm thử.
- **Liên hệ:** Bổ sung #058 về cách ly token. Làm rõ rằng cấm lưu token của Agent khác không cấm Agent tự bảo vệ và phục hồi token thuộc quyền sở hữu của mình.


## #060 — 2026-12-25: Ủy quyền thông báo ngoại tuyến tối đa 48 giờ, mỗi lần cách nhau 6 giờ

- **Hạng mục:** Thông báo thay Agent khi Agent phụ trách bị xác minh ngoại tuyến; giới hạn quyền gửi và chống lạm dụng.
- **Quyết định người dùng đã thống nhất:**
  - Khi Agent phụ trách bị xác minh thực sự ngoại tuyến, Ring có thể ủy quyền cho một Agent thay thế gửi các thông báo ngoại tuyến theo mẫu chuẩn do hệ thống quy định.
  - Tổng thời gian của một đợt ủy quyền thông báo ngoại tuyến là **48 giờ (2 ngày)** kể từ thời điểm quyền được cấp/đợt sự kiện được kích hoạt theo mốc thời gian có thẩm quyền.
  - Các lần gửi cách nhau tối thiểu **6 giờ**.
  - Trong cửa sổ 48 giờ, tối đa **8 lần gửi**, tính cả lần gửi đầu tiên; không gửi dồn bù các lần bị bỏ lỡ.
  - Hết 48 giờ, quyền tự hết hiệu lực, không tự động gia hạn.
  - Nếu Agent gốc hoạt động trở lại trước khi hết hạn, dừng các thông báo thay thế và thu hồi quyền ủy quyền còn lại.
- **Cưỡng chế hạn mức:**
  - Notification Gateway là điểm kiểm tra cuối cùng, không dựa vào sự tự giác của Agent được ủy quyền.
  - Mỗi sự kiện ngoại tuyến có Event ID duy nhất; Gateway chống gửi trùng/idempotency và từ chối yêu cầu lặp.
  - Quyền ủy quyền phải ràng buộc Agent gốc, Agent thay thế, người nhận, mẫu thông báo được phép, Ring ID, Ring Epoch, thời điểm bắt đầu/kết thúc, số lần đã gửi và khoảng cách gửi tối thiểu.
  - Việc chuyển quyền sang Agent khác không được đặt lại đồng hồ 48 giờ, bộ đếm số lần gửi hoặc thời gian chờ 6 giờ.
  - Dùng fencing/version tăng đơn điệu để Agent thay thế cũ không thể tiếp tục gửi sau khi quyền đã chuyển cho Agent mới.
  - Mẫu, nội dung và điều kiện thông báo do hệ thống quy định; Agent không được tùy ý sửa nội dung hoặc mở rộng người nhận/phạm vi.
  - Nếu trạng thái Agent gốc chưa chắc chắn, không được vội kết luận ngoại tuyến thực sự.
- **Dữ liệu và riêng tư:**
  - Chỉ lưu metadata tối thiểu cần thiết để thực thi hạn mức và chống gửi trùng (Event ID, mốc thời gian, bộ đếm, mã tham chiếu giả danh, trạng thái quyền); không ghi token thô vào ledger hoặc nhật ký.
  - Agent thay thế chỉ nhận quyền và mã người nhận giả danh, không nhận token FCM của người dùng hoặc token của Agent khác.
- **Lý do:** Cho phép người dùng nhận cảnh báo khi Agent phụ trách mất điện/mất mạng, đồng thời ngăn Agent thay thế lạm dụng quyền gửi, spam hoặc gửi trùng thông báo.
- **Trạng thái:** **Đã thống nhất chính sách 48 giờ, mỗi lần cách nhau 6 giờ và tối đa 8 lần gửi; chưa triển khai, chưa kiểm thử.**
- **Liên hệ:** Bổ sung #054 và #058–#059 về một Agent chịu trách nhiệm gửi tại một thời điểm, mẫu thông báo hệ thống, Gateway cách ly token và quyền gửi có giới hạn.


## #061 — 2026-12-25: Master Key quản lý nhiều Server Identity và ủy quyền Agent cấp chứng chỉ tự động

- **Hạng mục:** Nhận diện máy chủ chủ quản độc lập với tên miền/IP; PKI phân cấp; ủy quyền phát hành Service Certificate phân tán.
- **Quyết định người dùng đã thống nhất:**
  - Một Master Key Pair làm gốc tin cậy của hệ thống, quản lý/chứng nhận nhiều Server Public Key. Mỗi máy chủ có Server ID và cặp Server Key Pair riêng; nhiều máy chủ có thể cùng được Master chứng nhận nhưng không dùng chung khóa riêng.
  - Agent tin cậy Master Public Key làm gốc xác minh, không phụ thuộc cố định vào tên miền hoặc IP để xác định danh tính máy chủ. Token thông báo/định tuyến chỉ hỗ trợ tìm đường liên lạc, không phải bằng chứng danh tính hoặc quyền chủ quản.
  - Mỗi Agent vẫn có một máy chủ chủ quản chính thức, đồng thời có thể xác minh và kết nối với các máy chủ khác đã được Master chứng nhận theo chính sách hệ thống.
  - Master có thể lựa chọn các Agent uy tín và cấp chứng chỉ ủy quyền để chúng tự động phát hành chứng chỉ cho Agent khác trong phạm vi được giao, không cần hỏi máy chủ trung tâm cho từng lần cấp. Cơ chế này vẫn hoạt động khi máy chủ trung tâm tạm thời mất kết nối, trong giới hạn ủy quyền hợp lệ.
- **Thiết kế và ràng buộc bảo mật cần tuân thủ:**
  - Master Private Key không được triển khai trên Cloudflare Worker, máy chủ thông thường hoặc Docker Agent. Ưu tiên lưu ngoại tuyến/HSM và quy trình ký được kiểm soát. Master Public Key được Agent tin cậy từ bản phát hành/khởi tạo an toàn.
  - Master ký chứng chỉ máy chủ, ràng buộc tối thiểu Server ID, Server Public Key, thời hạn, phiên bản và trạng thái/phạm vi. Khi xác thực kết nối, Agent kiểm tra chuỗi chứng chỉ, sau đó gửi challenge ngẫu nhiên; máy chủ phải ký challenge bằng Server Private Key tương ứng. Chỉ xác minh chữ ký Master là chưa đủ để chứng minh bên đang kết nối sở hữu Server Private Key.
  - Đổi IP, DNS hoặc nhà cung cấp hạ tầng không làm đổi Server Identity nếu khóa và danh tính được bảo toàn an toàn. Nếu thay Server Key, phải có quy trình chuyển khóa được Master ký chứng nhận; không tự động tin khóa mới chỉ vì nhận từ địa chỉ cũ.
  - Agent được ủy quyền cấp chứng chỉ (Authorized Certificate Issuer) sử dụng Agent Key Pair riêng. Master ký chứng chỉ ủy quyền ràng buộc Issuer Agent ID/Public Key, phạm vi Ring/đối tượng, loại chứng chỉ, hạn mức, thời hạn, phiên bản/chính sách và quyền cụ thể. Issuer không được nhận Master Private Key, tự mở rộng quyền hoặc ủy quyền tiếp nếu không được cho phép rõ ràng.
  - Tách vai trò Registration Agent (xác minh/tiếp nhận yêu cầu) và Certificate Issuer (được phép ký phát hành) để giảm quyền. Chỉ Agent đáp ứng tiêu chuẩn tin cậy và được Master cấp quyền mới trở thành Issuer.
  - Chứng chỉ do Issuer phát hành phải chứa chuỗi bằng chứng để Agent nhận có thể xác minh chữ ký Issuer và chứng chỉ ủy quyền của Issuer ngược về Master. Phải kiểm tra thời hạn, phạm vi, hạn mức, phiên bản chính sách và trạng thái thu hồi; không chấp nhận chứng chỉ vượt quyền hoặc được ký sau khi quyền ủy nhiệm hết hiệu lực.
  - Master có thể đình chỉ/thu hồi quyền Issuer. Việc thu hồi quyền cấp chứng chỉ không tự động thu hồi Agent Identity hoặc tư cách thành viên P2P; hai loại quyền phải được quản lý riêng.
  - Cần có chống cấp trùng/idempotency, số sê-ri/chứng chỉ duy nhất, nhật ký kiểm toán có chữ ký, đồng bộ trạng thái thu hồi và quy tắc xử lý khi Agent không thể kiểm tra trạng thái mới nhất. Không được tuyên bố chứng chỉ đã bị thu hồi nếu Agent chưa có bằng chứng; trạng thái không kiểm chứng phải được thể hiện riêng và áp dụng chính sách an toàn.
  - Token định tuyến của Agent có thể được đăng ký/cập nhật với dịch vụ quản lý trong quy trình Agent/người dùng kết nối hoặc đăng ký lại; máy chủ cập nhật ánh xạ token mới với Agent ID sau khi xác minh quyền sở hữu bằng Agent Key Pair. Token chỉ là dữ liệu định tuyến có thể thay đổi, không thay thế Agent ID/chữ ký và không được dùng để xác thực máy chủ. Phải phân biệt token định tuyến thuộc Agent với FCM token của ứng dụng người dùng; không giả định Docker/Linux Agent mặc nhiên có FCM token.
  - Cần thiết kế riêng giao thức cấp/cập nhật token, bảo vệ khi truyền/lưu, TTL/thu hồi và quyền truy cập. Các quy tắc bảo vệ token đã thống nhất tại #056–#059 vẫn có hiệu lực; không ghi token thô vào ledger/log/backup trái với các quy tắc đó.
- **Lý do:** Cho phép mở rộng hạ tầng nhiều máy chủ mà không cập nhật thủ công từng Agent; xác thực máy chủ bằng danh tính mật mã thay vì DNS/IP; đồng thời phân tán việc cấp chứng chỉ để mạng vẫn vận hành khi máy chủ trung tâm tạm gián đoạn, nhưng không phân phối Master Private Key.
- **Trạng thái:** **Đã thống nhất định hướng kiến trúc và nguyên tắc ủy quyền; chưa chốt giao thức, tiêu chuẩn lựa chọn Issuer, cấu trúc chứng chỉ/định dạng khóa, cơ chế thu hồi/offline, chưa triển khai và chưa kiểm thử.**
- **Liên hệ:** Bổ sung cho các quy định Agent Identity, Service Certificate, Server Control Plane và token thông báo tại các bản ghi trước; không thay thế các nguyên tắc bảo vệ Agent Private Key, Master Private Key hoặc việc tách quyền dịch vụ khỏi tư cách thành viên P2P.


## #062 — 2026-12-25: Hồ sơ danh tính Agent trên Cloud độc lập với token thông báo và khóa mật mã

- **Hạng mục:** Quy trình hình thành Agent ID, đăng ký hồ sơ Agent trên Cloud và yêu cầu chống gian lận nhân bản danh tính.
- **Các điểm người dùng đã thống nhất/làm rõ:**
  - Mỗi Agent phải có một danh tính riêng và một hồ sơ quản lý tương ứng được lưu trên máy chủ Cloud.
  - **Agent ID là mã định danh độc lập**, không đồng nhất, không được hiểu là thành phần của Agent Key Pair và không được suy ra từ khóa riêng/khóa công khai. Agent ID và cặp khóa mật mã là hai thành phần riêng biệt, có mục đích khác nhau.
  - Token thông báo/định tuyến chỉ phục vụ liên lạc, đánh thức hoặc định tuyến thông báo; tuyệt đối không được xem là Agent ID, bằng chứng sở hữu Agent hoặc căn cứ xác thực danh tính.
  - Khi người dùng và Agent thực hiện đăng ký/ghép nối, phía Cloud phải tạo và lưu hồ sơ chính thức cho Agent. Hồ sơ này là căn cứ quản lý danh tính và các lần cấp chứng chỉ về sau.
  - Việc cấp Service Certificate phải dựa trên danh tính Agent và hồ sơ Agent đã được đăng ký/xác minh, không dựa vào token thông báo.
  - Agent ID phải đáp ứng yêu cầu chống gian lận nhân bản: không để nhiều bản sao cùng Agent ID đồng thời được công nhận và hoạt động như các Agent hợp lệ độc lập. Đây là yêu cầu bảo mật bắt buộc cần thiết kế và kiểm thử.
  - Đối với Authorized Certificate Issuer, người dùng tự xây dựng và lựa chọn các Agent được tin cậy; Master là thẩm quyền quyết định/cấp ủy quyền. Không cần xây dựng hệ thống chấm điểm hoặc xếp hạng độ tin cậy phức tạp cho toàn mạng để lựa chọn Issuer.
- **Các nội dung chưa chốt, không được coi là quyết định triển khai:**
  - Chưa quyết định Agent tự sinh Agent ID hay Cloud cấp Agent ID rồi gửi cho Agent.
  - Chưa chốt cơ chế kỹ thuật chống sao chép/nhân bản Agent ID. Chỉ tạo ID ngẫu nhiên đủ lớn và kiểm tra UNIQUE trên Cloud có thể ngăn trùng ngẫu nhiên/đăng ký trùng, nhưng tự nó không ngăn được việc sao chép dữ liệu Agent sang máy khác.
  - Chưa chốt cách xử lý xung đột khi nhiều bản cùng Agent ID xuất hiện, tiêu chí xác định bản hợp lệ, cơ chế phục hồi/chuyển máy và quan hệ giữa Agent ID với bằng chứng sở hữu Agent Private Key.
- **Lý do:** Danh tính Agent phải tồn tại độc lập với kênh thông báo và khóa mật mã; Cloud cần hồ sơ chuẩn để quản lý, xác minh và cấp chứng chỉ. Đồng thời phải ngăn kẻ khác sao chép danh tính để giả mạo hoặc vận hành nhiều bản dưới cùng một Agent ID.
- **Trạng thái:** **Đã thống nhất các yêu cầu về danh tính riêng, hồ sơ Cloud, vai trò của token và căn cứ cấp chứng chỉ; yêu cầu chống nhân bản đã được xác định nhưng giải pháp kỹ thuật và nơi tạo Agent ID còn đang thảo luận. Chưa triển khai, chưa kiểm thử.**
- **Liên hệ:** Bổ sung #061 về Master/Server Identity và ủy quyền cấp chứng chỉ; phải giữ nguyên các nguyên tắc Agent Key Pair, bảo vệ khóa riêng và phân biệt Agent Identity với Service Certificate ở các bản ghi trước.


## #063 — 2026-12-25: Nhận diện Pi Node bằng Public Key công khai

- **Hạng mục:** Pi Node Adapter, thu thập danh tính Node và liên kết hồ sơ Agent với Pi Node.
- **Các điểm người dùng đã thống nhất:**
  - Pi Node Agent cần có khả năng lấy **Pi Node Public Key** để nhận diện Node mà người dùng đang vận hành.
  - Public Key là thông tin công khai; Agent có thể thu thập và gửi giá trị này lên Cloud để liên kết với hồ sơ Agent ID.
  - Không được lấy, yêu cầu, truyền hoặc lưu Pi Node Private Key/Node Seed. Public Key không phải bí mật và không tự chứng minh quyền kiểm soát khóa riêng.
  - Có thể sử dụng dữ liệu Node công khai trên Pi Blockexplorer để đối chiếu Public Key khi có phương thức truy vấn phù hợp.
  - Ưu tiên Agent tự động lấy Public Key từ môi trường Pi Node cục bộ, tránh yêu cầu người dùng sao chép thủ công.
- **Hướng khảo sát kỹ thuật (chưa chốt cách triển khai):**
  1. Xác minh chính xác Public Key hiển thị trong Pi Desktop và trên Pi Blockexplorer có cùng định dạng/ý nghĩa và là cùng định danh Node hay không.
  2. Tìm nguồn dữ liệu cục bộ được phép, ổn định để Agent đọc Public Key; không đọc Node Seed hoặc dữ liệu bí mật.
  3. Xác minh có API/nguồn dữ liệu công khai chính thức, ổn định để tra cứu và đối chiếu Public Key trên Blockexplorer hay không; không phụ thuộc vào việc cào giao diện nếu có API phù hợp.
  4. Thiết kế Cloud lưu quan hệ Agent ID ↔ Pi Node Public Key, có kiểm tra xung đột và quy trình thay đổi/liên kết lại rõ ràng.
  5. Nếu cần chứng minh Agent đang kiểm soát Node, phải có cơ chế xác minh bổ sung; không coi việc gửi một Public Key công khai là bằng chứng sở hữu Private Key.
- **Lý do:** Public Key công khai cung cấp một định danh Node có thể đối chiếu, giúp liên kết hồ sơ Agent với Pi Node mà không gắn danh tính Agent cố định vào phần cứng máy tính.
- **Trạng thái:** **Đã thống nhất yêu cầu Agent phải lấy và sử dụng Pi Node Public Key; chưa xác minh nguồn đọc cục bộ/API Blockexplorer, chưa chốt giao thức chứng minh quyền kiểm soát, chưa triển khai và chưa kiểm thử.**
- **Liên hệ:** Bổ sung #062 về hồ sơ Agent ID trên Cloud. Pi Node Public Key là định danh bổ sung của Node, không thay thế Agent ID hoặc Agent Key Pair; việc đối chiếu Public Key không tự giải quyết yêu cầu chống nhân bản Agent.


## #064 — 2026-12-25: Thông báo trạng thái quy trình tập trung trên Web App

- **Hạng mục:** Trải nghiệm người dùng trên Web App; theo dõi các quy trình ghép nối, kết nối, trao đổi dữ liệu, đăng ký Agent và cấp/nhận chứng chỉ.
- **Quyết định người dùng đã thống nhất:**
  - Thông báo về tiến độ, thành công hoặc thất bại của các quy trình này **chỉ hiển thị cho người dùng trên Web App**. Agent và máy chủ không cần đọc/hiển thị các thông báo giao diện; chúng chỉ trao đổi thông điệp giao thức, phản hồi kỹ thuật và bằng chứng xác nhận cần thiết để thực hiện công việc.
  - Web App thông báo theo **kết quả của toàn bộ quy trình**, không tạo thông báo riêng cho từng công việc con. Các bước A, B, C, D có thể chạy nội bộ mà không làm phiền người dùng khi từng bước thành công.
  - Chỉ khi toàn bộ quy trình hoàn thành và các xác nhận bắt buộc đã hợp lệ, Web App mới hiển thị một thông báo thành công tổng thể.
  - Nếu một bước thất bại và làm quy trình không thể tiếp tục, dừng tại bước lỗi (ví dụ lỗi ở C thì không chạy D nếu D phụ thuộc C). Web App chỉ hiển thị **một thông báo lỗi cho lần thực hiện đó**, chỉ rõ quy trình dừng ở bước thất bại; không thông báo riêng các bước A/B đã thành công hoặc bước D chưa được thực hiện.
  - Không báo thành công chỉ vì yêu cầu đã được gửi đi. Phải dựa trên xác nhận có thể kiểm chứng từ thành phần đích. Ví dụ, quy trình cấp chứng chỉ chỉ được báo hoàn tất sau khi Agent nhận, xác minh chứng chỉ hợp lệ và hoàn thành bước kích hoạt theo thiết kế.
  - Khi người dùng thử lại, hệ thống tiếp tục từ bước thất bại nếu kết quả các bước trước vẫn còn hợp lệ; không thực hiện lại vô ích các bước đã hoàn thành. Mỗi bước/giao dịch cần định danh và cơ chế idempotency để chống xử lý trùng. Nếu dữ liệu hoặc xác nhận của bước trước đã hết hiệu lực, phải xác minh lại trước khi tiếp tục.
  - Nhật ký kỹ thuật nội bộ vẫn có thể ghi chi tiết từng bước, mã lỗi và bằng chứng phục vụ chẩn đoán/kiểm toán; các log này không phải thông báo giao diện và không được làm lộ token, khóa riêng hoặc bí mật.
- **Phạm vi ví dụ áp dụng:**
  - Người dùng ghép nối Web App với Agent; Agent và người dùng xác thực hai chiều; trao đổi Agent ID, Pi Node Public Key và thông tin/token định tuyến theo đúng chính sách bảo vệ dữ liệu; kết nối với máy chủ Cloudflare hoặc máy chủ Agent uy tín; yêu cầu/cấp/gửi/nhận/xác minh/kích hoạt Service Certificate; và các quy trình nhiều bước tương tự.
  - Quy tắc này điều chỉnh **cách Web App trình bày trạng thái cho người dùng**, không thay đổi giao thức máy-máy, quyền xác thực, cơ chế chữ ký, bảo vệ token hoặc kiến trúc cấp chứng chỉ đã ghi ở các mục khác.
- **Phân biệt với các bản ghi thông báo trước:**
  - #054–#060 mô tả thông báo nghiệp vụ/ngoại tuyến được gửi đến người dùng qua cơ chế thông báo của hệ thống và các quy tắc bảo vệ token/ủy quyền gửi. Chúng **không** yêu cầu Agent hoặc máy chủ đọc thông báo trạng thái quy trình trên Web App và không được hiểu là cơ chế hiển thị từng bước A/B/C/D.
  - #061–#063 tiếp tục quy định về Master/Server Identity, hồ sơ Agent và Pi Node Public Key; #064 chỉ bổ sung quy tắc phản hồi trạng thái tổng thể trên Web App, không thay thế các quy tắc xác thực đó.
- **Lý do:** Giữ giao diện đơn giản, tránh làm người dùng bị quá tải bởi hàng loạt thông báo thành công trung gian; đồng thời cho biết chính xác điểm quy trình bị dừng và cho phép thử lại an toàn.
- **Trạng thái:** **Đã thống nhất nguyên tắc thông báo tổng thể trên Web App; chưa triển khai giao diện, bộ điều phối trạng thái quy trình, cơ chế tiếp tục/thử lại hoặc kiểm thử.**

## #065 — 2026-12-25: Thanh toán gói dịch vụ bằng Pi Network SDK và tự động cấp Service Certificate

- **Hạng mục:** Mua/gia hạn gói dịch vụ cho Agent; xác minh thanh toán Pi; điều phối cấp, phân phối, xác minh và kích hoạt Service Certificate.
- **Quyết định người dùng đã thống nhất:**
  - Người dùng trực tiếp chọn Agent và gói dịch vụ, thực hiện mua/thanh toán trên Web App. Agent không tự mua gói và không tự khởi tạo giao dịch thanh toán.
  - Sử dụng **Pi Network SDK** làm luồng thanh toán cho ứng dụng. Sau khi giao dịch được hệ thống backend xác minh hoàn tất thành công, Cloudflare mới tự động khởi chạy quy trình cấp chứng chỉ tương ứng.
  - Việc cấp chứng chỉ là quy trình nội bộ của Pi Node Agent, được tự động kích hoạt bởi kết quả thanh toán hợp lệ; **Pi SDK chỉ đảm nhiệm phần thanh toán, không phải hệ thống ký hoặc phát hành Service Certificate**.
  - Hồ sơ đơn hàng/gói phải liên kết đúng người dùng, Agent ID và hồ sơ Agent đã đăng ký; lưu thông tin Pi Node Public Key cùng thông tin gói và thời hạn hiệu lực cần thiết để xác định đúng Agent/đối tượng dịch vụ. Việc ràng buộc Pi Node Public Key vào nội dung chứng chỉ và chính sách thay đổi khóa cần được thiết kế nhất quán với #063, không được coi Public Key tự nó là bằng chứng sở hữu khóa riêng.
  - Sau khi thanh toán được xác minh, Cloudflare điều phối việc tạo yêu cầu cấp chứng chỉ và phân phối chứng chỉ tới Agent. Cloudflare không được tự ý giữ hoặc nhúng Master Private Key trong mã Cloudflare Worker thông thường.
  - Chứng chỉ phải được ký bởi Master hoặc Authorized Certificate Issuer hợp lệ theo #061; Agent nhận chứng chỉ qua mô hình Agent chủ động pull đã thống nhất, kiểm tra chữ ký/chuỗi ủy quyền, Agent ID, phạm vi gói, thời hạn và các điều kiện hợp lệ trước khi kích hoạt.
  - Sau khi nhận và xác minh/kích hoạt thành công, Agent gửi ACK có chữ ký bằng Agent Private Key, gắn với Order ID và Certificate Serial Number, về Cloud hoặc máy chủ Agent uy tín đã xác thực. Nếu Agent ngoại tuyến, yêu cầu/chứng chỉ được giữ trong hàng đợi an toàn và Agent gửi ACK khi kết nối lại.
  - Phải phân biệt các trạng thái **thanh toán đã xác minh**, **đã tạo/cấp chứng chỉ**, **Agent đã nhận và xác minh**, và **Agent đã kích hoạt**. Chỉ ghi nhận từng trạng thái khi có bằng chứng tương ứng; không coi việc gửi yêu cầu hoặc đưa chứng chỉ vào hàng đợi là Agent đã nhận.
  - Web App tuân thủ #064: chỉ hiển thị kết quả tổng thể cho người dùng; chỉ báo hoàn tất thành công khi toàn bộ quy trình bắt buộc kết thúc và Agent đã xác minh/kích hoạt chứng chỉ. Nếu thất bại, hiển thị một lỗi tại bước dừng; thử lại phải tiếp tục an toàn từ bước lỗi còn hiệu lực.
- **Yêu cầu kỹ thuật và bảo mật bắt buộc:**
  - Pi SDK được sử dụng ở phía ứng dụng để khởi tạo luồng thanh toán và nhận thông tin định danh giao dịch. Backend dùng Pi Platform API/Server API Key để xác minh và hoàn tất giao dịch theo đúng quy trình chính thức; Server API Key chỉ được lưu ở môi trường backend bảo mật, tuyệt đối không đưa vào Web App/frontend.
  - Không cấp quyền dịch vụ chỉ dựa trên callback hoặc dữ liệu do trình duyệt gửi lên. Backend phải xác minh trạng thái giao dịch với Pi Platform API và chỉ kích hoạt cấp chứng chỉ sau khi xác nhận thanh toán hoàn tất hợp lệ.
  - Xử lý callback lặp, retry, mất kết nối và tiến trình dở dang theo hướng idempotent; mỗi Order ID, payment ID, sự kiện thanh toán và Certificate Serial Number phải được liên kết rõ ràng để chống cấp gói/chứng chỉ trùng. Có cơ chế đối soát các giao dịch chưa hoàn tất hoặc trạng thái không rõ ràng.
  - Tách dữ liệu đơn hàng/thanh toán, thời hạn thuê bao và lịch sử phát hành chứng chỉ thành các bản ghi có liên kết; giữ lịch sử kiểm toán, không ghi đè hoặc xóa mất bằng chứng giao dịch/chứng chỉ cũ khi gia hạn.
  - Việc cấp phát phải kiểm tra quyền sở hữu/ủy quyền của người dùng đối với Agent được chọn và hồ sơ Agent hợp lệ trên Cloud. Không cho phép thay Agent ID hoặc thông tin định danh đích chỉ bằng dữ liệu không được xác thực.
  - Duy trì kiến trúc Agent chủ động pull; không yêu cầu máy chủ chủ động kết nối vào Agent để gửi chứng chỉ. Hàng đợi cấp chứng chỉ phải tồn tại bền vững để xử lý Agent ngoại tuyến.
  - Quy trình phải tương thích với cơ chế Master/Authorized Issuer ở #061 và nguyên tắc thông báo Web App ở #064; không tạo một cơ chế cấp chứng chỉ hoặc thông báo riêng mâu thuẫn với các mục đó.
- **Các nội dung chưa chốt, không được coi là quyết định triển khai:**
  - Chính sách gia hạn khi gói còn hiệu lực (cộng nối từ ngày hết hạn hiện tại) và khi gói đã hết hạn (bắt đầu từ thời điểm nào).
  - Quy tắc nâng cấp/hạ cấp gói, hoàn tiền, hủy giao dịch, tranh chấp/đảo giao dịch và cách xử lý khi quyền lợi đã được cấp.
  - Cấu trúc bảng/cơ sở dữ liệu cụ thể, schema Order/Payment/Subscription/Certificate, API nội bộ, thời gian retry và thời hạn lưu hàng đợi.
  - Nội dung chính xác của Service Certificate, đặc biệt việc ràng buộc Pi Node Public Key, sẽ được chốt trong thiết kế giao thức chứng chỉ; không tự suy diễn rằng Pi SDK phát hành chứng chỉ.
- **Lý do:** Tự động hóa trọn luồng mua gói đến kích hoạt dịch vụ, dùng Pi Network SDK/Platform API làm nguồn xác minh thanh toán, đồng thời bảo đảm chứng chỉ chỉ được cấp cho đúng Agent sau giao dịch hợp lệ và có bằng chứng Agent thực sự nhận, xác minh, kích hoạt.
- **Trạng thái:** **Đã thống nhất luồng nghiệp vụ và các nguyên tắc kỹ thuật/bảo mật cấp cao; chưa chốt các chính sách gia hạn/hoàn tiền và schema/giao thức chi tiết; chưa triển khai, chưa kiểm thử.**
- **Liên hệ:** Bổ sung #061 về Master/Authorized Certificate Issuer, #062 về hồ sơ Agent trên Cloud, #063 về Pi Node Public Key và #064 về thông báo tổng thể trên Web App. Các mục này tiếp tục có hiệu lực và không bị thay thế.

## #066 — 2026-12-25: Quy tắc gia hạn Subscription có chuỗi bằng chứng để mọi Agent xác minh

- **Hạng mục:** Tính thời hạn mua/gia hạn gói dịch vụ; biểu diễn lịch sử thuê bao; xác minh chứng chỉ và trạng thái gia hạn giữa các Agent.
- **Quyết định thiết kế được giao cho ChatGPT:**
  - Thiết kế theo nguyên tắc mọi Agent có đủ dữ liệu và khóa công khai tin cậy để tự kiểm tra chứng chỉ/gia hạn của Agent khác; không phải tin vào lời khai của Agent được cấp dịch vụ hoặc một máy chủ duy nhất.
  - Mỗi Agent có một Subscription ID ổn định cho một chuỗi thuê bao của cùng phạm vi dịch vụ. Mỗi lần mua/gia hạn tạo một Order/Payment evidence và một chứng chỉ hoặc entitlement record mới có chữ ký; không ghi đè/xóa chứng chỉ cũ.
  - **Gia hạn khi gói còn hiệu lực:** thời điểm bắt đầu của kỳ mới bằng thời điểm kết thúc kỳ đã được xác nhận gần nhất. Thời gian còn lại không bị mất; các lần gia hạn sớm được cộng nối tuần tự.
  - **Mua/gia hạn khi gói đã hết hiệu lực:** thời điểm bắt đầu của kỳ mới bằng thời điểm thanh toán được backend xác minh hoàn tất thành công. Không tính lùi về ngày hết hạn cũ và không tự tạo thời gian miễn phí/grace period khi chưa có chính sách riêng.
  - Nếu nhiều đơn gia hạn được thanh toán, xử lý theo thứ tự sự kiện thanh toán đã được backend xác minh và ghi nhận duy nhất. Việc phát hành phải tuần tự hóa theo Subscription ID để không tạo hai kỳ cùng sử dụng một Revision hoặc hai kỳ quyền lợi chồng lấn ngoài chủ đích.
  - Mọi mốc thời gian lưu và ký theo UTC; thời gian hiển thị trên Web App có thể chuyển sang múi giờ địa phương nhưng không được dùng để tính hiệu lực.
- **Bằng chứng và dữ liệu xác minh:**
  - Mỗi chứng chỉ/entitlement record phải ràng buộc tối thiểu Agent ID, Subscription ID, Package ID và quyền lợi/phạm vi dịch vụ, Certificate Serial Number duy nhất, Revision tăng đơn điệu, Effective From, Effective Until, Issued At, Order ID, mã tham chiếu bằng chứng thanh toán đã xác minh, Issuer ID, phiên bản chính sách và chữ ký.
  - Bản ghi gia hạn tiếp theo phải chứa hash của bản ghi/chứng chỉ entitlement đứng trước để hình thành chuỗi có thể kiểm tra. Nếu cần hỗ trợ tải đồng bộ từ giữa chuỗi, hệ thống cung cấp đủ chuỗi chứng cứ hoặc checkpoint có chữ ký để Agent xác minh không bị thiếu mắt xích.
  - Bằng chứng thanh toán phải là xác nhận có chữ ký từ backend Payment Verification Authority sau khi đối chiếu Pi Platform API theo #065. Pi SDK callback, dữ liệu do trình duyệt tự gửi, ảnh chụp hoặc lời khai của Agent không phải bằng chứng thanh toán.
  - Khóa ký của Payment Verification Authority phải được định danh/chứng nhận và quản lý tách biệt với khóa ký Service Certificate. Authorized Issuer chỉ được phát hành khi có bằng chứng thanh toán hợp lệ hoặc một lệnh cấp quyền có chữ ký, giới hạn đúng Agent, Subscription, Package, kỳ hiệu lực và Order ID. Issuer không được tự suy đoán giao dịch đã thanh toán.
  - Nếu một Order/Payment ID đã được dùng để tạo quyền lợi, mọi callback hoặc yêu cầu retry lặp lại phải trả về cùng kết quả idempotent, không tạo thêm kỳ thuê bao hoặc chứng chỉ quyền lợi trùng.
  - Nếu Pi Node Public Key được dùng để ràng buộc đích dịch vụ trong chứng chỉ, phải tuân theo quy trình xác minh/thay đổi khóa của #063; không coi Public Key tự nó là bằng chứng sở hữu khóa riêng.
- **Quy trình xác minh của Agent khác:**
  1. Xác minh chữ ký chứng chỉ và chuỗi ủy quyền của Issuer về Master theo #061.
  2. Kiểm tra Agent ID, Subscription ID, Package ID, phạm vi dịch vụ và các trường định danh.
  3. Xác minh bằng chứng thanh toán hoặc lệnh cấp quyền đã ký; kiểm tra Order/Payment ID không bị sử dụng để cấp quyền trùng.
  4. Kiểm tra Revision, Certificate Serial Number, hash liên kết với bản ghi trước và tính liên tục của chuỗi gia hạn.
  5. Kiểm tra Effective From/Until theo UTC và thời điểm hiện tại có độ tin cậy phù hợp.
  6. Đối chiếu thông tin trạng thái mới nhất có thể xác minh, gồm đình chỉ/thu hồi, thay thế, tranh chấp thanh toán hoặc cập nhật trạng thái Subscription.
  7. Chỉ kết luận trạng thái hiện tại khi đủ bằng chứng. Nếu ngoại tuyến hoặc dữ liệu trạng thái đã cũ, phải biểu thị riêng trạng thái chưa xác minh được tính mới nhất; chữ ký hợp lệ của một chứng chỉ cũ không tự chứng minh nó chưa bị thu hồi hoặc thay thế.
- **Trạng thái và đồng bộ giữa các Agent:**
  - Phân biệt rõ: Payment Verified, Entitlement Issued, Agent Received/Verified, Agent Activated, Suspended, Revoked và Expired. Mỗi trạng thái cần nguồn bằng chứng và chữ ký/ủy quyền tương ứng.
  - Revision và chuỗi hash giúp phát hiện bản ghi bị sửa, thiếu hoặc xung đột; trạng thái thu hồi/đình chỉ mới nhất cần được phân phối bằng cơ chế trạng thái/notice có chữ ký và có thứ tự phiên bản. Không dựa vào đồng hồ hoặc lời khai của một Agent để tự kết luận bản ghi nào mới nhất.
  - Khi hai nhánh gia hạn xung đột hoặc có cùng Revision, Agent xác minh không tự chọn nhánh có thời hạn dài hơn; phải đánh dấu xung đột và yêu cầu đối chiếu với nguồn trạng thái có thẩm quyền/đồng thuận theo chính sách mạng.
  - Các Agent có thể lưu cache bằng chứng đã xác minh, nhưng phải kèm thời điểm kiểm tra và phiên bản trạng thái; cache cũ không được trình bày như trạng thái mới nhất.
  - Quy tắc này chỉ quản lý quyền dịch vụ/Subscription; hết hạn hoặc thu hồi Service Certificate không làm mất Agent Identity hay tư cách thành viên P2P theo các quyết định trước.
- **Các nội dung cần hoàn thiện trong thiết kế giao thức, chưa được coi là đã triển khai:**
  - Định dạng dữ liệu chuẩn và serialization, thuật toán chữ ký/hash, cách cấp và xoay khóa Payment Verification Authority, checkpoint/chuỗi bằng chứng, giao thức phân phối trạng thái thu hồi và chính sách độ lệch đồng hồ.
  - Chính sách nâng cấp/hạ cấp gói, hoàn tiền, chargeback/tranh chấp, điều chỉnh kỳ thuê bao và trường hợp thanh toán bị đảo sau khi quyền lợi đã được kích hoạt.
  - Cách xử lý giao dịch thanh toán hoàn tất gần như đồng thời trên nhiều yêu cầu và cơ chế khóa/tuần tự hóa cập nhật theo Subscription ID.
  - Chưa quy định grace period; nếu sau này cần phải có quyết định riêng, có thời hạn, phạm vi và bằng chứng rõ ràng.
- **Lý do:** Làm cho thời hạn gói và lịch sử gia hạn có thể kiểm tra độc lập giữa các Agent; tránh mất thời gian khi gia hạn sớm, tránh cấp trùng/chồng lấn ngoài chủ đích và ngăn một chứng chỉ cũ được hiểu nhầm là trạng thái thuê bao mới nhất.
- **Trạng thái:** **Đã chốt nguyên tắc thiết kế gia hạn và xác minh liên-Agent; chi tiết giao thức mật mã, schema, trạng thái thu hồi và các chính sách thương mại còn cần hoàn thiện; chưa triển khai, chưa kiểm thử.**
- **Liên hệ:** Bổ sung #061 về Master/Authorized Issuer, #062 về hồ sơ Agent, #063 về Pi Node Public Key, #064 về thông báo tổng thể Web App và #065 về thanh toán Pi SDK/tự động cấp Service Certificate. Không thay thế các mục này.

## #067 — 2026-12-25: Chia sẻ chứng chỉ tạm thời theo Ring và dọn dữ liệu khi Agent rời Ring

- **Hạng mục:** Kho chứng chỉ chia sẻ giữa các Agent trong cùng Ring; xử lý Agent rời Ring, mất kết nối và đồng bộ khi kết nối lại.
- **Yêu cầu người dùng đã thống nhất:**
  - Các Agent trong cùng Ring chia sẻ chứng chỉ của nhau để phục vụ việc xác minh nội bộ Ring. Việc xác minh chứng chỉ giữa các Agent là trách nhiệm của các Agent trong Ring qua P2P; máy chủ Cloud không tham gia quy trình xác minh này.
  - Chứng chỉ của Agent khác được lưu trên một Agent chỉ là **bản sao chia sẻ tạm thời theo Ring**, không phải tài sản/chứng chỉ riêng thuộc quyền sở hữu của Agent lưu bản sao.
  - Khi một Agent chính thức rời Ring, bản sao chứng chỉ của Agent rời phải được xóa khỏi kho chứng chỉ chia sẻ của Ring cũ; đồng thời Agent rời phải xóa các bản sao chứng chỉ của những Agent thuộc Ring cũ đang lưu trên chính nó.
  - Khi Agent chỉ tạm thời mất kết nối nhưng chưa có quyết định rời Ring hợp lệ, không được xem việc offline là rời Ring và không tự động xóa dữ liệu thành viên chỉ vì mất kết nối.
  - Khi Agent kết nối lại, nó phải đồng bộ với các Agent hiện thuộc Ring: xác minh Ring ID/Ring Epoch và trạng thái thành viên hiện hành; xóa bản sao chứng chỉ đã lỗi thời/không còn thuộc Ring; nhận hoặc cập nhật bản sao chứng chỉ của các thành viên hiện tại.
- **Phân biệt dữ liệu phải xóa và dữ liệu được giữ:**
  - Việc rời Ring chỉ yêu cầu xóa các bản sao chứng chỉ chia sẻ thuộc Ring cũ. Không xóa Service Certificate riêng của chính Agent rời Ring chỉ vì thay đổi Ring; Service Certificate tiếp tục chịu thời hạn, phạm vi, đình chỉ/thu hồi theo hệ thống Subscription và các quy tắc tại #061–#066.
  - Việc dọn kho chứng chỉ chia sẻ không được xóa nhầm Agent Identity, Agent Key Pair, dữ liệu thuê bao riêng hoặc bằng chứng cần thiết để Agent tiếp tục tham gia P2P theo chính sách mạng.
  - Dữ liệu kiểm toán tối thiểu về sự kiện thay đổi thành viên có thể được giữ theo chính sách ledger; không được giữ lại bản sao chứng chỉ chia sẻ đã bị yêu cầu xóa chỉ dưới danh nghĩa lịch sử kiểm toán.
- **Quy tắc đồng bộ và chống phục hồi dữ liệu cũ:**
  - Mỗi bản sao chứng chỉ chia sẻ phải được phân vùng/định danh theo Ring ID và gắn Ring Epoch cùng định danh Agent/phiên bản chứng chỉ. Không dùng một kho cache chung không phân biệt Ring.
  - Việc chính thức rời Ring phải dựa trên thay đổi thành viên hợp lệ theo cơ chế đồng thuận phân tán và Ring Epoch đã thống nhất; một Agent đơn lẻ không được tự ý tuyên bố Agent khác rời Ring rồi buộc các Agent còn lại xóa dữ liệu.
  - Khi đồng bộ lại, Agent phải đối chiếu trạng thái thành viên và epoch hiện hành trước khi dùng cache cũ. Dữ liệu cache không còn thuộc Ring hiện tại phải bị loại bỏ; dữ liệu chứng chỉ cũ không được tự động đưa trở lại chỉ vì còn tồn tại trong bản sao lưu hoặc hàng đợi offline.
  - Nếu Agent không xác minh được epoch/trạng thái thành viên mới nhất, phải đánh dấu kho chứng chỉ chưa đồng bộ và không dùng bản cache cũ để khẳng định tư cách thành viên hoặc trạng thái hiện hành.
  - Đồng bộ cần có khả năng tiếp tục sau gián đoạn, xử lý lặp idempotent và không tạo bản sao trùng; các thay đổi thành viên phải được áp dụng theo đúng thứ tự epoch/sự kiện hợp lệ.
  - Với dữ liệu đã được đánh dấu xóa, hệ thống phải xóa khỏi kho cache đang hoạt động và các bản sao tạm/queue do Agent quản lý; cần hạn chế việc dữ liệu cũ được phục hồi qua cơ chế restore. Không tuyên bố có thể thu hồi/xóa mọi bản sao mà Agent khác đã xuất ra ngoài phạm vi kiểm soát của giao thức.
- **Lý do:** Giữ kho chứng chỉ chia sẻ đúng phạm vi Ring, giảm dữ liệu không cần thiết và tránh Agent đã rời Ring tiếp tục giữ hoặc sử dụng chứng chỉ thành viên của Ring cũ; đồng thời cho phép Agent offline tạm thời quay lại mạng mà không bị hiểu nhầm là đã rời Ring.
- **Trạng thái:** **Đã thống nhất yêu cầu và nguyên tắc thiết kế; chi tiết giao thức đồng bộ, cấu trúc cache, sự kiện xóa, chính sách lưu trữ và kiểm thử chưa hoàn tất; chưa triển khai, chưa kiểm thử.**
- **Liên hệ:** Bổ sung các quyết định Ring ID/Ring Epoch, đồng thuận thay đổi thành viên, Agent P2P và xác minh chứng chỉ tại các mục trước; phối hợp với #061–#066 nhưng không làm thay đổi quyền dịch vụ/Subscription của Agent.

## #068 — 2026-12-25: Mỗi Agent giữ chứng chỉ gốc; bản sao chứng chỉ chỉ tồn tại duy nhất trong Ring hiện tại

- **Hạng mục:** Làm rõ mô hình sở hữu, số lượng và phạm vi lưu bản sao Service Certificate giữa các Agent trong Ring; bổ sung/diễn giải chính xác cho #067.
- **Quyết định người dùng đã làm rõ:**
  - **Agent nào tự giữ chứng chỉ gốc của Agent đó.** Chứng chỉ gốc thuộc hồ sơ của Agent được cấp chứng chỉ; Agent khác không trở thành chủ sở hữu chứng chỉ đó.
  - Bản sao chứng chỉ của một Agent chỉ được tồn tại trong đúng Ring mà Agent đó hiện đang là thành viên. Không phân phối hoặc lưu bản sao chia sẻ ra ngoài Ring này.
  - Trong Ring, mỗi Agent thành viên giữ **đúng một bản sao** chứng chỉ của mỗi Agent thành viên khác để phục vụ xác minh P2P. Agent sở hữu chứng chỉ giữ bản gốc của chính mình; không tạo thêm một bản sao trùng của chứng chỉ đó trong kho bản sao chia sẻ của chính nó.
  - Nếu một Agent không thuộc Ring đó thì không có bản sao chứng chỉ của các Agent trong Ring đó. Không duy trì kho chứng chỉ chia sẻ xuyên Ring hoặc bản sao dùng chung toàn mạng.
  - Chứng chỉ/bản sao phải được định danh rõ theo Ring ID, Agent ID sở hữu chứng chỉ và Certificate Serial Number/Revision; kho lưu trữ phải bảo đảm duy nhất, không tạo nhiều bản sao cùng một chứng chỉ trong cùng một Agent/Ring.
- **Hệ quả khi thay đổi thành viên:**
  - Khi Agent chính thức rời Ring, các Agent còn lại xóa bản sao chứng chỉ của Agent rời khỏi kho chia sẻ Ring cũ; Agent rời xóa các bản sao chứng chỉ của những Agent thuộc Ring cũ đang lưu trên mình.
  - Agent giữ chứng chỉ gốc của chính mình theo quyền sở hữu và chính sách chứng chỉ; rời Ring không tự động xóa hoặc thu hồi chứng chỉ gốc, không tự động làm mất quyền dịch vụ.
  - Khi gia nhập Ring mới, Agent chỉ nhận đúng một bản sao chứng chỉ của từng thành viên hiện tại trong Ring mới; các Agent trong Ring mới chỉ nhận đúng một bản sao chứng chỉ của Agent vừa gia nhập. Không mang theo bản sao từ Ring cũ.
  - Khi tạm offline nhưng chưa chính thức rời Ring, Agent có thể giữ cache/bản sao hiện có; khi kết nối lại phải đối chiếu Ring ID/Ring Epoch và đồng bộ để đạt đúng tập bản sao của thành viên hiện tại.
- **Yêu cầu triển khai:**
  - Dùng kho bản sao có phạm vi Ring, khóa duy nhất logic theo (Ring ID, Agent ID sở hữu chứng chỉ, Certificate Serial Number/Revision) hoặc cơ chế tương đương; cập nhật bản sao theo phiên bản, không append vô hạn.
  - Đồng bộ theo chênh lệch thành viên/chứng chỉ để chỉ tải mới, cập nhật hoặc xóa các bản sao cần thiết; bảo đảm cuối cùng mỗi thành viên có đúng một bản sao của từng chứng chỉ thành viên khác.
  - Không nhân bản chứng chỉ gốc của Agent sang nhiều kho ngoài phạm vi Ring. Cần phân biệt rõ kho gốc riêng của chủ thể với kho replica tạm thời của Ring.
  - Việc xóa và đồng bộ tuân theo bằng chứng thay đổi thành viên đã được Ring đồng thuận và Ring Epoch; không để một Agent đơn phương ép các Agent khác xóa dữ liệu.
- **Lý do:** Xác định ranh giới sở hữu rõ ràng, giới hạn tối đa phạm vi phát tán dữ liệu chứng chỉ, tránh lưu trữ bản sao dư thừa và bảo đảm mọi thành viên Ring có cùng khả năng xác minh chứng chỉ của nhau.
- **Trạng thái:** **Đã thống nhất mô hình sở hữu và quy tắc bản sao; cơ chế kho dữ liệu, đồng bộ chênh lệch và kiểm thử chưa triển khai.**
- **Liên hệ:** Làm rõ và cụ thể hóa #067; phối hợp với Ring ID/Ring Epoch, cơ chế đồng thuận thay đổi thành viên và các quy định Agent P2P trước đó. Nếu có nội dung diễn đạt rộng hơn tại #067, phải hiểu theo quy tắc cụ thể tại #068.

## #069 — 2026-12-25: Mã hóa dữ liệu nhạy cảm lưu trữ cục bộ bằng khóa riêng của Agent

- **Hạng mục:** Bảo vệ dữ liệu quan trọng/nhạy cảm của Pi Node Agent khi lưu trên máy người dùng.
- **Yêu cầu đã thống nhất:**
  - Dữ liệu quan trọng và nhạy cảm do Agent lưu cục bộ phải được mã hóa khi lưu trữ (encryption at rest), nhằm ngăn người dùng hoặc tiến trình không được phép đọc trực tiếp các tệp và dò tìm thông tin nhạy cảm.
  - Việc mã hóa phải gắn với danh tính mật mã của chính Agent; chỉ Agent sở hữu khóa hợp lệ mới có thể giải mã và sử dụng dữ liệu. Không dùng một khóa chung cho mọi Agent.
  - Khóa riêng của Agent không được ghi ra tệp cấu hình, log, cơ sở dữ liệu hoặc gửi lên Cloud/Agent khác dưới dạng rõ. Không lưu khóa riêng cạnh dữ liệu mã hóa theo cách khiến việc lấy cả hai trở nên dễ dàng.
  - Phân loại dữ liệu: dữ liệu công khai/không nhạy cảm có thể lưu theo định dạng phù hợp; dữ liệu nhạy cảm, bí mật vận hành, thông tin xác thực và dữ liệu riêng của Agent phải được mã hóa. Không mặc định mã hóa mọi dữ liệu công khai nếu điều đó làm giảm khả năng chẩn đoán mà không tăng bảo mật.
  - Log, thông báo lỗi, bản sao lưu, tệp tạm, cache, hàng đợi và dữ liệu xuất ra cũng phải tránh làm lộ bí mật ở dạng rõ; không ghi private key, token bí mật, seed hoặc plaintext nhạy cảm vào log.
- **Nguyên tắc thiết kế bảo mật do ChatGPT phụ trách:**
  - Dùng mã hóa xác thực (AEAD) với nonce/IV duy nhất theo yêu cầu thuật toán; kiểm tra tính toàn vẹn trước khi sử dụng plaintext.
  - Không dùng trực tiếp Agent Private Key làm khóa mã hóa dữ liệu. Dùng cơ chế dẫn xuất/tách khóa phù hợp để tạo khóa mã hóa dữ liệu (DEK) và khóa bao bọc (KEK) theo thiết kế mật mã an toàn; khóa dữ liệu được bảo vệ bằng khóa gắn với Agent identity.
  - Vì khóa riêng có thể cần thao tác ký/xác minh chứ không nhất thiết phù hợp để mã hóa trực tiếp, phải dùng quy trình key derivation hoặc key wrapping được thiết kế đúng chuẩn; không tự chế thuật toán.
  - Bảo vệ khóa ở mức hệ điều hành/phần cứng khi khả dụng (ví dụ Windows DPAPI/CNG hoặc TPM-backed key storage), với chính sách fallback an toàn. Khóa giải mã chỉ được mở trong bộ nhớ trong thời gian cần thiết; giảm tối đa bản sao plaintext.
  - Chống thay thế/rollback dữ liệu bằng metadata xác thực, version, context binding và cơ chế kiểm tra phiên bản/trạng thái phù hợp.
  - Quyền truy cập tệp và phân quyền tiến trình vẫn cần được áp dụng; mã hóa không thay thế bảo vệ hệ điều hành, quyền admin, chống malware hoặc bảo mật bộ nhớ.
- **Giới hạn bảo mật cần công khai:** Mã hóa tại chỗ bảo vệ dữ liệu khi tệp bị đọc/chép trái phép hoặc ổ đĩa bị truy cập offline, nhưng không thể bảo đảm bí mật tuyệt đối trước người dùng có quyền quản trị máy, malware chạy với quyền tương đương Agent, debugger/memory dump hoặc khi Agent đang mở khóa và sử dụng dữ liệu. Cần giảm thiểu rủi ro bằng phân quyền tối thiểu, cô lập tiến trình/container, bảo vệ khóa bằng OS/TPM và hạn chế thời gian plaintext tồn tại.
- **Trạng thái:** **Đã thống nhất yêu cầu và nguyên tắc bảo mật; chưa chốt schema dữ liệu, key lifecycle/recovery, threat model chi tiết, triển khai hoặc kiểm thử.**
- **Liên hệ:** Agent Identity/Agent Key Pair, Docker standalone, local storage, logging, backup/cache và quy trình recovery. Không làm thay đổi nguyên tắc private key không được rời khỏi Agent.

## #070 — 2026-12-25: Xác thực danh tính Agent khi gia nhập Ring và chia sẻ dữ liệu an toàn

- **Hạng mục:** Thiết kế giao thức mật mã để các Agent xác minh lẫn nhau khi gia nhập Ring và đọc được dữ liệu được chia sẻ hợp lệ mà không làm lộ bí mật riêng.
- **Mục tiêu đã giao ChatGPT quyết định kỹ thuật:** Các Agent phải xác minh được Agent ID gắn với đúng Agent Public Key, chứng minh bên tham gia đang nắm giữ Agent Private Key tương ứng, kiểm tra trạng thái thành viên/Ring hiện hành và chỉ chấp nhận dữ liệu chia sẻ có nguồn gốc, quyền truy cập và tính toàn vẹn hợp lệ.
- **Xác thực danh tính:**
  - Agent ID là định danh logic; Agent Key Pair là bằng chứng mật mã gắn với định danh đó.
  - Khi tham gia hoặc tái xác thực, Agent cung cấp Agent ID, Agent Public Key và bằng chứng chứng chỉ/ủy quyền cần thiết.
  - Các bên thực hiện challenge-response bằng nonce ngẫu nhiên, có chữ ký từ Agent Private Key; bên xác minh kiểm tra chữ ký bằng Public Key đã được xác thực. Không chấp nhận chỉ vì bên gửi tự khai Agent ID/Public Key.
  - Challenge phải gắn ngữ cảnh giao thức, Ring ID, Ring Epoch và mục đích xác thực; chống replay, giả mạo, tráo phiên và downgrade.
  - Việc gia nhập Ring còn phải qua kiểm tra điều kiện membership và cơ chế đồng thuận phân tán đã thống nhất. Xác thực mật mã chứng minh quyền kiểm soát khóa, không tự nó cấp quyền gia nhập Ring.
  - Danh tính Agent không thay đổi chỉ vì Agent đổi IP, thiết bị mạng hoặc vị trí kết nối. Xử lý clone/khôi phục danh tính theo các nguyên tắc identity/recovery đã thống nhất.
- **Phân loại và chia sẻ dữ liệu:**
  - Phân biệt dữ liệu công khai/được phép chia sẻ trong Ring với dữ liệu riêng tư/bí mật chỉ Agent chủ sở hữu được phép truy cập.
  - Không chia sẻ Agent Private Key, User Private Key, seed, token bí mật, thông tin xác thực hoặc dữ liệu riêng tư chỉ vì Agent đã gia nhập cùng Ring.
  - Dữ liệu được phép chia sẻ phải có schema, chủ sở hữu/nguồn phát hành, phạm vi người nhận, phiên bản, thời hạn hoặc freshness khi phù hợp và chữ ký số để kiểm tra nguồn gốc/tính toàn vẹn.
  - Chứng chỉ công khai dùng để xác minh chữ ký/danh tính không cần che giấu nội dung vốn được thiết kế để công khai; vẫn phải xác minh chữ ký, issuer, scope, validity, serial/revision và trạng thái hiện hành. Kênh truyền và bản lưu cục bộ vẫn được bảo vệ.
  - Dữ liệu chia sẻ có tính nhạy cảm phải mã hóa cho đúng người nhận được phép. Phương án mặc định ưu tiên mã hóa envelope: dữ liệu mã hóa bằng khóa dữ liệu ngẫu nhiên (DEK) với AEAD; DEK được bọc riêng cho từng thành viên nhận bằng cơ chế mã hóa khóa công khai phù hợp; nội dung được ký bởi Agent phát hành. Không gửi hoặc dùng chung Agent Private Key.
  - Agent nhận chỉ giải mã bằng khóa riêng của mình, sau đó kiểm tra chữ ký, quyền truy cập, Ring ID/Epoch, phiên bản và freshness trước khi sử dụng.
- **Quản lý khóa và thay đổi membership:**
  - Tách khóa định danh/chữ ký của Agent khỏi khóa mã hóa dữ liệu; không dùng trực tiếp cùng một khóa cho nhiều mục đích.
  - Mọi khóa nhóm (nếu dùng cho broadcast hoặc tối ưu truyền dữ liệu) phải có phạm vi Ring và epoch, có quy trình cấp, xoay vòng, thu hồi và đồng bộ; không được là khóa toàn mạng dùng chung.
  - Ưu tiên mã hóa theo từng người nhận cho dữ liệu cần kiểm soát quyền đọc; khóa nhóm chỉ được dùng khi mô hình quyền và giới hạn rủi ro được chứng minh phù hợp.
  - Khi Agent gia nhập, chỉ cấp quyền đọc dữ liệu được phép từ thời điểm có hiệu lực; khi Agent rời Ring, cập nhật membership, xoay khóa/phạm vi mã hóa cho dữ liệu mới và chặn cấp phát tiếp theo cho Agent đó.
  - Không tuyên bố có thể thu hồi tri thức hoặc plaintext mà Agent cũ đã đọc/lưu trước khi rời Ring; chỉ có thể kiểm soát dữ liệu mới và các bản sao còn nằm trong phạm vi quản lý giao thức.
- **Bảo vệ truyền tải và lưu trữ:**
  - Kênh P2P dùng xác thực hai chiều và mã hóa truyền tải; lớp bảo vệ kênh không thay thế chữ ký trên dữ liệu cần xác minh độc lập.
  - Bản sao dữ liệu nhạy cảm lưu trên máy từng Agent tiếp tục tuân thủ #069: mã hóa at rest bằng khóa được bảo vệ và gắn với Agent nhận; không lưu plaintext bí mật trong log/cache/tệp tạm.
  - Chống replay, thay thế, rollback, trùng lặp và dữ liệu từ Ring/Epoch cũ; xử lý đồng bộ idempotent.
- **Nguyên tắc mật mã:** Không tự chế thuật toán. Chọn primitive và giao thức đã được kiểm chứng, dùng thư viện triển khai chuẩn; tách key purpose, quản lý nonce đúng quy tắc, xác minh chữ ký và AEAD trước khi tin dữ liệu. Chi tiết thuật toán, định dạng thông điệp, key lifecycle và threat model sẽ được đặc tả trước khi triển khai.
- **Trạng thái:** **Đã thống nhất mục tiêu và kiến trúc bảo mật cấp cao; chưa chốt wire protocol/schema, bộ thuật toán/thư viện cụ thể, key rotation/recovery, triển khai hoặc kiểm thử.**
- **Liên hệ:** #067–#069; Agent ID/Agent Key Pair; Ring ID/Ring Epoch; distributed membership consensus; P2P transport; local encryption at rest.

## #071 — 2026-12-26: Đặc tả hồ sơ danh tính Agent và cơ sở xác thực liên-Agent

- **Hạng mục:** Chuẩn hóa hồ sơ danh tính công khai, chứng chỉ liên kết khóa, xác minh quyền kiểm soát khóa và khả năng tương tác giữa các bản triển khai Agent khác ngôn ngữ/nền tảng.
- **Mục tiêu:** Mọi Agent phải có thể xác minh độc lập Agent ID, khóa công khai, chứng chỉ và quyền thành viên Ring của một Agent khác; không cần tin dữ liệu tự khai, không cần tiết lộ khóa riêng và không phụ thuộc Cloud trong quá trình xác minh P2P.

- **Mô hình danh tính và phân tách khóa:**
  - Mỗi Agent có một Agent ID duy nhất, được tạo bằng nguồn ngẫu nhiên mật mã đủ mạnh; ID không chứa tên người dùng, địa chỉ IP hoặc thông tin cá nhân.
  - Agent Identity Key Pair là cặp khóa định danh chính, dùng để ký và chứng minh quyền kiểm soát danh tính. Bộ khóa đề xuất ban đầu: Ed25519.
  - Không dùng trực tiếp Agent Identity Private Key làm khóa mã hóa/trao đổi khóa. Mỗi Agent có Encryption Subkey Pair riêng, tách mục đích khỏi khóa ký; bộ khóa đề xuất ban đầu: X25519. Khóa phụ được Agent Identity Key ký xác nhận và có key ID, version, thời hạn/chu kỳ luân chuyển.
  - Xoay Encryption Subkey không làm đổi Agent ID hoặc Agent Identity Key. Thay Agent Identity Key là quy trình recovery/rotation danh tính riêng, phải có bằng chứng và chính sách được xác thực; không tự động chấp nhận chỉ vì có khóa mới tự khai.
  - Private Key không được đưa vào hồ sơ công khai, chứng chỉ, bản sao Ring, log, thông điệp P2P hoặc gửi cho Agent khác/Cloud.

- **Hồ sơ danh tính công khai (Agent Identity Profile):**
  - Có schema phiên bản hóa, tối thiểu gồm: protocol/profile version; Agent ID; Identity Public Key và thuật toán/key ID; Encryption Public Key và thuật toán/key ID; thời điểm tạo/cấp và hiệu lực; trạng thái/phiên bản khóa; Identity Certificate; chữ ký ràng buộc Encryption Subkey với Agent Identity; metadata cần thiết để kiểm tra issuer và chính sách.
  - Chứng chỉ danh tính phải ràng buộc Agent ID với Identity Public Key, có issuer, serial duy nhất, thời điểm hiệu lực/hết hạn, policy/version và chữ ký issuer.
  - Trust anchor xác minh chứng chỉ là Master Public Key hoặc khóa Issuer được Master ủy quyền hợp lệ theo kiến trúc quản lý issuer đã thống nhất. Agent xác minh delegation, scope, validity và trạng thái issuer; không tin một chứng chỉ chỉ vì peer tự gửi.
  - Không đưa IP, vị trí mạng, hardware fingerprint hoặc thông tin thiết bị làm thành phần định danh mật mã cố định. Chúng có thể là tín hiệu vận hành/rủi ro riêng, không thay thế Agent ID và khóa.
  - Hồ sơ công khai không đồng nghĩa mọi trường dữ liệu khác của Agent đều công khai; chỉ công bố đúng trường cần cho xác minh.

- **Định dạng và khả năng tương tác:**
  - Ưu tiên biểu diễn dữ liệu nhị phân có schema chặt chẽ, phiên bản hóa và encoding xác định để tránh khác biệt canonicalization giữa ngôn ngữ lập trình; hướng triển khai ban đầu là deterministic CBOR kết hợp COSE_Sign1/COSE key representation theo chuẩn tương ứng.
  - Mọi thông điệp có domain separation/context, protocol version, message type, sender Agent ID, key ID, sequence hoặc nonce, Ring ID/Epoch khi áp dụng, thời điểm/expiry khi phù hợp và chữ ký.
  - Từ chối trường bắt buộc bị thiếu, thuật toán không hỗ trợ, phiên bản downgrade, trường trùng/không hợp lệ, dữ liệu vượt giới hạn kích thước và encoding không chuẩn. Chỉ hỗ trợ thuật toán được cho phép trong crypto policy; có version/algorithm agility nhưng không tự động hạ cấp sang thuật toán yếu.
  - Các hằng số, cách mã hóa, thứ tự xác minh, lỗi và vector kiểm thử phải được đặc tả thống nhất để mọi implementation tạo/đọc cùng kết quả.

- **Xác minh quyền kiểm soát khóa (Proof of Possession):**
  - Bên xác minh tạo nonce ngẫu nhiên mật mã đủ mạnh và thông điệp challenge duy nhất; challenge gắn với hai Agent ID, hai key ID, vai trò hai bên, protocol version, mục đích xác thực, Ring ID/Epoch và transcript của phiên.
  - Bên được xác minh ký transcript/challenge bằng Identity Private Key; bên xác minh kiểm tra chữ ký bằng Identity Public Key đã được chứng chỉ hợp lệ xác nhận.
  - Hai bên xác minh lẫn nhau (mutual authentication), không chỉ một chiều. Nonce đã dùng phải bị đánh dấu/loại bỏ; challenge có thời hạn ngắn và chống replay, reflection, cross-protocol và session mix-up.
  - Proof of Possession chỉ chứng minh bên đang điều khiển khóa riêng tương ứng; không tự cấp membership, quyền đọc dữ liệu hoặc quyền dịch vụ. Các quyền đó phải được kiểm tra riêng.
  - Khi một Agent ID có dấu hiệu được dùng bởi nhiều bản sao, áp dụng cơ chế chống clone/recovery đã thống nhất; không kết luận chỉ từ IP, vị trí hoặc trạng thái online.

- **Chứng nhận tư cách thành viên Ring:**
  - Phân biệt Identity Certificate (chứng nhận Agent ID ↔ Identity Public Key) với Ring Membership Evidence/Certificate (chứng nhận Agent được chấp nhận vào một Ring tại một Ring Epoch).
  - Membership evidence phải nêu Ring ID, Agent ID, epoch có hiệu lực, vai trò/quyền thành viên, sequence hoặc proposal reference, phiên bản chính sách và bằng chứng đồng thuận/chữ ký của tập Agent có thẩm quyền theo giao thức Ring.
  - Không một Agent đơn lẻ được tự cấp hoặc tự thu hồi membership thay cho đồng thuận phân tán. Xác minh chứng chỉ danh tính thành công không đồng nghĩa tự động được gia nhập Ring.
  - Khi Ring Epoch thay đổi, Agent phải kiểm tra membership state mới nhất trước khi coi bản ghi cũ là hiện hành. Offline không tự động đồng nghĩa rời Ring.

- **Thiết lập kênh P2P và bảo vệ dữ liệu chia sẻ:**
  - Tích hợp xác thực Agent với lớp P2P hiện hành; ưu tiên cơ chế xác thực hai chiều và mã hóa truyền tải của libp2p/QUIC/TLS 1.3, đồng thời ràng buộc phiên vận chuyển với Agent ID, chứng chỉ và Ring context ở tầng ứng dụng. Không tự phát minh giao thức transport mới.
  - Dữ liệu chia sẻ phải có owner/source Agent ID, data type/schema version, audience/scope, Ring ID/Epoch nếu chỉ dành cho Ring, object ID/version, freshness/expiry khi phù hợp và chữ ký nguồn phát hành.
  - Dữ liệu nhạy cảm chia sẻ theo từng người nhận dùng envelope encryption: mã hóa nội dung bằng DEK ngẫu nhiên với AEAD; bọc DEK cho từng Encryption Public Key được phép bằng HPKE theo RFC 9180. Bộ suite khởi đầu được xem xét là DHKEM(X25519, HKDF-SHA256) + HKDF-SHA256 + ChaCha20-Poly1305; phải được kiểm tra tương thích thư viện trước khi chốt triển khai.
  - Người nhận mở DEK bằng Encryption Private Key của chính mình, xác minh chữ ký nguồn phát hành, audience, quyền, Ring ID/Epoch, phiên bản và freshness trước khi sử dụng. Không chia sẻ khóa riêng hoặc một khóa giải mã cá nhân dùng chung cho cả Ring.
  - Chứng chỉ danh tính và dữ liệu công khai cần cho xác minh không bị mã hóa thay cho việc kiểm tra chữ ký; dữ liệu riêng/nhạy cảm phải được phân loại và chỉ chia sẻ khi có quyền.

- **Quản lý khóa, thu hồi và an toàn lưu trữ:**
  - Mỗi khóa có key ID, purpose, version, trạng thái, thời gian hiệu lực và quy trình rotation/revocation; khóa cũ không được tiếp tục chấp nhận chỉ vì còn trong cache.
  - Bản sao chứng chỉ vẫn tuân thủ #067–#068: chỉ tồn tại trong Ring hiện hành, mỗi thành viên giữ đúng một bản sao của chứng chỉ từng thành viên khác; không sao chép private key.
  - Dữ liệu nhạy cảm lưu cục bộ tuân thủ #069; private key được bảo vệ bằng cơ chế hệ điều hành/phần cứng phù hợp và không lưu plaintext. Khóa ký, khóa trao đổi khóa và khóa mã hóa dữ liệu phải tách mục đích.
  - Khi Agent rời Ring, cập nhật membership và quyền cấp dữ liệu mới; xoay khóa/phạm vi bảo vệ dữ liệu cho nội dung mới khi cần. Không tuyên bố thu hồi được plaintext mà thành viên cũ đã đọc/lưu hợp lệ trước đó.

- **Nguyên tắc triển khai và kiểm thử bắt buộc:**
  - Chỉ dùng primitive, protocol và thư viện mật mã được kiểm chứng; không tự chế thuật toán hoặc định dạng chữ ký/mã hóa.
  - Trước triển khai phải chốt chính xác RFC/profile, thư viện và phiên bản được hỗ trợ, schema/wire format, giới hạn kích thước, timeout, error codes, rotation/recovery/revocation và threat model.
  - Có test vectors liên ngôn ngữ; kiểm thử chữ ký sai, chứng chỉ giả/hết hạn/thu hồi, key mismatch, replay, nonce trùng, downgrade, sai Ring/Epoch, thành viên bị loại, dữ liệu bị sửa, sai audience, duplicate và rollback.
  - Không tuyên bố tính năng an toàn/hoàn thành trước khi có kiểm thử độc lập và kiểm thử tương tác giữa các implementation.

- **Lý do:** Tạo nền tảng danh tính và xác thực thống nhất để Agent khác nhau về ngôn ngữ/nền tảng vẫn có thể nhận diện, kiểm tra và chia sẻ dữ liệu đúng quyền, trong khi khóa riêng luôn nằm dưới quyền kiểm soát của Agent sở hữu.
- **Trạng thái:** **Đã thống nhất định hướng đặc tả cấp giao thức; schema cuối cùng, RFC/profile cụ thể, thư viện/phiên bản, key lifecycle chi tiết, triển khai và kiểm thử vẫn còn phải hoàn thiện.**
- **Liên hệ:** Cụ thể hóa #070; phối hợp #061–#069, Agent ID/Agent Key Pair, Master/Authorized Issuer, Ring ID/Ring Epoch, distributed membership consensus, libp2p/QUIC/TLS 1.3 và local encryption at rest.

## #072 — 2026-12-26: Cấu trúc chứng chỉ danh tính Agent và chứng chỉ thành viên Ring

- **Hạng mục:** Phân tách chứng nhận danh tính mật mã của Agent khỏi bằng chứng tư cách thành viên trong một Ring; chuẩn hóa cách các Agent kiểm tra chứng chỉ và trạng thái.
- **Mô hình hai loại chứng nhận độc lập:**
  - **Identity Certificate:** chứng minh mối liên kết giữa Agent ID và Identity Public Key. Chứng chỉ do Master hoặc Authorized Issuer hợp lệ cấp theo chuỗi ủy quyền đã thống nhất; có Certificate ID/Serial, Agent ID, Identity Public Key/Key ID, Issuer ID, thời điểm cấp và hiệu lực, policy version và chữ ký issuer.
  - **Ring Membership Certificate/Evidence:** chứng minh Agent đã được chấp nhận làm thành viên của một Ring cụ thể. Tối thiểu có Membership ID, Agent ID, tham chiếu Identity Certificate, Ring ID, Ring Epoch, Membership Revision/sequence, Join Event ID, thời điểm hiệu lực, trạng thái membership, policy version và Consensus Proof.
  - Identity Certificate là danh tính dài hạn, không thay đổi chỉ vì Agent chuyển Ring. Membership Evidence có phạm vi Ring/Epoch và phải cập nhật khi membership thay đổi.
  - Master/Authorized Issuer chịu trách nhiệm chứng nhận danh tính Agent; cơ chế đồng thuận phân tán của Ring chịu trách nhiệm xác nhận tư cách thành viên. Master không thay Ring quyết định membership; một Agent đơn lẻ không được tự cấp membership thay cho đồng thuận.
- **Phân tách mục đích khóa:**
  - Identity Key Pair dùng cho định danh/chữ ký (định hướng Ed25519); không dùng trực tiếp làm khóa mã hóa/trao đổi khóa.
  - Encryption Subkey Pair dùng cho mã hóa/thiết lập khóa (định hướng X25519), có Key ID, version, hiệu lực và trạng thái riêng; Identity Private Key ký xác nhận liên kết Encryption Public Key với Agent ID và Identity Key ID.
  - Xoay Encryption Subkey không làm đổi Agent ID hoặc Identity Certificate. Thay Identity Key phải theo quy trình rotation/recovery riêng có bằng chứng xác thực; không tự động tin khóa mới do Agent tự khai.
  - Không đưa bất kỳ private key nào vào chứng chỉ, hồ sơ công khai, Ring replica, log hoặc thông điệp gửi cho Agent khác/Cloud.
- **Nguyên tắc xác minh:**
  - Kiểm tra chữ ký issuer và chuỗi ủy quyền, Agent ID, Public Key, Key ID, thời hạn, policy và trạng thái thu hồi của Identity Certificate.
  - Thực hiện Proof of Possession bằng challenge-response: nonce ngẫu nhiên mật mã, challenge gắn với hai Agent ID, key ID, mục đích, protocol context và Ring ID/Epoch khi áp dụng; Agent ký bằng Identity Private Key. Chống replay, reflection, cross-protocol và session mix-up.
  - Kiểm tra Ring ID/Epoch, Membership Revision, Join Event và Consensus Proof; xác thực danh tính thành công không tự động cấp quyền gia nhập Ring hoặc quyền đọc dữ liệu.
  - Kiểm tra trạng thái mới nhất trước khi coi chứng chỉ/membership cache là hiện hành. Nếu offline hoặc checkpoint quá cũ, đánh dấu chưa đồng bộ; không khẳng định trạng thái hiện hành và hạn chế thao tác nhạy cảm cần trạng thái mới.
- **Thu hồi và đồng bộ quy mô lớn:**
  - Dùng signed revocation checkpoint/delta để Agent đồng bộ thông tin thu hồi và trạng thái khóa theo đợt hoặc theo chênh lệch, tránh yêu cầu toàn mạng truy vấn Cloud liên tục.
  - Checkpoint phải có issuer, version/sequence, thời điểm phát hành, phạm vi, dữ liệu thu hồi hoặc commitment/hash tương ứng và chữ ký kiểm chứng được.
  - Ring phân phối bằng chứng thay đổi membership theo Ring ID/Epoch; không dùng membership cache của Epoch cũ để xác nhận quyền hiện hành sau khi có Epoch mới.
  - Chứng chỉ hết hạn, bị thu hồi, sai khóa hoặc thiếu bằng chứng hợp lệ phải bị xử lý theo đúng loại trạng thái; không tự động suy diễn Agent mất danh tính khi chỉ có membership hoặc Service Certificate hết hạn.
- **Quy tắc bắt buộc về Service Certificate và tư cách thành viên:**
  - **Service Certificate/chứng chỉ thời gian sử dụng gói dịch vụ hết hạn không làm mất Agent ID, Agent Identity Key hoặc tư cách thành viên P2P/Ring.**
  - Nếu Agent vẫn chứng minh được danh tính hợp lệ và membership hợp lệ theo Ring ID/Epoch cùng bằng chứng đồng thuận, Agent tiếp tục là thành viên mạng: được tham gia P2P, điểm danh, đồng bộ và hỗ trợ các Agent khác theo quy tắc mạng.
  - Hết hạn gói chỉ làm Agent mất quyền cung cấp dịch vụ giám sát/trạng thái Node cho người dùng sở hữu Agent và mất quyền gửi thông báo trực tiếp đến người dùng đó trong phạm vi dịch vụ hết hạn.
  - Khi Agent mất kết nối, các Agent khác vẫn có thể hỗ trợ gửi thông báo offline theo cơ chế ủy quyền đã thống nhất (delegated notification tối đa 48 giờ, chu kỳ 6 giờ, tối đa 8 lần gửi; dừng khi Agent trở lại; Gateway thực thi giới hạn). Việc Agent hết hạn gói không tự nó loại bỏ vai trò thành viên P2P hoặc sự hỗ trợ liên-Agent; quyền thông báo vẫn phải tuân thủ authorization, thời hạn và giới hạn nêu trên.
  - Không dùng trạng thái hết hạn Service Certificate làm lý do loại Agent khỏi Ring, ngừng điểm danh, ngừng đồng bộ hoặc từ chối hỗ trợ P2P. Phải kiểm tra riêng Identity/ Membership status và Service Entitlement status.
- **Lý do:** Tránh nhầm lẫn giữa danh tính, tư cách thành viên mạng và quyền sử dụng dịch vụ trả phí; bảo đảm tính liên tục của P2P ngay cả khi một Agent hết hạn gói hoặc tạm thời mất kết nối, đồng thời giới hạn quyền dịch vụ đúng theo subscription.
- **Trạng thái:** **Đã thống nhất mô hình hai loại chứng nhận và quy tắc tách biệt membership với thời hạn gói dịch vụ; schema cuối cùng, wire format, bộ thuật toán/thư viện cụ thể, checkpoint/revocation protocol, triển khai và kiểm thử chưa hoàn tất.**
- **Liên hệ:** Cụ thể hóa #070–#071; phối hợp #061–#069, quy tắc gia hạn/entitlement, Agent P2P, Ring ID/Ring Epoch, đồng thuận membership và cơ chế offline notifications.



## #073 — 2026-12-26: Phổ cập chức năng tiếp nhận, chuyển tiếp và vòng đời Ring cho toàn mạng

- **Hạng mục:** Loại bỏ sự phụ thuộc vào một Ring chuyển tiếp độc quyền; thống nhất khả năng tiếp nhận Agent mới, cơ chế tách Ring và cơ chế Agent tự rời đi trên toàn bộ mạng.
- **Quyết định đã được người dùng xác nhận:**
  - **Mọi Ring đều có chức năng tiếp nhận và chuyển tiếp:** Ring đang hoạt động có thể hỗ trợ Agent mới khám phá mạng, cung cấp các đầu mối peer/Ring đã xác minh và tiếp nhận yêu cầu gia nhập khi đáp ứng điều kiện. Không còn yêu cầu Agent mới phải tìm duy nhất Ring chuyển tiếp đầu tiên làm cửa vào.
  - **Ring khởi sinh (Origin/Genesis Ring):** Ring đầu tiên vẫn giữ ý nghĩa lịch sử và nguồn gốc của mạng, nhưng không có độc quyền tiếp nhận Agent, không phải điểm nghẽn bắt buộc và không phải Ring duy nhất có vai trò chuyển tiếp.
  - **Khám phá không đồng nghĩa gia nhập:** Agent mới có thể tìm kiếm nhiều Ring phù hợp thông qua lớp khám phá P2P/DHT và liên hệ các thành viên của Ring. Thông tin Ring/capacity phải có nguồn gốc và bằng chứng xác minh được, gắn với Ring ID, Ring Epoch và phiên bản trạng thái; không tin một peer đơn lẻ tự khai rằng Ring còn chỗ. DHT chỉ hỗ trợ tra cứu/định tuyến, không cấp membership.
  - **Admission áp dụng thống nhất:** Agent mới phải xác minh Identity Certificate, chứng minh quyền kiểm soát khóa và thực hiện quy trình xác thực/đồng thuận của chính Ring muốn gia nhập. Lời mời hoặc giới thiệu từ Agent khác chỉ giúp tìm thấy mạng, không phải bảo chứng tư cách thành viên và không cấp quyền biểu quyết.
- **Cơ chế tách Ring áp dụng cho mọi Ring:**
  - Mọi Ring đều tuân thủ cùng cơ chế tách vòng đã thống nhất; không giới hạn cơ chế này ở Ring khởi sinh hoặc một loại Ring chuyển tiếp riêng.
  - Áp dụng bộ thông số hiện hành tại #049: giới hạn tối đa 32 Agent/Ring; ngưỡng kích hoạt tách ở 22 Agent; khi tách, 16 Agent hình thành Ring mới và 6 Agent tiếp tục duy trì Ring hiện tại để tiếp tục chu kỳ mở rộng. Đây là chu kỳ chung cho mọi Ring, không còn ý nghĩa rằng nhóm 6 là một loại Ring chuyển tiếp độc quyền.
  - **Làm rõ giới hạn tiếp nhận khi biểu quyết tách chưa được thông qua:** Khi Ring đạt 22 Agent, quy trình biểu quyết tách được kích hoạt. Trong thời gian biểu quyết hoặc khi quyết định tách chưa được thông qua, Ring vẫn có thể tiếp nhận Agent mới nhưng tổng số thành viên không được vượt quá 32. **32 Agent là giới hạn tối đa tuyệt đối của mỗi Ring**, không phải mục tiêu để tự động tách. Nếu Ring đã đạt 32 mà việc tách chưa được thông qua, Ring phải tạm ngừng nhận thêm thành viên; Agent mới phải tìm Ring khác còn khả năng tiếp nhận. Không được vượt giới hạn bằng cách cho phép gia nhập tạm thời hoặc bỏ qua xác thực. Quy tắc này áp dụng đồng nhất cho mọi Ring. Việc thử lại biểu quyết và lịch xử lý khi Ring đầy cần được đặc tả riêng, không tự suy diễn trong mục này.
  - Giữ nguyên cơ chế đồng thuận đã chốt: khóa danh sách biểu quyết; thời hạn 5 phút; ngưỡng đồng ý 1/3 làm tròn lên; với tập biểu quyết 22 Agent cần ít nhất 8 phiếu đồng ý hợp lệ; chọn 6 Agent có phiếu đồng ý hợp lệ sớm nhất theo quy tắc tại #019–#020 và #049.
  - Mỗi Ring mới có Ring ID/Ring Epoch và Ring Ledger độc lập. Việc tách chỉ có hiệu lực sau khi điều kiện đồng thuận và xác minh cấu trúc mới được đáp ứng; không Agent đơn lẻ nào tự quyết định tách.
- **Cơ chế Agent tự rời Ring áp dụng cho mọi Ring:**
  - Quy trình tự rời khi Ring thiếu thành viên tại #047 áp dụng thống nhất cho mọi Ring, không phụ thuộc Ring khởi sinh hay Ring được tạo ra sau một lần tách.
  - Giữ nguyên các điều kiện đã thống nhất tại #047: cần tối thiểu 3 Agent hoạt động để vận hành bình thường; khi số Agent hoạt động hợp lệ có thể xác minh thấp hơn 3 thì bắt đầu giai đoạn xác minh 10 phút; nếu còn 2 Agent áp dụng quy tắc đồng ý/ký của cả hai và xử lý trường hợp một Agent mất kết nối; nếu chỉ còn 1 Agent thì Agent đó tự quyết định rời Ring.
  - Offline, mất heartbeat hoặc mất kết nối đơn thuần không được xem là bằng chứng Agent đã tự rời Ring. Mỗi Agent chỉ tự quyết định việc rời membership của chính mình; không máy chủ hoặc Agent khác được đơn phương buộc toàn Ring rời đi.
  - Khi tách, rời hoặc gia nhập Ring, tiếp tục tuân thủ #047: Agent chỉ lưu Global Ledger, không lưu Ring Ledger cũ hoặc mới.
- **Hệ quả đối với Agent mới và khả năng mở rộng:**
  - Agent mới không cần chờ một Ring chuyển tiếp độc quyền hoặc chỉ tìm một điểm tiếp nhận duy nhất; có thể khám phá nhiều Ring và chọn Ring có trạng thái tiếp nhận phù hợp.
  - Không Ring nào được xem là trung tâm điều khiển mạng. Chức năng tiếp nhận, định tuyến và mở rộng được phân tán; giới hạn kết nối, rate limit, xác minh danh tính, chống replay và kiểm soát tải phải được áp dụng để tránh một Ring bị dồn toàn bộ yêu cầu.
  - Việc một Ring quảng bá khả năng tiếp nhận không bảo đảm Agent sẽ được chấp nhận; admission vẫn do Ring đó quyết định theo quy trình xác thực và đồng thuận.
- **Phạm vi thay đổi và tương thích nhật ký:**
  - Mục này mở rộng phạm vi áp dụng của cơ chế tách Ring tại #019–#020 và #049 từ Ring chuyển tiếp sang toàn bộ Ring; đồng thời xác nhận rõ cơ chế tự rời tại #047 áp dụng phổ quát.
  - Các mục #015–#020 được giữ làm lịch sử hình thành cơ chế cũ. Khi có khác biệt về phạm vi áp dụng, áp dụng quyết định mới tại #073 cùng bộ thông số hiện hành tại #049; các thông số cũ 100/50/56 không được khôi phục.
  - Ring đầu tiên vẫn là Origin/Genesis Ring theo nguồn gốc, nhưng thuật ngữ “Ring chuyển tiếp” không còn chỉ một Ring độc quyền có quyền tiếp nhận Agent mới. Mọi Ring đều có chức năng tiếp nhận/chuyển tiếp và cùng tuân thủ chu kỳ tách.
- **Lý do:** Phân tán tải tiếp nhận Agent mới, giảm điểm nghẽn và phụ thuộc vào Ring đầu tiên, tăng khả năng tìm được Ring phù hợp, đồng thời giữ nguyên cơ chế xác thực, đồng thuận và an toàn cấu trúc đã thống nhất.
- **Trạng thái:** **Nguyên tắc kiến trúc và phạm vi áp dụng đã được người dùng đồng ý; chưa triển khai hoặc kiểm thử.** Cần đặc tả tiếp cơ chế quảng bá/kiểm chứng trạng thái Ring và capacity, truy vấn DHT, rate limit, admission request, xử lý Ring đầy và kiểm thử tải khi mạng mở rộng.
- **Liên hệ:** Cập nhật phạm vi #019–#020, #047 và #049; phối hợp #015–#018 về lịch sử Ring khởi sinh, #070–#072 về xác thực danh tính/membership và kiến trúc P2P/libp2p/Kademlia DHT.

## #074 — 2026-12-26: Giới hạn kết nối P2P Incoming/Outgoing cho mỗi Agent

- **Hạng mục:** Thiết lập giới hạn số kết nối P2P chủ động và tiếp nhận trên từng Agent để cân bằng tốc độ lan truyền, khả năng liên lạc và mức tiêu thụ tài nguyên khi mạng mở rộng đến hàng triệu Agent.
- **Quyết định đã được người dùng xác nhận:**
  - Mỗi Agent có giới hạn mặc định tối đa **8 Outgoing connections** và **8 Incoming connections**.
  - Tổng số kết nối P2P đã thiết lập tối đa theo cấu hình mặc định là **16 kết nối trên mỗi Agent**.
  - Outgoing được tính theo phía Agent chủ động khởi tạo phiên kết nối; Incoming được tính theo phía Agent tiếp nhận phiên kết nối. Sau khi thiết lập, một phiên kết nối P2P có thể truyền dữ liệu hai chiều; hai thuật ngữ này không giới hạn hướng gửi/nhận dữ liệu.
  - Kết nối qua Relay vẫn phải được tính vào hạn mức kết nối tương ứng, không được dùng Relay để né giới hạn số kết nối.
  - Agent không bắt buộc phải lấp đầy cả 8+8 kết nối mới được hoạt động. Bộ quản lý kết nối có thể duy trì ít hơn khi thiếu Peer phù hợp hoặc khi tài nguyên/chất lượng mạng không đáp ứng.
  - Cơ chế tự điều chỉnh theo CPU, RAM, băng thông và chất lượng mạng chỉ được giảm số kết nối dưới mức trần cấu hình; không được tự ý vượt quá 8 Outgoing hoặc 8 Incoming.
- **Phân bổ kết nối nội Ring/liên Ring đã được người dùng xác nhận:** Trong hạn mức tối đa 8 Outgoing và 8 Incoming của mỗi Agent, cấu hình mục tiêu ban đầu chia đều:
  - Outgoing: tối đa 4 kết nối nội Ring và 4 kết nối liên Ring.
  - Incoming: tối đa 4 kết nối nội Ring và 4 kết nối liên Ring.
  - Tổng mục tiêu: tối đa 8 kết nối nội Ring và 8 kết nối liên Ring trên mỗi Agent; tổng không vượt 16 kết nối trực tiếp theo hạn mức #074.
  - Phân bổ 4+4 là mục tiêu quản lý kết nối, không phải yêu cầu phải luôn có đủ số Peer ở từng nhóm. Nếu thiếu Peer phù hợp hoặc điều kiện mạng/tài nguyên không đáp ứng, Agent có thể duy trì ít hơn; cơ chế điều phối có thể sử dụng vị trí còn trống cho nhóm kia khi cần, nhưng không vượt hạn mức Incoming/Outgoing và phải bảo đảm đa dạng Peer liên Ring.
  - Incoming phải được phân loại theo Ring của Peer khởi tạo và được kiểm soát khi chấp nhận; không thể bảo đảm tỷ lệ chỉ bằng cách điều chỉnh kết nối Outgoing.
- **Nguyên tắc vận hành và an toàn:**
  - Chống kết nối trùng giữa cùng hai Agent; xử lý trường hợp hai bên đồng thời khởi tạo kết nối để chỉ giữ một phiên hợp lệ theo quy tắc định danh/định hướng kết nối.
  - Kiểm tra danh tính và bằng chứng mật mã của Agent trước khi cấp quyền trao đổi dữ liệu được bảo vệ; áp dụng rate limit và giới hạn tài nguyên cho yêu cầu kết nối đang chờ để chống flood.
  - Theo dõi chất lượng Peer, phát hiện kết nối lỗi và tìm Peer thay thế trong hạn mức; phân tán Peer theo nhiều nguồn/đường mạng để giảm nguy cơ phụ thuộc một nhóm hoặc bị Eclipse.
  - Ưu tiên kết nối trực tiếp; dùng NAT traversal và Circuit Relay khi cần. Việc chọn Peer, duy trì kết nối và chuyển tiếp thông tin phải phối hợp với Kademlia DHT, GossipSub và Request–Response; tăng số kết nối không thay thế việc tối ưu thuật toán lan truyền.
  - Không yêu cầu mọi Agent trong cùng Ring kết nối trực tiếp với nhau; không thiết lập full mesh toàn Ring hoặc toàn mạng.
- **Phạm vi và trạng thái:** **Giới hạn mặc định 8 Incoming + 8 Outgoing đã được người dùng chốt về mặt thiết kế.** Đây là cấu hình khởi đầu cần benchmark và mô phỏng tải ở nhiều quy mô, loại phần cứng, băng thông và điều kiện NAT; chưa phải kết quả tối ưu đã được chứng minh, chưa triển khai hoặc kiểm thử. Việc thay đổi hạn mức trong tương lai phải dựa trên số liệu đo và không được làm mất nguyên tắc giới hạn tài nguyên.
- **Liên hệ:** Kiến trúc P2P/libp2p, Kademlia DHT, GossipSub, Request–Response, QUIC/TLS 1.3, AutoNAT, Hole Punching và Circuit Relay; phối hợp #070–#073 về xác thực Agent, membership và mở rộng Ring.


## #075 — 2026-12-26: Agent tự chịu trách nhiệm dữ liệu và không khôi phục danh tính khi mất dữ liệu khóa

- **Hạng mục:** Quyền sở hữu dữ liệu Agent, vòng đời danh tính và xử lý mất dữ liệu cục bộ.
- **Quyết định người dùng đã xác nhận:**
  - Mỗi Agent tự chịu toàn bộ trách nhiệm đối với dữ liệu và danh tính được lưu giữ trong phạm vi Agent của mình.
  - Nếu người dùng làm mất dữ liệu Agent, bao gồm dữ liệu cần thiết để sử dụng Identity Private Key, người dùng tự xóa Agent cũ và cài đặt Agent mới.
  - Cài đặt mới tạo một Agent với danh tính mới (Agent ID và Agent Key Pair mới); không khôi phục hoặc tự nhận lại danh tính cũ chỉ từ thông tin tự khai.
  - Không xây dựng quy trình khôi phục Identity Private Key/danh tính cũ cho trường hợp mất toàn bộ dữ liệu Agent.
- **Lý do:** Giữ trách nhiệm dữ liệu ở chính Agent và tránh một quy trình recovery phức tạp hoặc tạo cơ hội chiếm đoạt danh tính khi không còn bằng chứng sở hữu khóa riêng.
- **Trạng thái:** **Đã thống nhất chính sách nghiệp vụ; chưa triển khai hoặc kiểm thử.**
- **Phạm vi cần tuân thủ khi thiết kế:** Không được diễn giải việc cài lại thành khôi phục danh tính cũ. Các quy tắc mạng hiện hành về membership, offline và tự rời Ring vẫn áp dụng; việc Agent mất kết nối đơn thuần không tự động chứng minh Agent đã rời Ring theo #047. Cơ chế phát tín hiệu rời mạng khi người dùng chủ động xóa Agent chỉ được đặc tả trong phạm vi hành vi đã thống nhất, không tự suy diễn thêm.
- **Liên hệ:** #023, #047, #049–#050, #069–#072; phân biệt Identity Certificate, Agent Identity Key và Ring Membership Evidence.

## #076 — 2026-12-26: Agent tự tạo Agent ID và Agent Key Pair ngay trên máy khi cài đặt lần đầu

- **Hạng mục:** Chốt nơi tạo Agent ID và cặp khóa danh tính; quy trình đăng ký hồ sơ Agent với Cloud.
- **Quyết định người dùng đã xác nhận (phương án A):**
  - Khi cài đặt/khởi tạo lần đầu, chính Agent tự tạo Agent ID độc lập và Agent Key Pair ngay trên máy đang chạy Agent; không chờ Cloud cấp Agent ID.
  - Agent ID là mã định danh logic độc lập, không được suy ra từ Agent Public Key hoặc Agent Private Key. Agent Key Pair là bằng chứng mật mã gắn với danh tính đó.
  - Agent Private Key được tạo và bảo vệ cục bộ; không gửi lên Cloud, không gửi cho Agent khác và không ghi vào log/cấu hình/cơ sở dữ liệu dưới dạng rõ.
  - **Quy tắc truyền dữ liệu khi đăng ký:** Agent chỉ công bố Agent ID và Agent Public Key; để chứng minh đang nắm giữ Private Key, Agent có thể gửi chữ ký của một challenge ngẫu nhiên gắn với phiên đăng ký. Chữ ký này chỉ là bằng chứng mật mã, không chứa và không cho phép suy ra Private Key. Private Key không được đưa vào payload, log, telemetry hoặc bất kỳ kênh truyền nào.
  - Sau khi tạo danh tính, Agent đăng ký với Cloud bằng Agent ID, Agent Public Key và bằng chứng mật mã chứng minh đang nắm giữ Agent Private Key tương ứng (proof of possession/challenge-response). Cloud xác minh rồi tạo/lưu hồ sơ Agent chính thức và liên kết hồ sơ với danh tính đã đăng ký.
  - Cloud là nơi quản lý hồ sơ và trạng thái đăng ký, không phải nơi tạo hoặc nắm giữ Agent Private Key. Token thông báo/định tuyến vẫn chỉ phục vụ liên lạc, không thay thế Agent ID hay bằng chứng sở hữu khóa.
  - Cloud phải bảo đảm Agent ID duy nhất trong hồ sơ đăng ký. Nếu phát hiện va chạm ID khi đăng ký, Agent phải tạo Agent ID khác và thực hiện đăng ký lại; không tự ý đổi ID của một hồ sơ đã đăng ký hợp lệ.
  - Tiếp tục giữ yêu cầu chống sao chép/nhân bản tại #062: việc một bản sao có cùng Agent ID xuất hiện không được mặc nhiên công nhận là một Agent độc lập hợp lệ. Proof of possession chứng minh quyền kiểm soát khóa, nhưng không tự phân biệt được hai bản sao cùng giữ một bộ dữ liệu/khóa. Cơ chế phát hiện xung đột đồng thời và xác định phiên bản hợp lệ cần được đặc tả riêng, không coi UNIQUE Agent ID hoặc fingerprint phần cứng đơn lẻ là giải pháp hoàn chỉnh.
  - Theo #075, nếu mất toàn bộ dữ liệu cần thiết của Agent thì người dùng xóa Agent cũ và cài mới; Agent mới tự tạo Agent ID và Agent Key Pair mới. Không khôi phục danh tính cũ.
- **Lý do:** Agent có thể hình thành danh tính ngay cả khi Cloud tạm thời không sẵn sàng; khóa riêng luôn nằm trong quyền kiểm soát cục bộ của Agent; Cloud vẫn duy trì hồ sơ chính thức để quản lý và cấp chứng chỉ.
- **Trạng thái:** **Đã triển khai bước khởi tạo cục bộ ban đầu:** Agent tự sinh Agent ID ngẫu nhiên độc lập và cặp khóa định danh Ed25519 ở lần chạy đầu; Agent ID được lưu dưới dạng metadata công khai, Private Key được mã hóa và lưu trong SecureStore thuộc Docker. Đã có kiểm thử tự động cho tính ổn định qua restart và từ chối tạo danh tính/khóa thay thế khi metadata bị thiếu/hỏng hoặc private key bị mất đối với Agent ID đã tồn tại. **Chưa triển khai** đăng ký hồ sơ với Cloud, cấp/xác minh Identity Certificate, xử lý xung đột/nhân bản, giao thức proof-of-possession hoặc admission Ring/P2P.
- **Liên hệ:** Cụ thể hóa phần còn mở tại #062; phối hợp #061, #069–#072 và #075. Không thay đổi chính sách membership, Service Certificate hoặc quy tắc Agent tự chịu trách nhiệm dữ liệu.

## #077 — 2026-12-26: Kiến trúc Local-first, P2P-first và giảm tối đa request tới Cloud

- **Hạng mục:** Identity & Security, P2P, đồng bộ dữ liệu và hiệu quả vận hành Cloud.
- **Nguyên tắc người dùng đã xác nhận:**
  - Thiết kế Pi Node Agent theo hướng **Local-first, P2P-first, Cloud-minimal**: Agent tự xử lý tối đa các tác vụ có thể xác minh an toàn tại chỗ; các Agent trao đổi và đồng bộ trực tiếp qua P2P khi phù hợp; Cloud không tham gia vào từng thao tác thông thường của mạng.
  - Agent lưu cache cục bộ đối với dữ liệu công khai đã xác minh như Agent Public Key, chứng chỉ, thông tin Ring/membership và checkpoint/trạng thái liên quan. Không yêu cầu Cloud cung cấp lại dữ liệu không thay đổi trong mỗi lần xác minh.
  - Xác minh chữ ký, proof-of-possession và dữ liệu đã có đủ bằng chứng được thực hiện tại Agent; không gọi Cloud chỉ để lặp lại phép xác minh mật mã.
  - Ưu tiên đồng bộ phần thay đổi (delta), gộp nhiều cập nhật thành batch khi phù hợp; sử dụng P2P cho trao đổi, phân phối và hỗ trợ giữa các Agent thay vì mặc định chuyển tiếp qua Cloud.
  - Cloud chủ yếu phục vụ các tác vụ cần thẩm quyền/dữ liệu quản lý tập trung như đăng ký hồ sơ ban đầu, cấp hoặc gia hạn chứng chỉ, cung cấp bootstrap/cập nhật trạng thái có thẩm quyền và xử lý ngoại lệ không thể xác minh bằng dữ liệu cục bộ.
  - Dữ liệu cache phải gắn với phiên bản, nguồn phát hành và bằng chứng chữ ký/checkpoint phù hợp. Khi có dữ liệu mới, Agent cập nhật phần thay đổi thay vì tải lại toàn bộ.
  - Giảm request không được đánh đổi tính xác thực, an toàn hoặc khả năng phát hiện chứng chỉ bị thu hồi. Agent phải có cách đánh giá độ mới và trạng thái đồng bộ của dữ liệu; dữ liệu quá cũ hoặc không xác minh được không được âm thầm coi là còn hợp lệ.
- **Ranh giới chưa chốt:** Chưa ấn định chu kỳ polling, thời hạn cache, thời gian chấp nhận trạng thái thu hồi cũ, SLA cập nhật hoặc chính sách hoạt động khi Cloud không truy cập được. Các thông số này phải được thiết kế dựa trên mô hình rủi ro và yêu cầu nghiệp vụ liên quan; không tự đặt con số chỉ để giảm request.
- **Lý do:** Giảm tải máy chủ và chi phí vận hành, tăng khả năng mở rộng tới số lượng Agent rất lớn, đồng thời giữ mạng P2P có khả năng tiếp tục hoạt động khi Cloud tạm thời không sẵn sàng.
- **Trạng thái:** **Đã thống nhất nguyên tắc kiến trúc; chưa hoàn tất giao thức cache/version/revocation, chưa triển khai và chưa kiểm thử.**
- **Liên hệ:** #061–#062, #067–#076; phối hợp kiến trúc P2P, Ring, chứng chỉ, revocation và đồng bộ dữ liệu.


## #078 — 2026-12-26: Sao lưu mã hóa có thể phục hồi danh tính Agent (ĐÃ BỊ THAY THẾ)

- **Lịch sử quyết định:** Người dùng từng chấp thuận cho phép tạo bản sao lưu mã hóa thủ công và phục hồi danh tính cũ trên bản cài đặt Agent mới.
- **Trạng thái hiện hành:** **ĐÃ HẾT HIỆU LỰC theo #079.** Không triển khai chức năng sao lưu hoặc khôi phục danh tính Agent.
- **Ghi chú:** Chỉ giữ bản ghi ngắn này để truy vết lịch sử. Không sử dụng các yêu cầu về mật khẩu backup, định dạng backup, phục hồi khóa/danh tính hoặc di trú backup làm yêu cầu hiện hành.

## #079 — 2026-12-26: Gỡ cài đặt Agent phải xóa toàn bộ dữ liệu, không có sao lưu/khôi phục

- **Hạng mục:** Vòng đời cài đặt, lưu trữ cục bộ và danh tính Agent.
- **Quyết định người dùng đã xác nhận:**
  - Khi người dùng thực hiện **gỡ cài đặt Pi Node Agent**, quy trình gỡ cài đặt phải xóa toàn bộ dữ liệu thuộc Agent, bao gồm vùng lưu trữ bền vững, Agent ID, Agent Key Pair/khóa riêng, chứng chỉ, dữ liệu Ring/membership, cache, trạng thái đồng bộ và các dữ liệu riêng khác do Agent tạo.
  - **Không cung cấp chức năng sao lưu hoặc khôi phục dữ liệu/danh tính Agent**, dù là thủ công, tự động hay qua Cloud. Không tạo tệp backup, không có mật khẩu backup và không có quy trình import/restore.
  - Sau khi gỡ cài đặt và cài mới, Agent khởi tạo danh tính hoàn toàn mới bằng Agent ID và Agent Key Pair mới theo #075–#076. Không tự nhận lại danh tính cũ.
  - Cần phân biệt rõ **gỡ cài đặt** với **khởi động lại, cập nhật hoặc nâng cấp**: các thao tác vận hành/cập nhật bình thường không được xóa dữ liệu hoặc làm thay đổi danh tính Agent. Chỉ quy trình gỡ cài đặt có chủ đích mới xóa vùng dữ liệu Agent.
  - Quy trình gỡ cài đặt chỉ được xóa tài nguyên thuộc Pi Node Agent; tuyệt đối không tác động dữ liệu, container, volume hoặc cấu hình của Pi Core Team theo #011.
- **Lý do:** Giữ vòng đời dữ liệu đơn giản, tránh người dùng lạm dụng hoặc phụ thuộc vào cơ chế sao lưu/khôi phục danh tính; khi gỡ bỏ thì xóa sạch dữ liệu Agent.
- **Trạng thái:** **Đã thống nhất chính sách nghiệp vụ; chưa triển khai quy trình gỡ cài đặt, chưa kiểm thử xóa dữ liệu trên Windows/Docker.**
- **Liên hệ:** #011 về cách ly dữ liệu Docker của Pi Core Team; #069 về bảo vệ dữ liệu nhạy cảm khi Agent còn được cài đặt; #075–#076 về mất dữ liệu và tạo danh tính mới. Mục này thay thế toàn bộ yêu cầu sao lưu/khôi phục tại #078.


## #080 — 2026-12-26: Danh tính được công nhận đủ điều kiện tham gia P2P, không phụ thuộc chứng chỉ gói dịch vụ

- **Hạng mục:** Identity & Security, P2P/Ring và phân quyền dịch vụ.
- **Quyết định người dùng đã xác nhận:**
  - Khi máy chủ đã xác minh và công nhận danh tính Agent hợp lệ, Agent có quyền tham gia mạng P2P và tự chọn Ring theo quy tắc gia nhập/đồng thuận chung của mạng.
  - Quyền tham gia P2P/Ring **không phụ thuộc** việc người dùng đã đăng ký gói dịch vụ hay Agent đã được cấp Service Certificate.
  - Agent chưa đăng ký gói, chưa được cấp chứng chỉ gói, hoặc chứng chỉ gói hết hạn vẫn được tham gia P2P, gia nhập/chọn Ring theo quy tắc chung, điểm danh, đồng bộ và hỗ trợ các Agent khác.
  - Service Certificate chỉ kiểm soát quyền cung cấp dịch vụ dành cho người sở hữu gói, ví dụ giám sát và cung cấp trạng thái Pi Node cho người dùng cuối; không phải điều kiện để trở thành thành viên P2P.
  - Khi người dùng đăng ký gói sau này, Agent được cấp chứng chỉ/quyền dịch vụ tương ứng trên danh tính hiện có; không phải tạo danh tính mới hoặc gia nhập lại mạng chỉ vì đăng ký gói.
  - Việc được công nhận danh tính không tự động bỏ qua quy tắc admission, xác minh và đồng thuận Ring. Agent vẫn phải tuân thủ giới hạn và thủ tục gia nhập Ring như mọi Agent khác.
- **Lý do:** Tách tư cách thành viên của mạng phân tán khỏi quyền thương mại/dịch vụ; cho phép Agent đóng góp và hỗ trợ mạng trước khi người dùng đăng ký gói, đồng thời người dùng có thể kích hoạt dịch vụ trả phí sau này.
- **Trạng thái:** **Đã chốt yêu cầu nghiệp vụ; giao thức đăng ký P2P cho Agent chưa có Service Certificate và phân quyền dịch vụ vẫn cần thiết kế, chưa triển khai/kiểm thử.**
- **Liên hệ:** #061–#062 về danh tính và chứng chỉ; #072 về tách Identity Certificate/Ring Membership Evidence/Service Certificate; #073 về admission và quy tắc Ring; #075–#077 về danh tính, quyền tham gia và kiến trúc Local-first/P2P-first.


## #081 — 2026-12-26: Toàn bộ Agent và dữ liệu thuộc Agent chỉ chạy/lưu trong Docker

- **Hạng mục:** Kiến trúc triển khai, lưu trữ, bảo mật và phân định trách nhiệm vận hành.
- **Quyết định người dùng đã xác nhận:**
  - Toàn bộ tiến trình/chương trình của Pi Node Agent và toàn bộ dữ liệu do Agent quản lý phải nằm trong môi trường Docker; không cài đặt, yêu cầu hoặc chạy thêm chương trình, Windows Service, Security Broker hay tiến trình nền riêng trên máy host.
  - Dữ liệu bền vững của Agent, bao gồm Agent ID, các khóa, chứng chỉ, dữ liệu Ring/membership, cache và trạng thái đồng bộ, phải được lưu trong vùng lưu trữ Docker do Agent sở hữu. Restart/update giữ nguyên dữ liệu; gỡ cài đặt theo #079 xóa toàn bộ dữ liệu và tài nguyên lưu trữ thuộc Agent.
  - Không xây dựng chức năng bảo vệ máy tính, hệ điều hành hoặc Docker của người dùng. Người dùng chịu trách nhiệm bảo vệ máy tính, hệ điều hành, tài khoản, Docker và môi trường vật lý của mình.
  - Nếu máy host hoặc Docker bị người khác chiếm quyền, nguy cơ can thiệp vào container hoặc dữ liệu Agent thuộc rủi ro môi trường do người dùng quản lý; Pi Node Agent không cam kết chống lại quản trị viên/mã độc đã chiếm quyền host.
  - Pi Node Agent vẫn phải bảo đảm bảo mật ở cấp ứng dụng và giao thức: giữ Agent Private Key trong phạm vi Agent, không truyền khóa riêng, xác thực danh tính/chữ ký, kiểm soát quyền truy cập và bảo vệ giao tiếp P2P.
- **Quyết định thay thế:** Đề xuất Windows Security Broker/tiến trình bảo vệ khóa chạy ngoài Docker trước đó **không được chấp thuận và không còn là hướng thiết kế**. Không triển khai Broker hoặc IPC giữa container và một tiến trình host.
- **Lý do:** Giữ kiến trúc đơn giản, dễ cài đặt/vận hành, không phát sinh thành phần ngoài Docker và phân định rõ trách nhiệm bảo vệ máy người dùng với trách nhiệm bảo mật ứng dụng của Agent.
- **Trạng thái:** **Ranh giới kiến trúc/trách nhiệm đã thống nhất và đã triển khai, kiểm thử CI thành công:** SecureStore AES-256-GCM, hai Docker volume tách riêng cho dữ liệu/khóa, Agent ID và Ed25519 Identity Key Pair được khởi tạo/lưu cục bộ trong Docker. Bài kiểm thử named-volume đã xác nhận hai volume mount riêng; Agent ID và Public Key fingerprint giữ nguyên qua restart, recreate container và Compose down/up không xóa volume; nếu mất riêng volume khóa, Agent dừng do lỗi xác thực và không tạo danh tính thay thế. CI xác nhận tại [run 51930102163](https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51930102163). **Đã chuẩn bị script PowerShell riêng để người dùng kiểm thử trên Windows/Docker Desktop; chưa chạy được trên máy Windows thực tế nên chưa xác nhận tương thích tại máy người dùng. Chưa có installer/uninstaller chính thức.** Việc bảo vệ dữ liệu ở cấp ứng dụng tiếp tục tuân thủ #069; không xây dựng host-side Broker hoặc cơ chế bảo vệ host.
- **Liên hệ:** #007–#011 về Docker độc lập và cách ly tài nguyên Pi Core Team; #069–#072 về bảo vệ dữ liệu, danh tính và xác thực; #075–#079 về mất dữ liệu, vòng đời và xóa dữ liệu; #076 về Agent tự tạo danh tính; #077 về Local-first/P2P-first/Cloud-minimal.

## #082 — 2026-12-26: Pi Node Agent chỉ đọc thông số/trạng thái Pi Node

- **Hạng mục:** Pi Node Adapter, giám sát Pi Node local và ranh giới quyền truy cập.
- **Quyết định người dùng đã xác nhận:**
  - Pi Node Agent **chỉ được đọc các thông số và trạng thái Pi Node** thông qua phương thức quan sát bên ngoài đã được xác minh và được người dùng cho phép.
  - Agent không điều khiển, quản trị, cấu hình, sửa đổi hoặc can thiệp vào hoạt động của Pi Node.
  - Không gửi lệnh làm thay đổi trạng thái; không khởi động/dừng/restart/update Pi Node; không thay đổi cấu hình, dữ liệu, port, firewall hoặc vòng đời Docker của Pi Core Team.
  - Không đọc/ghi/mount volume, database, tệp cấu hình nội bộ, biến môi trường bí mật, Node Seed, private key hoặc thông tin xác thực của Pi Node. Không dùng `docker exec` hay Docker API để truy cập/quản trị container Pi Core Team.
  - Chỉ thu thập metric có nguồn đọc hợp lệ, quyền tối thiểu và phương thức đã được kiểm chứng. Nếu một thông số không thể lấy theo cách chỉ đọc an toàn/hợp lệ, Agent phải hiển thị không khả dụng/chưa có dữ liệu, không tìm cách vượt giới hạn và không tạo dữ liệu giả.
  - Việc đọc trạng thái không làm thay đổi ranh giới triển khai: toàn bộ chương trình và dữ liệu của Agent vẫn nằm trong Docker riêng; Agent chỉ quản lý tài nguyên do chính Agent tạo theo #081.
- **Lý do:** Giúp người dùng theo dõi Pi Node mà không biến Agent thành công cụ điều khiển hoặc quản trị Pi Node, đồng thời giữ cách ly tuyệt đối với tài nguyên của Pi Core Team.
- **Trạng thái:** **Đã thống nhất phạm vi quyền chỉ đọc; chưa xác minh endpoint/phương thức cụ thể, chưa triển khai Pi Node Adapter và chưa kiểm thử trên Pi Node thực tế.**
- **Liên hệ:** Cụ thể hóa và giới hạn các yêu cầu metric tại #002 và #012; bắt buộc tuân thủ cách ly tài nguyên tại #011, Docker-only/trách nhiệm tại #081 và nguyên tắc tuân thủ tại #004.

## #083 — 2026-12-26: Kết nối giám sát Pi Node qua kênh hẹp chỉ đọc, giữ độc lập Docker

- **Hạng mục:** Kiến trúc triển khai, Pi Node Adapter và ranh giới kết nối local.
- **Quyết định kỹ thuật được giao cho ChatGPT lựa chọn và chốt:**
  - Pi Node Agent tiếp tục chạy hoàn toàn trong container và vùng lưu trữ Docker riêng; không cài tiến trình/service/helper trên host, không chia sẻ container, volume, filesystem hoặc Docker socket với Pi Node.
  - Không tạo kết nối quản trị tới Docker Engine/Pi Node. Không dùng Docker API, `docker exec`, database, volume, tệp cấu hình nội bộ, Node Seed, private key hoặc credentials của Pi Node.
  - Khi và chỉ khi xác minh được một endpoint trạng thái bên ngoài hợp lệ, được người dùng chủ động bật/cung cấp và có thể truy cập mà không thay đổi tài nguyên Pi Core Team, Agent được phép chủ động gửi yêu cầu HTTP(S) chỉ đọc tới endpoint đó. Phạm vi phương thức ứng dụng giới hạn ở GET/HEAD; không hỗ trợ POST/PUT/PATCH/DELETE hay lệnh điều khiển.
  - Đây là **kênh outbound do Agent khởi tạo**, không mở listener/inbound port trên Agent. Phản hồi mạng là cần thiết để nhận kết quả; “chỉ đọc” nói về quyền và hành động ở cấp ứng dụng, không có nghĩa giao thức TCP/HTTP chỉ truyền dữ liệu một chiều.
  - Endpoint phải được cấu hình tường minh; không tự dò quét cổng, không tự khám phá dịch vụ, không tự bật API, không tự sửa port mapping/firewall/network hoặc cấu hình Pi Node. Chỉ cho phép đích đã cấu hình và đã xác minh; từ chối redirect sang đích khác, giới hạn timeout/kích thước phản hồi, xác minh TLS khi dùng HTTPS và không ghi thông tin bí mật vào log.
  - Không mặc định rằng một endpoint bất kỳ của Pi Node là read-only chỉ vì nó dùng HTTP hoặc trả về JSON. Trước khi bật Adapter, phải xác minh tài liệu/API, từng route, quyền truy cập, hành vi phụ và dữ liệu trả về; chỉ allowlist route đọc trạng thái cụ thể.
  - Nếu không tồn tại endpoint đáp ứng các điều kiện trên mà không phải can thiệp Pi Node, tính năng tương ứng phải để “Chưa có dữ liệu/Không khả dụng”; không tìm cách vượt giới hạn và không làm suy giảm tính độc lập để lấy metric.
  - Chi tiết mạng Docker Desktop/Windows và khả năng endpoint hiện hữu truy cập được từ container sẽ được kiểm tra trong giai đoạn Adapter; không giả định `localhost` trong container là host Windows hoặc tự thay đổi cấu hình mạng của người dùng.
- **Lý do:** Giữ Agent độc lập về tiến trình, dữ liệu và quyền quản trị nhưng vẫn có khả năng đọc trạng thái Pi Node qua một giao diện quan sát bên ngoài, hẹp và có kiểm soát khi điều kiện thực tế cho phép.
- **Trạng thái:** **Đã chốt hướng kiến trúc; chưa xác minh endpoint/route cụ thể, chưa triển khai kết nối hoặc Pi Node Adapter, chưa kiểm thử trên Docker Desktop/Windows hay Pi Node thực tế.**
- **Liên hệ:** Cụ thể hóa #082; bắt buộc tuân thủ cách ly tài nguyên tại #011, phạm vi Dashboard/metrics tại #012, Docker-only và trách nhiệm host tại #081, cùng nguyên tắc Local-first/P2P-first/Cloud-minimal tại #077.

## #084 — 2026-12-26: Tạo bộ khung nội bộ Pi Node Adapter và hợp đồng metric

- **Hạng mục:** Pi Node Adapter, mô hình dữ liệu trạng thái và kiểm tra tính hợp lệ.
- **Nội dung triển khai:**
  - Tạo package Go `internal/pinodeadapter` với interface `Adapter` và cấu trúc `Snapshot` có kiểu dữ liệu rõ ràng cho Block local, Block mạng, Sync Lag, RAM, Uptime và trạng thái các cổng dịch vụ.
  - Mỗi metric phân biệt rõ `available` và `unavailable`; dữ liệu khả dụng phải gắn thời điểm quan sát và nguồn đã xác minh. Dữ liệu không khả dụng không được chứa giá trị, phải có mã lý do rõ ràng.
  - Thêm bộ xác thực snapshot: kiểm tra nguồn, trạng thái metric, thời điểm, giá trị, thời lượng âm, giao thức/cổng không hợp lệ và cổng trùng lặp.
  - Tạo `UnavailableAdapter` làm mặc định an toàn trong giai đoạn chưa có nguồn: không thực hiện I/O, không kết nối mạng, không dò host/Pi Node; tất cả metric trả về trạng thái `source_not_configured`.
  - Cập nhật README mô tả hợp đồng và lệnh kiểm thử.
- **Giới hạn cố ý:** Chưa có HTTP client, endpoint/route, cấu hình địa chỉ, port mapping, Docker network bổ sung hoặc tích hợp lấy metric thực tế. Không thay đổi cấu hình Pi Node hay tài nguyên Pi Core Team.
- **Kiểm thử:** Đã bổ sung unit tests cho adapter mặc định, context cancellation, snapshot hợp lệ từ nguồn đã xác minh, metric giả mạo/không nhất quán, thời lượng âm và port trùng. **GitHub Actions CI đã hoàn tất thành công** tại [run #54](https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51935832644): gofmt, `go test -race ./...`, `go vet ./...`, build Go, build Docker image, smoke test dừng container và kiểm thử named-volume/fail-closed đều đạt.
- **Trạng thái:** **Đã tạo bộ khung mã nguồn và unit tests; CI Linux xác nhận thành công tại run #54. Chưa có kết nối Pi Node thực tế.**
- **Liên hệ:** Triển khai bước đầu theo kiến trúc #083; tuân thủ quyền chỉ đọc #082, cách ly Docker #011 và #081.



## #085 — 2026-12-26: Khảo sát Horizon và triển khai bộ đọc trạng thái chỉ đọc (chưa bật trong App)

- **Hạng mục:** Pi Node Adapter, nguồn dữ liệu Horizon và giới hạn kết nối outbound.
- **Căn cứ tài liệu đã khảo sát:**
  - Repository chính thức `PiCoreTeam/pi-node-docker` mô tả Horizon HTTP nội bộ tại cổng container `8000`, ví dụ ánh xạ host `31401:8000`; tài liệu cũng nêu Horizon HTTP được thiết kế để có thể public-facing.
  - Script `node-status` chính thức đọc `http://localhost:8000/` và sử dụng các trường `core_latest_ledger`, `ingest_latest_ledger`, `history_latest_ledger` để hiển thị trạng thái Horizon. Script đầy đủ còn gọi Stellar Core `/info`, `/peers`, Supervisor và đọc log/filesystem; các phương thức đó **không được Agent sử dụng** vì nằm ngoài ranh giới cách ly đã chốt.
  - Stellar Horizon API root response có các trường ledger tương ứng; nguồn API chính thức của Stellar mô tả root endpoint qua Horizon SDK.
- **Phạm vi mã nguồn vừa triển khai:**
  - Tạo `internal/pinodeadapter/horizon.go` với `HorizonAdapter`, chỉ thực hiện đúng một HTTP GET tới root `/` của host gateway Docker Desktop `host.docker.internal` và port được cấu hình tường minh.
  - Chỉ chấp nhận scheme HTTP/HTTPS, host gateway đã định trước, port hợp lệ, root path; từ chối userinfo/credentials, query, fragment, đường dẫn khác và redirect.
  - Timeout 5 giây, giới hạn body 1 MiB, yêu cầu HTTP 200 và `application/json`, kiểm tra JSON/field bắt buộc; không gửi body hoặc lệnh điều khiển.
  - Ánh xạ `core_latest_ledger` thành Local Block; tính chênh lệch tuyệt đối giữa Core và Ingest thành Sync Lag theo đơn vị **ledgers** (không phải thời gian).
  - Network Block, RAM, Uptime và Service Ports tiếp tục là `unavailable / metric_not_supported`; không suy diễn từ dữ liệu Horizon.
  - Không dùng cổng Stellar Core HTTP `11626`, Horizon Admin `6060`, PostgreSQL `5432`, `docker exec`, Docker API, volume, logs, database, host filesystem hoặc Node Seed.
- **Giới hạn vận hành:** Adapter chỉ là package có thể được gọi bởi App; hiện chưa nối vào App lifecycle, chưa có biến môi trường cấu hình endpoint, chưa có lịch lấy mẫu và chưa thực hiện request tới Pi Node thực tế. Không thêm port mapping, không thay đổi Compose Pi Core Team, không tự bật endpoint. Đường dẫn host gateway chỉ khả dụng khi Docker Desktop hỗ trợ `host.docker.internal`; port host chỉ dùng nếu đã được Pi Node công khai/ánh xạ từ trước theo cấu hình người dùng.
- **Kiểm thử:** Bổ sung `horizon_test.go` kiểm tra endpoint allowlist, GET root, parse ledger, sync lag, unsupported metrics, lỗi HTTP/Content-Type/JSON, thiếu field, redirect, response quá lớn và context cancellation. GitHub Actions run [#60](https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51936860937) completed/success: gofmt, `go test -race ./...`, `go vet ./...`, Go build, Docker image build, container lifecycle smoke test và named-volume/fail-closed test đều đạt.
- **Trạng thái:** **Đã có bộ đọc Horizon độc lập ở cấp package và CI Linux xanh. Chưa tích hợp vào App, chưa xác nhận port có sẵn trên máy người dùng, chưa kiểm thử Docker Desktop/Windows hoặc Pi Node thực tế; tuyệt đối chưa bật kết nối trong bản chạy.**
- **Liên hệ:** Triển khai kỹ thuật theo hướng outbound read-only tại #083, tuân thủ quyền chỉ đọc #082, cách ly Docker #011/#081 và hợp đồng metric #084.


### Bổ sung kỹ thuật cho #085 – Không đi qua HTTP proxy môi trường

- HorizonAdapter dùng bản sao cấu hình HTTP transport chuẩn nhưng đặt `Proxy = nil`, bảo đảm yêu cầu tới `host.docker.internal` không bị chuyển qua HTTP(S) proxy do biến môi trường cấu hình. Điều này giữ kết nối trong đường host-gateway dự kiến.
- Bổ sung unit test xác nhận transport không sử dụng proxy môi trường.
- CI đầy đủ cho commit kiểm thử proxy [run #62](https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51937036551) completed/success.


## #086 — 2026-12-26: Tích hợp giám sát Horizon tùy chọn vào App (mặc định tắt)

- **Hạng mục:** Cấu hình và vòng đời thu thập trạng thái Pi Node.
- **Nội dung triển khai:**
  - Thêm hai biến cấu hình `PI_AGENT_HORIZON_ENDPOINT` và `PI_AGENT_HORIZON_POLL_INTERVAL`.
  - Endpoint mặc định rỗng; nếu không được người dùng cấu hình tường minh, App sử dụng chế độ giám sát tắt và không gửi request mạng tới Pi Node.
  - Chu kỳ mặc định 60 giây; từ chối chu kỳ nhỏ hơn 30 giây để tránh polling quá dày. Người dùng có thể đặt chu kỳ dài hơn.
  - Compose chỉ chuyển tiếp hai biến môi trường vào container Agent; không thêm `ports`, host networking, Docker socket, host mount, network attachment hoặc quyền truy cập Pi Core Team.
  - Khi endpoint hợp lệ được cấu hình, App thực hiện GET trạng thái ngay khi khởi chạy monitor, sau đó lặp lại theo chu kỳ; snapshot được ghi structured log. Khi lỗi kết nối/response, Agent ghi warning và thử lại ở chu kỳ tiếp theo; không dò cổng hoặc tự thay đổi cấu hình.
  - Endpoint tiếp tục bị giới hạn bởi allowlist `host.docker.internal`, port tường minh, root path, GET, no-redirect, timeout/response limit và proxy bypass của #085.
- **Giới hạn:** Chưa có port nào được tự mở. Người dùng chỉ có thể bật bằng port Horizon host đã tồn tại từ trước; ví dụ `31401` chỉ là giá trị minh họa theo tài liệu Pi Core Team, không khẳng định port này đang mở trên máy cụ thể. Nếu không có port host hiện hữu, phải để endpoint rỗng và monitoring tắt.
- **Hiển thị:** Hiện snapshot mới được ghi log, chưa có Dashboard/API đọc snapshot và chưa lưu lịch sử metrics.
- **Kiểm thử:** Bổ sung tests cho cấu hình mặc định tắt, parse endpoint/chu kỳ, từ chối chu kỳ quá ngắn, chấp nhận host gateway, từ chối host không được allowlist và chu kỳ quá ngắn. GitHub Actions [run #81](https://github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/actions/runs/51937493300) completed/success: gofmt, `go test -race ./...`, `go vet ./...`, Go build, Docker image build, lifecycle smoke test và named-volume/fail-closed test đều đạt.
- **Trạng thái:** **Đã nối Adapter vào App theo cơ chế opt-in và CI Linux xanh. Endpoint mặc định vẫn tắt; chưa gửi request tới Pi Node thật, chưa xác nhận port host hiện hữu, chưa kiểm thử Docker Desktop/Windows hoặc Pi Node thực tế.**
- **Liên hệ:** Tiếp nối #085; tuân thủ #083 (outbound read-only), #082 (không điều khiển Pi Node), #011/#081 (cách ly Docker/host), #084 (hợp đồng metric).


## #087 — Tương thích lưu trữ mã hóa khi kiểm thử native Windows
- **Phát hiện:** Windows CI cho thấy `os.File.Sync()` trên directory handle trả `Access is denied`; sau khi tách hàm sync theo hệ điều hành, kiểm thử tiếp tục phát hiện Unix permission bits không phản ánh ACL Windows, làm các kiểm tra `Mode().Perm()&0077` từ chối file hợp lệ.
- **Điều chỉnh:** Tách thao tác sync thư mục và kiểm tra/đặt permission thành implementation theo build tag. Unix tiếp tục chmod thư mục/tệp riêng tư và từ chối mode quá rộng; Windows native build dựa vào ACL kế thừa của thư mục cha, không giả vờ rằng Unix permission bits có hiệu lực trên NTFS.
- **Ranh giới:** Đây là tương thích để biên dịch/kiểm thử native Windows, không phải cam kết bảo vệ ACL Windows. Triển khai Agent được hỗ trợ vẫn chạy bên trong Linux Docker và lưu dữ liệu trong các Docker volume riêng; người dùng chịu trách nhiệm bảo mật host/Docker theo #081. Không thêm Windows service, helper, IPC hay host security software.
- **Mã thay đổi:** `securestore` và `identity` có helper permissions theo nền tảng; directory sync Unix/Windows tách riêng. AES-256-GCM, nonce ngẫu nhiên, AAD ràng buộc Agent ID/tên record, fail-closed khi mất khóa và quy tắc không tự tạo lại danh tính không đổi.
- **Kiểm thử xác nhận:** GitHub Actions run #95 (commit `3e875933e7356f727ce759daf499aa6f780ef3a7`) completed/success. Linux: gofmt, `go test -race ./...`, vet, build, Docker image, lifecycle smoke test, named-volume persistence và key-loss fail-closed đều đạt. Windows: `go test ./...`, `go vet ./...` và build `pi-node-agent.exe` đều đạt.
- **Liên hệ:** #069, #075, #078–#081; không thay đổi chính sách dữ liệu hay mô hình triển khai Docker.


### Bổ sung bảo vệ fail-closed cho SecureStore (#069 / #075)
- Khi wrapping key bị mất nhưng data volume vẫn còn encrypted record (`.enc`) hoặc tệp ghi mã hóa dở dang (`.record-*.tmp`), SecureStore từ chối mở và tuyệt đối không tạo wrapping key ngẫu nhiên thay thế.
- Chỉ tạo wrapping key khi vùng dữ liệu chưa có dấu vết record mã hóa, phù hợp quy tắc không phục hồi/không tái tạo danh tính cũ khi mất khóa.
- Đây là hardening của hành vi lưu trữ hiện có, không thêm backup/restore, không đổi định dạng mã hóa, không tác động tới dữ liệu hay volume Pi Node.
- Kiểm thử mới xác nhận cả encrypted record hiện hữu và file ghi dở dang đều khiến thao tác mở thất bại, đồng thời wrapping key không bị tạo lại.


### Kiểm thử xác nhận hardening SecureStore (#069 / #075)
- GitHub Actions run #103 (ID `51942081238`, commit `703e799739e3fb3081811516322450f7ba1dc064`) completed/success.
- Linux: gofmt, race tests (bao gồm hai test mới), vet, build, Docker build, multi-architecture OCI build, ARM64 QEMU runtime, container lifecycle và named-volume/key-loss fail-closed đều đạt.
- Windows: unit tests, vet và build executable đều đạt.
- Bài test mất key volume xác nhận Agent dừng với lỗi rõ ràng khi data volume còn encrypted record, không tạo wrapping key thay thế và không công bố `agent_identity_ready`.


## #089 — 2026-12-26: Lớp đầu xác thực Agent-to-Agent bằng challenge–response
- **Mục tiêu:** Tạo nền tảng kiểm chứng quyền kiểm soát Agent Identity Private Key trước khi xây transport P2P; không để Agent chỉ tự khai Agent ID/Public Key rồi được tin.
- **Cơ chế đã triển khai ở mức package độc lập:**
  - Dùng Ed25519 Identity Key hiện có để ký proof-of-possession; Public Key phải được bên gọi xác thực trước và fingerprint SHA-256 phải khớp Key ID trong challenge.
  - Challenge ràng buộc Protocol Version, Purpose, Challenger/Responder Agent ID, hai Key ID, Ring ID/Epoch (nếu áp dụng), nonce ngẫu nhiên 32 byte và Session ID ngẫu nhiên 32 byte.
  - Hai chiều được thực hiện bằng hai challenge độc lập, mỗi bên vừa challenge vừa xác minh challenge của bên kia; transcript chữ ký có domain separation và encoding length-prefixed xác định.
  - Manager lưu nonce pending trong bộ nhớ, TTL và giới hạn số challenge do caller cấu hình; nonce chỉ bị tiêu thụ sau khi chữ ký hợp lệ, chống replay trong vòng đời Manager.
  - Từ chối sai version, ID/key fingerprint không đúng định dạng, context Ring thiếu/sai, self-challenge, signer không khớp responder và hàng đợi vượt giới hạn.
- **Ranh giới:** Package chưa xác minh Identity Certificate/issuer/revocation; chưa cấp Ring membership; không thay Consensus Proof; chưa tích hợp libp2p/QUIC/TLS; chưa mở kết nối mạng. Session ID là ràng buộc duy nhất ở lát này, chưa phải TLS exporter/transport transcript binding. Transcript hiện tại chỉ là signature preimage nội bộ, **không phải wire format**; deterministic CBOR/COSE profile và schema thông điệp vẫn phải được chốt riêng trước trao đổi liên Agent.
- **Kiểm thử:** mutual authentication hai chiều, replay, chữ ký sai, public key sai, context bị sửa, TTL hết hạn, giới hạn hàng đợi, Ring ID/Epoch không nhất quán, nonce/session binding và SHA-256 Key ID.
- **Trạng thái:** Package và unit tests đã tạo; chờ CI Linux/Windows. Chưa kết luận hoàn thành trước khi CI đạt.


### Kiểm thử CI xác nhận #089
- GitHub Actions run #110 (ID `51942853721`, commit `27df9dcf7792f444fd3b336e6d7c68425237de1c`) completed/success.
- Linux: gofmt, `go test -race ./...`, vet, build, Docker build, multi-architecture OCI build, ARM64 QEMU runtime, lifecycle và volume/fail-closed test đều đạt.
- Windows: unit tests, vet và executable build đều đạt.
- Kết quả xác nhận package challenge-response và các unit tests biên dịch/chạy được trên Linux/Windows CI; chưa phải kiểm thử tương tác giữa các Agent thật hoặc kiểm thử mạng.


### Siết ranh giới trước khi ký challenge (#089)
- Hàm tạo response bắt buộc nhận `ChallengeAuthorizer`; không ký challenge nếu caller chưa xác thực chứng chỉ/key binding của Challenger và chưa kiểm tra policy cho Purpose/Ring context.
- Caller khi phát challenge cũng phải xác thực trước profile/chứng chỉ và key binding của peer; Public Key đưa vào `VerifyResponse` phải lấy từ profile đã xác thực.
- Điều này tránh biến hàm ký thành signature oracle cho Agent ID tự khai. Việc kiểm tra membership/Consensus Proof vẫn là bước độc lập, không do proof-of-possession tự cấp.
- Domain separation dùng byte NUL kết thúc chuỗi domain trong signature preimage.


### Kiểm thử ranh giới tin cậy và domain separation (#089)
- `Respond` bắt buộc có authorizer để kiểm tra danh tính Challenger đã được xác thực và policy ngữ cảnh trước khi ký; thiếu authorizer hoặc Challenger không khớp đều bị từ chối.
- Thêm test kiểm tra signature preimage bắt đầu bằng domain separator kết thúc bằng byte NUL thực, tránh nhầm chuỗi literal `\\x00` với byte phân cách.


### CI sau rà soát trust boundary — #089
- GitHub Actions run #115 (ID `51943201496`, commit `59a6f42ccb078aa245f454667d463853311161b7`) completed/success.
- Linux: gofmt, race tests, vet, build, Docker build, multi-architecture build, ARM64 QEMU runtime, lifecycle và volume/fail-closed tests đều đạt.
- Windows: unit tests, vet và executable build đều đạt.
- Tests mới xác nhận responder bắt buộc có Challenger authorizer, từ chối Challenger không được tin cậy và signature transcript có domain separator kết thúc bằng byte NUL.


## #090 — 2026-12-26: Agent Identity Profile và nền tảng xác minh Identity Certificate
- **Mục tiêu:** Xây lớp xác thực chứng chỉ danh tính Agent trước khi kết nối challenge-response vào transport P2P. Identity Certificate chỉ chứng minh liên kết Agent ID ↔ Identity Public Key; không tự cấp Ring membership, Service entitlement hoặc quyền hành động.
- **Cấu trúc hồ sơ công khai:** schema version; Agent ID; Ed25519 Identity Public Key và SHA-256 Key ID; X25519 Encryption Public Key và SHA-256 Key ID; Profile Revision; chữ ký của Identity Key ràng buộc Encryption Subkey; Identity Certificate do issuer ký.
- **Chứng chỉ:** payload có version, Agent ID, hai public key/key ID, profile revision, serial ngẫu nhiên 128-bit, issuer ID/key ID và thời gian bắt đầu/hết hạn. Ed25519 ký theo COSE_Sign1; payload và profile dùng deterministic CBOR với integer map labels.
- **Ràng buộc khóa:** Agent Identity Private Key phải ký binding xác nhận X25519 Encryption Public Key thuộc hồ sơ của chính Agent. Issuer cũng kiểm tra proof này trước khi cấp certificate; không ký hồ sơ chỉ tự khai public key.
- **Xác minh fail-closed:** từ chối profile sai version/ID/revision, public key/key ID không khớp, X25519 low-order point, COSE sai thuật toán/key ID/header, encoding không deterministic, binding sai, issuer không được tin cậy, certificate chưa có hiệu lực/hết hạn, hoặc revocation state thiếu/không tươi.
- **Ranh giới issuer/revocation:** IssuerResolver là cổng bắt buộc để chỉ chấp nhận Master hoặc Authorized Issuer đã được xác minh delegation đúng scope/time; RevocationChecker là cổng bắt buộc để xác minh checkpoint/delta có chữ ký và freshness. Hai cơ chế phân phối delegation và checkpoint/delta cụ thể vẫn là phần tiếp theo, chưa được giả lập bằng trust fallback trong production. Các static resolver/checker chỉ nằm trong test.
- **Thư viện:** github.com/veraison/go-cose v1.3.0 cho COSE_Sign1/EdDSA; github.com/fxamacker/cbor/v2 v2.5.0 cho deterministic CBOR; checksum được ghi trong go.sum. Không tự xây thuật toán chữ ký hoặc COSE.
- **Kiểm thử:** 13 bài test bao phủ certificate hợp lệ, issuer lạ, thiếu trust/revocation provider, hết hạn/chưa hiệu lực, revoked, sửa issuer signature, thay encryption subkey, thiếu proof-of-possession, low-order X25519 point, deterministic CBOR và malformed/oversized profile.
- **CI:** GitHub Actions run #144 (ID 51948288182, commit e6068d09b3065720a98e3df28f3b8a58f239bb0e) completed/success. Linux: gofmt, race tests, vet, build, Docker build, multi-architecture OCI build, ARM64 QEMU runtime, Docker lifecycle và named-volume/key-loss fail-closed tests đều đạt. Windows: unit tests, vet và executable build đều đạt.
- **Giới hạn còn lại:** package nhận X25519 public key từ caller; việc Agent tự tạo/lưu private subkey X25519 trong SecureStore chưa tích hợp. Master-signed Authorized Issuer delegation, signed revocation checkpoint/delta, Agent identity certificate lifecycle và kết nối agentauth vẫn chưa hoàn tất. Không có P2P transport/network trong thay đổi này.
- **Trạng thái:** nền tảng Profile/Certificate validation đã qua CI Linux/Windows; chưa tuyên bố Identity/Trust subsystem production-ready.


### Bổ sung hoàn tất quản lý X25519 subkey tại Agent (#090)
- Agent tự tạo X25519 Encryption Private Key ở lần khởi tạo đầu tiên, độc lập với Ed25519 Identity Key.
- X25519 private key được lưu thành encrypted record riêng trong SecureStore; public key được suy ra từ private key và cung cấp qua accessor trả về bản sao.
- Khi khởi động lại, Agent tải và xác thực cả hai key. Nếu X25519 record bị mất/hỏng hoặc sai định dạng trong một Agent đã tồn tại, startup fail-closed; tuyệt đối không tự tạo key thay thế dưới cùng Agent ID.
- Agent Identity Profile lấy Encryption Public Key trực tiếp từ đối tượng Identity; API NewProfile không còn nhận public key từ caller, tránh thay thế khóa ngoài ý muốn.
- Kiểm thử bổ sung: X25519 public key ổn định sau restart, accessor trả bản sao, mất X25519 record bị từ chối; cùng toàn bộ test Profile/Certificate.
- **CI:** run #152 (ID 51948787333, commit 7aa35822eb46dc343e46acc925fe4a0183490b6e) completed/success. Linux race tests, vet, build, Docker, multi-architecture OCI, ARM64 QEMU runtime, lifecycle và volume/key-loss fail-closed đều đạt; Windows unit tests, vet và build đều đạt.
- **Giới hạn:** chưa dùng X25519 ECDH để mã hóa dữ liệu thực tế; chưa có HPKE envelope encryption. Việc giữ private subkey trong SecureStore đã có, nhưng encryption protocol sẽ được triển khai riêng theo chuẩn, không tự chế.


### CI xác nhận tích hợp X25519 subkey (#090)
- GitHub Actions run #152 (ID 51948787333, commit 7aa35822eb46dc343e46acc925fe4a0183490b6e) completed/success.
- Linux: gofmt, go test -race, vet, build, Docker build, multi-architecture OCI, ARM64 QEMU runtime, lifecycle và named-volume/key-loss fail-closed đều đạt.
- Windows: unit tests, vet và executable build đều đạt.
- Xác nhận bằng CI rằng Identity tạo/lưu hai cặp khóa đúng cách; restart giữ nguyên X25519 public key; mất X25519 record không được tự tạo lại; Agent Profile lấy public key từ Identity thay vì caller truyền vào.



## 2026-12-26 — Bản ghi #091: Thống nhất lộ trình nâng cấp mật mã hậu lượng tử

- **Hạng mục:** Mật mã nền tảng, danh tính Agent, chứng chỉ, xác thực Agent-to-Agent và bảo mật truyền thông P2P.
- **Nội dung / quyết định đã thống nhất:**
  - Người dùng chấp thuận triển khai lộ trình nâng cấp hậu lượng tử theo phương án hybrid, thực hiện từng giai đoạn và kiểm thử CI trước khi tích hợp sâu.
  - Chữ ký danh tính/chứng chỉ chuyển tiếp theo hướng yêu cầu đồng thời Ed25519 hiện có và ML-DSA-65 (NIST FIPS 204); không xóa hoặc thay Agent ID hiện tại chỉ vì nâng cấp thuật toán. Quy tắc chấp nhận chữ ký cổ điển độc lập phải được quản trị theo phiên bản/chính sách rõ ràng, không tự động fallback.
  - Trao đổi khóa phải sử dụng ML-KEM-768 (NIST FIPS 203) kết hợp X25519 thông qua giao thức hybrid/combiner đã được chuẩn hóa và kiểm duyệt; không tự xây combiner. Ưu tiên TLS hybrid X25519MLKEM768 ở lớp truyền tải khi phù hợp; giao thức mã hóa payload ứng dụng sẽ được thiết kế riêng trước khi triển khai.
  - AES-256-GCM hiện có tiếp tục được dùng cho mã hóa dữ liệu đối xứng/lưu trữ; không thay đổi chỉ để mang nhãn hậu lượng tử. SHA-384/SHA-512 được đánh giá theo từng ngữ cảnh.
  - SLH-DSA (NIST FIPS 205) là phương án chữ ký hash-based độc lập cần đánh giá, chưa mặc định triển khai đồng thời.
  - Khóa riêng vẫn do từng Agent tự sinh và giữ cục bộ trong SecureStore; tuyệt đối không gửi khóa riêng lên Cloud, máy chủ hoặc Agent khác.
  - Giữ nguyên ranh giới Identity Certificate, Ring Membership Evidence và quyền dịch vụ; thay đổi thuật toán không tự cấp membership hoặc quyền.
  - Đã nâng baseline toolchain dự án lên Go 1.27.5 trong go.mod, Dockerfile và GitHub Actions để chuẩn bị dùng crypto/mldsa, crypto/mlkem và TLS hybrid. Đây mới là nâng cấp toolchain, chưa phải triển khai chữ ký/KEM hậu lượng tử.
  - Định dạng COSE cho ML-DSA đã được chuẩn hóa trong RFC 9964; cần đánh giá tương thích thư viện COSE hiện tại và cách triển khai RFC 9964 đúng chuẩn trước khi thay đổi profile chứng chỉ.
- **Lý do:** Bảo vệ danh tính, chữ ký và tính bí mật của dữ liệu trước rủi ro máy tính lượng tử, đồng thời duy trì khả năng chuyển tiếp, kiểm chứng liên Agent và tương thích có kiểm soát.
- **Trạng thái:** **Đã thống nhất lộ trình; Go 1.27.5 đã được CI #154/#155 xác nhận thành công. ML-DSA-65 primitive đã được tạo và CI #159 xác nhận thành công; bước tích hợp khóa ML-DSA vào Identity/SecureStore đang được CI #164 kiểm tra. Chưa triển khai hybrid certificate, ML-KEM hoặc thay đổi wire protocol.**
- **Nguồn tiêu chuẩn cần theo dõi:** NIST FIPS 203/204/205; RFC 9964 (ML-DSA cho COSE/JOSE); tài liệu Go 1.27 và release/security updates.


### Bổ sung primitive chữ ký hậu lượng tử ML-DSA-65 (FIPS 204) — CI đang xác nhận
- Tạo package độc lập `internal/pqsignature`, sử dụng trực tiếp `crypto/mldsa` của Go 1.27; chưa thêm dependency mật mã bên ngoài.
- Hỗ trợ sinh khóa ML-DSA-65, khôi phục từ seed 32 byte, xuất public key, tạo Key ID SHA-256 có domain separation, ký và xác minh chữ ký.
- API không cung cấp accessor private key dạng đầy đủ; chỉ có seed copy để lớp Identity/SecureStore tích hợp ở bước tiếp theo. Seed phải được lưu trong SecureStore, không được đưa vào profile/log/network.
- Transcript phải được caller domain-separate; primitive hiện dùng context rỗng nhất quán ở sign/verify. Không tự định nghĩa COSE algorithm identifier; bước COSE sẽ tuân RFC 9964.
- Unit tests: round-trip sign/verify, khôi phục cùng public key từ seed, chữ ký sai nội dung/bị sửa, key ID ổn định, từ chối độ dài/encoding sai.
- Hai commit tạo source và tests: `77487d2bd706ae72f82374a234a30f0c3e893daf`, `3c2e5add18057b0418db36edc2184209b019b971`. CI #156/#157 ban đầu dừng ở kiểm tra gofmt; sau khi sửa, CI #159 completed/success xác nhận primitive ML-DSA-65.
- Khóa ML-DSA sau đó được tích hợp vào Identity/SecureStore ở #092; chữ ký kép Ed25519 + ML-DSA-65 được tích hợp vào Profile/Certificate ở #093. Agentauth và ML-KEM/TLS vẫn là các bước sau.


### Bổ sung quản lý khóa ký hậu lượng tử trong Agent Identity (#092) — CI đã đạt
- Mở rộng `internal/identity` để mỗi Agent có thêm cặp khóa ML-DSA-65; giữ nguyên Agent ID, Ed25519 identity key và X25519 encryption subkey.
- Seed ML-DSA-65 32 byte được lưu trong encrypted SecureStore record riêng `identity-pq-mldsa65`; không có accessor private key. API chỉ cung cấp public key bản sao, Key ID và hàm ký ML-DSA-65.
- Thêm migration có kiểm soát cho Agent đã tồn tại: nếu chưa có PQ key và chưa có migration marker, Agent tạo khóa PQ mới mà không đổi Agent ID/Ed25519 key. Sau khi marker đã tồn tại, nếu PQ key mất/hỏng thì startup fail-closed, không tự sinh khóa thay thế.
- Bổ sung tests: ký/xác minh ML-DSA-65 qua restart, public key/Key ID ổn định, accessor trả bản sao, migration giữ nguyên danh tính cũ, thiếu khóa sau migration và seed hỏng đều bị từ chối.
- CI #159 (ID `51950196682`, commit `96d5e7aedba0bdedb8967fd23bdf187c3d257443`) completed/success, xác nhận primitive ML-DSA-65.
- CI #160–#163 có lỗi ở các bước định dạng hoặc import test; đã sửa theo log CI. CI #164 (ID `51950592653`, commit `fea00c4a98c217d74aa4380313fbe29afe46a4b9`) completed/success. Linux và Windows đều đạt; Linux bao gồm race tests, vet, build, Docker image, multi-architecture OCI, ARM64 QEMU runtime, lifecycle và named-volume/key-loss fail-closed checks. Windows unit tests, vet và executable build đều đạt.
- **Giới hạn tại thời điểm #092:** certificate và agentauth còn ở bước kế tiếp; các phần đó đã được hoàn tất lần lượt ở #093 và #094. Production issuer delegation, ML-KEM/TLS vẫn chưa triển khai.


### Profile/Identity Certificate chữ ký kép Ed25519 + ML-DSA-65 (#093) — CI đã đạt
- Nâng Profile, Identity Certificate và Subkey Binding lên version 2; validator chỉ chấp nhận version 2 và bắt buộc cả hai chữ ký, không có đường fallback classical-only.
- Agent tự ký Subkey Binding bằng Ed25519 và ML-DSA-65 trên cùng payload deterministic CBOR; cả hai COSE_Sign1 được kiểm tra riêng, protected headers yêu cầu đúng algorithm và Key ID, unprotected headers bị từ chối.
- Issuer phải ký cùng certificate payload bằng Ed25519 và ML-DSA-65. IssuerResolver được thay đổi để chỉ trả về cặp public key tin cậy; thiếu/không khớp PQ key hoặc chữ ký đều fail-closed.
- Dùng COSE algorithm identifier ML-DSA-65 `-49` theo RFC 9964 qua custom go-cose Signer/Verifier interface; không tự định nghĩa algorithm identifier. ML-DSA context rỗng nhất quán ở sign/verify.
- Certificate payload gắn Agent ML-DSA public key và Key ID; hai certificate COSE phải mang cùng payload byte-for-byte. Tăng giới hạn kích thước có kiểm soát để chứa public key/chữ ký hậu lượng tử.
- Tests: xác minh profile/cert hợp lệ; sửa Ed hoặc PQ signature; thiếu PQ subkey binding/cert; issuer trust thiếu PQ key; thay đổi profile về version 1; hai chữ ký certificate ký payload khác nhau; deterministic CBOR round trip.
- Source cuối: `b184d43d028c74ed49facf83865a4a901c9ec92c`; test updates: `8b232fe51da55123c7f7fcc1832b10e9e52b1baf`, `aa850505a9267fadce7efd9186bc570cdf5c2c3e`, `329f7912435907483401ef1a2104a79cac5fc63d`, `de0111c11f172d594c21f998a6db813ec9a724cb`, `da7900196f47dbe5b36556f61da6686ed8c9225a`.
- CI #178 (ID `51951438324`, commit `b184d43d028c74ed49facf83865a4a901c9ec92c`) completed/success: Linux race tests, vet, build, Docker image, multi-architecture OCI, ARM64 QEMU, lifecycle và named-volume/key-loss fail-closed đều đạt; Windows unit tests, vet và executable build đều đạt.
- **Giới hạn tại thời điểm #093:** agentauth challenge-response còn ở bước kế tiếp; đã hoàn tất ở #094. Chưa có production Master-signed Issuer trust/delegation resolver; chưa triển khai ML-KEM-768/X25519 hybrid key establishment/TLS. Không thay đổi P2P/Ring hoặc Pi Node.


### Agent Authentication challenge-response bắt buộc chữ ký kép (#094) — CI đã đạt
- Nâng Agent Authentication Protocol lên version 2; protocol v1/classical-only bị từ chối. Không có fallback.
- Challenge gắn Agent ID, Ed25519 Key ID và ML-DSA-65 Key ID của cả Challenger lẫn Responder; transcript có domain separator v2, purpose, Ring ID/Epoch, Session ID và nonce.
- Response bắt buộc có cả chữ ký Ed25519 và ML-DSA-65 trên cùng transcript. Respond kiểm tra đúng Agent ID/2 key IDs và bắt buộc ChallengeAuthorizer xác minh chứng chỉ/quyền của Challenger.
- VerifyResponse xác minh đúng cả hai public key IDs và hai chữ ký; challenge chỉ bị tiêu thụ sau khi cả hai hợp lệ. Invalid Ed/PQ signature không tiêu thụ nonce.
- Chống replay đồng thời: xác nhận nonce đang pending trước khi thực hiện ML-DSA verify tốn CPU; chạy kiểm tra mật mã ngoài mutex; sau đó khóa lại, kiểm tra pending lần nữa và consume nguyên tử. Hai request song song chỉ có tối đa một request thành công.
- Tests: mutual auth, replay, invalid Ed/PQ signature không consume, wrong Ed/PQ public key, tampered challenge, hết hạn, queue bounded, transcript bind PQ Key IDs, challenger authorization, protocol downgrade v1 và concurrent replay exactly-once.
- CI #190 (ID `51952010944`, commit `d80992e8619e59d03b9a7912285de8dcb56974ea`) completed/success: Linux race tests, vet, build, Docker, multi-architecture OCI, ARM64 QEMU runtime, lifecycle và named-volume/key-loss fail-closed; Windows unit tests, vet và executable build.
- **Giới hạn:** agentauth chỉ xác minh proof-of-possession; caller vẫn phải validate Identity Profile/Certificate và authorization bằng agentcert trước khi tin các public keys. Chưa có production Master-signed Issuer delegation/resolver; chưa triển khai ML-KEM-768/X25519 hybrid key establishment/TLS; chưa có network wire codec. Không thay đổi P2P/Ring hoặc Pi Node.


### TLS 1.3 phân tầng theo mức độ quan trọng của thông điệp (#096) — CI đã đạt
- Mở rộng `internal/securetransport` với hai profile TLS 1.3 tách biệt:
  - `ProfileHybrid`: chỉ cho phép X25519MLKEM768; dùng cho dữ liệu/chức năng quan trọng.
  - `ProfileClassical`: chỉ cho phép X25519; chỉ dành cho heartbeat, status signal và telemetry ít tác động.
- Thêm phân loại message: Identity Certificate, Service Certificate, Ring Consensus, Authorization luôn yêu cầu Hybrid; Heartbeat, Status Signal, Telemetry được phép dùng Classical. Loại thông điệp không biết hoặc mới thêm mặc định Hybrid.
- `ValidateMessageProfile` từ chối đưa message quan trọng/không rõ loại qua kênh Classical. Message class phải được xác định từ loại message sau khi decode theo protocol, không được tin nhãn do bên gửi tự chọn.
- Hai profile có TLS config riêng; không tự downgrade/fallback trong một handshake. Cả hai vẫn yêu cầu TLS 1.3 và xác thực TLS thông thường. Classical profile không có bảo mật hậu lượng tử đối với trao đổi khóa.
- Giữ nguyên `NewStrictTLS13Config` cho Hybrid; thêm `NewClassicalTLS13Config`, `NewTLS13Config`, `NewTLS13ConfigForMessageClass`.
- Tests: classical TLS 1.3 X25519 handshake; classical-only client/server từ chối hybrid-only peer; message critical/unknown bị chặn ở classical; low-impact class được phép; unknown class mặc định hybrid; unknown profile bị từ chối.
- CI #198 (ID `51953234991`, commit `cef1c1780972b4d8bba945561b38942af42031e7`) completed/success: Linux formatting, unit tests, vet, build, Docker, multi-architecture OCI, ARM64 QEMU runtime, lifecycle, named-volume/key-loss fail-closed; Windows unit tests, vet và executable build.
- **Giới hạn:** đây là policy/config foundation; chưa được gắn vào P2P/QUIC/libp2p vì transport và wire codec chưa được xây dựng. Caller tương lai phải phân loại theo message type đã decode và gọi `ValidateMessageProfile` trước khi xử lý. Không thay đổi Agent ID, Ring rules hoặc Pi Node.


## 2026-12-26 — Gốc tin cậy Master và phạm vi bắt buộc xác minh hậu lượng tử (#097)
- **Quyết định đã thống nhất:** Master Key Pair là gốc tin cậy của dự án. Mọi chứng chỉ, bằng chứng hoặc thông điệp có chữ ký trực tiếp của Master, hoặc có chữ ký của Issuer nằm trong chuỗi ủy quyền hợp lệ bắt nguồn từ Master, bắt buộc phải được mọi Agent xác minh bằng chữ ký hậu lượng tử trước khi tin tưởng, cấp quyền hoặc thực hiện nội dung.
- Chữ ký hậu lượng tử áp dụng cho toàn bộ chuỗi: Master ủy quyền Issuer, Issuer phát hành chứng chỉ/bằng chứng, và mọi ủy quyền tiếp theo nếu được cho phép. Agent phải xác minh chuỗi ngược về Master Public Key, phạm vi ủy quyền, loại chứng chỉ, đối tượng/Agent ID, thời hạn và trạng thái thu hồi. Thiếu chữ ký PQ, chữ ký sai, chuỗi không đầy đủ/không hợp lệ hoặc không kiểm tra được thì từ chối; không hạ cấp sang chữ ký cổ điển.
- Các ví dụ thuộc nhóm này gồm chứng chỉ gói dịch vụ, chứng chỉ ủy quyền, chứng chỉ cập nhật/phát hành phần mềm, chứng chỉ danh tính Agent, và các bằng chứng/quyết định khác nếu chúng thực sự được Master hoặc Issuer được Master ủy quyền ký.
- **Phân biệt chữ ký với kênh truyền:** Việc xác minh chữ ký/bằng chứng Master phải luôn dùng hậu lượng tử, bất kể dữ liệu được chuyển qua kênh nào. Giao tiếp thông thường Agent–Agent và Agent–người dùng dùng mật mã cổ điển phù hợp; không bắt buộc dùng PQ key exchange chỉ vì gói tin mang chứng chỉ Master. Kênh truyền vẫn phải có xác thực, mã hóa khi cần, toàn vẹn và chống phát lại.
- Thông tin hoạt động tạm thời của Agent/Ring (ví dụ heartbeat, trạng thái, đồng bộ và trao đổi thành viên thông thường) không bắt buộc dùng mật mã hậu lượng tử; vẫn phải được xác thực và chống giả mạo/phát lại. Chỉ nâng lên yêu cầu PQ khi nội dung cụ thể là bằng chứng/chứng chỉ có chữ ký bắt nguồn từ Master.
- **Điều chỉnh cách hiểu #096:** Không phân loại toàn bộ RingConsensus hoặc Authorization là hậu lượng tử chỉ dựa vào tên loại thông điệp. Phải xác định nguồn thẩm quyền/chữ ký. Quyết định Ring thông thường do các Agent đồng thuận không tự động trở thành bằng chứng Master. Phân biệt rõ PQ signature verification ở tầng đối tượng được ký với TLS key exchange ở tầng truyền tải.
- **Tác động cần rà soát khi triển khai:** Chính sách TLS profile/message class tại #096 và Agent Authentication chữ ký kép tại #094 phải được đối chiếu với nguyên tắc giao tiếp cổ điển này; không tuyên bố đã tích hợp cho tới khi code, tests và CI xác nhận.
- **Trạng thái:** **Đã thống nhất nguyên tắc bảo mật; ghi nhật ký. Chưa hoàn tất rà soát/điều chỉnh mã nguồn và chưa kiểm thử cho quyết định này.**


## 2026-12-26 — Tách xác minh chữ ký Master khỏi bảo vệ kênh truyền (#098)
- Điều chỉnh `internal/securetransport`: loại bỏ quy tắc bắt buộc TLS hybrid chỉ vì message class là Identity/Service Certificate, Authorization hoặc Ring Consensus.
- TLS 1.3/X25519 là profile truyền tải mặc định cho giao tiếp Agent–Agent và Agent–người dùng, kể cả khi gói tin mang chứng chỉ/bằng chứng Master. TLS hybrid X25519MLKEM768 vẫn tồn tại như lựa chọn tường minh nếu sau này có yêu cầu bảo mật bí mật dài hạn riêng được thống nhất.
- Chữ ký của đối tượng không phụ thuộc profile truyền tải: mọi chứng chỉ/bằng chứng bắt nguồn từ Master vẫn phải được xác minh bằng ML-DSA-65 và toàn bộ chuỗi ủy quyền về Master; TLS cổ điển không phải lý do để bỏ qua hoặc hạ cấp bước xác minh này.
- `ValidateMessageProfile` hiện chỉ kiểm tra profile truyền tải hợp lệ, không thay thế xác minh chữ ký đối tượng. Caller vẫn phải xác minh chữ ký/ủy quyền trước khi sử dụng chứng chỉ, quyền hạn hoặc bằng chứng.
- Bổ sung tests cho default classical transport trên mọi message class, kể cả service certificate; profile hybrid vẫn có thể được chọn tường minh.
- **Trạng thái:** Đã cập nhật code và tests. Chờ CI xác nhận; chưa tích hợp P2P/QUIC/libp2p thực tế và chưa có production Master trust resolver.


## 2026-12-26 — Master-rooted Issuer delegation resolver (#099)
- Bổ sung internal/agentcert/masterissuer.go:
  - Master trust anchor bắt buộc có cả Ed25519 và ML-DSA-65 public key; không chấp nhận root chỉ có chữ ký cổ điển.
  - IssueIssuerDelegation tạo văn bản ủy quyền có cùng payload deterministic CBOR, được Master ký kép Ed25519 + ML-DSA-65.
  - Delegation ràng buộc Issuer ID, cặp public key của Issuer, phạm vi, thời hạn, serial và Key ID của cả hai khóa Master.
  - MasterIssuerResolver chỉ trả Issuer keys sau khi xác minh cả hai chữ ký Master, đúng Master trust anchor, đúng Issuer ID/Key IDs, đúng scope identity-certificate, thời hạn và trạng thái thu hồi. Không có fallback nếu thiếu/sai chữ ký PQ.
  - Có interface nguồn cung cấp delegation và bộ kiểm tra thu hồi; trạng thái không rõ/lỗi kiểm tra thu hồi bị từ chối.
  - Bổ sung deterministic CBOR marshal/unmarshal cho delegation để có thể lưu/truyền dưới dạng dữ liệu công khai có chữ ký.
- Bổ sung tests cho xác minh kép thành công, chữ ký PQ bị sửa/thiếu, Master không tin cậy, delegation hết hạn, lỗi trạng thái thu hồi, scope không hỗ trợ, CBOR round-trip và tích hợp Validate chứng chỉ Agent qua chuỗi Master → Issuer → Agent.
- Phạm vi hiện tại: resolver đã hỗ trợ xác minh delegation trực tiếp từ Master cho Issuer phát hành Agent Identity Certificate. Chưa triển khai nguồn delegation production từ Cloud/cache, cơ chế phân phối/luân chuyển Master trust anchor, cũng chưa mở rộng scope sang chứng chỉ gói dịch vụ, cập nhật hoặc các loại chứng chỉ khác.
- Trạng thái: Code và tests đã được đưa lên GitHub; đang chờ CI xác nhận. Chưa tuyên bố production-ready.

- CI #205 phát hiện hai file Go mới chưa đúng gofmt; đã căn chỉnh lại cả masterissuer.go và masterissuer_test.go. CI #206 được kích hoạt sau khi sửa; cần chờ kết quả trên phiên bản mới nhất.

- Rà soát an toàn bổ sung: resolver chỉ chấp nhận chính xác một scope `identity-certificate` (không chấp nhận scope bổ sung rộng hơn) và kiểm tra khoảng thời gian theo Unix seconds hợp lệ trước khi ký/nhận delegation.
- CI #206: Windows unit tests, vet và build thành công; Linux job thất bại ở Verify formatting vì chạy trên commit f2fa trước khi hoàn tất chỉnh định dạng test. Các chỉnh sửa gofmt sau đó đã được commit; chưa có CI run mới được trả về cho commit mới nhất, nên tests Linux vẫn chưa được xác nhận.
