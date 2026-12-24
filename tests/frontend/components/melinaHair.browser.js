// Run in the isolated overlay. Seek the animation clock instead of relying on wall time.
async function checkHair(page) {
  await page.waitForSelector('.melina-art .hair .left')
  await page.evaluate(async()=>{
    const locks=[...document.querySelectorAll('.hair img')]
    await Promise.all(locks.map(el=>el.decode()))
    if(locks.length!==2||document.querySelector('.melina-base').getAnimations().length||locks[0].src!==locks[1].src) throw Error('Expected a fixed crown')
    for(const el of locks){
      const a=el.getAnimations()[0]
      a.pause()
      const transform=ms=>{
        a.currentTime=ms
        return getComputedStyle(el).transform
      }
      if(transform(0)!==transform(40)||transform(40)===transform(43))throw Error('Expected 24 fps cuts')
      if(transform(0)!==transform(8000))throw Error('Unexpected gap at loop boundary')
    }
    const blink=document.querySelector('.melina-blink')
    const b=blink.getAnimations()[0]
    b.pause()
    for(let ms=2590;ms<2810;ms+=4){
      b.currentTime=ms
      if(!['0','1'].includes(getComputedStyle(blink).opacity))throw Error('Interpolated blink')
    }
  })
  await page.emulateMedia({reducedMotion:'reduce'})
  await page.waitForFunction(()=>document.querySelector('.hair .left').getAnimations().length===0)
  await page.emulateMedia({reducedMotion:'no-preference'})
  await page.waitForFunction(()=>document.querySelector('.hair .left').getAnimations().length===1)
}
