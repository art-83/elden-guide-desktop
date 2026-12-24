import { portraitSizes } from '../../../src/views/utils/portrait.ts'

Deno.test('Small portraits reduce progressively to the physical display resolution', () => {
  for (
    const [width, ratio, target] of [[146, 1, 146], [83, 2, 166], [
      288,
      1.25,
      360,
    ], [1500, 1, 1254]]
  ) {
    const sizes = portraitSizes(1254, width, ratio)
    if (sizes.at(-1) !== target) throw Error('Incorrect pixel density')
    let previous = 1254
    for (const size of sizes) {
      if (size > previous || size * 2 < previous) {
        throw Error('Excessive downsampling')
      }
      previous = size
    }
  }
})

Deno.test('Hidden or unloaded portraits defer rendering', () => {
  if (portraitSizes(1254, 0, 1).length || portraitSizes(0, 100, 1).length) {
    throw Error('No pixels available')
  }
})

import {hairFrames,hairFPS,loopSeconds} from '../../../src/views/utils/hair.ts'

Deno.test('Hair cels hold at 24 fps with independent locks and a seamless loop',()=>{
 const left=hairFrames('left'), right=hairFrames('right')
 if(hairFPS!==24||left.length!==loopSeconds*24+1||right.length!==left.length)throw Error('Wrong frame count')
 for(const frames of [left,right]){
 if(frames[0].transform!==frames.at(-1)?.transform)throw Error('Loop discontinuity')
 for(const [index,frame] of frames.entries()){
 if(frame.easing!=='steps(1, end)'||Math.abs(frame.offset*loopSeconds*24-index)>1e-6)throw Error('Interpolated frame')
 }
 }
 if(left.every((frame,i)=>frame.transform===right[i].transform))throw Error('Locks should move independently')
})
