'use strict'
const portraits = /* PORTRAITS */
const $ = s => document.querySelector(s)
const $$ = s => [...document.querySelectorAll(s)]
const catalog = /* CATALOG */
const dict={
 home:['首页','Home'],models:['模型广场','Models'],usage:['用量查询','Usage'],docs:['接入文档','API docs'],
 login:['登录控制台','Log in'],start:['开始接入','Get started'],read:['查看文档','Read docs'],all:['查看全部','View all'],
 title:['一套 API','One API.'],title2:['连接多种模型','Many models.'],close:['关闭','Close'],language:['简体中文','English'],
 switch:['切换至 ','Switch to '],info:['了解 ','Learn about '],menu:['菜单','Menu'],nav:['导航','Navigation'],
 choose:['选择模型','Select a model'], gallery:['模型回廊','Model gallery'],carousel:['轮播','carousel'],copy:['复制','Copy'],
 copied:['已复制','Copied'], manual:['请手动复制','Select and copy'], key:['管理密钥','Manage keys'],details:['查看模型广场','Open models'],
 guide:['快速接入','Quick start'], types:['全部角色','All characters'],selected:['当前模型','Selected model'],
 note:['可用版本、价格和具体能力以模型广场为准。','See Models for available versions, pricing and capabilities.']
}
let language=0, active=1
const t=k=>dict[k][language]
const htmlIcon=(key,ui=true)=>'<svg aria-hidden="true" class="'+(ui?'ic':'mark')+'"><use href="#'+(ui?'':'m-')+key+'"/></svg>'
const badge=m=>htmlIcon(m[0],false)
const appOrigin=location.protocol==='file:'?'https://api.yuanxinai.xyz':''
const route=path=>appOrigin+path
if(appOrigin) for(const link of $$('a[href^="/"]'))link.href=route(link.getAttribute('href'))
const popup=$('#popup'), panel=$('#panel'), doors=$('#doors'), langButton=$('#language'), nav=$('#mainnav'), toggle=$('#toggle')
const index=k=>((k%catalog.length)+catalog.length)%catalog.length
const thumb=m=>'<img alt="" src="'+portraits[m[0]]+'">'
const doorPath='M150 0C84 29 0 66 0 155V575Q80 582 150 606Q220 582 300 575V155C300 66 216 29 150 0Z'
function archShape(id){
 return '<svg viewBox="0 0 300 600" class="frame" aria-hidden="true"><defs>'+
 '<clipPath id="clip'+id+'"><path d="'+doorPath+'"/></clipPath>'+
 '<linearGradient id="edge'+id+'" x2=".8" y2="1"><stop stop-color="#b6885c"/><stop offset=".31" stop-color="#ffebbb"/><stop offset=".55" stop-color="#b38562"/><stop offset=".8" stop-color="#ffeabe"/><stop offset="1" stop-color="#c99369"/></linearGradient>'+
 '<linearGradient id="shadow'+id+'" x2="0" y2="1"><stop stop-color="#0a0e2e" stop-opacity=".29"/><stop offset=".27" stop-color="#101637" stop-opacity="0"/><stop offset=".47" stop-color="#101637" stop-opacity="0"/><stop offset=".73" stop-color="#10142d" stop-opacity=".77"/><stop offset=".97" stop-color="#0c1129"/></linearGradient></defs>'+
 '<g stroke="url(#edge'+id+')" fill="#10142d" stroke-width="1.7"><path d="'+doorPath+'" transform="translate(-9 -10) scale(1.06 1.034)"/><path d="'+doorPath+'" stroke-width="2.5" transform="translate(-4.5 -5) scale(1.03 1.017)"/></g>'+
 '<g clip-path="url(#clip'+id+')"><image href="'+portraits[id]+'" width="300" height="607" preserveAspectRatio="xMidYMin slice"/><path d="'+doorPath+'" fill="url(#shadow'+id+')"/></g>'+
 '<path d="'+doorPath+'" fill="none" stroke="#ffdfa7" stroke-width="1.4"/><path d="'+doorPath+'" fill="none" stroke="#ffdfa790" transform="translate(5 6) scale(.967 .98)"/>'+
 '<g stroke="#f6d7a2" fill="#0f162c" stroke-width="1.5"><path d="M150 -22l7 12-7 12-7-12Z M-6 140l5 11-5 11-5-11Z M306 140l5 11-5 11-5-11Z"/><path fill="#f6d7a2" d="M150 -17l2 7-2 7-2-7Z M150 606l4 9-4 9-4-9Z"/></g></svg>'
}
doors.innerHTML=catalog.map(([id,label],i)=>'<button class="door unseen" data-id="'+id+'" data-model="'+i+'">'+archShape(id)+'<span class="label"><span class="badge">'+htmlIcon(id,false)+'</span>'+label+'</span></button>').join('')
const choices=$('#choices')
choices.innerHTML=catalog.map((m,i)=>'<button class="choice" data-model="'+i+'">'+badge(m)+m[1]+'</button>').join('')
const cards=$$('.door'), tabs=$$('.choice'), reduced=matchMedia('(prefers-reduced-motion: reduce)')
const summaryZh=$('#summary').innerHTML
let position=active, frame=0
function updateSelection(){
 const left=index(active-1),right=index(active+1)
 for(const [i,b] of cards.entries()){
  const side=i===active?'center':i===left?'left':i===right?'right':'unseen'
  b.className='door '+side
  b.inert=side==='unseen'
  b.setAttribute('aria-label',t(i===active?'info':'switch')+catalog[i][1])
  tabs[i].setAttribute('aria-pressed',i===active)
 }
}
// Keep each portrait mounted. Only its position on the circular track changes.
const relative=d=>d-Math.round(d/catalog.length)*catalog.length
function renderTrack(value){
 position=value
 const next=index(Math.round(value))
 if(next!==active){active=next;updateSelection()}
 for(const [i,card] of cards.entries()){
  const offset=relative(i-value), distance=Math.abs(offset)
  if(distance>=2){card.hidden=true;continue}
  card.hidden=false
  const side=Math.min(1,distance), outside=distance-side
  const x=Math.sign(offset)*(88*side+46*outside)
  card.style.transform='translate('+x+'%,'+(1+3*distance)+'%) scale('+(1-.26*side-.16*outside)+')'
  card.style.opacity=1-outside
 }
}
function finishMove(target,focus){
 frame=0
 renderTrack(index(target))
 doors.setAttribute('aria-busy','false')
 $('#announcement').textContent=t('selected')+' '+catalog[active][1]
 if(focus)cards[active].focus({preventScroll:true})
 if(choices.scrollWidth>choices.clientWidth){
  const bar=choices.getBoundingClientRect(), tab=tabs[active].getBoundingClientRect()
  if(tab.left<bar.left||tab.right>bar.right-16){
   choices.scrollBy({left:tab.left-bar.left+(tab.width-bar.width)/2,behavior:reduced.matches?'instant':'smooth'})
  }
 }
}
function selectModel(target,focus=false){
 cancelAnimationFrame(frame)
 // Footer targets are absolute. Swipes and side cards can move one slot across either end.
 const from=active+relative(position-active), delta=target-from, steps=Math.abs(delta)
 if(reduced.matches||steps<.001)return finishMove(target,focus)
 doors.setAttribute('aria-busy','true')
 const start=performance.now(), duration=300+155*steps
 function animate(now){
  const progress=Math.max(0,(now-start)/duration)
  if(progress>=1||reduced.matches)return finishMove(target,focus)
  const eased=steps<=1 ? 1-(1-progress)**3 : progress-Math.sin(2*Math.PI*progress)/(3*Math.PI)
  renderTrack(from+delta*eased)
  frame=requestAnimationFrame(animate)
 }
 frame=requestAnimationFrame(animate)
}
function setLanguage(lang){
 language=lang==='en'?1:0
 document.documentElement.lang=language?'en':'zh-CN'
 document.title=language?'Yuanxin AI · Model Gallery':'元欣 AI · 星穹回廊'
 for(const el of $$('[data-t]'))el.textContent=t(el.dataset.t)
 for(const el of $$('[data-lang]'))el.setAttribute('aria-pressed',el.dataset.lang===lang)
 for(const [selector,key] of [['.dismiss','close'],['#toggle','menu'],['#mainnav','nav'],['#choices','choose'],['#arch','gallery']])$(selector).setAttribute('aria-label',t(key))
 $('#arch').setAttribute('aria-roledescription',t('carousel'))
 $('#language span').textContent=t('language')
 langButton.setAttribute('aria-label',t('language'))
 $('#summary').innerHTML=language?'Connect GPT, Claude, Gemini and more through one API. Manage keys, usage and costs in one place.':summaryZh
 updateSelection()
 if(!frame)finishMove(active,false)
}
function closeMenus(){
 $('#languages').hidden=true
 langButton.setAttribute('aria-expanded',false)
 nav.classList.remove('open')
 toggle.setAttribute('aria-expanded',false)
 $('#toggle use').setAttribute('href','#menu')
}
function showPanel(contents){
 if(frame){cancelAnimationFrame(frame);finishMove(active,false)}
 closeMenus()
 panel.innerHTML=contents
 if(!popup.open)popup.showModal()
 popup.scrollTop=0
 $('.dismiss').focus({preventScroll:true})
}
const overline=name=>'<div class="eyebrow"><i></i>'+name+'</div>'
const cta=(routePath,key)=>'<a class="btn prime" href="'+route(routePath)+'">'+t(key)+htmlIcon('arrow')+'</a>'
function guide(){
 const lines=language?['Create an API key for your project in <a href="'+route('/keys')+'">Keys</a>.','Set the base URL in your OpenAI-compatible client.','Copy an available model ID from <a href="'+route('/model-plaza')+'">Models</a> and enter it in your client.']:['在控制台的<a href="'+route('/keys')+'">密钥管理</a>中，为项目创建一把 API 密钥。','在兼容 OpenAI 的客户端中填入以下接口地址。','到<a href="'+route('/model-plaza')+'">模型广场</a>查看可用模型，复制模型 ID 并填入客户端。']
 showPanel(overline('API GUIDE')+'<h2 id="popTitle">'+t('guide')+'</h2><ol><li>'+lines[0]+'</li><li>'+lines[1]+'<div id="address"><code>https://api.yuanxinai.xyz/v1</code><button id="copy" aria-live="polite">'+t('copy')+'</button></div></li><li>'+lines[2]+'</li></ol><div class="buttons">'+cta('/keys','key')+'</div>')
 $('#copy').onclick=async()=>{
  const b=$('#copy'), code=$('#address code')
  try{await navigator.clipboard.writeText(code.textContent);b.textContent=t('copied')}
  catch{const range=document.createRange();range.selectNodeContents(code);const s=getSelection();s.removeAllRanges();s.addRange(range);b.textContent=t('manual')}
 }
}
function showAll(){
 showPanel(overline('MODEL GALLERY')+'<h2 id="popTitle">'+t('types')+'</h2><div class="catalog">'+catalog.map((m,i)=>'<button data-model="'+i+'" aria-pressed="'+(i===active)+'">'+thumb(m)+m[1]+'</button>').join('')+'</div><p>'+t('note')+'</p><div class="buttons">'+cta('/model-plaza','details')+'</div>')
}
function showProfile(){
 const m=catalog[active]
 showPanel(overline('MODEL PROFILE')+'<div class="profile">'+thumb(m)+'<div><h2 id="popTitle">'+badge(m)+m[1]+'</h2><p>'+m[language+2]+'</p><p>'+t('note')+'</p></div></div><div class="buttons">'+cta('/model-plaza','details')+'<button id="guide" class="btn">'+t('docs')+'</button></div>')
 $('#guide').onclick=guide
}
$('#all').onclick=showAll
for(const el of $$('.docs'))el.onclick=guide
$('.dismiss').onclick=()=>popup.close()
popup.addEventListener('click',e=>{if(e.target===popup)popup.close()})
function choose(event){
 const b=event.target.closest('[data-model]')
 if(!b)return
 const i=+b.dataset.model
 if(popup.open){popup.close();selectModel(i,true);return}
 if(i===active&&!frame){showProfile();return}
 const isDoor=b.classList.contains('door')
 selectModel(isDoor?active+relative(i-active):i,isDoor&&event.detail===0)
}
choices.onclick=choose
panel.onclick=choose
let downAt,ignoreUntil=0
const arch=$('#arch')
arch.addEventListener('pointerdown',e=>{if(e.isPrimary)downAt=[e.clientX,e.clientY]})
arch.addEventListener('pointercancel',()=>downAt=null)
arch.addEventListener('pointerup',e=>{
 if(!downAt||!e.isPrimary)return
 const dx=e.clientX-downAt[0],dy=e.clientY-downAt[1]
 downAt=null
 if(Math.abs(dx)>32&&Math.abs(dx)>Math.abs(dy)*1.4){
  ignoreUntil=performance.now()+360
  selectModel(active-Math.sign(dx))
 }
})
arch.addEventListener('dragstart',e=>e.preventDefault())
arch.addEventListener('click',e=>{if(performance.now()>ignoreUntil||e.detail===0)choose(e)})
document.addEventListener('keydown',e=>{
 if(popup.open)return
 if(e.key==='Escape'){if(nav.classList.contains('open'))toggle.focus();if(!$('#languages').hidden)langButton.focus();closeMenus()}
 if(!$('#languages').hidden||nav.classList.contains('open')||e.metaKey||e.ctrlKey||e.altKey)return
 if(['ArrowRight','ArrowLeft'].includes(e.key)){
  e.preventDefault()
  selectModel(active+(e.key==='ArrowRight'?1:-1),true)
 }
})
document.addEventListener('click',e=>{
 if(e.target.closest('#language')){
  const open=$('#languages').hidden;closeMenus()
  $('#languages').hidden=!open;langButton.setAttribute('aria-expanded',open)
 }else if(e.target.closest('#toggle')){
  const open=!nav.classList.contains('open');closeMenus()
  nav.classList.toggle('open',open);toggle.setAttribute('aria-expanded',open)
  $('#toggle use').setAttribute('href',open?'#close':'#menu')
  if(open)nav.querySelector('a').focus()
 }else{
  const item=e.target.closest('[data-lang]')
  if(item){setLanguage(item.dataset.lang);langButton.focus()}
  closeMenus()
 }
})
setLanguage('zh')
