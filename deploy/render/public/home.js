'use strict';
const parts = {
 edge: ['Phiên đăng nhập và nguồn yêu cầu','Render nhận HTTPS. Cổng Go kiểm tra chính xác Host, Origin và tiêu đề chống CSRF trước khi chuyển tiếp tới API nội bộ. JavaScript không đọc được cookie phiên.','deploy/render/main.go'],
 go: ['Xác thực trước khi xử lý','API kiểm tra quyền sở hữu, kiểu số nguyên và khóa chống trùng. Mỗi lần thử có mã yêu cầu riêng để truy vết. Một lệnh được gửi lại giữ nguyên khóa nghiệp vụ.','internal/transport/http.go'],
 pg: ['Ghi cả hai bên trong một giao dịch','Khóa hai ví theo thứ tự UUID để tránh đảo thứ tự khóa. Ghi số dư, bút toán, kết quả, nhật ký và sự kiện trong cùng giao dịch. Nếu một phần thất bại, toàn bộ thay đổi bị hủy.','ARCHITECTURE.md'],
 box: ['Tách việc gửi sự kiện khỏi giao dịch','Sự kiện được lưu trong PostgreSQL cùng bút toán. Worker có thể chuyển tiếp sau khi giao dịch hoàn tất. Bản demo lưu sự kiện trong PostgreSQL và không gửi tới AWS.','internal/outbox/worker.go']
};
for(const button of document.querySelectorAll('[data-part]')) button.onclick=()=>{
 for(const b of document.querySelectorAll('[data-part]')) b.setAttribute('aria-pressed',String(b===button));
 const [title,description,path]=parts[button.dataset.part];
 document.querySelector('#part').textContent=title;
 document.querySelector('#detail').textContent=description;
 document.querySelector('#file').href='https://github.com/SteveKO00/ledger-guard/blob/feature/8-render-wallet-demo/'+path;
};
const health=document.querySelector('#health');
const probe=document.querySelector('#probe');
async function checkHealth(){
 const start=performance.now();
 probe.disabled=true;
 try{
  const res=await fetch('/demo/health',{cache:'no-store',credentials:'omit',redirect:'error'});
  const data=await res.json();
  if(!res.ok||!data.ready)throw Error();
  const persistent=data.storage==='neon';
  health.textContent='API sẵn sàng';health.className='ready';
  document.querySelector('#database').textContent=persistent?'PostgreSQL · Neon':'PostgreSQL · Tạm thời';
  document.querySelector('#pulse').textContent='Go API và PostgreSQL phản hồi lúc '+new Date().toLocaleTimeString('vi-VN')+'. Thời gian từ trình duyệt đến máy chủ và trở về là '+Math.round(performance.now()-start)+' ms.';
  document.querySelector('#retention').textContent=persistent?'Cơ sở dữ liệu chạy độc lập trên Neon. Ví đăng ký có thể truy cập lại bằng cách đăng nhập. Phiên hướng dẫn hết hạn sau một giờ.':'Dữ liệu tạm thời trên Render sẽ mất khi dịch vụ ngủ hoặc khởi động lại.';
 }catch{
  health.textContent='Chưa xác nhận API';health.className='';
  document.querySelector('#database').textContent='PostgreSQL';
  document.querySelector('#pulse').textContent='Không xác nhận được kết nối. Máy chủ có thể đang khởi động. Hãy thử lại.';
  document.querySelector('#retention').textContent='';
 }finally{probe.disabled=false}
}
probe.onclick=checkHealth;
checkHealth();
