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

## 2026-12-24 — Bản ghi #002: Bảo toàn giám sát Pi Node local khi chạy qua SoloHost

- **Hạng mục:** Pi Node Adapter, thu thập metrics và kết nối giữa Agent với Pi Node.
- **Nội dung thay đổi / yêu cầu đã thống nhất:**
  - Khi chuyển Pi Node Agent sang cài đặt qua SoloHost, vẫn phải giữ khả năng giám sát trực tiếp Pi Node đang chạy trên cùng máy tính.
  - Các chỉ số cần bảo toàn gồm: Block cục bộ, Block mạng, độ trễ đồng bộ (Lag), RAM, Uptime và trạng thái các cổng dịch vụ Pi Node.
  - Dashboard tiếp tục nhận và hiển thị dữ liệu trạng thái cập nhật trực tiếp.
  - Không được âm thầm loại bỏ các chỉ số trên chỉ vì thay đổi cách đóng gói hoặc môi trường container.
- **Ràng buộc kỹ thuật và an toàn:**
  - Không giả định `localhost` bên trong container Agent là máy chủ Pi Node hoặc container Pi Node.
  - Phải khảo sát API/cổng Pi Node thực tế, cơ chế mạng được SoloHost cho phép và cách Pi Desktop cô lập ứng dụng trước khi chọn phương án kết nối.
  - Chỉ sử dụng phương thức kết nối được môi trường SoloHost hỗ trợ; không tìm cách vượt qua cơ chế cô lập, không yêu cầu quyền host networking, privileged mode hoặc quyền truy cập trái phép.
  - Nếu một chỉ số không thể lấy trực tiếp trong giới hạn được phép, phải báo rõ nguyên nhân và đề xuất phương án thay thế được người dùng chấp thuận; không hiển thị dữ liệu giả hoặc coi dữ liệu Horizon là dữ liệu Pi Node local.
- **Lý do:** Bảo toàn giá trị cốt lõi của Agent là giám sát tình trạng Pi Node trên chính máy tính đang vận hành Node, đồng thời tuân thủ yêu cầu bảo mật của SoloHost.
- **Trạng thái:** **Đã thống nhất yêu cầu; chưa thiết kế giải pháp kết nối, chưa triển khai, chưa kiểm thử.**
- **Công việc cần thực hiện:**
  1. Xác minh chính xác các endpoint/cổng local mà Pi Node hiện tại cung cấp và dữ liệu trả về.
  2. Đọc quy định mạng và sandbox hiện hành của SoloHost/Pi Desktop.
  3. Thiết kế Pi Node Adapter tách biệt khỏi P2P Engine để dễ thay đổi phương thức kết nối.
  4. Xác định rõ từng metric lấy từ Pi Node local hay từ Horizon.
  5. Thử nghiệm trên môi trường SoloHost thật và ghi nhận các metric truy cập được/không truy cập được.

---

## 2026-12-24 — Bản ghi #003: Xây dựng lại Pi Node Agent từ đầu

- **Hạng mục:** Định hướng kiến trúc và phát triển toàn bộ Pi Node Agent.
- **Nội dung thay đổi / quyết định đã thống nhất:**
  - Không tiếp tục phát triển bằng cách vá, chỉnh sửa hoặc mở rộng kiến trúc của mã nguồn Agent hiện tại.
  - Xây dựng lại Pi Node Agent từ đầu với kiến trúc mới, lấy yêu cầu sản phẩm và SoloHost Developer Contract làm cơ sở thiết kế ngay từ đầu.
  - Mã nguồn hiện tại chỉ được giữ làm tài liệu tham khảo để tìm hiểu các chức năng, giao thức, dữ liệu và kinh nghiệm đã có; không mặc định kế thừa cấu trúc, cách triển khai hoặc các quyết định kỹ thuật cũ.
  - Các yêu cầu sản phẩm đã được thống nhất trước đó, đặc biệt khả năng giám sát Pi Node local, vẫn là yêu cầu cần xem xét và bảo toàn trong đặc tả mới; cách thực hiện sẽ được thiết kế lại và xác minh tính khả thi trong SoloHost.
  - Tiến trình thực hiện theo từng hạng mục: phân tích yêu cầu và ràng buộc → thống nhất đặc tả/thiết kế → triển khai mới → kiểm thử và xác nhận.
- **Lý do:** Tránh mang theo các giới hạn kiến trúc cũ, thiết kế sản phẩm phù hợp với môi trường SoloHost ngay từ đầu và tạo nền tảng dễ kiểm thử, bảo trì, mở rộng.
- **Trạng thái:** **Đã thống nhất định hướng xây dựng lại; chưa có kiến trúc mới được chốt, chưa triển khai, chưa kiểm thử.**
- **Ghi chú:** Bản ghi #001 và #002 tiếp tục là các định hướng/yêu cầu sản phẩm cần xét đến. Bản ghi này thay đổi cách tiếp cận mã nguồn: không coi code hiện tại là nền tảng để nâng cấp.

## 2026-12-24 — Bản ghi #004: Ưu tiên nguyên tắc và quy định của Pi Network

- **Hạng mục:** Nguyên tắc nền tảng, tuân thủ và quản trị rủi ro của toàn bộ Pi Node Agent.
- **Nội dung / quyết định đã thống nhất:**
  - Đặt nguyên tắc, chính sách, tài liệu dành cho nhà phát triển và các yêu cầu chính thức hiện hành của Pi Network lên hàng đầu trong mọi quyết định sản phẩm và kỹ thuật.
  - Không đánh đổi việc tuân thủ để đổi lấy tính năng, hiệu năng, khả năng truy cập hoặc sự tiện lợi.
  - Không thiết kế cơ chế vượt qua sandbox/cô lập của SoloHost hoặc Pi Desktop; không truy cập trái phép Pi Node, dữ liệu, dịch vụ hay tài nguyên của ứng dụng khác.
  - Không yêu cầu hoặc thu thập passphrase, private key hay thông tin xác thực bí mật của ví người dùng; không giả mạo danh tính, giao dịch, trạng thái Node hoặc dữ liệu giám sát.
  - Chỉ sử dụng API, endpoint, quyền và phương thức tích hợp được tài liệu/chính sách chính thức cho phép. Nếu chưa xác minh được quyền hoặc tính hợp lệ, phải dừng ở bước khảo sát và làm rõ, không tự suy diễn là được phép.
  - Mọi tính năng có rủi ro ảnh hưởng đến Node, mạng, tài sản hoặc dữ liệu người dùng phải được đánh giá rủi ro, giới hạn quyền, có cơ chế an toàn và được người dùng chấp thuận trước khi triển khai.
  - Duy trì hồ sơ nguồn tham chiếu chính thức, ngày kiểm tra và kết quả đánh giá tuân thủ cho các quyết định quan trọng; rà soát lại khi Pi Network hoặc SoloHost cập nhật chính sách/contract.
- **Lý do:** Tránh rủi ro vi phạm chính sách, ảnh hưởng Pi Node/mạng Pi, gây mất an toàn tài sản hoặc dữ liệu và phát sinh vấn đề cho người vận hành về sau.
- **Trạng thái:** **Đã thống nhất nguyên tắc định hướng; chưa thay thế việc rà soát từng yêu cầu theo tài liệu chính thức hiện hành.**
- **Áp dụng:** Bắt buộc đối với phân tích yêu cầu, thiết kế kiến trúc, lựa chọn API/quyền truy cập, triển khai, phát hành và vận hành.

## 2026-12-24 — Bản ghi #005: Loại bỏ tính năng Remote Desktop khỏi Pi Node Agent

- **Hạng mục:** Phạm vi sản phẩm, giao diện và kiến trúc Pi Node Agent.
- **Nội dung thay đổi / quyết định đã thống nhất:**
  - Loại bỏ hoàn toàn tính năng Remote Desktop khỏi phạm vi sản phẩm Pi Node Agent.
  - Không đưa nút Remote Desktop, giao diện điều khiển máy tính từ xa, dịch vụ truyền màn hình/điều khiển từ xa hoặc thành phần WebRTC phục vụ chức năng này vào kiến trúc mới.
  - Không phát triển lại placeholder Remote Desktop đang có trong mã nguồn cũ.
  - Mã nguồn cũ chỉ được tham khảo; việc từng có nút hoặc placeholder Remote Desktop không tạo thành yêu cầu phải kế thừa.
- **Lý do:** Thu hẹp phạm vi Agent, tránh phát sinh quyền truy cập và rủi ro bảo mật không cần thiết; tập trung nguồn lực vào các chức năng cốt lõi và yêu cầu tuân thủ Pi Network/SoloHost.
- **Trạng thái:** **Đã thống nhất loại bỏ khỏi đặc tả và kiến trúc mới; chưa triển khai việc chỉnh sửa mã nguồn cũ, chưa kiểm thử.**
- **Ghi chú:** Quyết định này áp dụng cho tính năng Remote Desktop của Pi Node Agent, không mặc nhiên thay đổi các khả năng truy cập từ xa do Pi Desktop/Pi Network cung cấp độc lập.

## 2026-12-24 — Bản ghi #006: Định hướng người dùng phổ thông tự vận hành Pi Node trên máy tính cá nhân

- **Hạng mục:** Đối tượng người dùng mục tiêu và định hướng sản phẩm.
- **Nội dung thay đổi / quyết định đã thống nhất:**
  - Định hướng Pi Node Agent phục vụ người dùng phổ thông tự cài đặt, tự build/cấu hình và vận hành Pi Node trên máy tính cá nhân của họ.
  - Không định vị Agent là công cụ dành cho các máy chủ/VPS chuyên chạy Pi Node; không lấy nhóm vận hành Pi Node trên VPS làm đối tượng người dùng mục tiêu.
  - Ưu tiên trải nghiệm cài đặt và cấu hình đơn giản, hướng dẫn dễ hiểu, thông báo rõ ràng và khả năng giám sát Pi Node local trên chính máy tính người dùng, trong phạm vi API, quyền truy cập và cơ chế tích hợp được Pi Network/SoloHost chính thức cho phép.
  - Việc hỗ trợ hệ điều hành, cấu hình phần cứng và phương thức cài đặt cụ thể sẽ được xác định sau khi khảo sát yêu cầu Pi Node và giới hạn SoloHost; không mặc định mọi máy tính cá nhân đều tương thích.
- **Lý do:** Tập trung sản phẩm vào cộng đồng người dùng phổ thông tự vận hành Pi Node, giảm độ phức tạp khi sử dụng và tránh mở rộng phạm vi sang mô hình máy chủ/VPS chuyên dụng không phải mục tiêu của dự án.
- **Trạng thái:** **Đã thống nhất định hướng sản phẩm; chưa hoàn tất phân tích chân dung người dùng, yêu cầu hệ thống, thiết kế trải nghiệm hoặc kiểm thử trên thiết bị thực tế.**
- **Ghi chú:** Quyết định này bổ sung định hướng người dùng mục tiêu cho các bản ghi #001–#004. Không làm thay đổi nguyên tắc tuân thủ tại #004 hoặc quyết định loại bỏ Remote Desktop tại #005.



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
    1. **Tổng quan hệ thống:** trạng thái Agent và các chỉ số tổng quan có nguồn dữ liệu hợp lệ.
    2. **Pi Node Monitoring:** các chỉ số Pi Node/Horizon đã xác minh, kèm trạng thái chưa có dữ liệu khi chưa có nguồn hợp lệ.
    3. **P2P Network:** khu vực chính độc lập, có vị trí ngang hàng với Pi Node Monitoring; hiển thị trạng thái mạng, Agent/peer kết nối và hoạt động điểm danh khi các tính năng tương ứng đã được triển khai và xác minh.
    4. **System Information:** thông tin Windows, Docker, CPU, RAM, dung lượng lưu trữ và trạng thái Agent.
  - P2P Network không phải tiện ích phụ hoặc mục con của Pi Node Monitoring; đây là một phần cốt lõi của sản phẩm.
  - Bố cục cụ thể, biểu đồ, cách điều hướng và mức độ chi tiết sẽ được thiết kế ở bước UI riêng; không hiển thị số liệu giả trong bản phác thảo hoặc Dashboard thực tế.
- **Lý do:** Thể hiện đúng hai mục tiêu cốt lõi của sản phẩm: quan sát Pi Node local trong phạm vi cho phép và xây dựng mạng lưới Agent P2P điểm danh có khả năng mở rộng.
- **Trạng thái:** **Đã thống nhất cấu trúc bốn khu vực; chưa thiết kế UI chi tiết, chưa triển khai, chưa kiểm thử.**
- **Liên hệ:** Bổ sung cách trình bày cho phạm vi metrics tại #012; tiếp tục tuân thủ ranh giới dữ liệu và Docker tại #011.

## 2026-12-24 — Bản ghi #014: Lưu trữ lịch sử điểm danh phân tán giữa các Agent và xoay vòng dữ liệu

- **Hạng mục:** P2P Network, xác thực điểm danh, lưu trữ lịch sử và tối ưu dung lượng.
- **Nội dung / yêu cầu người dùng đã nêu:**
  - Lịch sử điểm danh không được ghi và phụ thuộc vào máy chủ trung tâm làm nơi lưu trữ chính. Các Agent trong mạng P2P tự lưu trữ và trao đổi lịch sử điểm danh của nhau theo mô hình phân tán, lấy cảm hứng từ nguyên lý blockchain.
  - Bản ghi điểm danh cần gắn với danh tính Agent và được ký bằng khóa bí mật tương ứng để các Agent khác có thể xác minh tính xác thực; không được giả mạo hoặc tự ý sửa lịch sử của Agent khác.
  - Dữ liệu lịch sử cần có cơ chế liên kết/kiểm chứng tính toàn vẹn và trình tự, để có thể phát hiện bản ghi bị sửa đổi hoặc thiếu hụt.
  - Áp dụng chu kỳ 100 vòng điểm danh: sau khi hoàn thành 100 vòng, hệ thống rút gọn phần dữ liệu chi tiết của 90 vòng cũ, chỉ giữ 10 vòng gần nhất ở dạng chi tiết; tiếp tục áp dụng chu kỳ tương tự cho các vòng tiếp theo nhằm hạn chế tăng dung lượng lưu trữ.
  - Khi rút gọn dữ liệu cũ, cần nghiên cứu cơ chế checkpoint/tóm tắt mật mã để vẫn kiểm chứng được tính liên tục và toàn vẹn của lịch sử đã được rút gọn, thay vì xóa dấu vết kiểm chứng.
- **Lý do:** Bảo đảm lịch sử điểm danh tiếp tục tồn tại và được xác minh trong mạng P2P mà không phụ thuộc máy chủ trung tâm; hạn chế dung lượng lưu trữ tăng không kiểm soát khi số Agent và số vòng điểm danh ngày càng lớn.
- **Trạng thái:** **Đã ghi nhận yêu cầu kiến trúc; chưa chốt mô hình phân phối/lưu bản sao giữa các Agent, cấu trúc bản ghi/checkpoint, quy tắc xác minh và phục hồi; chưa triển khai, chưa kiểm thử.**
- **Các điểm cần thiết kế tiếp:**
  1. Xác định mỗi Agent lưu toàn bộ lịch sử của mạng hay chỉ lưu một phần lịch sử theo cơ chế phân phối dữ liệu.
  2. Định nghĩa chính xác “100 vòng” là chu kỳ điểm danh nào, cách đánh số vòng và xử lý Agent offline/tham gia muộn.
  3. Thiết kế cấu trúc bản ghi có chữ ký, sequence/round, định danh sự kiện và liên kết hash; quy tắc chống phát lại, trùng lặp và rollback.
  4. Thiết kế checkpoint cho 90 vòng được rút gọn, cách các Agent xác minh checkpoint và cách khôi phục/đối chiếu khi các bản sao không đồng nhất.
  5. Xác định chính sách sao chép, số bản sao tối thiểu, lựa chọn Agent lưu trữ và xử lý trường hợp Agent mất dữ liệu hoặc rời mạng.
- **Liên hệ:** Bản ghi này cụ thể hóa yêu cầu P2P Network tại #013. Cần được đối chiếu với đặc tả P2P gốc và các giao thức hiện có trước khi chốt thiết kế; không tự ý thay thế hoặc làm thay đổi giao thức cũ khi chưa đối chiếu.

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
- **Trạng thái:** **Đã thống nhất ngưỡng duy trì tối thiểu 3 Agent hoạt động; cách xử lý khi số Agent hoạt động giảm xuống dưới 3, cũng như cơ chế Agent cũ quay lại, vẫn cần được thống nhất; chưa triển khai, chưa kiểm thử.**
- **Liên hệ:** Bổ sung cho quy tắc tách vòng 56 → 50 + 6 và vòng mới có sức chứa 100 tại #016, #017, #018 và #020. Không thay đổi ngưỡng biểu quyết 1/3 hoặc thời hạn 5 phút tại #020.

## 2026-12-24 — Bản ghi #022: Biểu quyết giải thể vòng khi số Agent hoạt động dưới 3 và quy trình Agent khởi động lại

- **Hạng mục:** P2P Network, xử lý vòng thiếu thành viên, giải thể vòng và phục hồi sau sự cố mất kết nối/nguồn điện.
- **Nội dung / quy tắc người dùng đã thống nhất:**
  - Ngưỡng duy trì hoạt động bình thường của vòng là **ít nhất 3 Agent đang hoạt động**, tiếp nối quy tắc tại #021. Khi số Agent hoạt động giảm xuống **dưới 3**, vòng có quyền kích hoạt quy trình biểu quyết giải thể.
  - **Khi còn 2 Agent hoạt động:** cả hai phải đồng ý giải thể và ký xác nhận. Nếu một Agent mất kết nối trong lúc biểu quyết, Agent còn lại là Agent cuối cùng và có quyền đưa ra quyết định cuối cùng.
  - **Khi chỉ còn 1 Agent hoạt động:** Agent đó có quyền biểu quyết quyết định giải thể; không phải chờ các Agent mất kết nối thức dậy.
  - Khi quyết định giải thể đã đáp ứng điều kiện và có chữ ký hợp lệ theo quy tắc tương ứng, máy chủ có trách nhiệm xác minh và ghi nhận, không có quyền tùy ý phủ quyết quyết định hợp lệ. Máy chủ chỉ được từ chối ghi nhận khi phát hiện lỗi giao thức/xác thực, ví dụ chữ ký không hợp lệ, sai Ring Epoch hoặc yêu cầu trùng lặp/đã xử lý.
  - Quyết định giải thể phải gắn với định danh vòng, Ring Epoch và thông tin phiên/yêu cầu; chữ ký được tạo bằng khóa riêng của Agent.
  - Nếu Agent đã ký quyết định nhưng chưa kịp gửi lên máy chủ trước khi mất kết nối hoặc sụp nguồn, quyết định/chữ ký phải được lưu bền vững trên thiết bị. Khi khởi động lại, Agent có thể gửi lại để máy chủ xác minh và ghi nhận; không làm mất quyết định chỉ vì gián đoạn kết nối.
  - **Trình tự bắt buộc khi Agent thức dậy/khởi động lại:**
    1. Trước tiên kiểm tra với máy chủ xem vòng của mình đã có quyết định giải thể được ghi nhận hay chưa; đồng thời đối chiếu Ring ID và Ring Epoch để không tự khôi phục một cấu trúc đã hết hiệu lực.
    2. Nếu thiết bị có quyết định giải thể đã ký đang chờ gửi/ghi nhận, khôi phục và gửi lại để xác minh theo giao thức.
    3. Nếu vòng chưa được ghi nhận giải thể, Agent kiểm tra lại danh sách thành viên và đếm số Agent đang hoạt động.
    4. Nếu số Agent hoạt động vẫn dưới 3, Agent có quyền tham gia/kích hoạt biểu quyết giải thể theo quy tắc nêu trên; nếu từ 3 trở lên thì không khởi tạo biểu quyết giải thể chỉ dựa trên trạng thái thiếu thành viên trước khi sụp.
    5. Chỉ chuyển về vòng chuyển tiếp sau khi quyết định giải thể hợp lệ đã được xác minh và ghi nhận; Agent không tự ý chuyển vòng hoặc tự khôi phục cấu trúc cũ chỉ dựa trên dữ liệu cục bộ.
  - Nếu nhiều Agent thức dậy cùng lúc, từng Agent đều phải tuân thủ trình tự kiểm tra trạng thái giải thể trước, sau đó mới đếm lại số thành viên hoạt động và xác định có đủ điều kiện biểu quyết hay không. Việc thức dậy đồng thời không được tự tạo ra hai cấu trúc vòng có hiệu lực.
- **Lý do:** Tránh vòng bị treo vô thời hạn khi chỉ còn một hoặc hai Agent; cho phép thành viên còn hoạt động xử lý tình trạng thiếu thành viên, đồng thời ngăn Agent khởi động lại sử dụng nhầm cấu trúc vòng cũ hoặc tạo ra trạng thái split-brain.
- **Trạng thái:** **Đã thống nhất các nguyên tắc nghiệp vụ nêu trên; giao thức xác định số Agent hoạt động, thời điểm chốt biểu quyết, xử lý đồng thời, chứng chỉ/quyết định giải thể, cơ chế máy chủ xác minh và chống split-brain vẫn cần được đặc tả kỹ thuật; chưa triển khai, chưa kiểm thử.**
- **Các điểm cần đặc tả tiếp:**
  1. Cách xác định một Agent thực sự đang hoạt động và cách các Agent xác minh cùng một tập hợp thành viên tại thời điểm biểu quyết.
  2. Cách xử lý trường hợp Agent cuối cùng quyết định giải thể nhưng mạng bị phân vùng hoặc máy chủ tạm thời không truy cập được.
  3. Định dạng quyết định/chứng chỉ giải thể, chữ ký, Ring Epoch, mã phiên, chống phát lại và lưu trữ bền vững trên thiết bị.
  4. Cách xử lý nhất quán khi quyết định đã được hai Agent ký trước khi sụp nhưng nhiều Agent thức dậy đồng thời; phải tuân thủ trình tự kiểm tra trạng thái giải thể trước, rồi đếm lại thành viên hoạt động, không tự suy diễn kết quả ngoài giao thức.
  5. Cơ chế máy chủ xác minh và phát hành xác nhận ghi nhận mà không trở thành chủ thể có quyền tùy ý quyết định thay mạng P2P.
- **Liên hệ:** Bổ sung và cụ thể hóa phần xử lý dưới ngưỡng 3 Agent còn để mở tại #021; tiếp tục áp dụng nguyên tắc đồng thuận phân tán, chữ ký Agent và Ring Epoch tại #019–#020. Không thay đổi quy tắc tách vòng 56 → 50 + 6 hoặc ngưỡng biểu quyết tách vòng 1/3 tại #020; đây là quy trình riêng cho biểu quyết giải thể vòng khi số Agent hoạt động dưới 3.

## 2026-12-24 — Bản ghi #023: Agent giữ danh tính khi quay về vòng chuyển tiếp sau giải thể

- **Hạng mục:** P2P Network, tái gia nhập vòng chuyển tiếp sau khi vòng cũ được giải thể.
- **Nội dung / quy tắc người dùng đã thống nhất:**
  - Khi vòng cũ được giải thể hợp lệ và Agent chuyển về vòng chuyển tiếp, Agent **giữ nguyên danh tính và cặp khóa riêng/công khai** của mình; không tạo danh tính Agent mới chỉ vì thay đổi vòng.
  - Agent được cấp **vị trí thành viên mới** trong vòng chuyển tiếp theo **thứ tự gia nhập/yêu cầu tái gia nhập được giao thức xác minh**.
  - Vị trí thành viên trong vòng cũ không được mặc nhiên giữ nguyên hoặc dùng lại làm vị trí trong vòng chuyển tiếp.
- **Lý do:** Bảo toàn danh tính lâu dài của Agent trong mạng P2P, đồng thời bảo đảm việc sắp xếp thành viên của vòng chuyển tiếp phản ánh đúng thứ tự gia nhập sau khi giải thể.
- **Trạng thái:** **Đã thống nhất quy tắc nghiệp vụ; cách ghi nhận thứ tự yêu cầu tái gia nhập một cách có thể xác minh và cách cấp vị trí trong vòng chuyển tiếp cần được đặc tả kỹ thuật; chưa triển khai, chưa kiểm thử.**
- **Liên hệ:** Bổ sung cho quy trình giải thể và khởi động lại tại #022. Không thay đổi danh tính Agent, chữ ký bằng khóa riêng hoặc nguyên tắc Ring Epoch tại #019–#022.

## 2026-12-24 — Bản ghi #024: Vòng đã giải thể mất hiệu lực vĩnh viễn

- **Hạng mục:** P2P Network, hiệu lực vòng và xử lý Agent cũ quay lại sau giải thể.
- **Nội dung / quy tắc người dùng đã thống nhất:**
  - Khi một vòng được giải thể hợp lệ, vòng đó **mất hiệu lực**.
  - Vòng đã mất hiệu lực không được khôi phục hoặc tái hoạt động, kể cả khi các Agent thành viên cũ cùng khởi động lại hoặc kết nối trở lại.
  - Agent cũ muốn tiếp tục tham gia mạng phải gia nhập lại vòng chuyển tiếp theo quy trình tái gia nhập đã thống nhất tại #023: giữ nguyên danh tính/cặp khóa, nhưng nhận vị trí thành viên mới theo thứ tự yêu cầu được giao thức xác minh.
  - Không được dùng dữ liệu thành viên, vị trí hoặc trạng thái cũ để tự phục hồi vòng đã giải thể.
- **Lý do:** Bảo đảm quyết định giải thể có hiệu lực dứt khoát, tránh tái xuất hiện cấu trúc vòng cũ và ngăn trạng thái split-brain khi các Agent cũ thức dậy ở những thời điểm khác nhau.
- **Trạng thái:** **Đã thống nhất quy tắc nghiệp vụ; cơ chế kỹ thuật đánh dấu vòng hết hiệu lực, lan truyền/xác minh quyết định giải thể và từ chối mọi thông điệp phục hồi thuộc Ring ID/Ring Epoch cũ cần được đặc tả; chưa triển khai, chưa kiểm thử.**
- **Liên hệ:** Cụ thể hóa quy trình sau giải thể tại #022 và quy tắc tái gia nhập tại #023.


## 2026-12-24 — Bản ghi #025: Lịch sử điểm danh không bị xóa khi vòng giải thể

- **Hạng mục:** P2P Network, bảo toàn và lưu trữ lịch sử điểm danh phân tán.
- **Nội dung / quy tắc người dùng đã làm rõ và thống nhất:**
  - Việc một vòng bị giải thể **không phải là lý do để xóa lịch sử điểm danh** của vòng đó. Lịch sử đã ghi nhận vẫn được giữ lại sau khi cấu trúc vòng mất hiệu lực.
  - Lịch sử điểm danh vẫn tuân theo chính sách lưu trữ theo chu kỳ đã thống nhất tại **#014**: sau mỗi 100 vòng điểm danh, xóa 90 vòng điểm danh cũ nhất và giữ lại 10 vòng gần nhất ở dạng chi tiết.
  - Vì vậy, lịch sử của vòng đã giải thể chỉ được loại bỏ khi đến lượt theo chính sách lưu trữ 100 vòng; không xóa ngay tại thời điểm giải thể và không được giữ vĩnh viễn trái với quy tắc dọn lịch sử đã thống nhất.
  - Việc giải thể vòng và việc dọn lịch sử điểm danh là hai sự kiện độc lập: giải thể làm mất hiệu lực cấu trúc vòng, còn dọn lịch sử chỉ diễn ra theo chu kỳ lưu trữ.
- **Lý do:** Bảo toàn dấu vết điểm danh để có thể đối chiếu hoạt động trong quá khứ, đồng thời kiểm soát dung lượng lưu trữ theo chính sách đã thống nhất.
- **Trạng thái:** **Đã thống nhất quy tắc nghiệp vụ; cơ chế đồng bộ/xóa lịch sử trên các Agent, bảo đảm các bản sao phân tán cùng áp dụng một mốc chu kỳ và tránh xóa nhầm dữ liệu vẫn cần được đặc tả; chưa triển khai, chưa kiểm thử.**
- **Liên hệ:** Làm rõ cách áp dụng chính sách lưu trữ lịch sử tại #014 trong trường hợp vòng giải thể tại #022–#024. Không thay đổi quy tắc vòng đã giải thể mất hiệu lực vĩnh viễn tại #024.


## 2026-12-24 — Bản ghi #026: Dùng số thứ tự vòng điểm danh toàn mạng làm mốc lưu trữ

- **Hạng mục:** P2P Network, đánh số vòng điểm danh và đồng bộ chính sách lưu trữ lịch sử phân tán.
- **Nội dung / quy tắc người dùng đã thống nhất:**
  - Dùng **số thứ tự vòng điểm danh toàn mạng** làm mốc chung để xác định chu kỳ lưu trữ lịch sử; không dùng bộ đếm vòng riêng của từng Agent.
  - Tất cả Agent phải dựa trên cùng một số thứ tự toàn mạng khi xác định thời điểm áp dụng quy tắc tại #014 và #025: sau mỗi 100 vòng điểm danh, xóa 90 vòng cũ nhất và giữ lại 10 vòng gần nhất ở dạng chi tiết.
  - Số thứ tự vòng toàn mạng và dữ liệu dùng để xác minh thứ tự phải được thiết kế để các Agent có thể đối chiếu, tránh mỗi Agent tự tính ra mốc lưu trữ khác nhau.
  - Cách tạo, xác minh và đồng bộ số thứ tự toàn mạng một cách phi tập trung vẫn cần được đặc tả kỹ thuật; bản ghi này chưa mặc định máy chủ là nguồn quyết định duy nhất.
- **Lý do:** Bảo đảm các bản sao lịch sử điểm danh phân tán áp dụng cùng một mốc dọn dữ liệu, tránh xóa lệch chu kỳ hoặc xóa nhầm lịch sử.
- **Trạng thái:** **Đã thống nhất dùng số thứ tự vòng điểm danh toàn mạng; cơ chế phi tập trung để cấp số, xác minh thứ tự và phối hợp việc dọn dữ liệu giữa các Agent cần được đặc tả; chưa triển khai, chưa kiểm thử.**
- **Liên hệ:** Bổ sung cho chính sách lưu trữ lịch sử tại #014 và #025; không thay đổi quy tắc vòng giải thể mất hiệu lực vĩnh viễn tại #024.

## 2026-12-24 — Bản ghi #027: Lưu trữ cuốn chiếu theo cửa sổ thời gian 6 giờ, giữ lại 1 giờ

- **Hạng mục:** P2P Network, lưu trữ lịch sử điểm danh phân tán và kiểm soát dung lượng.
- **Nội dung / quy tắc người dùng đã thống nhất:**
  - Chuyển cách kích hoạt cắt dữ liệu chi tiết từ đếm số vòng sang **khoảng thời gian giữa bản ghi đầu tiên và bản ghi cuối cùng**.
  - Khi khoảng thời gian dữ liệu đang lưu đạt **6 giờ**, thực hiện cắt bỏ **5 giờ dữ liệu cũ nhất**, chỉ giữ lại **1 giờ dữ liệu mới nhất** để tiếp tục ghi.
  - Ví dụ: dữ liệu trải từ 1h đến 7h thì cắt đoạn 1h–6h và giữ lại đoạn 6h–7h.
  - Tiếp tục ghi nối tiếp; khi khoảng thời gian từ bản ghi đầu tiên đến bản ghi cuối cùng của phần dữ liệu đang lưu lại đạt 6 giờ, lặp lại quy trình cắt 5 giờ, giữ 1 giờ.
  - Trước khi xóa dữ liệu chi tiết cũ, phải tạo và lưu checkpoint/bằng chứng kiểm chứng để duy trì khả năng xác minh tính liên tục của lịch sử. Cách tạo, phân phối và xác minh checkpoint vẫn cần được đặc tả.
- **Lý do:** Giới hạn dung lượng dữ liệu chi tiết theo thời gian, tránh để lịch sử tăng không giới hạn, đồng thời vẫn giữ một khoảng dữ liệu gần nhất để đối chiếu và tiếp tục ghi.
- **Trạng thái:** **Đã thống nhất quy tắc nghiệp vụ 6 giờ – cắt 5 giờ – giữ 1 giờ; chưa triển khai, chưa kiểm thử.** Cơ chế checkpoint, cách xử lý ranh giới thời gian, đồng bộ cắt trên các bản sao phân tán và phục hồi khi Agent offline vẫn cần được đặc tả kỹ thuật.
- **Liên hệ:** Bản ghi này **thay thế chính sách lưu trữ theo số vòng (mỗi 100 vòng xóa 90, giữ 10) tại #014, #025 và mốc lưu trữ theo số vòng toàn mạng tại #026**. Số thứ tự vòng điểm danh toàn mạng vẫn có thể được dùng cho việc định danh/thứ tự vòng, nhưng không còn là điều kiện kích hoạt cắt lịch sử chi tiết.

## 2026-12-24 — Bản ghi #028: Dùng mốc điểm danh mới nhất đã xác minh làm chuẩn cắt lịch sử

- **Hạng mục:** P2P Network, xác định ranh giới thời gian và đồng bộ việc cắt lịch sử điểm danh phân tán.
- **Nội dung / quy tắc người dùng đã thống nhất:**
  - Khi xác định thời điểm cắt lịch sử, sử dụng **thời điểm của bản ghi điểm danh mới nhất đã được xác minh trong toàn mạng** làm mốc kết thúc của cửa sổ thời gian; không lấy bản ghi cũ nhất trên một Agent hoặc đồng hồ riêng của Agent làm mốc chính.
  - Từ mốc mới nhất đó, xác định cửa sổ 6 giờ lùi về trước. Theo quy tắc tại #027, cắt bỏ 5 giờ đầu của cửa sổ và giữ lại 1 giờ cuối.
  - Ví dụ: nếu bản ghi mới nhất đã xác minh có thời điểm 8h, cửa sổ xét là 2h–8h; cắt phần 2h–7h và giữ phần 7h–8h.
  - Mốc mới nhất phải là bản ghi điểm danh hợp lệ đã được xác minh theo giao thức, không được suy ra chỉ từ giờ hệ thống của một Agent.
  - Nếu chưa xác định được mốc mới nhất đáng tin cậy hoặc dữ liệu xác minh không nhất quán, chưa thực hiện cắt; tránh xóa dữ liệu dựa trên một mốc thời gian không chắc chắn.
  - Trước khi xóa dữ liệu chi tiết, vẫn phải bảo đảm checkpoint/bằng chứng kiểm chứng theo #027.
- **Lý do:** Dùng một mốc kết thúc chung, mới nhất và có thể xác minh để các Agent xác định cùng một cửa sổ cắt, hạn chế sai lệch do mỗi Agent lưu lịch sử ở những khoảng thời gian khác nhau hoặc có đồng hồ máy không đồng bộ.
- **Trạng thái:** **Đã thống nhất nguyên tắc xác định mốc thời gian; chưa đặc tả thuật toán xác định bản ghi mới nhất toàn mạng, cơ chế đồng thuận/xác minh mốc, checkpoint và đồng bộ cắt giữa các Agent; chưa triển khai, chưa kiểm thử.**
- **Liên hệ:** Bổ sung và làm rõ cách xác định ranh giới cắt tại #027. Giữ nguyên quy tắc 6 giờ – cắt 5 giờ – giữ 1 giờ; bản ghi này chỉ xác định cách chọn mốc kết thúc của cửa sổ thời gian.

## 2026-12-24 — Bản ghi #029: Loại trừ vòng đã giải thể khi xác định mốc điểm danh mới nhất

- **Hạng mục:** P2P Network, xác định mốc thời gian mới nhất để cắt lịch sử điểm danh phân tán.
- **Nội dung / quy tắc người dùng đã thống nhất:**
  - Khi xác định bản ghi điểm danh mới nhất làm mốc kết thúc cửa sổ cắt theo #028, chỉ xét các Agent thuộc những vòng **đang hoạt động hợp lệ**.
  - Agent/lịch sử thuộc một vòng đã được giải thể hợp lệ không được tham gia xác định mốc mới nhất, kể cả khi lịch sử của vòng đó có dấu thời gian muộn hơn các vòng đang hoạt động.
  - Lịch sử của vòng đã giải thể vẫn phải được bảo tồn và có thể dùng để kiểm chứng/đối chiếu theo chính sách lưu trữ; việc loại trừ chỉ áp dụng cho việc chọn mốc thời gian mới nhất để cắt lịch sử hiện hành.
  - Nếu Agent cũ tái gia nhập một vòng đang hoạt động hợp lệ, Agent đó được xem xét trở lại trong phạm vi tư cách thành viên và các bản ghi hợp lệ của vòng mới. Lịch sử thuộc vòng cũ đã giải thể không tự động trở thành lịch sử mới của vòng mới.
  - Ví dụ: vòng A đã giải thể có bản ghi cuối lúc 10h; vòng B đang hoạt động có bản ghi mới nhất lúc 8h; vòng C đang hoạt động có bản ghi mới nhất lúc 9h. Mốc dùng để tính cửa sổ cắt là 9h, không phải 10h.
- **Lý do:** Ngăn lịch sử của cấu trúc vòng đã mất hiệu lực làm đẩy sai mốc thời gian cắt dữ liệu của mạng đang hoạt động; đồng thời bảo toàn lịch sử cũ để kiểm chứng mà không nhầm lẫn giữa trạng thái lịch sử và trạng thái thành viên hiện hành.
- **Trạng thái:** **Đã thống nhất quy tắc nghiệp vụ; tiêu chí xác minh trạng thái vòng đang hoạt động, thời điểm hiệu lực giải thể và cách xử lý Agent tái gia nhập cần được đặc tả kỹ thuật; chưa triển khai, chưa kiểm thử.**
- **Liên hệ:** Bổ sung điều kiện phạm vi cho cách chọn mốc mới nhất tại #028 và chính sách lưu trữ 6 giờ – cắt 5 giờ – giữ 1 giờ tại #027. Không xóa lịch sử vòng đã giải thể theo quy tắc tại #024–#025.

## 2026-12-24 — Bản ghi #030: Chuỗi khối độc lập theo từng vòng; Node chuyển vòng xóa lịch sử khối cũ

- **Hạng mục:** P2P Network, quản lý chuỗi khối khi tách vòng, giải thể vòng và tái gia nhập.
- **Nội dung / quy tắc người dùng đã thống nhất:**
  - Mỗi vòng có **chuỗi khối riêng biệt**, không dùng chung khối với bất kỳ vòng nào khác. Khối của vòng này không trở thành khối thuộc chuỗi của vòng khác.
  - Khi một Node tách khỏi vòng hiện tại hoặc rời vòng do giải thể, Node đó được xem là **Node vô gia cư/bắt đầu một lần tham gia mới**: giữ nguyên danh tính Agent và các khóa đã được cấp, nhưng xóa toàn bộ lịch sử khối cũ đang lưu trên chính Node đó.
  - Sau khi trở thành Node vô gia cư, Node gia nhập vòng chuyển tiếp và đồng bộ lại chuỗi khối của vòng chuyển tiếp; không mang lịch sử khối cũ sang và không nối/hợp nhất chuỗi khối cũ với chuỗi khối mới.
  - Khi nhóm 6 Agent tách khỏi vòng chuyển tiếp để hình thành một vòng mới, cả nhóm xóa lịch sử chuỗi khối của vòng chuyển tiếp cũ trên các Node thuộc nhóm tách ra, sau đó khởi tạo chuỗi khối riêng của vòng 6 Agent từ khối đầu tiên. Các Agent gia nhập sau phải đồng bộ chuỗi khối riêng của vòng mới này.
  - Việc xóa chỉ áp dụng trên các Node chuyển vòng/tách vòng. Các Node tiếp tục ở vòng cũ không vì việc chuyển vòng của nhóm khác mà phải xóa chuỗi khối cục bộ của mình.
  - Nhật ký điểm danh và bằng chứng hoạt động được ghi/ký trong các khối cũ nên cũng bị xóa khỏi Node chuyển vòng cùng với các khối đó. Không giữ bản sao lịch sử khối cũ trên Node đã chuyển vòng.
- **Lý do:** Tách biệt tuyệt đối dữ liệu lịch sử giữa các vòng, tránh phải đánh số lại, nối chuỗi hoặc hợp nhất lịch sử của nhiều vòng; mỗi Node chỉ đồng bộ và lưu chuỗi khối của vòng mà nó đang tham gia.
- **Trạng thái:** **Đã thống nhất quy tắc nghiệp vụ; chưa đặc tả đầy đủ giao thức khởi tạo khối đầu tiên, đồng bộ chuỗi khối sau khi chuyển vòng và xác minh tư cách thành viên; chưa triển khai, chưa kiểm thử.**
- **Liên hệ và điều chỉnh quyết định trước:** Bản ghi này làm rõ và thay đổi phạm vi áp dụng của #023–#025 và #027–#029: lịch sử khối/điểm danh cũ không được bảo tồn trên chính Node đã chuyển vòng; quy tắc lưu trữ cuốn chiếu 6 giờ – cắt 5 giờ – giữ 1 giờ tiếp tục áp dụng cho lịch sử của vòng hiện tại. Các Node còn ở vòng cũ vẫn quản lý lịch sử riêng của vòng đó. Các bản ghi trước được giữ lại làm lịch sử quyết định, không còn được hiểu là yêu cầu giữ lịch sử cũ trên Node đã chuyển vòng.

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
- **Liên hệ:** Cụ thể hóa mục đích của chuỗi khối độc lập theo từng vòng tại #030 và bám theo giao thức heartbeat/điểm danh đã mô tả trong tài liệu “Giải pháp chi tiết.txt” (các phần về gói heartbeat, phát hiện Node vắng mặt, Cloudflare Worker và T_step/T_timeout). Không thay đổi quy tắc tách vòng, giải thể hoặc lưu trữ lịch sử đã thống nhất ở các bản ghi trước.

## 2026-12-24 — Bản ghi #032: Chuẩn thời gian UTC Unix timestamp dùng chung cho các Agent

- **Hạng mục:** P2P Network, thời gian heartbeat, khối điểm danh và xác minh bằng chứng.
- **Nội dung / quy tắc người dùng đã thống nhất:**
  - Tất cả Agent sử dụng **UTC Unix timestamp** làm định dạng thời gian thống nhất trong gói heartbeat, bản ghi/khối điểm danh và bằng chứng liên quan.
  - Mỗi Agent tự đồng bộ đồng hồ hệ thống với nguồn thời gian đáng tin cậy; thiết kế không yêu cầu một máy chủ duy nhất phải cấp thời gian cho toàn mạng.
  - Khi xác minh heartbeat và bằng chứng, các Agent áp dụng quy tắc chung về timestamp và giới hạn sai lệch cho phép; không lấy đồng hồ tùy ý của một Agent làm chuẩn duy nhất.
  - Nếu đồng hồ của Agent lệch vượt giới hạn cho phép hoặc không thể xác minh độ tin cậy của thời gian, Agent đó không được tạo bản ghi/bằng chứng điểm danh hợp lệ cho đến khi đồng bộ và đáp ứng điều kiện xác minh.
- **Lý do:** Giảm sai lệch thời gian giữa các máy tính cá nhân, bảo đảm các Agent có cùng cách diễn giải thời điểm heartbeat và hạn chế kết luận Node vắng mặt nhầm do đồng hồ cục bộ không đồng bộ.
- **Trạng thái:** **Đã thống nhất chuẩn thời gian và nguyên tắc sử dụng; chưa chốt nguồn đồng bộ cụ thể, giới hạn sai lệch, cách phát hiện đồng hồ bị chỉnh lùi/nhảy tiến và cách xử lý khi mất nguồn thời gian; chưa triển khai, chưa kiểm thử.**
- **Liên hệ:** Bổ sung cho cơ chế heartbeat/điểm danh và phát hiện Node vắng mặt tại #031. Không thay đổi chu kỳ heartbeat, công thức T_step/T_timeout hoặc quy tắc tách/giải thể vòng đã ghi trước đó.

## #033 — 2026-12-24: Tách cơ chế phát hiện online/offline khỏi đồng hồ lịch

- **Nội dung thống nhất:**
  - Trạng thái online/offline được xác định bằng heartbeat thực tế có chữ ký hợp lệ, nhận đúng lượt và trong thời hạn quy định; không dựa vào giờ Windows của Agent.
  - Dùng Monotonic Clock để đo thời gian chờ heartbeat và tính timeout. Đồng hồ đơn điệu đo thời gian trôi qua, không bị ảnh hưởng khi đồng hồ lịch của máy bị chỉnh.
  - Timestamp ghi trong heartbeat/khối sử dụng mốc thời gian chung đã được mạng xác minh; không lấy giờ máy cục bộ làm căn cứ thời gian chính thức.
  - Chỉ tạo báo cáo vắng mặt khi không nhận được heartbeat hợp lệ sau thời hạn. Giữ cơ chế xác minh chéo của Node kế tiếp trước khi gửi cảnh báo.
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


## #040 — 2026-12-24: Đính chính mô hình sổ cái riêng của từng Node và chính sách lưu lịch sử 100 vòng

- **Hạng mục:** P2P Network, sổ cái điểm danh và lưu trữ lịch sử.
- **Nội dung / quyết định người dùng đã đính chính:**
  - **Mỗi Node có sổ cái riêng của mình**; không thiết kế theo giả định chỉ có một sổ cái dùng chung duy nhất cho cả vòng.
  - Các Node đồng bộ dữ liệu điểm danh với nhau để có thể đối chiếu và xác minh dữ liệu.
  - Do dữ liệu đã được đồng bộ giữa các Node, chính sách lưu trữ cuốn chiếu theo thời gian **6 giờ / cắt 5 giờ / giữ 1 giờ** tại #027–#029 không còn phù hợp và được thay thế.
  - Chính sách mới: theo chu kỳ **100 vòng điểm danh**, cắt bỏ **90 vòng cũ** và giữ lại **10 vòng mới nhất**.
- **Lý do:** Mỗi Node duy trì sổ cái riêng nhưng dữ liệu được đồng bộ giữa các Node; vì vậy chính sách lưu trữ cần dựa trên số vòng điểm danh thay vì cửa sổ thời gian 6 giờ.
- **Trạng thái:** Đã thống nhất quy tắc nghiệp vụ; chưa triển khai, chưa kiểm thử. Cách đồng bộ, xác minh tính đầy đủ và tạo checkpoint/bằng chứng trước khi cắt lịch sử sẽ do thiết kế kỹ thuật cụ thể hóa, không thay đổi quy tắc 100–90–10.
- **Liên hệ / đính chính:** Thay thế chính sách 6 giờ / cắt 5 giờ / giữ 1 giờ tại #027–#029. Khôi phục và xác nhận lại nguyên tắc lưu trữ theo 100 vòng / cắt 90 / giữ 10 đã nêu ở #014. Đính chính giả định “mỗi Node lưu toàn bộ một sổ cái chung của vòng” trong trao đổi #040 trước đó: mỗi Node có sổ cái riêng và đồng bộ dữ liệu với các Node khác.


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
- **Ghi chú:** Bản ghi này không thay đổi cơ chế đồng thuận tách vòng, giải thể vòng hoặc đồng bộ sổ cái đã thống nhất ở #019–#041.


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
- **Liên hệ:** Bổ sung cho #042 về ủy quyền Agent tin cậy và khôi phục quyền điều hành khi máy chủ trung tâm gián đoạn. Không thay thế các quy tắc tách vòng, giải thể vòng hoặc đồng bộ sổ cái tại #019–#041.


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
- **Liên hệ:** Bổ sung cho #042–#043. Không thay thế quy tắc đồng thuận tách vòng, giải thể vòng hoặc đồng bộ sổ cái tại #019–#041.


## #045 — 2026-12-25: Tách dữ liệu riêng của Agent khỏi sổ cái chung và giảm vai trò máy chủ trung tâm

- **Hạng mục:** Kiến trúc dữ liệu, danh tính, sổ cái P2P và vai trò máy chủ trung tâm.
- **Nội dung / định hướng người dùng đã thống nhất:**
  - Mỗi Agent tự quản lý dữ liệu riêng và bí mật của chính mình; đặc biệt **khóa riêng tư không rời khỏi Agent**, không gửi lên máy chủ và không đưa vào sổ cái chung.
  - Các dữ liệu chung không cần giữ bí mật, cần được các Agent xác minh và cùng tham chiếu sẽ được ghi nhận thành các sự kiện trong sổ cái P2P. Nhóm dữ liệu dự kiến gồm ID danh tính, khóa công khai, chứng nhận danh tính/tư cách thành viên, chứng nhận gói dịch vụ và thời điểm kết thúc gói, gia hạn/thay đổi trạng thái gói, ghi nhận giải thể vòng và các sự kiện quản trị mạng hợp lệ khác.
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
- **Liên hệ:** Bổ sung cho #040–#044 về sổ cái riêng được đồng bộ, vận hành P2P khi máy chủ gián đoạn, ủy quyền Agent tin cậy và phục hồi máy chủ. Không làm thay đổi các quy tắc đồng thuận tách vòng/giải thể vòng hoặc xác minh quyền sở hữu đã thống nhất trước đó.


## #046 — 2026-12-25: Tách kiến trúc thành hai sổ cái với phạm vi đồng bộ khác nhau

- **Hạng mục:** Kiến trúc sổ cái phân tán, đồng bộ toàn mạng và đồng bộ theo vòng.
- **Nội dung / quyết định người dùng đã xác nhận:**
  - Hệ thống có **hai cuốn sổ cái riêng biệt**, không gộp thành một sổ cái duy nhất:
    1. **Sổ cái lớn – Global Ledger:** chứa dữ liệu chung và sự kiện có phạm vi toàn mạng; được đồng bộ cho mọi Agent thuộc mạng, không phụ thuộc Agent đang ở vòng nào.
    2. **Sổ cái nhỏ – Ring Ledger:** mỗi vòng có sổ cái điểm danh riêng; chỉ các Agent thuộc vòng tương ứng đồng bộ sổ cái đó. Không yêu cầu Agent ở vòng khác tải toàn bộ lịch sử điểm danh của vòng này.
  - Global Ledger dự kiến ghi nhận ID danh tính, khóa công khai, chứng nhận thành viên, chứng nhận gói dịch vụ/thời điểm hết hạn, gia hạn/thay đổi trạng thái gói, sự kiện tạo/tách/giải thể vòng và các sự kiện quản trị toàn mạng đã được xác minh.
  - Ring Ledger ghi nhận lịch sử điểm danh, chữ ký heartbeat, tình trạng hoạt động, các phép kiểm tra sức khỏe, độ trễ/synchronization, tình trạng port, bằng chứng cảnh báo và phục hồi cùng dữ liệu vận hành riêng của vòng.
  - Hai sổ cái có phạm vi, mục đích và nhóm Agent đồng bộ khác nhau; sự kiện toàn mạng có thể tham chiếu đến vòng/epoch liên quan nhưng không làm biến Ring Ledger thành một phần của Global Ledger.
- **Nguyên tắc kỹ thuật cần bảo đảm:**
  - Mỗi Agent lưu bản sao Global Ledger và tự xác minh tính hợp lệ; các Agent trong cùng một vòng duy trì và đồng bộ Ring Ledger của vòng đó.
  - Sự kiện thay đổi thành viên/vòng phải được ghi nhận theo trình tự có thể kiểm chứng trong Global Ledger; việc chuyển Agent giữa các vòng phải xác định rõ mốc hiệu lực và Ring Epoch để tránh một Agent đồng thời thuộc hai vòng.
  - Ring Ledger phải gắn định danh vòng và epoch; dữ liệu từ vòng đã giải thể không được nhập nhầm vào sổ cái của vòng mới.
  - Cơ chế đồng bộ, checkpoint, xác minh và lưu trữ cuốn chiếu 100 vòng/cắt 90/giữ 10 tại #040 tiếp tục áp dụng cho Ring Ledger theo phạm vi vòng; không tự động áp dụng chính sách đó cho Global Ledger.
  - Việc cập nhật Global Ledger và Ring Ledger cần có tham chiếu chéo/định danh sự kiện đủ để kiểm tra tính nhất quán, nhưng không bắt buộc mọi Agent tải dữ liệu điểm danh của mọi vòng.
- **Lý do:** Bảo đảm mọi Agent có cùng nền tảng danh tính và quản trị toàn mạng, đồng thời giới hạn lưu lượng và dung lượng lịch sử điểm danh trong phạm vi từng vòng.
- **Trạng thái:** Đã thống nhất mô hình hai sổ cái và phạm vi đồng bộ; cấu trúc block/event, quy tắc tham chiếu chéo, đồng bộ khi tách/giải thể vòng và chính sách lưu trữ chi tiết sẽ do ChatGPT thiết kế tiếp. Chưa triển khai, chưa kiểm thử.
- **Liên hệ:** Cụ thể hóa kiến trúc dữ liệu tại #045; kế thừa mô hình mỗi Node có bản sao sổ cái và đồng bộ dữ liệu tại #040–#041. Chính sách 100 vòng/cắt 90/giữ 10 áp dụng cho Ring Ledger, không mặc nhiên áp dụng cho Global Ledger.


## #047 — 2026-12-25: Giảm dữ liệu sổ cái — tách vòng và Agent tự rời đi trong phạm vi vòng

- **Hạng mục:** Tối ưu dung lượng Global Ledger/Ring Ledger; quy trình Agent tự rời khỏi vòng khi không còn đủ thành viên hoạt động.
- **Nội dung / quyết định người dùng đã xác nhận:**
  - **Không ghi sự kiện tách vòng lên Global Ledger.** Việc tách vòng và biểu quyết là hoạt động nội bộ của vòng, không phải dữ liệu cần phát tán đến toàn mạng.
  - Phiếu bầu và dữ liệu biểu quyết tách vòng chỉ được dùng trong quá trình xác minh nội bộ. Sau khi kết quả tách vòng được xác nhận và cấu trúc vòng mới có hiệu lực, dữ liệu biểu quyết tạm thời được xóa; không đồng bộ lên Global Ledger.
  - **Không ghi sự kiện Agent tự rời đi hoặc tình trạng vòng không còn Agent hoạt động lên Global Ledger.** Mỗi Agent tự xác minh và tự rời khỏi vòng theo quy tắc nội bộ; không cần máy chủ hoặc Global Ledger ban hành/xác nhận lệnh.
  - Ring Ledger cũ được giữ lại làm lịch sử, không bị xóa khi Agent rời đi hoặc khi không còn Agent nào tiếp tục hoạt động trong vòng. Agent đã rời vòng ngừng sử dụng/đồng bộ sổ cái đó cho hoạt động hiện tại; việc lưu giữ lịch sử tách biệt với tư cách thành viên đang hoạt động.
  - Agent thức dậy sau sẽ tự kiểm tra các thành viên còn hoạt động và điều kiện tiếp tục tham gia vòng. Nếu vòng không còn đủ điều kiện, Agent đó cũng tự rời đi; quá trình tiếp diễn cho đến khi không còn Agent nào hoạt động trong vòng cũ.
  - **Thời gian xác minh trước khi tự rời đi: 10 phút**, áp dụng thống nhất. Khi phát hiện số Agent hoạt động có thể xác minh thấp hơn ngưỡng tối thiểu 3, Agent bắt đầu khoảng xác minh; trong thời gian đó tiếp tục kiểm tra heartbeat có chữ ký hợp lệ và khả năng liên lạc. Nếu xác minh lại thấy đủ ít nhất 3 Agent hoạt động thì hủy quy trình tự rời đi.
  - Hết 10 phút mà vẫn không đủ điều kiện: áp dụng quy tắc đã thống nhất tại #022 — nếu còn 2 Agent thì cần sự đồng ý/chữ ký của cả hai; nếu một Agent mất kết nối trong quá trình quyết định thì Agent còn lại có quyền quyết định cuối cùng; nếu chỉ còn 1 Agent thì Agent đó tự quyết định rời vòng.
- **Nguyên tắc kỹ thuật cần bảo đảm:**
  - Không được coi một lần mất heartbeat hoặc một lần không liên lạc được là bằng chứng đủ để tự rời đi; phải có khoảng xác minh 10 phút và kiểm tra nhất quán Ring Epoch/trạng thái vòng để giảm nguy cơ rời nhầm do gián đoạn mạng.
  - Phải xử lý được trường hợp mạng bị phân vùng: các nhóm Agent không được tự tạo ra hai trạng thái vòng có hiệu lực mâu thuẫn. Điều kiện xác minh và quyết định cuối cùng phải gắn với epoch, bằng chứng hoạt động và quy tắc đồng thuận đã chốt.
  - Việc giữ Ring Ledger cũ là lưu trữ lịch sử; không đồng nghĩa vòng cũ vẫn còn hoạt động hoặc Agent cũ vẫn là thành viên của vòng đó.
  - Không áp dụng việc xóa dữ liệu biểu quyết tạm thời đối với lịch sử điểm danh đã được xác nhận trong Ring Ledger.
- **Lý do:** Giảm tối đa dung lượng và lưu lượng đồng bộ toàn mạng; chỉ giữ dữ liệu chung thực sự cần thiết trong Global Ledger, còn hoạt động vận hành và lịch sử điểm danh được giới hạn trong phạm vi từng vòng.
- **Trạng thái:** Đã được người dùng đồng ý về nguyên tắc và ngưỡng 10 phút; chưa triển khai, chưa kiểm thử. Chi tiết giao thức chống phân vùng mạng và xác minh điều kiện tự rời đi cần được thiết kế tiếp.
- **Liên hệ:** Điều chỉnh phạm vi dữ liệu đã ghi tại #046: loại bỏ dữ liệu biểu quyết tách vòng và sự kiện Agent tự rời đi khỏi Global Ledger; giữ mô hình hai sổ cái và phạm vi đồng bộ riêng. Kế thừa ngưỡng tối thiểu 3 Agent tại #021 và các quy tắc phối hợp đã thống nhất trước đó; thuật ngữ “tự rời đi” được làm rõ tại #048.


## #048 — 2026-12-25: Chuẩn hóa thuật ngữ “Agent tự rời đi”

- **Quyết định:** Trong thiết kế hiện hành, dùng thuật ngữ **“Agent tự rời đi”** thay cho “Agent tự tự rời đi” hoặc cách diễn đạt khiến người đọc hiểu rằng một Agent có quyền tự rời đi toàn bộ vòng.
- **Ý nghĩa chính xác:** Mỗi Agent tự xác minh điều kiện và quyết định rời khỏi tư cách thành viên của vòng theo giao thức đã thống nhất. Các Agent khác cũng tự thực hiện việc rời đi khi thức dậy và xác minh thấy vòng không còn đủ điều kiện duy trì. Khi không còn Agent nào ở lại, vòng cũ đơn giản là không còn Agent hoạt động; Ring Ledger cũ vẫn được giữ làm lịch sử.
- **Không có quyết định tự rời đi tập trung:** Không cần máy chủ, Global Ledger hoặc một Agent đơn lẻ phát quyết định tự rời đi toàn bộ vòng. Không tạo sự kiện “tự rời đi vòng” trên Global Ledger.
- **Thời gian xác minh:** Giữ nguyên ngưỡng 10 phút đã được người dùng đồng ý tại #047; quy tắc phối hợp khi còn 2 hoặc 1 Agent được kế thừa từ quyết định nghiệp vụ trước đó, nhưng phải được diễn đạt là quyết định tự rời đi của Agent.
- **Phạm vi hiệu lực:** Đây là chỉnh sửa thuật ngữ và làm rõ chủ thể hành động cho thiết kế hiện hành; các mục lịch sử trước đây được giữ nguyên để bảo toàn nhật ký quyết định, nhưng khi thiết kế/coding tiếp theo phải áp dụng thuật ngữ và cách hiểu mới tại #047–#048.
- **Trạng thái:** Người dùng đã yêu cầu và xác nhận chỉnh thuật ngữ; chưa triển khai/chưa kiểm thử.


## #049 — 2026-12-25: Ring Ledger tiếp tục tồn tại cho đến khi thành viên cuối cùng rời vòng

- **Quyết định làm rõ:** Một Agent tự rời đi không làm vòng biến mất và không làm Ring Ledger của vòng bị xóa. Vòng cùng Ring Ledger tiếp tục tồn tại trong thời gian vẫn còn thành viên ở lại.
- Mỗi Agent tự rời đi chỉ chấm dứt tư cách thành viên của chính Agent đó; không có hành động xóa vòng hoặc xóa Ring Ledger do một Agent rời đi.
- Ring Ledger chỉ đạt điều kiện kết thúc tồn tại khi **tất cả thành viên của vòng đã tự rời đi**, tức không còn thành viên nào ở lại.
- Quy tắc này thay thế cách diễn đạt trước đó có thể bị hiểu là vòng/sổ cái cũ chấm dứt ngay khi một Agent tự rời đi.
- **Điểm cần đặc tả trước khi triển khai:** xác định cách xác minh chắc chắn thành viên cuối cùng đã rời đi và cách xử lý bản sao Ring Ledger đang nằm trên các thiết bị đã rời vòng/đang ngoại tuyến, để không xóa nhầm khi còn Agent chưa thức dậy. Việc “không còn thành viên hoạt động” không tự động chứng minh “tất cả thành viên đã rời đi”.
- **Trạng thái:** Nguyên tắc vòng và Ring Ledger tiếp tục tồn tại cho đến khi thành viên cuối cùng rời đi đã được người dùng làm rõ; cơ chế xác minh thành viên cuối cùng và thời điểm xử lý/xóa các bản sao sổ cái chưa được chốt, chưa triển khai/chưa kiểm thử.


## #050 — 2026-12-25: Agent thức dậy sau đọc Ring Ledger cũ và tự rời đi; sổ cái biến mất khi không còn bản sao thành viên

- **Làm rõ quy trình thành viên còn lại thức dậy muộn:**
  - Khi một Agent thức dậy sau, Agent đọc bản Ring Ledger cũ mà nó đang lưu trên máy để kiểm tra lịch sử và trạng thái các thành viên.
  - Nếu Ring Ledger cho thấy tất cả thành viên khác đã tự rời đi, Agent còn lại không cố khôi phục vòng cũ; Agent đó thực hiện quy trình xác minh 10 phút đã thống nhất và sau đó tự rời đi.
  - Việc Agent cuối cùng tự rời đi kết thúc vòng cũ. Khi đó không còn Agent thành viên nào cần duy trì hoặc đồng bộ Ring Ledger này; bản sao Ring Ledger cuối cùng được xóa khỏi thiết bị của Agent cuối cùng sau khi quyết định tự rời đi đã được ghi nhận cục bộ an toàn.
  - Vì Agent thức dậy muộn vẫn còn giữ bản sao sổ cái, Ring Ledger chưa biến mất ngay khi các Agent khác rời đi. Nó chỉ biến mất sau khi Agent giữ bản sao cuối cùng thức dậy, xác minh không còn thành viên khác và tự rời đi.
- **Yêu cầu dữ liệu:** Các lần tự rời đi của thành viên phải được ghi nhận bằng bản ghi có thể xác minh trong Ring Ledger cũ để Agent thức dậy sau đọc được trạng thái. Các bản ghi này chỉ thuộc Ring Ledger của vòng, không đồng bộ lên Global Ledger.
- **An toàn:** Agent phải xác minh đúng Ring ID, Ring Epoch và tính toàn vẹn/chuỗi chữ ký của Ring Ledger trước khi kết luận các thành viên khác đã rời đi. Nếu dữ liệu thiếu, hỏng hoặc chưa đồng bộ đến checkpoint cần thiết, Agent không được kết luận rằng không còn ai; phải tiếp tục khôi phục/xác minh thay vì xóa sổ cái.
- **Phân biệt:** “Không thấy heartbeat gần đây” hoặc “không có Agent đang trực tuyến” không đồng nghĩa tất cả thành viên đã rời đi. Điều kiện để Agent cuối cùng tự rời đi là trạng thái rời đi của các thành viên khác được xác minh từ Ring Ledger, kết hợp thời gian xác minh 10 phút theo quy tắc đã chốt.
- **Trạng thái:** Người dùng đã làm rõ hành vi mong muốn; nguyên tắc đã được ghi nhận, cơ chế ghi nhận/chứng minh trạng thái rời đi và xóa bản sao cuối cùng cần được đặc tả và kiểm thử trước khi triển khai.
