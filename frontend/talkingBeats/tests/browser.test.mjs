import assert from 'node:assert/strict'
import { after, before, test } from 'node:test'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { existsSync } from 'node:fs'
import { chromium } from 'playwright'
import { createServer } from 'vite'

let server
let browser
let baseURL
const password = '  A long test passphrase 界  '
const alice = { id: 1, username: 'alice' }
const bob = { id: 2, username: 'bob' }
const seedTopic = { id: 1, title: 'Favourite records', description: 'What are you listening to?', author: 'bob', author_id: 2, date_created: '2026-12-01 12:00:00' }

before(async () => {
  server = await createServer({ server: { host: '127.0.0.1', port: 0, strictPort: true, open: false } })
  await server.listen()
  baseURL = `http://127.0.0.1:${server.httpServer.address().port}`
  browser = await chromium.launch({
    headless: true,
    ...(existsSync(chromium.executablePath()) ? { executablePath: chromium.executablePath() } : { channel: 'chrome' }),
  })
}, { timeout: 60000 })

after(async () => {
  await browser?.close()
  await server?.close()
})

async function setup(t, overrides = {}) {
  const context = await browser.newContext()
  t.after(() => context.close())
  const page = await context.newPage()
  page.setDefaultTimeout(8000)
  const pageErrors = []
  page.on('pageerror', (error) => pageErrors.push(error.message))
  t.after(() => assert.deepEqual(pageErrors, [], 'the page must not throw uncaught errors'))
  const state = { user: null, topics: [{ ...seedTopic }], failures: new Map(), calls: [], delayTopics: false, releaseTopics: null, ...overrides }

  // Intercept every API route so tests never read or modify a real forum database.
  await page.route(`${baseURL}/api/**`, async (route) => {
    const request = route.request()
    const path = new URL(request.url()).pathname
    const method = request.method()
    const json = request.postData() ? request.postDataJSON() : undefined
    state.calls.push({ path, method, json })
    const send = (status, body) => route.fulfill({ status, contentType: 'application/json', ...(status === 204 ? {} : { body: JSON.stringify(body) }) })
    const failure = state.failures.get(`${method} ${path}`)
    if (failure) {
      if (failure.html) return route.fulfill({ status: failure.status, contentType: 'text/html', body: '<html>Unavailable</html>' })
      return send(failure.status, { error: failure.message })
    }
    if (path === '/api/auth/me' && method === 'GET') return state.user ? send(200, state.user) : send(401, { error: 'Not signed in' })
    if (path === '/api/auth/register' && method === 'POST') {
      state.user = { id: 1, username: json.username.trim() }
      return send(201, state.user)
    }
    if (path === '/api/auth/login' && method === 'POST') {
      if (json.password !== password || !['alice', 'bob'].includes(json.username)) return send(401, { error: 'Invalid username or password' })
      state.user = json.username === 'alice' ? alice : bob
      return send(200, state.user)
    }
    if (path === '/api/auth/logout' && method === 'POST') {
      state.user = null
      return send(204)
    }
    if (path === '/api/topics' && method === 'GET') {
      const topics = structuredClone(state.topics)
      if (state.delayTopics) await new Promise((resolve) => { state.releaseTopics = resolve })
      return send(200, topics)
    }
    if (method === 'GET' && /^\/api\/topics\/\d+$/.test(path)) {
      if (state.topicReady) await state.topicReady
      const id = Number(path.split('/').pop())
      const topic = state.topics.find((topic) => topic.id === id)
      return topic ? send(200, topic) : send(404, { error: 'Topic not found' })
    }
    if (path.startsWith('/api/topics') && method !== 'GET') {
      if (!state.user) return send(401, { error: 'Not signed in' })
      if (json) assert.deepEqual(Object.keys(json).sort(), ['description', 'title'], 'the client must never send author IDs')
      if (path === '/api/topics' && method === 'POST') {
        const topic = { ...json, id: Math.max(0, ...state.topics.map((topic) => topic.id)) + 1, author: state.user.username, author_id: state.user.id, date_created: '2026-12-17 10:00:00' }
        state.topics.push(topic)
        return send(201, topic)
      }
      const id = Number(path.split('/').pop())
      const topic = state.topics.find((topic) => topic.id === id)
      if (!topic) return send(404, { error: 'Resource not found' })
      if (topic.author_id !== state.user.id) return send(403, { error: 'You do not own this resource' })
      if (method === 'PUT') {
        Object.assign(topic, json)
        return send(200, topic)
      }
      if (method === 'DELETE') {
        state.topics = state.topics.filter((topic) => topic.id !== id)
        return send(204)
      }
    }
    return send(500, { error: `Unexpected test request: ${method} ${path}` })
  })
  await page.goto(baseURL)
  try {
    await page.getByRole('heading', { name: 'Favourite records' }).waitFor()
  } catch (error) {
    error.message += `\nPage diagnostics: ${JSON.stringify({ body: await page.locator('body').innerText(), pageErrors, calls: state.calls })}`
    throw error
  }
  return { page, state }
}

async function signIn(page, username = 'alice', value = password) {
  await page.getByRole('button', { name: 'Sign in', exact: true }).click()
  await page.getByLabel('Username', { exact: true }).fill(username)
  await page.getByLabel('Password', { exact: true }).fill(value)
  await page.getByRole('button', { name: 'Continue', exact: true }).click()
}

test('account buttons sit above the full-width topics list on desktop and mobile', async (t) => {
  const { page } = await setup(t)
  const header = page.getByRole('banner')
  const signInButton = header.getByRole('button', { name: 'Sign in' })
  const registerButton = header.getByRole('button', { name: 'Register' })
  await registerButton.waitFor()
  for (const [width, height] of [[1280, 720], [390, 844], [320, 568]]) {
    await page.setViewportSize({ width, height })
    const brand = await header.getByRole('heading', { name: 'TalkingBeats' }).boundingBox()
    const login = await signInButton.boundingBox()
    const register = await registerButton.boundingBox()
    const card = await page.getByRole('article').boundingBox()
    assert.ok(login.x >= brand.x + brand.width && register.x >= login.x + login.width, 'account buttons sit to the right of the title')
    assert.ok(card.y > register.y + register.height, 'topics sit below the header')
    assert.ok(Math.abs(card.x - brand.x) < 1, 'topics align with the site title')
    assert.ok(Math.abs(card.x + card.width - register.x - register.width) < 1, 'topics extend to the right edge of Register')
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth))
  }
  assert.equal(await page.getByRole('dialog').count(), 0)
  await registerButton.click()
  const register = page.getByRole('dialog', { name: 'Register' })
  await register.getByLabel('Password', { exact: true }).fill('temporary')
  assert.ok(await register.evaluate((dialog) => dialog.scrollWidth <= dialog.clientWidth))
  await page.keyboard.press('Escape')
  await register.waitFor({ state: 'hidden' })
  assert.ok(await registerButton.evaluate((button) => button === document.activeElement))
  await signInButton.click()
  const login = page.getByRole('dialog', { name: 'Sign in' })
  assert.equal(await login.getByLabel('Password', { exact: true }).inputValue(), '')
  await login.getByRole('button', { name: 'Cancel' }).click()
  await login.waitFor({ state: 'hidden' })
  assert.ok(await signInButton.evaluate((button) => button === document.activeElement))
})

test('visitors can open a topic, reload its details, and return to the list', async (t) => {
  const second = { ...seedTopic, id: 42, title: 'Live albums', description: 'Which concert recordings do you love?' }
  const details = Promise.withResolvers()
  const { page } = await setup(t, { topics: [seedTopic, second], topicReady: details.promise })
  const firstLink = page.getByRole('link', { name: seedTopic.title })
  assert.equal(await firstLink.getAttribute('href'), '/topics/1')
  await page.getByRole('link', { name: second.title }).click()
  await page.waitForURL(`${baseURL}/topics/42`)
  await page.getByRole('status').filter({ hasText: 'Loading topic…' }).waitFor()
  details.resolve()
  const article = page.getByRole('article', { name: second.title })
  const heading = article.getByRole('heading', { name: second.title, level: 2 })
  await heading.waitFor()
  await article.getByText(second.description, { exact: true }).waitFor()
  await article.getByText('By bob').waitFor()
  assert.equal(await article.locator('time').getAttribute('datetime'), '2026-12-01T12:00:00Z')
  await page.getByRole('heading', { name: 'Posts', exact: true }).waitFor()
  await page.getByRole('banner').getByRole('button', { name: 'Sign in' }).waitFor()
  assert.equal(await firstLink.count(), 0)

  second.description = 'Updated after opening the topic.'
  await page.reload()
  await heading.waitFor()
  await article.getByText(second.description, { exact: true }).waitFor()
  await page.getByRole('link', { name: /Back to topics/ }).click()
  await page.waitForURL(`${baseURL}/`)
  await firstLink.waitFor()
})

test('invalid IDs skip the API and topic errors keep the back link available', async (t) => {
  const { page, state } = await setup(t)
  const alert = page.getByRole('alert')
  for (const id of ['abc', '0', '-1']) {
    await page.goto(`${baseURL}/topics/${id}`)
    await alert.filter({ hasText: 'Invalid topic ID' }).waitFor()
    assert.ok(!state.calls.some((call) => call.path === `/api/topics/${id}`))
  }
  await page.goto(`${baseURL}/topics/999`)
  await alert.filter({ hasText: 'Topic not found' }).waitFor()
  assert.equal(await page.getByRole('article').count(), 0)

  state.failures.set('GET /api/topics/1', { status: 500, message: 'Could not load topic.' })
  await page.goto(`${baseURL}/topics/1`)
  await alert.filter({ hasText: 'Could not load topic.' }).waitFor()
  await page.getByRole('link', { name: /Back to topics/ }).click()
  await page.getByRole('link', { name: seedTopic.title }).waitFor()
})

test('registration, refresh, owned topic CRUD, logout, and login', async (t) => {
  const { page, state } = await setup(t)
  assert.equal(await page.getByRole('button', { name: 'Edit topic' }).count(), 0)
  await page.getByRole('button', { name: 'Register', exact: true }).click()
  await page.getByLabel('Username', { exact: true }).fill('alice')
  await page.getByLabel('Password', { exact: true }).fill(password)
  await page.getByRole('button', { name: 'Create account' }).click()
  await page.getByRole('button', { name: 'Sign out', exact: true }).waitFor()
  assert.equal(state.calls.find((call) => call.path === '/api/auth/register').json.password, password)
  await page.reload()
  await page.getByRole('button', { name: 'Sign out', exact: true }).waitFor()
  assert.deepEqual(await page.evaluate(() => Object.keys(localStorage)), [])

  const createTopicButton = page.getByRole('button', { name: 'Create a topic' })
  await createTopicButton.click()
  const form = page.getByRole('dialog', { name: 'Create a topic' })
  await form.getByLabel('Title', { exact: true }).fill('A new discovery')
  await form.getByLabel('Description', { exact: true }).fill('Tell me about your favourite new artist.')
  await form.getByRole('button', { name: 'Publish topic' }).click()
  let card = page.getByRole('article', { name: 'A new discovery' })
  await card.waitFor()
  assert.equal(await page.getByRole('button', { name: 'Edit topic' }).count(), 1)
  await form.waitFor({ state: 'hidden' })
  await createTopicButton.click()
  assert.equal(await form.getByLabel('Title', { exact: true }).inputValue(), '')
  await form.getByRole('button', { name: 'Cancel' }).click()
  await card.getByRole('button', { name: 'Edit topic' }).click()
  await card.getByLabel('Title', { exact: true }).fill('An updated discovery')
  await card.getByRole('button', { name: 'Save changes' }).click()
  card = page.getByRole('article', { name: 'An updated discovery' })
  await card.getByRole('button', { name: 'Edit topic' }).waitFor()
  await card.getByRole('button', { name: 'Delete topic' }).click()
  await card.getByRole('button', { name: 'Keep topic' }).click()
  assert.equal(state.topics.length, 2)
  await card.getByRole('button', { name: 'Delete topic' }).click()
  await card.getByRole('button', { name: 'Confirm delete' }).click()
  await card.waitFor({ state: 'hidden' })
  assert.equal(state.topics.length, 1)
  await page.getByRole('button', { name: 'Sign out', exact: true }).click()
  await page.getByRole('button', { name: 'Sign in', exact: true }).waitFor()
  assert.equal(await createTopicButton.count(), 0)
  await signIn(page, 'alice', 'wrong')
  await page.getByRole('alert').filter({ hasText: 'Invalid username or password' }).waitFor()
  await page.getByLabel('Password', { exact: true }).fill(password)
  await page.getByRole('button', { name: 'Continue', exact: true }).click()
  await page.getByRole('button', { name: 'Sign out', exact: true }).waitFor()
})

test('permission errors keep the session and draft; expiry clears protected controls', async (t) => {
  const own = { ...seedTopic, id: 2, author: 'alice', author_id: 1, title: 'My topic' }
  const { page, state } = await setup(t, { user: alice, topics: [{ ...seedTopic }, own] })
  const card = page.getByRole('article', { name: 'My topic' })
  await card.getByRole('button', { name: 'Edit topic' }).click()
  await card.getByLabel('Title', { exact: true }).fill('My unsaved draft')
  state.failures.set('PUT /api/topics/2', { status: 403, message: 'You do not own this resource' })
  await card.getByRole('button', { name: 'Save changes' }).click()
  await card.getByRole('alert').filter({ hasText: 'permission' }).waitFor()
  assert.equal(await card.getByLabel('Title', { exact: true }).inputValue(), 'My unsaved draft')
  assert.equal(await page.getByRole('button', { name: 'Sign out', exact: true }).count(), 1)
  state.failures.delete('PUT /api/topics/2')
  state.user = null
  await card.getByRole('button', { name: 'Save changes' }).click()
  await page.getByText('Your session has expired. Sign in to continue.', { exact: true }).waitFor()
  await page.getByRole('button', { name: 'Sign in', exact: true }).waitFor()
  assert.equal(await page.getByRole('button', { name: 'Edit topic' }).count(), 0)
  assert.equal(await page.getByRole('button', { name: 'Create a topic' }).count(), 0)
})

test('session lookup and logout failures can be retried', async (t) => {
  const failures = new Map([['GET /api/auth/me', { status: 500, message: 'Session service unavailable' }]])
  const { page, state } = await setup(t, { user: alice, failures })
  await page.getByRole('alert').filter({ hasText: 'Session service unavailable' }).waitFor()
  assert.equal(await page.getByRole('heading', { name: 'Favourite records' }).count(), 1)
  state.failures.clear()
  await page.getByRole('button', { name: 'Retry session' }).click()
  await page.getByRole('button', { name: 'Sign out', exact: true }).waitFor()
  state.failures.set('POST /api/auth/logout', { status: 500, message: 'Sign out unavailable' })
  await page.getByRole('button', { name: 'Sign out', exact: true }).click()
  await page.getByRole('alert').filter({ hasText: 'Sign out unavailable' }).waitFor()
  assert.equal(await page.getByRole('button', { name: 'Create a topic' }).count(), 1)
  state.failures.clear()
  await page.getByRole('button', { name: 'Sign out', exact: true }).click()
  await page.getByRole('button', { name: 'Sign in', exact: true }).waitFor()
})

test('a non-JSON topic failure shows an error and can be retried', async (t) => {
  const { page, state } = await setup(t)
  state.failures.set('GET /api/topics', { status: 502, html: true })
  await page.getByRole('button', { name: 'Refresh topics' }).click()
  await page.getByRole('alert').filter({ hasText: '502' }).waitFor()
  state.failures.clear()
  await page.getByRole('button', { name: 'Retry topics' }).click()
  await page.getByRole('alert').waitFor({ state: 'hidden' })
  assert.equal(await page.getByRole('heading', { name: 'Favourite records' }).count(), 1)
})

test('an older topic refresh cannot overwrite a completed create', async (t) => {
  const { page, state } = await setup(t, { user: alice })
  await page.getByRole('button', { name: 'Sign out', exact: true }).waitFor()
  state.delayTopics = true
  const started = page.waitForRequest((request) => new URL(request.url()).pathname === '/api/topics' && request.method() === 'GET')
  await page.getByRole('button', { name: 'Refresh topics' }).click()
  await started
  await page.getByRole('button', { name: 'Create a topic' }).click()
  const form = page.getByRole('dialog', { name: 'Create a topic' })
  await form.getByLabel('Title', { exact: true }).fill('Keep this new topic')
  await form.getByLabel('Description', { exact: true }).fill('A new conversation.')
  await form.getByRole('button', { name: 'Publish topic' }).click()
  await page.getByRole('heading', { name: 'Keep this new topic' }).waitFor()
  const response = page.waitForResponse((response) => new URL(response.url()).pathname === '/api/topics' && response.request().method() === 'GET')
  state.releaseTopics()
  await (await response).finished()
  await page.evaluate(() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve))))
  assert.equal(await page.getByRole('heading', { name: 'Keep this new topic' }).count(), 1)
})

test('account switching updates ownership controls and the layout fits mobile', async (t) => {
  const { page } = await setup(t)
  await signIn(page, 'alice')
  await page.getByRole('button', { name: 'Sign out', exact: true }).waitFor()
  assert.equal(await page.getByRole('button', { name: 'Edit topic' }).count(), 0)
  await page.getByRole('button', { name: 'Sign out', exact: true }).click()
  await signIn(page, 'bob')
  await page.getByRole('button', { name: 'Edit topic' }).waitFor()
  const screenshotPath = process.env.BROWSER_SCREENSHOT_PATH || join(tmpdir(), 'talkingbeats-react.png')
  await page.screenshot({ path: screenshotPath, fullPage: true })
  t.diagnostic(`Screenshot: ${screenshotPath}`)
  await page.setViewportSize({ width: 390, height: 844 })
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), 'the page must not overflow on mobile')
})
