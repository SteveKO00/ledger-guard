'use strict';
const el=id=>document.getElementById(id);
let busy=false, cursor='', pending={};
function message(s){el('status').textContent=s}
function clear(){el('wallet').hidden=true;el('auth').hidden=false;for(const id of ['balances','requests','history','source'])el(id).replaceChildren();for(const id of ['password','old','new','destination','amount','funding'])el(id).value='';pending={};cursor='';el('next').disabled=true}
async function api(path,method='GET',body,id){
 const headers={'X-LG-Browser':'1'};
 if(body!==undefined)headers['Content-Type']='application/json';
 if(id)headers['Idempotency-Key']=id;
 const r=await fetch(path,{method,headers,credentials:'same-origin',cache:'no-store',redirect:'error',body:body===undefined?undefined:JSON.stringify(body)});
 const data=await r.json();
 if(!r.ok){if(r.status===401)clear();const e=Error(data.code||'HTTP '+r.status);e.status=r.status;throw e}
 return data
}
function line(parent,text){const p=document.createElement('p');p.textContent=text;parent.append(p)}
async function history(next=''){
 const data=await api('/v1/transfers'+(next?'?cursor='+encodeURIComponent(next):''));
 el('history').replaceChildren();for(const row of data.items)line(el('history'),JSON.stringify(row));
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
function intent(kind,payload){const fingerprint=JSON.stringify(payload);if(pending[kind]&&pending[kind].fingerprint!==fingerprint)throw Error('Retry the original unresolved request before changing its fields.');return pending[kind]||=( {fingerprint,id:crypto.randomUUID()} )}
el('transfer').onsubmit=e=>{e.preventDefault();run(async()=>{const raw=el('amount').value;const n=Number(raw);if(!Number.isSafeInteger(n)||n<=0||String(n)!==raw)throw Error('Enter a positive whole VND amount within the safe integer range.');const body={source_account_id:el('source').value,destination_account_id:el('destination').value,amount_vnd:n,currency:'VND'};const op=intent('transfer',body);try{await api('/v1/transfers','POST',body,op.id)}catch(e){if(e.status&&e.status<500)delete pending.transfer;throw e}delete pending.transfer;await refresh();message('Transfer posted')})};
el('clearing').onsubmit=e=>{e.preventDefault();run(async()=>{const wallet=el('source').value,body={direction:el('direction').value,amount_vnd:el('funding').value};const op=intent('clearing',{wallet,body});try{await api('/v1/clearing/'+encodeURIComponent(wallet)+'/'+op.id+'/request','POST',body)}catch(e){if(e.status&&e.status<500)delete pending.clearing;throw e}delete pending.clearing;await refresh();message('Request submitted for independent approval')})};
el('rotate').onsubmit=e=>{e.preventDefault();run(async()=>{const body={old_password:el('old').value,new_password:el('new').value};el('old').value='';el('new').value='';await api('/v1/auth/password','POST',body);clear();message('Password changed. Sign in again.')})};
window.addEventListener('pagehide',clear);window.addEventListener('pageshow',()=>run(refresh));
