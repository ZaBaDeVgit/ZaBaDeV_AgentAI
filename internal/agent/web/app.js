'use strict';
const $ = id => document.getElementById(id);
const token = location.hash.slice(1) || sessionStorage.getItem('zabadev-token');
if (location.hash) { sessionStorage.setItem('zabadev-token', token); history.replaceState(null, '', '/'); }
const headers = {'X-ZaBaDeV-Token': token || '', 'Content-Type': 'application/json'};
let busy = false;
function message(role, title, text = '') {
  $('welcome').classList.add('hidden');
  const item = document.createElement('div'); item.className = 'message ' + role;
  const icon = document.createElement('div'); icon.className = 'bubble-icon'; icon.textContent = role === 'user' ? 'T' : role === 'tool' ? '⌘' : '✦';
  const body = document.createElement('div'); body.className = 'message-body';
  const heading = document.createElement('strong'); heading.textContent = title;
  const content = document.createElement('pre'); content.textContent = text;
  body.append(heading, content); item.append(icon, body); $('messages').append(item); scroll(); return content;
}
function scroll() { $('conversation').scrollTop = $('conversation').scrollHeight; }
async function status() {
 try {
  const response = await fetch('/api/status', {headers}); if (!response.ok) throw new Error('Acceso no autorizado. Abre la URL mostrada en la terminal.');
  const data = await response.json(); $('model').textContent = data.model; $('project-path').textContent = data.directory; $('project-path').title = data.directory;
  const missing = data.online && data.installed === false;
  $('status').className = 'status ' + (data.online && !missing ? 'online' : 'offline');
  $('status').innerHTML = '<i></i>' + (data.online ? (missing ? 'Modelo no descargado' : data.unverified ? 'Proveedor sin verificar' : 'Conectado') : 'Ollama desconectado');
  $('setup').classList.toggle('hidden', data.online && !missing);
  if (!data.online) { $('setup-title').textContent = 'Ollama no está en marcha'; $('setup-copy').textContent = 'En Windows, abre Ollama desde el menú Inicio y espera a que arranque. Si no se inicia, ejecuta ollama serve en otra terminal y déjala abierta. Después ejecuta ollama pull qwen2.5-coder:7b y vuelve a comprobar.'; }
  else if (missing) { $('setup-title').textContent = 'Falta descargar el modelo'; $('setup-copy').textContent = 'Ollama está conectado, pero no encuentra ' + data.model + '. Descárgalo con ollama pull ' + data.model.replace(/^ollama\//, '') + ' en otra terminal y vuelve a comprobar.'; }
 } catch (e) { $('status').className = 'status offline'; $('status').textContent = 'Sin conexión'; $('setup').classList.remove('hidden'); $('setup-title').textContent = 'No se pudo comprobar la conexión'; $('setup-copy').textContent = e.message; }
}
async function action(path, data) { const res = await fetch(path, {method:'POST', headers, body:JSON.stringify(data)}); if (!res.ok) throw new Error(await res.text()); }
async function chat(text) {
 if (busy || !text.trim()) return; busy = true; $('send').disabled = true; $('prompt').value = ''; message('user', 'Tú', text); let current = message('assistant', 'ZaBaDeV');
 try {
  const res = await fetch('/api/chat', {method:'POST', headers, body:JSON.stringify({text})}); if (!res.ok) throw new Error(await res.text());
  const reader = res.body.getReader(); const decoder = new TextDecoder(); let buffer = ''; let finished = false;
  while (true) {
   const {value, done} = await reader.read(); buffer += decoder.decode(value || new Uint8Array(), {stream:!done}).replace(/\r\n/g,'\n');
   let boundary; while ((boundary = buffer.indexOf('\n\n')) >= 0) {
    const frame = buffer.slice(0,boundary); buffer = buffer.slice(boundary+2); const kind = frame.match(/^event: (.*)$/m)?.[1]; const raw = frame.match(/^data: (.*)$/m)?.[1]; if (!kind || !raw) continue; const data = JSON.parse(raw);
    if (kind === 'delta') { current.textContent += data; scroll(); }
    else if (kind === 'approval') { $('approval-detail').textContent = data.name + '\n' + JSON.stringify(data.arguments, null, 2); $('approval').classList.remove('hidden'); scroll(); }
    else if (kind === 'tool_result') { $('approval').classList.add('hidden'); message('tool','Resultado de la herramienta',data); current = message('assistant','ZaBaDeV'); }
    else if (kind === 'error') { message('error','No se pudo completar',data); finished = true; }
    else if (kind === 'done') finished = true;
   }
   if (done) { if (!finished) throw new Error('La conexión se interrumpió. Inténtalo de nuevo.'); break; }
  }
 } catch (e) { message('error','No se pudo completar',e.message); }
 finally { $('approval').classList.add('hidden'); busy = false; $('send').disabled = false; $('prompt').focus(); status(); }
}
$('chat-form').addEventListener('submit',e=>{e.preventDefault();chat($('prompt').value)});
$('prompt').addEventListener('keydown',e=>{if(e.key==='Enter'&&!e.shiftKey&&!e.isComposing){e.preventDefault();chat($('prompt').value)}});
document.querySelectorAll('[data-prompt]').forEach(b=>b.addEventListener('click',()=>chat(b.dataset.prompt)));
for (const [id,allow] of [['allow',true],['deny',false]]) $(id).addEventListener('click',async()=>{ $('allow').disabled=true; $('deny').disabled=true; try {await action('/api/approval',{allow}); $('approval').classList.add('hidden')} catch(e){message('error','Error',e.message)} finally {$('allow').disabled=false; $('deny').disabled=false} });
$('new-chat').addEventListener('click',async()=>{if(busy) return; try {await action('/api/reset',{});$('messages').replaceChildren();$('welcome').classList.remove('hidden')} catch(e){message('error','Error',e.message)}});
$('refresh').addEventListener('click',status); $('setup-refresh').addEventListener('click',status); status();
