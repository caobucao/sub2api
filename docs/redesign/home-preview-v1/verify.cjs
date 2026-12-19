const {chromium}=require("playwright"),path=require("node:path"),{pathToFileURL}=require("node:url"),assert=require("node:assert/strict")
const target=process.argv.includes('--online')?'https://api.yuanxinai.xyz/testHome':pathToFileURL(path.join(__dirname,"testHome.html")).href
;(async()=>{
const browser=await chromium.launch({channel:'chrome',headless:true})
try{
const page=await browser.newPage({viewport:{width:1600,height:1000},hasTouch:true})
page.setDefaultTimeout(4200)
const errors=[]
page.on('pageerror',e=>{errors.push(e.message);console.log(e.message)})
page.on('console',m=>{if(m.type()==='error'){errors.push(m.text().slice(0,200));console.log(m.text().slice(0,200))}})
const response=await page.goto(target)
console.log(target,response.status())
assert.equal(response.status(),200)
const shot=filename=>page.screenshot({path:path.join(__dirname,filename+'.png'),fullPage:true})
const labels=['GPT','Claude','Gemini','Grok','Deepseek','GLM','Kimi','MiniMax']
const ids=labels.map(label=>label.toLowerCase())
const checkOrder=async selector=>{
 const entries=await page.locator(selector).evaluateAll(nodes=>nodes.map(el=>[
  Number(el.dataset.model),el.textContent.trim(),el.dataset.id||el.textContent.trim().toLowerCase()
 ]))
 assert.deepEqual(entries,ids.map((id,i)=>[i,labels[i],id]),selector+' order')
}
const waitForModel=async i=>{
 await page.locator('#doors[aria-busy="false"] .door.center[data-id="'+ids[i]+'"]').waitFor()
 await page.locator('.choice[data-model="'+i+'"][aria-pressed="true"]').waitFor({state:'attached'})
}
const jump=async (from,to)=>{
 await page.evaluate(()=>{
  const nodes=document.querySelector('#doors')
  const trace=window.centerTrace=[nodes.querySelector('.door.center').dataset.id]
  window.traceObserver=new MutationObserver(()=>{
   const id=nodes.querySelector('.door.center')?.dataset.id
   if(id&&id!==trace.at(-1))trace.push(id)
  })
  window.traceObserver.observe(nodes,{attributes:true,attributeFilter:['class'],subtree:true})
 })
 await page.click('.choice[data-model="'+to+'"]')
 await waitForModel(to)
 const trace=await page.evaluate(()=>{window.traceObserver.disconnect();return window.centerTrace})
 console.log('Carousel',trace.join(' → '))
 const step=Math.sign(to-from)
 assert.deepEqual(trace,Array.from({length:Math.abs(to-from)+1},(_,k)=>ids[from+k*step]))
}
await checkOrder('.choice')
await checkOrder('.door')
await waitForModel(1)
assert.equal(await page.locator('.door.left').getAttribute('data-id'),'gpt')
assert.equal(await page.locator('.door.right').getAttribute('data-id'),'gemini')
assert.match((await page.textContent('#summary')).replace(/\s/g,''),/GPT、Claude、和Gemini等/)
for(const [selector,attr] of [['.wordmark img','src'],['link[rel="icon"]','href']]){
 const valid=await page.locator(selector).evaluate(async(el,attr)=>{
  const src=el.getAttribute(attr)
  if(!src?.startsWith('data:image/png'))return false
  const img=new Image()
  img.src=src
  await img.decode()
  return img.naturalWidth>0&&img.naturalHeight>0
 },attr)
 assert.ok(valid,selector+' should contain a decodable inline PNG')
}
await shot('desktop')
await page.click('.door.left')
await waitForModel(0)
await page.keyboard.press('ArrowRight')
await waitForModel(1)
await page.click('.door.center')
assert.equal((await page.textContent('#popTitle')).trim(),'Claude')
await page.click('#guide')
await page.locator('#address code').waitFor()
await page.keyboard.press('Escape')
await page.click('#all')
await checkOrder('.catalog button')
await page.click('.catalog button[data-model="0"]')
await waitForModel(0)
await jump(0,7)
await jump(7,1)
await page.click('#language')
await page.click('[data-lang=en]')
assert.equal(await page.textContent('h1 span'),'One API.')
assert.match(await page.textContent('#summary'),/GPT.*Claude.*Gemini/)
for(let [width,height] of [[1366,768],[1024,768],[844,390],[768,1024],[390,844],[320,640]]){
 await page.setViewportSize({width,height})
 const dims=await page.evaluate(()=>[document.documentElement.scrollWidth,document.documentElement.scrollHeight,document.querySelector('header').scrollWidth,document.querySelector('.strip').scrollWidth])
 console.log('English',width,height,dims)
 assert.ok(dims[0]<=width&&dims[2]<=width&&dims[3]<=width,'horizontal overflow at '+width)
 if(width===390)await shot('mobile-en')
}
await page.setViewportSize({width:390,height:844})
await page.tap('#language')
await page.tap('[data-lang=zh]')
await page.mouse.move(0,0)
await shot('mobile')
assert.equal(await page.locator('#language svg:first-child use').isVisible(),true)
await page.tap('#all')
await page.tap('.catalog button[data-model="4"]')
await waitForModel(4)
await shot('long')
await page.tap('#all')
await page.tap('.catalog button[data-model="1"]')
await waitForModel(1)
await page.tap('#toggle')
await page.tap('nav .docs')
await page.locator('#address code').waitFor()
await page.tap('.dismiss')
const center=await page.locator('.door.center').boundingBox()
const x=center.x+center.width*.5,y=center.y+center.height*.5
await page.mouse.move(x,y)
await page.mouse.down()
await page.mouse.move(x-84,y,{steps:6})
await page.mouse.up()
await waitForModel(2)
await page.tap('#all')
await shot('gallery')
await page.tap('.catalog button[data-model="3"]')
await waitForModel(3)
await page.emulateMedia({reducedMotion:'reduce'})
assert.equal(await page.locator('.ring').evaluate(el=>getComputedStyle(el).animationName),'none')
await page.tap('.choice[data-model="7"]')
await waitForModel(7)
assert.deepEqual(errors,[])
console.log("Preview interaction checks passed")
}finally{await browser.close()}
})().catch(e=>{console.error(e);process.exitCode=1})
