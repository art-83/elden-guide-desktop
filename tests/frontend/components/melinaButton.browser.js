// Run in the main webview with the launcher available.
async function checkMelinaButton() {
  const button = document.querySelector('.melina-button')
  const game = document.querySelector('.launcher button')
  const rect = button.getBoundingClientRect()
  const play = game.getBoundingClientRect()
  if (rect.right !== play.right || rect.bottom >= play.top || rect.width !== rect.height) {
    throw Error('Expected a round button above the game launcher')
  }
  if (button.draggable || getComputedStyle(button).cursor !== 'pointer' ||
    document.elementFromPoint(rect.x+rect.width/2,rect.y+rect.height/2)!==button) {
    throw Error('Melina button is not clickable')
  }
  const api=window.go.functions.FunctionInterface
  const execute=api.Execute
  const calls=[]
  try {
    api.Execute=(name,args)=> {
      if(name!=='voice.open')return execute(name,args)
      calls.push(name)
      return Promise.resolve()
    }
    button.click()
    await Promise.resolve()
    if(calls.length!==1)throw Error('Expected exactly one open request')
  } finally {
    api.Execute=execute
  }
}
