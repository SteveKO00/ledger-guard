'use strict';
const parts = {
 edge: ['Phiên đăng nhập và nguồn yêu cầu','Render nhận HTTPS. Cổng Go kiểm tra chính xác Host, Origin và tiêu đề chống CSRF trước khi chuyển tiếp tới API nội bộ. JavaScript không đọc được cookie phiên.','deploy/render/main.go'],
 go: ['Xác thực trước khi xử lý','API kiểm tra quyền sở hữu, kiểu số nguyên và khóa chống trùng. Mỗi lần thử có mã yêu cầu riêng để truy vết. Một lệnh được gửi lại giữ nguyên khóa nghiệp vụ.','internal/transport/http.go'],
 pg: ['Ghi cả hai bên trong một giao dịch','Khóa hai ví theo thứ tự UUID để tránh đảo thứ tự khóa. Ghi số dư, bút toán, kết quả, nhật ký và sự kiện trong cùng giao dịch. Nếu một phần thất bại, toàn bộ thay đổi bị hủy.','ARCHITECTURE.md'],
 box: ['Tách việc gửi sự kiện khỏi giao dịch','Sự kiện được lưu trong PostgreSQL cùng bút toán. Worker có thể chuyển tiếp sau khi giao dịch hoàn tất. Bản Render chỉ lưu sự kiện tạm thời và không gửi tới AWS.','internal/outbox/worker.go']
};
for(const button of document.querySelectorAll('[data-part]')) button.onclick=()=>{
 for(const b of document.querySelectorAll('[data-part]')) b.setAttribute('aria-pressed',String(b===button));
 const [title,description,path]=parts[button.dataset.part];
 document.querySelector('#part').textContent=title;
 document.querySelector('#detail').textContent=description;
 document.querySelector('#file').href='https://github.com/SteveKO00/ledger-guard/blob/feature/8-render-wallet-demo/'+path;
};
const health=document.querySelector('#health');
fetch('/demo/health',{cache:'no-store'}).then(r=>r.json()).then(data=>{
 if(!data.ready)throw Error();
 health.textContent='API sẵn sàng';health.className='ready';
}).catch(()=>health.textContent='Chưa xác nhận API');
