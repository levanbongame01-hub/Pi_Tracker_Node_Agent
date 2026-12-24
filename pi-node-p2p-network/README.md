# PI NODE P2P NETWORK - BỘ MÃ NGUỒN TRIỂN KHAI

## Cấu trúc thư mục
- `worker/worker.js`: Mã nguồn Cloudflare Worker (Quản lý Vòng Chuyển Tiếp, tách vòng 56 -> 50 + 6, cấp chứng chỉ Ed25519 và chống dùng thử lặp lại).
- `agent/agent.go`: Mã nguồn Docker Agent viết bằng Go thuần (~8MB RAM, điểm danh chéo P2P gói tin 128 byte, cắt lô 100 -> 10 vòng, luồng SSE trực tiếp và giải mã Pi Memo Beacon 96 byte).
- `agent/Dockerfile`: Tệp đóng gói Docker Image siêu nhẹ (~10MB).
- `frontend/index.html`: Giao diện Dashboard 2 chế độ (Xem nhanh Xanh/Vàng/Đỏ & Thông số kỹ thuật), kết nối SSE trực tiếp tới Agent và tra cứu ví Pi Zero-Storage trên RAM.

## Hướng dẫn chạy nhanh
1. **Sinh cặp khóa gốc Offline (`Master_Keypair`):** Tạo cặp khóa Ed25519 trên máy tính ngắt mạng, dán `Master_Public_Key` (dạng Hex) vào hằng số `MasterPublicKeyHex` trong cả `worker/worker.js` và `agent/agent.go`.
2. **Deploy Cloudflare Worker:** Tạo KV Namespace tên `SHARD_STORE`, thêm biến môi trường `SERVER_PRIVATE_KEY_HEX` và `SERVER_PUBLIC_KEY_HEX`, sau đó deploy `worker/worker.js`.
3. **Chạy Docker Agent trên máy Pi Node:**
```bash
cd agent
docker build -t pinode-p2p-agent .
docker run -d --name pi-agent --network host \
  -v /opt/pinode-agent:/data \
  -e SERVER_URL="https://your-worker.workers.dev" \
  -e USER_ID="user_01" \
  -e PUBLIC_ENDPOINT="http://YOUR_PUBLIC_IP:31499" \
  pinode-p2p-agent
```
4. **Mở Dashboard:** Mở trực tiếp `frontend/index.html` trên trình duyệt hoặc host miễn phí lên Cloudflare Pages.
