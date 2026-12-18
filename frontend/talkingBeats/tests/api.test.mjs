import assert from 'node:assert/strict'
import { test } from 'node:test'
import { ApiError, apiRequest } from '../src/api/client.ts'

test('JSON requests include session cookies and preserve credentials exactly', async (t) => {
  const credentials = { username: 'alice', password: '  A long passphrase 界  ' }
  t.mock.method(globalThis, 'fetch', async (path, options) => {
    assert.equal(path, '/api/auth/login')
    assert.equal(options.method, 'POST')
    assert.equal(options.credentials, 'same-origin')
    assert.equal(options.headers.get('Content-Type'), 'application/json')
    assert.deepEqual(JSON.parse(options.body), credentials)
    return Response.json({ id: 1, username: 'alice' })
  })
  assert.deepEqual(await apiRequest('/api/auth/login', { method: 'POST', json: credentials }), { id: 1, username: 'alice' })
})

test('empty successful responses do not attempt JSON decoding', async (t) => {
  t.mock.method(globalThis, 'fetch', async () => new Response(null, { status: 204 }))
  assert.equal(await apiRequest('/api/auth/logout', { method: 'POST' }), undefined)
})

test('API errors preserve status and the server message', async (t) => {
  t.mock.method(globalThis, 'fetch', async () => Response.json({ error: 'Invalid username or password' }, { status: 401 }))
  await assert.rejects(apiRequest('/api/auth/login'), (error) => {
    assert.ok(error instanceof ApiError)
    assert.equal(error.status, 401)
    assert.equal(error.message, 'Invalid username or password')
    return true
  })
})

test('proxy errors without JSON still produce a useful API error', async (t) => {
  t.mock.method(globalThis, 'fetch', async () => new Response('<html>Unavailable</html>', { status: 502 }))
  await assert.rejects(apiRequest('/api/topics'), (error) => {
    assert.ok(error instanceof ApiError)
    assert.equal(error.status, 502)
    assert.match(error.message, /502/)
    return true
  })
})
