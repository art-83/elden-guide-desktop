// Run in an isolated Playwright page with the built app served at url.
async function checkExploration(page, url) {
  await page.addInitScript(() => {
    let mode = 'silent'
    let offset = 0
    const now = Date.now
    Date.now = () => now() + offset
    const interval = window.setInterval.bind(window)
    window.setInterval = (fn, ms) => {
      if (ms !== 2500) return interval(fn, ms)
      window.sample = async () => { offset += 20000; await fn() }
      return 0
    }
    window.local = false
    window.spoken = []
    Object.defineProperty(window,'speechSynthesis',{value:{
      getVoices:()=>[{localService:window.local,lang:'pt-BR'}],
      speak:u=>window.spoken.push(u.text),
      cancel:()=>window.cancelled=true,
    }})
    window.SpeechSynthesisUtterance=class {constructor(text){this.text=text}}
    window.go={desktop:{Melina:{Execute:async(name,args)=>{
      if(name==='voice.state')return {status:'connected',inputLevel:window.level||0,outputLevel:0,speaking:false,muted:false}
      if(name==='voice.start'||name==='voice.stop')return
      if(name!=='world.exploration')throw Error(name)
      if(typeof args[0]==='string')mode=args[0]
      const suggestion=args[0]===true?{title:'Stone',translation:'Pedra',direction:'W',category:'Upgrade Materials'}:undefined
      return {mode,slot:null,characters:[{slot:1,name:'Hero',level:25}],suggestion}
    }}}}
  })
  await page.goto(url)
  const tick=()=>page.evaluate(()=>window.sample())
  await page.waitForSelector('.radar')
  await tick()
  if(await page.locator('.hint').count()) throw Error('silent mode showed a hint')
  await page.click('.radar')
  await page.click('.radar-menu > button:text("Discreto")')
  await tick()
  await page.waitForSelector('.hint:text("Pedra")')
  await page.click('.hint')
  await page.click('.radar')
  await page.click('.radar-menu > button:text("Assistido")')
  await page.click('.provider-toggle')
  await page.click('.codex')
  await page.waitForSelector('.hangup')
  await tick()
  await page.waitForSelector('.hint')
  if(await page.evaluate(()=>window.spoken.length))throw Error('used a remote voice')
  await page.click('.hint')
  await page.evaluate(()=>window.local=true)
  await tick()
  if(await page.evaluate(()=>window.spoken.length)!==1)throw Error('missing local voice')
  await page.evaluate(()=>window.level=1)
  await page.waitForFunction(()=>window.cancelled)
  await tick()
  if(await page.evaluate(()=>window.spoken.length)!==1)throw Error('interrupted speech')
  await page.setViewportSize({width:200,height:180})
  const bar=await page.locator('.melina-actions').boundingBox()
  if(bar.x<0||bar.x+bar.width>200)throw Error('controls overflow')
}
