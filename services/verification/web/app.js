const app = window.Telegram?.WebApp
const challenge = new URLSearchParams(location.search).get('challenge')
const element = id => document.getElementById(id)
const error = element('error')
let finished = false
let sending = false
let countdown
let selected
let turnstileWidget
let heading = {
  title: element('title').firstElementChild.textContent,
  status: element('status').firstElementChild.textContent
}
let headingTransition
let headingPending
let activePanel
let panelAnimations = []

function setHeading(title, status) {
  heading = {title, status}
  for (const [id, value] of Object.entries(heading)) element(id).setAttribute('aria-label', value)
  if (headingTransition) {
    headingPending = heading
    return
  }
  const layers = Object.entries(heading).map(([id, value]) => ({
    container: element(id),
    current: element(id).firstElementChild,
    next: element(id).lastElementChild,
    height: element(id).getBoundingClientRect().height,
    value
  })).filter(({current, value}) => current.textContent !== value)
  if (!layers.length) return
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
    for (const {current, value} of layers) current.textContent = value
    return
  }
  const animations = []
  for (const {container, current, next, height, value} of layers) {
    next.textContent = value
    current.classList.add('text-exit')
    next.classList.add('text-enter')
    animations.push(container.animate([{height: `${height}px`}, {height: `${next.getBoundingClientRect().height}px`}], {
      duration: 220,
      easing: getComputedStyle(container).getPropertyValue('--motion-emphasized').trim(),
      fill: 'both'
    }))
  }
  headingTransition = Promise.all(animations.map(animation => animation.finished)).then(() => {
    for (const {current, next} of layers) {
      current.textContent = next.textContent
      current.classList.remove('text-exit')
      next.textContent = ''
      next.classList.remove('text-enter')
    }
    for (const animation of animations) animation.cancel()
    headingTransition = undefined
    if (headingPending) {
      const pending = headingPending
      headingPending = undefined
      setHeading(pending.title, pending.status)
    }
  })
}

function showPanel(next) {
  if (activePanel === next) return
  const container = element('panels')
  const panels = [element('methods'), element('result')]
  const visible = panels.filter(panel => !panel.hidden)
  const height = container.getBoundingClientRect().height
  const states = new Map(visible.map(panel => {
    const style = getComputedStyle(panel)
    return [panel, {opacity: style.opacity, transform: style.transform}]
  }))
  for (const animation of panelAnimations) animation.cancel()
  panelAnimations = []
  activePanel = next
  container.classList.remove('transitioning')
  for (const panel of panels) {
    panel.hidden = panel !== next
    panel.inert = panel !== next
  }
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
  const nextHeight = container.getBoundingClientRect().height
  const options = {duration: 260, easing: getComputedStyle(container).getPropertyValue('--motion-emphasized').trim(), fill: 'both'}
  if (next) panelAnimations.push(next.animate([
    states.get(next) || {opacity: 0, transform: 'translateY(12px)'},
    {opacity: 1, transform: 'translateY(0)'}
  ], options))
  for (const panel of visible.filter(panel => panel !== next)) {
    panel.hidden = false
    panelAnimations.push(panel.animate([states.get(panel), {opacity: 0, transform: 'translateY(-12px)'}], options))
  }
  if (visible.length) {
    container.classList.add('transitioning')
    panelAnimations.push(container.animate([{height: `${height}px`}, {height: `${nextHeight}px`}], options))
  }
  const animations = panelAnimations
  Promise.all(animations.map(animation => animation.finished)).then(() => {
    if (panelAnimations !== animations) return
    for (const panel of panels) panel.hidden = panel !== activePanel
    container.classList.remove('transitioning')
    for (const animation of animations) animation.cancel()
    panelAnimations = []
  }).catch(() => {})
}

function finish(title, message, success = false) {
  finished = true
  clearInterval(countdown)
  showTimer(false)
  setHeading(title, message)
  const result = element('result')
  showPanel(success ? result : undefined)
  if (success) {
    const ring = result.querySelector('.result-ring')
    const current = getComputedStyle(ring)
    ring.style.strokeDasharray = current.strokeDasharray
    ring.style.strokeDashoffset = current.strokeDashoffset
    ring.style.transform = current.transform
    result.classList.add('success')
    ring.getBoundingClientRect()
    ring.style.strokeDasharray = '100 0'
  } else {
    result.classList.remove('success')
  }
  element('close').hidden = !app
}

element('close').onclick = () => app.close()

function expire() {
  finish('本次验证已结束', '如果还未通过，请返回私聊发送 /retry 重新验证。')
}

function showTimer(visible) {
  const timer = element('timer')
  timer.classList.toggle('faded', !visible)
  timer.setAttribute('aria-hidden', String(!visible))
}

async function request(method, answer) {
  const response = await fetch('api', {
    method: 'POST',
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify({initData: app.initData, challenge, method, answer})
  })
  if (response.status === 410 || response.status === 401) expire()
  if (response.status === 422) throw new Error(method === 'sudoku' ? '答案有误，请检查盘面。' : '验证未通过，请重试或换一种方式。')
  if (!response.ok) throw new Error('暂时无法验证，请稍后重试。')
  if (response.status !== 204) return response.json()
}

async function submit(method, answer) {
  if (finished || sending) return
  sending = true
  const previousHeading = heading
  error.textContent = ''
  setHeading('正在提交验证', '正在确认验证结果，请稍候…')
  showTimer(false)
  const result = element('result')
  result.classList.remove('success')
  showPanel(result)
  try {
    await request(method, answer)
    if (finished) return
    finish('验证通过', '请返回聊天，重新发送上一条消息。', true)
    setTimeout(() => app.close(), 1200)
  } catch (reason) {
    if (finished) return
    setHeading(previousHeading.title, previousHeading.status)
    error.textContent = reason.message
    showPanel(element('methods'))
    showTimer(true)
    if (method === 'turnstile' && turnstileWidget !== undefined && typeof window.turnstile?.reset === 'function') window.turnstile.reset(turnstileWidget)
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
      if (finished || turnstileWidget !== undefined) return
      if (typeof window.turnstile?.render !== 'function') {
        panel.textContent = '浏览器检查初始化失败，请收起后重试或选择其他方式。'
        return
      }
      panel.textContent = ''
      try {
        turnstileWidget = window.turnstile.render(panel, {
          sitekey, action: 'badelgram', cData: challenge,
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
    window.onBadelgramTurnstileLoad = render
    script.src = 'https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit&onload=onBadelgramTurnstileLoad'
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

function setupSudoku() {
  let loaded = false
  let loading = false
  element('sudoku').onclick = async () => {
    if (finished || !toggle(element('sudoku'), element('game')) || loading || loaded) return
    loading = true
    error.textContent = ''
    element('rules').textContent = '正在生成题目…'
    element('board').replaceChildren()
    element('pad').replaceChildren()
    element('submit').disabled = true
    try {
      const puzzle = await request('puzzle')
      if (finished) return
      drawPuzzle(puzzle)
      loaded = true
    } catch (reason) {
      if (!finished) element('rules').textContent = '加载失败，请收起数独后重新打开以重试。'
    } finally {
      loading = false
    }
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
  const source = options.contentRisk ? '聊天内容' : '账号特征'
  setHeading(heading.title, `由于${source}触发风控规则，请任选一种方式完成验证后继续对话。`)
  setupSudoku()
  if (options.siteKey) setupTurnstile(options.siteKey)
  if (options.biometrics) setupBiometrics()
  showPanel(element('methods'))
}

start().catch(() => {
  if (!finished) finish('暂时无法加载', '请返回聊天，重新打开验证页面。')
})
