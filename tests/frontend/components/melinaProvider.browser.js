// Run in an idle assistant webview with no active calls.
async function checkMelinaProvider() {
  const api = window.go.desktop.Melina
  const execute = api.Execute
  const requests = []
  const click = async selector => {
    document.querySelector(selector).click()
    await new Promise(resolve=>setTimeout(resolve,45))
  }
  try {
    api.Execute = async (name,args) => {
      requests.push([name,args[1]])
      throw Error('Call failed')
    }
    for (let i=0;i<3;i++){
      await click('.provider-toggle')
      if (!document.querySelector('.call.codex')||!document.querySelector('.antigravity img')?.naturalWidth) throw Error('Missing provider')
      await click('.dismiss')
      if(document.querySelector('.call')||!document.querySelector('.provider-toggle'))throw Error('Overlapping controls')
    }
    await click('.provider-toggle')
    await click('.antigravity')
    if (JSON.stringify(requests) !== '[["voice.start","antigravity"]]' || !document.querySelector('#melina [role=alert]') ||
      document.querySelector('.hangup')) throw Error('Unexpected audio fallback')
  } finally {
    api.Execute = execute
  }
}
