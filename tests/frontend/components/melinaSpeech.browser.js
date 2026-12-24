// Run in an isolated assistant webview with no call in progress.
async function checkMelinaSpeech() {
  const api = window.go.desktop.Melina
  const execute = api.Execute
  const lips = document.querySelector('.melina-lips')
  const pause = (ms) => new Promise((resolve) => setTimeout(resolve, ms))
  let outputLevel = 0.8
  api.Execute = async (name) => {
    if (name === 'voice.state') {
      return { status: 'connected', speaking: outputLevel > 0, muted: false, inputLevel: 0, outputLevel }
    }
  }
  try {
    document.querySelector('.provider-toggle').click()
    await pause(30)
    document.querySelector('.call.codex').click()
    await pause(150)
    if (document.querySelectorAll('.melina-meter').length !== 2) throw Error('Expected both meters')
    const samples = []
    for (let i = 0; i < 30; i++) {
      await pause(40)
      samples.push(getComputedStyle(lips).opacity)
    }
    if (lips.width <= 1 || samples.filter((s,i) => s === "0" && samples[i-1] === "1").length < 2) throw Error("Missing speech alternations")
    outputLevel = 0
    await pause(150)
    if (getComputedStyle(lips).opacity !== '0') throw Error('Expected closed lips in silence')
  } finally {
    document.querySelector('.hangup')?.click()
    await pause(40)
    api.Execute = execute
  }
}
