// Run against the ready portrait in the main window or voice overlay.
async function checkMelinaBlink(page,selector) {
  const blink = page.locator(selector+' .melina-blink')
  await blink.waitFor({state:'attached'})
  await page.waitForFunction(sel=>document.querySelector(sel+' .melina-blink')?.width>1,selector)
  await blink.evaluate(el=>{
    const animation=el.getAnimations()[0]
    if(!animation||getComputedStyle(el).maskImage==='none')throw Error('Missing eyelid sprite')
    animation.pause()
    for(const [ms,opacity] of [[0,'0'],[2670,'1'],[2800,'0'],[7260,'1'],[7400,'0'],[7580,'1'],[7800,'0']]){
      animation.currentTime=ms
      if(getComputedStyle(el).opacity!==opacity)throw Error('Unexpected blink at '+ms)
    }
    animation.play()
  })
  await page.emulateMedia({reducedMotion:'reduce'})
  if(await blink.evaluate(el=>getComputedStyle(el).opacity!=='0'||el.getAnimations().length!==0))throw Error('Blink ignored reduced motion')
  await page.emulateMedia({reducedMotion:'no-preference'})
}
