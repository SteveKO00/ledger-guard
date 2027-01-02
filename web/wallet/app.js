'use strict';
const el=id=>document.getElementById(id);
let busy=false, cursor='';
function message(s){el('status').textContent=s}
function clear(){el('wallet').hidden=true;el('auth').hidden=false;for(const id of ['balances','requests','history','source'])el(id).replaceChildren();for(const id of ['password','old','new','destination','amount','funding'])el(id).value='';cursor='';el('next').disabled=true}
async function api(path,method='GET',body,id){
 const headers={'X-LG-Browser':'1'};
 if(body!==undefined)headers['Content-Type']='application/json';
 if(id)headers['Idempotency-Key']=id;
 const r=await fetch(path,{method,headers,credentials:'same-origin',cache:'no-store',redirect:'error',body:body===undefined?undefined:JSON.stringify(body)});
 const data=r.ok?await r.json():await r.json().catch(()=>({}));
 if(!r.ok){if(r.status===401)clear();const e=Error(data.code||'HTTP '+r.status);e.status=r.status;throw e}
 return data
}
function line(parent,text){const p=document.createElement('p');p.textContent=text;parent.append(p)}
async function history(next=''){
 const data=await api('/v1/transfers'+(next?'?cursor='+encodeURIComponent(next):''));
 el('history').replaceChildren();for(const row of data.items)line(el('history'),document.documentElement.lang==='vi'?new Date(row.created_at).toLocaleString('vi-VN')+' · '+BigInt(row.amount_vnd).toLocaleString('vi-VN')+' ₫ → '+row.destination_account_id+' · ID '+row.transfer_id:JSON.stringify(row));
 if(!data.items.length)line(el('history'),'No outgoing transfers');
 cursor=data.next_cursor||'';el('next').disabled=!cursor
}
async function refresh(){
 const data=await api('/v1/wallets');
 const selected=el('source').value;el('balances').replaceChildren();el('source').replaceChildren();el('requests').replaceChildren();
 for(const w of data.wallets){
  line(el('balances'),w.balance_vnd+' VND · '+(w.frozen?'Frozen':'Active')+' · '+w.id);
  const option=document.createElement('option');option.value=w.id;option.textContent=w.id;el('source').append(option);
  for(const q of w.clearing)line(el('requests'),q.direction+' '+q.amount_vnd+' VND · '+q.status+' · '+q.id)
 }
 if(data.wallets.some(w=>w.id===selected))el('source').value=selected;
 el('auth').hidden=true;el('wallet').hidden=false;await history();message('Live wallet data')
}
async function run(fn){if(busy)return;busy=true;for(const b of document.querySelectorAll('button'))b.disabled=true;try{await fn()}catch(e){message(e.message||'Unavailable')}finally{busy=false;for(const b of document.querySelectorAll('button'))b.disabled=false;el('next').disabled=!cursor}}
function creds(){const v={username:el('username').value,password:el('password').value};el('password').value='';return v}
el('credentials').onsubmit=e=>{e.preventDefault();run(async()=>{await api('/v1/auth/login','POST',creds());await refresh()})};
el('register').onclick=()=>run(async()=>{await api('/v1/auth/register','POST',creds());message('Registered. Sign in with your password.')});
el('reset').onclick=()=>run(async()=>{await api('/v1/auth/reset','POST');clear();message('Session reset')});
el('logout').onclick=()=>run(async()=>{await api('/v1/auth/logout','POST');clear();message('Signed out')});
el('refresh').onclick=()=>run(refresh);el('next').onclick=()=>run(()=>history(cursor));
// Serialize the complete operation lifecycle across same-origin tabs.
// Never queue a second click: after the first completes it could become a new payment.
async function exclusive(wallet,kind,fn){
 if(!navigator.locks||!crypto.subtle)throw Error('Safe payment retry is unavailable in this browser.');
 if(!/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/.test(wallet))throw Error('Select an owned wallet.');
 const scope=await crypto.subtle.digest('SHA-256',new TextEncoder().encode(wallet+':'+kind));
 const key='lg.intent.v1.'+Array.from(new Uint8Array(scope),b=>b.toString(16).padStart(2,'0')).join('');
 return navigator.locks.request(key,{ifAvailable:true},async lock=>{
  if(!lock)throw Error('Another tab is processing this wallet operation. Check its result before retrying.');
  // Verify ownership again after acquiring the lock; the cookie may have changed in another tab.
  const current=await api('/v1/wallets');
  if(!current.wallets.some(w=>w.id===wallet))throw Error('Wallet access changed. Refresh before retrying.');
  // Migrate existing unresolved references without discarding them.
  const legacy='lg.intent.v1.'+wallet+'.'+kind;
  const old=localStorage.getItem(legacy),saved=localStorage.getItem(key);
  if(old!==null){
   if(saved!==null&&saved!==old)throw Error('Conflicting retry references. Contact the lab operator.');
   localStorage.setItem(key,old);localStorage.removeItem(legacy);
  }
  return fn(key)
 })
}
// Keep unresolved IDs across reloads. Never store credentials or raw payment fields.
async function intent(storageKey,payload){
 const fingerprint=Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',new TextEncoder().encode(JSON.stringify(payload)))),b=>b.toString(16).padStart(2,'0')).join('');
 const raw=localStorage.getItem(storageKey);
 if(raw){
  const saved=JSON.parse(raw);
  if(!/^[0-9a-f-]{36}$/.test(saved.id)||saved.fingerprint!==fingerprint)throw Error('Unresolved request: re-enter the original fields before retrying.');
  return {id:saved.id,storageKey}
 }
 const id=crypto.randomUUID();
 localStorage.setItem(storageKey,JSON.stringify({id,fingerprint}));
 return {id,storageKey}
}
function complete(op){
 const saved=JSON.parse(localStorage.getItem(op.storageKey)||'null');
 if(!saved||saved.id!==op.id)throw Error('Retry reference changed; inspect the original outcome before retrying.');
 localStorage.removeItem(op.storageKey)
}
// A definite non-authorization business denial can be acknowledged after inspection.
// Never discard automatically after an ambiguous transport or server error.
async function acknowledge(kind){
 const wallet=el('source').value;
 await exclusive(wallet,kind,async k=>{
  if(localStorage.getItem(k)&&confirm('Only clear this retry reference after checking the original outcome in history or with the lab operator. Clearing it may allow a duplicate posting. Continue?')){localStorage.removeItem(k);message('Retry reference cleared by user')}
 })
}
el('clear-transfer').onclick=()=>run(()=>acknowledge('transfer'));
el('clear-clearing').onclick=()=>run(()=>acknowledge('clearing'));
el('transfer').onsubmit=e=>{e.preventDefault();run(async()=>{
 const raw=el('amount').value,n=Number(raw);
 if(!Number.isSafeInteger(n)||n<=0||String(n)!==raw)throw Error('Enter a positive whole VND amount within the safe integer range.');
 const body={source_account_id:el('source').value,destination_account_id:el('destination').value,amount_vnd:n,currency:'VND'};
 await exclusive(body.source_account_id,'transfer',async key=>{
  const op=await intent(key,body);
  const result=await api('/v1/transfers','POST',body,op.id);
  if(result.code!=='POSTED'||!result.transfer_id)throw Error('Uncertain transfer result. Retry with the same fields.');
  complete(op)
 });await refresh();message('Transfer posted')
})};
el('clearing').onsubmit=e=>{e.preventDefault();run(async()=>{
 const wallet=el('source').value,body={direction:el('direction').value,amount_vnd:el('funding').value};
 await exclusive(wallet,'clearing',async key=>{
  const op=await intent(key,{wallet,body});
  const result=await api('/v1/clearing/'+encodeURIComponent(wallet)+'/'+op.id+'/request','POST',body);
  if(!['PENDING','POSTED','REJECTED'].includes(result.code))throw Error('Uncertain funding result. Retry with the same fields.');
  complete(op)
 });await refresh();message('Request submitted for independent approval')
})};
el('rotate').onsubmit=e=>{e.preventDefault();run(async()=>{const body={old_password:el('old').value,new_password:el('new').value};el('old').value='';el('new').value='';await api('/v1/auth/password','POST',body);clear();message('Password changed. Sign in again.')})};
window.addEventListener('pagehide',clear);window.addEventListener('pageshow',()=>run(async()=>{
 try{await refresh()}catch(e){
  if(e.status!==401||document.documentElement.lang!=='vi')throw e;
  message('Đăng nhập hoặc đăng ký để mở ví.');
 }
}));
