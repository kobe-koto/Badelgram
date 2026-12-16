const app = window.Telegram?.WebApp
const challenge = new URLSearchParams(location.search).get('challenge')
const element = id => document.getElementById(id)
const error = element('error')
let finished = false
let sending = false
let countdown
let level
let selected
let turnstileWidget

function finish(title, message) {
  finished = true
  clearInterval(countdown)
  element('timer').textContent = ''
  element('title').textContent = title
  element('status').textContent = message
  element('methods').hidden = true
  element('close').hidden = !app
}

element('close').onclick = () => app.close()

function expire() {
  finish('本次验证已结束', '如果还未通过，请返回私聊发送 /retry 重新验证。')
}

async function request(method, answer) {
  const response = await fetch('api', {
    method: 'POST',
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify({initData: app.initData, challenge, method, level, answer})
  })
  if (response.status === 410 || response.status === 401) expire()
  if (response.status === 422) throw new Error(method === 'sudoku' ? '答案有误，请检查盘面。' : '验证未通过，请重试或换一种方式。')
  if (!response.ok) throw new Error('暂时无法验证，请稍后重试。')
  if (response.status !== 204) return response.json()
}

async function submit(method, answer) {
  if (finished || sending) return
  sending = true
  error.textContent = '正在提交…'
  try {
    await request(method, answer)
    finish('验证通过', '请返回聊天，重新发送上一条消息。')
    setTimeout(() => app.close(), 1200)
  } catch (reason) {
    error.textContent = reason.message
    if (method === 'turnstile' && !finished && turnstileWidget !== undefined && typeof window.turnstile?.reset === 'function') window.turnstile.reset(turnstileWidget)
  } finally {
    sending = false
  }
}

function setupBiometrics() {
  const manager = app.BiometricManager
  if (!manager || !app.isVersionAtLeast('7.2')) return
  const reason = {reason: '确认由你本人发起本次对话'}
  const authenticate = () => manager.authenticate(reason, success => {
    if (success) submit('biometrics', 'authenticated')
    else error.textContent = '生物识别未完成，请重试或选择其他方式。'
  })
  manager.init(() => {
    if (!manager.isBiometricAvailable) return
    element('biometrics').hidden = false
    element('bio').onclick = () => {
      error.textContent = ''
      if (manager.isAccessGranted) return authenticate()
      if (manager.isAccessRequested) return manager.openSettings()
      manager.requestAccess(reason, granted => {
        if (granted) authenticate()
        else error.textContent = '未获得授权，可以选择其他方式。'
      })
    }
  })
}

function toggle(button, panel) {
  error.textContent = ''
  panel.hidden = !panel.hidden
  button.setAttribute('aria-expanded', String(!panel.hidden))
  return !panel.hidden
}

function setupTurnstile(sitekey) {
  const button = element('cloud')
  const panel = element('widget')
  let loading = false
  element('cloud-method').hidden = false
  button.onclick = () => {
    if (!toggle(button, panel) || loading || turnstileWidget !== undefined) return
    const render = () => {
      loading = false
      if (finished) return
      if (typeof window.turnstile?.render !== 'function') {
        panel.textContent = '浏览器检查初始化失败，请收起后重试或选择其他方式。'
        return
      }
      panel.textContent = ''
      try {
        turnstileWidget = window.turnstile.render(panel, {
          sitekey, action: 'topicgram', cData: challenge,
          size: panel.clientWidth < 310 ? 'compact' : 'normal',
          callback: token => submit('turnstile', token),
          'error-callback': () => { error.textContent = '浏览器检查暂不可用，请选择其他方式。' }
        })
      } catch {
        panel.textContent = '浏览器检查初始化失败，请收起后重试或选择其他方式。'
      }
    }
    if (typeof window.turnstile?.render === 'function') return render()
    const script = document.createElement('script')
    loading = true
    panel.textContent = '正在加载…'
    script.src = 'https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit'
    script.onload = () => {
      if (typeof window.turnstile?.ready === 'function') window.turnstile.ready(render)
      else render()
    }
    script.onerror = () => {
      loading = false
      panel.textContent = '无法连接 Cloudflare，请收起后重试或选择其他方式。'
    }
    panel.append(script)
  }
}

function makeButton(label, onClick) {
  const button = document.createElement('button')
  button.textContent = label
  button.onclick = onClick
  return button
}

function drawPuzzle({size, boxRows, grid}) {
  const boxCols = size / boxRows
  const values = grid.split('')
  const board = element('board')
  const pad = element('pad')
  const send = element('submit')
  element('rules').textContent = `每行、每列和每个 ${boxRows}×${boxCols} 宫内分别填入 1 至 ${size}，数字不能重复。`
  board.style.gridTemplateColumns = `repeat(${size}, minmax(0, 1fr))`
  board.replaceChildren()
  pad.replaceChildren()
  const select = index => {
    board.querySelector('.selected')?.classList.remove('selected')
    selected = index
    board.children[selected].classList.add('selected')
  }
  values.forEach((digit, index) => {
    const row = Math.floor(index / size) + 1
    const column = index % size + 1
    const cell = makeButton(digit === '0' ? '' : digit, () => select(index))
    cell.disabled = digit !== '0'
    if (column % boxCols === 0 && column < size) cell.classList.add('right')
    if (row % boxRows === 0 && row < size) cell.classList.add('bottom')
    cell.setAttribute('aria-label', `第 ${row} 行，第 ${column} 列`)
    board.append(cell)
  })
  select(values.indexOf('0'))
  function enter(digit) {
    error.textContent = ''
    values[selected] = digit
    board.children[selected].textContent = digit === '0' ? '' : digit
    send.disabled = values.includes('0')
    if (digit !== '0' && send.disabled) {
      const next = values.indexOf('0', selected + 1)
      select(next === -1 ? values.indexOf('0') : next)
    }
  }
  for (let digit = 1; digit <= size; digit++) pad.append(makeButton(digit, () => enter(String(digit))))
  pad.append(makeButton('⌫', () => enter('0')))
  send.onclick = () => submit('sudoku', values.join(''))
}

function setupSudoku(levels) {
  const labels = {easy: '简单 4×4', medium: '中等 6×6', hard: '困难 9×9'}
  async function choose(next) {
    if (level === next) return
    level = next
    error.textContent = ''
    element('rules').textContent = '正在生成题目…'
    element('board').replaceChildren()
    element('pad').replaceChildren()
    element('submit').disabled = true
    for (const button of element('levels').children) button.setAttribute('aria-pressed', String(button.value === next))
    try {
      const puzzle = await request('puzzle')
      if (level === next) drawPuzzle(puzzle)
    } catch (reason) {
      if (level !== next) return
      level = null
      element('rules').textContent = '加载失败，请点击难度重试。'
    }
  }
  for (const name of levels) {
    const button = makeButton(labels[name], () => choose(name))
    button.value = name
    element('levels').append(button)
  }
  element('sudoku').onclick = () => {
    if (toggle(element('sudoku'), element('game')) && !level) choose(levels[0])
  }
}

async function start() {
  app?.ready()
  if (!app?.initData || !challenge) return finish('请从 Telegram 打开', '请在私聊中点击机器人发送的验证按钮。')
  app.expand()
  const options = await request('options')
  const deadline = Date.now() + options.seconds * 1000
  function tick() {
    const left = Math.ceil((deadline - Date.now()) / 1000)
    if (left <= 0) return expire()
    element('timer').textContent = `${Math.floor(left / 60)}:${String(left % 60).padStart(2, '0')}`
    element('timer').classList.toggle('urgent', left <= 30)
  }
  countdown = setInterval(tick, 1000)
  tick()
  if (finished) return
  element('status').textContent = '任选一种方式完成验证，即可继续对话。'
  element('methods').hidden = false
  setupSudoku(options.levels)
  if (options.siteKey) setupTurnstile(options.siteKey)
  if (options.biometrics) setupBiometrics()
}

start().catch(() => {
  if (!finished) finish('暂时无法加载', '请返回聊天，重新打开验证页面。')
})
