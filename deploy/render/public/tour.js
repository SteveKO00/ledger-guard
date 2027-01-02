'use strict';
const el=id=>document.getElementById(id);
const admin=location.pathname==='/admin';
const money=n=>BigInt(n).toLocaleString('vi-VN')+' ₫';
let visit,active=false;
if(admin) {
 el('role').textContent='Admin Dashboard　/　Chỉ phiên demo này';
 document.title=el('title').textContent='Bàn duyệt nạp tiền';
 el('listtitle').textContent='Chi tiết yêu cầu mẫu';
}
function show(id,visible=true){el(id).hidden=!visible}
function message(text){
 el('status').textContent=text;
 if(el('status').getBoundingClientRect().bottom<0)el('status').scrollIntoView({block:'center'});
}
async function api(path,body,headers={}){
 const post=body!==undefined;
 const r=await fetch(path,{method:post?'POST':'GET',cache:'no-store',redirect:'error',
  credentials:'same-origin',headers:{'X-LG-Browser':'1','Content-Type':'application/json',...headers},
  body:post&&body!==null?JSON.stringify(body):undefined});
 if(!r.ok){
  const e=Error(({401:'Phiên đã kết thúc.',403:'Cần phiên demo riêng.',409:'Trạng thái đã thay đổi. Kiểm tra trước khi thử lại.',429:'Đang có nhiều lượt thử. Vui lòng đợi một phút.'})[r.status]||'Không xác nhận được kết quả. Kiểm tra lại trước khi thử tiếp.');
  e.status=r.status;throw e;
 }
 return {data:await r.json(),replayed:r.headers.get('Idempotent-Replay')==='true'};
}
function row(title,detail,value){
 const item=document.createElement('article');
 item.className='row';
 const left=document.createElement('div'),small=document.createElement('small'),b=document.createElement('b');
 small.textContent=detail;b.textContent=value;left.append(title,small);item.append(left,b);el('history').append(item);
}
function step(n,title,text,...actions){
 el('step').textContent='Bước '+n+' / 4';
 el('action').textContent=title;el('description').textContent=text;
 for(const id of ['fund','review','approve','reject','back','send','replay'])show(id,actions.includes(id));
}
async function load(v){
 visit=v;
 const state=(await api('/v1/wallets')).data.wallets.find(w=>w.id===v.wallet);
 if(!state)throw Error('Ví đã đổi ở thẻ khác. Kiểm tra lại phiên.');
 const q=state.clearing.find(x=>x.id===v.request);
 const items=admin?[]:(await api('/v1/transfers')).data.items;
 el('balance').textContent=money(state.balance_vnd);
 el('walletid').textContent='Ví · '+v.wallet.slice(0,8)+'…'+v.wallet.slice(-4);
 el('history').replaceChildren();
 for(const t of items)row('Chuyển đi · '+new Date(t.created_at).toLocaleTimeString('vi-VN'),'ID '+t.transfer_id,'−'+money(t.amount_vnd));
 if(q)row('Nạp mẫu · '+({PENDING:'Chờ duyệt',POSTED:'Đã duyệt',REJECTED:'Từ chối',EXPIRED:'Hết hạn'}[q.status]||q.status),'ID '+q.id,(q.status==='POSTED'?'+':'')+money(q.amount_vnd));
 if(!q&&!items.length)el('history').textContent='Chưa có giao dịch.';
 if(admin){
  message('Bạn đang đóng vai người duyệt. Máy chủ dùng danh tính riêng và chỉ xử lý yêu cầu mẫu của phiên này.');
  if(q?.status==='PENDING'&&q.direction==='deposit'&&q.amount_vnd==='100000')
   step(2,'Nạp 100.000 ₫','Đối chiếu mã yêu cầu bên dưới. Duyệt để ghi sổ hoặc từ chối để giữ nguyên số dư.','approve','reject');
  else step(2,q?.status==='POSTED'?'Đã ghi sổ':'Không có yêu cầu chờ duyệt','Quay lại ví để xem kết quả.','back');
 }else{
  message('VND mô phỏng · Phiên hướng dẫn tối đa 1 giờ.');
  if(!q)step(1,'Nạp tiền mẫu','Số dư sẽ giữ nguyên cho tới khi yêu cầu được duyệt.','fund');
  else if(q.status==='PENDING')step(2,'Chờ phê duyệt','Chuyển sang vai người duyệt để xử lý khoản nạp trong vòng 15 phút.','review');
  else if(q.status!=='POSTED')step(2,'Yêu cầu đã đóng','Kết thúc phiên để thử với ví mới.');
  else if(!items.some(t=>t.destination_account_id===v.recipient&&t.amount_vnd===25000))step(3,'Chuyển tới ví mẫu','Ví nhận '+v.recipient.slice(0,8)+'… sẽ nhận 25.000 ₫. Ví gửi được trừ đúng số tiền này.','send');
  else step(4,'Thử gửi lại','Dùng cùng khóa chống trùng như lần đầu. So sánh số dư, mã giao dịch và số dòng lịch sử trước và sau.','replay');
 }
 show('intro',false);show('session');show('reset',false);
 return {balance:state.balance_vnd,items};
}
async function check(){
 show('session',false);show('intro',false);show('reset',false);
 try{await load((await api('/demo/session')).data)}
 catch(e){
  if(![401,403].includes(e.status))throw e;
  if(admin){location.replace('/demo');return}
  show('intro',e.status===401);show('reset',e.status===403);
  message(e.status===401?'Ví mới bắt đầu với 0 ₫.':'Có phiên khác hoặc phiên cũ đã hết hạn. Mở ví thủ công hoặc đăng xuất để tạo phiên demo.');
 }
}
async function run(fn){
 if(active)return;
 active=true;show('retry',false);
 for(const b of document.querySelectorAll('button'))b.disabled=true;
 try{await fn()}catch(e){message(e.message);show('retry');if(e.status===409||e.status===401)show('reset')}
 finally{active=false;for(const b of document.querySelectorAll('button'))b.disabled=false}
}
function bind(id,fn){el(id).onclick=()=>run(fn)}
bind('start',async()=>{message('Đang tạo ví…');await load((await api('/demo/start',null)).data)});
bind('fund',async()=>{
 await api('/v1/clearing/'+visit.wallet+'/'+visit.request+'/request',{direction:'deposit',amount_vnd:'100000'});
 await load(visit);
});
for(const id of ['approve','reject'])bind(id,async()=>{
 await api('/demo/'+id,null,{'X-LG-Request':visit.request});await load(visit);
});
// One fixed transfer per visit. Reloads and overlapping tabs reuse the same key.
async function transfer(){
 const v=visit;
 const before=el('balance').textContent;
 const result=await api('/v1/transfers',{source_account_id:v.wallet,destination_account_id:v.recipient,amount_vnd:25000,currency:'VND'},{'Idempotency-Key':v.transfer});
 const after=await load(v);
 if(!after.items.some(t=>t.transfer_id===result.data.transfer_id))throw Error('Cần đối chiếu lại lịch sử.');
 message((result.replayed?'Máy chủ trả lại giao dịch cũ. ':'Đã ghi sổ. ')+before+' → '+money(after.balance)+' · '+after.items.length+' giao dịch chuyển đi.');
}
bind('send',transfer);bind('replay',transfer);
bind('refresh',check);bind('retry',check);
for(const id of ['end','reset'])bind(id,async()=>{
 if(id==='reset'&&!confirm('Đăng xuất phiên hiện tại trên trình duyệt này?'))return;
 await api('/v1/auth/reset',null);location.replace('/demo');
});
window.addEventListener('pagehide',()=>{show('session',false);visit=null});
window.addEventListener('pageshow',()=>run(check));
