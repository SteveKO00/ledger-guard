'use strict';
const el=id=>document.getElementById(id);
const sections=['overview','clients','wallets','transfers','wallet_controls','clearing','risk','investigations','reconciliation','audit'];
let key='',role='',section='overview',cursor='',generation=0;
function reset(){generation++;key='';role='';cursor='';el('key').value='';el('records').replaceChildren();el('next').disabled=true;el('nav').replaceChildren();el('status').textContent='Access cleared'}
async function request(path,method='GET',body){
 const requestGeneration=generation;
 const options={method,headers:{'X-API-Key':key},cache:'no-store',redirect:'error',credentials:'omit'};
 if(body!==undefined){options.headers['Content-Type']='application/json';options.body=JSON.stringify(body)}
 const r=await fetch(path,options);if(!r.ok){if(requestGeneration===generation&&(r.status===401||r.status===403))reset();throw Error('Request failed: HTTP '+r.status)}return r.json()
}
function button(label,fn){const b=document.createElement('button');b.type='button';b.textContent=label;b.onclick=fn;return b}
async function act(path,body){if(role!=='admin'||!key||!confirm('Submit '+path+'?'))return;const g=generation;try{const data=await request(path,'POST',body);if(g!==generation)return;el('status').textContent=data.code;await load()}catch(e){if(g===generation)el('status').textContent=e.message}}
function actions(row){
 const cell=document.createElement('td');if(role!=='admin')return cell;
 const id=encodeURIComponent(row.id),wallet=encodeURIComponent(row.wallet||'');
 const add=(label,path,body)=>cell.append(button(label,()=>act(path,body)));
 if(section==='clients'&&row.identity_state==='active')add('Lock','/v1/admin/identities/'+id+'/lock');
 if(section==='clients'&&row.identity_state==='locked')add('Unlock','/v1/admin/identities/'+id+'/unlock');
 if(['wallet_controls','clearing','investigations'].includes(section)&&row.approved===null&&Date.parse(row.expires_at)>Date.now()){
   for(const d of ['approve','reject']){
     if(section==='wallet_controls')add(d,'/v1/wallets/'+wallet+'/'+(row.desired?'freeze':'unfreeze')+'/'+id+'/'+d);
     if(section==='clearing')add(d,'/v1/clearing/'+wallet+'/'+id+(row.reversal_of?'/reverse/'+encodeURIComponent(row.reversal_of):'')+'/'+d,{direction:row.direction,amount_vnd:row.amount_vnd});
     if(section==='investigations')add(d,'/v1/admin/risk/'+encodeURIComponent(row.alert_id)+'/investigation/'+id+'/'+d)
   }
 }
 if(section==='risk'&&!row.disposition){for(const d of ['false_positive','escalate'])add(d,'/v1/admin/risk/'+id+'/review/'+d)}
 if(section==='risk'&&row.disposition==='escalate')cell.append(button('Request investigation freeze',()=>act('/v1/admin/risk/'+id+'/investigation/'+crypto.randomUUID()+'/request')));
 return cell
}
async function load(next=''){
 if(!key)return;const g=++generation;el('records').replaceChildren();el('next').disabled=true;el('heading').textContent=section.replaceAll('_',' ');el('status').textContent='Loading…';
 try{
   const path=section==='risk'||section==='reconciliation'?'/v1/admin/'+section:'/v1/admin/operations/'+section;
   const data=await request(path+(next?'?cursor='+encodeURIComponent(next):''));
   if(g!==generation)return;if(data.role)role=data.role;
   const rows=data.items;cursor=data.next_cursor||'';el('next').disabled=!cursor;
   if(section==='overview'){const dl=document.createElement('dl');for(const [k,v] of Object.entries(rows[0])){const div=document.createElement('div'),dt=document.createElement('dt'),dd=document.createElement('dd');dt.textContent=k.replaceAll('_',' ');dd.textContent=String(v);div.append(dt,dd);dl.append(div)}el('records').append(dl)}
   else if(rows.length){const table=document.createElement('table'),head=document.createElement('tr'),fields=Object.keys(rows[0]);for(const name of [...fields,'actions']){const th=document.createElement('th');th.textContent=name;head.append(th)}table.append(head);for(const row of rows){const tr=document.createElement('tr');for(const k of fields){const td=document.createElement('td');td.textContent=String(row[k]??'—');tr.append(td)}tr.append(actions(row));table.append(tr)}el('records').append(table)}
   else el('records').textContent='No records';
   el('status').textContent='Live data · '+role+' · '+new Date().toLocaleTimeString()
 }catch(e){if(g===generation){el('status').textContent=e.message;el('records').replaceChildren()}}
}
el('login').onsubmit=async e=>{e.preventDefault();const supplied=el('key').value;reset();key=supplied;section='overview';const expected=generation+1;await load();if(expected!==generation)return;if(!role){reset();el('status').textContent='Access denied or unavailable';return}for(const s of sections)el('nav').append(button(s.replaceAll('_',' '),()=>{section=s;load()}))};
el('logout').onclick=reset;el('next').onclick=()=>load(cursor);window.addEventListener('pagehide',reset);
